package manager

import (
	"fmt"
	"log/slog"
	"math/rand/v2"

	matchactor "simplegoactor/server/center/modules/gomokumatch/actor"
	"simplegoactor/server/center/modules/gomokumatch/model"
	"simplegoactor/server/center/modules/gomokuroommgr"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
)

// GomokuMatchManager 负责在 GomokuMatchActor 邮箱内串行管理全局 FIFO 匹配队列与成局建房
type GomokuMatchManager struct {
	roomMgrService *gomokuroommgr.GomokuRoomMgrService `inject:""`
	idService      *id.IDService                       `inject:""`
}

// 功能：在邮箱内处理玩家入队请求，满 2 人立即随机黑白并轮询选健康 Room 建房
func (gomokuMatchManager *GomokuMatchManager) HandleMatchStart(
	gomokuMatchActor *matchactor.GomokuMatchActor,
	centerGomokuMatchStartAsk *rpcpb.CenterGomokuMatchStartAsk,
) (*rpcpb.CenterGomokuMatchStartAnswer, error) {
	gomokuMatchActor.State.EnsureInitialized()
	playerID := centerGomokuMatchStartAsk.GetPlayerId()
	if playerID <= 0 {
		return &rpcpb.CenterGomokuMatchStartAnswer{Code: clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM}, nil
	}
	if _, alreadyQueued := gomokuMatchActor.State.PlayerID2EntryMap[playerID]; alreadyQueued {
		return &rpcpb.CenterGomokuMatchStartAnswer{Code: clientpb.ErrorCode_GOMOKU_ALREADY_MATCHING}, nil
	}

	// 防重校验：确认玩家当前没有未结束对局
	routeAnswer, err := gomokuMatchManager.roomMgrService.RequestQueryRoute(&rpcpb.CenterGomokuQueryRouteAsk{
		PlayerId: playerID,
	})
	if err != nil {
		slog.Error("query room route during match start failed", "playerId", playerID, "error", err)
		return &rpcpb.CenterGomokuMatchStartAnswer{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE}, nil
	}
	if routeAnswer.GetInRoom() {
		return &rpcpb.CenterGomokuMatchStartAnswer{Code: clientpb.ErrorCode_GOMOKU_ALREADY_IN_ROOM}, nil
	}

	matchEntry := &model.MatchEntry{
		PlayerID:   playerID,
		GameNodeID: centerGomokuMatchStartAsk.GetGameNodeId(),
		Brief:      centerGomokuMatchStartAsk.GetBrief(),
	}
	gomokuMatchActor.State.Queue = append(gomokuMatchActor.State.Queue, matchEntry)
	gomokuMatchActor.State.PlayerID2EntryMap[playerID] = matchEntry

	slog.Info("player joined gomoku match queue",
		"playerId", playerID,
		"gameNodeId", centerGomokuMatchStartAsk.GetGameNodeId(),
		"queueLen", len(gomokuMatchActor.State.Queue),
	)

	// 凑满 2 人立即成局
	if len(gomokuMatchActor.State.Queue) >= 2 {
		firstEntry := gomokuMatchActor.State.Queue[0]
		secondEntry := gomokuMatchActor.State.Queue[1]
		gomokuMatchActor.State.Queue = gomokuMatchActor.State.Queue[2:]
		delete(gomokuMatchActor.State.PlayerID2EntryMap, firstEntry.PlayerID)
		delete(gomokuMatchActor.State.PlayerID2EntryMap, secondEntry.PlayerID)

		if err := gomokuMatchManager.createMatchedRoom(firstEntry, secondEntry); err != nil {
			slog.Error("create matched gomoku room failed",
				"firstPlayerId", firstEntry.PlayerID,
				"secondPlayerId", secondEntry.PlayerID,
				"error", err,
			)
			// 将先排队的玩家放回队首，当前触发者返回错误由 Game 原地退豆
			gomokuMatchActor.State.Queue = append([]*model.MatchEntry{firstEntry}, gomokuMatchActor.State.Queue...)
			gomokuMatchActor.State.PlayerID2EntryMap[firstEntry.PlayerID] = firstEntry
			return &rpcpb.CenterGomokuMatchStartAnswer{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE}, nil
		}
	}

	return &rpcpb.CenterGomokuMatchStartAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：在邮箱内将玩家从匹配队列移除（仅移出成功返回 removed=true，供 Game 决定是否退豆）
func (gomokuMatchManager *GomokuMatchManager) HandleMatchCancel(
	gomokuMatchActor *matchactor.GomokuMatchActor,
	centerGomokuMatchCancelAsk *rpcpb.CenterGomokuMatchCancelAsk,
) (*rpcpb.CenterGomokuMatchCancelAnswer, error) {
	gomokuMatchActor.State.EnsureInitialized()
	playerID := centerGomokuMatchCancelAsk.GetPlayerId()
	if _, exists := gomokuMatchActor.State.PlayerID2EntryMap[playerID]; !exists {
		return &rpcpb.CenterGomokuMatchCancelAnswer{
			Code:    clientpb.ErrorCode_GOMOKU_NOT_MATCHING,
			Removed: false,
		}, nil
	}

	delete(gomokuMatchActor.State.PlayerID2EntryMap, playerID)
	remainingQueue := gomokuMatchActor.State.Queue[:0]
	for _, entry := range gomokuMatchActor.State.Queue {
		if entry.PlayerID != playerID {
			remainingQueue = append(remainingQueue, entry)
		}
	}
	gomokuMatchActor.State.Queue = remainingQueue

	slog.Info("player cancelled gomoku match",
		"playerId", playerID,
		"queueLen", len(gomokuMatchActor.State.Queue),
	)
	return &rpcpb.CenterGomokuMatchCancelAnswer{
		Code:    clientpb.ErrorCode_ERROR_CODE_OK,
		Removed: true,
	}, nil
}

// 功能：停服时关闭匹配队列单例 Actor
func (gomokuMatchManager *GomokuMatchManager) HandleMatchShutdown(
	gomokuMatchActor *matchactor.GomokuMatchActor,
) (*rpcpb.CenterActorShutdownAnswer, error) {
	gomokuMatchActor.Close()
	return &rpcpb.CenterActorShutdownAnswer{}, nil
}

func (gomokuMatchManager *GomokuMatchManager) createMatchedRoom(
	firstEntry *model.MatchEntry,
	secondEntry *model.MatchEntry,
) error {
	blackPlayer := firstEntry
	whitePlayer := secondEntry
	if rand.IntN(2) == 1 {
		blackPlayer = secondEntry
		whitePlayer = firstEntry
	}

	roomNode, err := rpc.PickHealthyRoomNode()
	if err != nil {
		return err
	}
	roomID, err := gomokuMatchManager.idService.NextRoomID()
	if err != nil {
		return err
	}

	createAnswer, err := rpc.CallGomokuRoom(roomNode.NodeID, rpcpb.GomokuRoomRpcServiceClient.CreateGomokuRoom, &rpcpb.RoomCreateGomokuAsk{
		RoomId:          roomID,
		BlackPlayerId:   blackPlayer.PlayerID,
		BlackGameNodeId: blackPlayer.GameNodeID,
		BlackBrief:      blackPlayer.Brief,
		WhitePlayerId:   whitePlayer.PlayerID,
		WhiteGameNodeId: whitePlayer.GameNodeID,
		WhiteBrief:      whitePlayer.Brief,
	})
	if err != nil {
		return err
	}
	if createAnswer.GetCode() != clientpb.ErrorCode_ERROR_CODE_OK {
		return fmt.Errorf("create gomoku room failed: %s", createAnswer.GetCode().String())
	}

	// 登记双向房间路由，支撑断线重连
	_, err = gomokuMatchManager.roomMgrService.RequestRegisterRoute(&rpcpb.RoomMgrRegisterRouteAsk{
		RoomId:        roomID,
		RoomNodeId:    roomNode.NodeID,
		BlackPlayerId: blackPlayer.PlayerID,
		WhitePlayerId: whitePlayer.PlayerID,
	})
	if err != nil {
		slog.Error("register room route failed after room created", "roomId", roomID, "error", err)
	}

	// 异步通知双方 Game 节点匹配成功并绑定房间路由
	rpc.PostGame(blackPlayer.GameNodeID, rpcpb.GameRpcServiceClient.GomokuMatchSuccess, &rpcpb.GameGomokuMatchSuccessAsk{
		PlayerId:   blackPlayer.PlayerID,
		RoomId:     roomID,
		RoomNodeId: roomNode.NodeID,
		MyColor:    clientpb.GomokuColor_GOMOKU_COLOR_BLACK,
	})
	rpc.PostGame(whitePlayer.GameNodeID, rpcpb.GameRpcServiceClient.GomokuMatchSuccess, &rpcpb.GameGomokuMatchSuccessAsk{
		PlayerId:   whitePlayer.PlayerID,
		RoomId:     roomID,
		RoomNodeId: roomNode.NodeID,
		MyColor:    clientpb.GomokuColor_GOMOKU_COLOR_WHITE,
	})

	slog.Info("gomoku match succeeded",
		"roomId", roomID,
		"roomNodeId", roomNode.NodeID,
		"blackPlayerId", blackPlayer.PlayerID,
		"whitePlayerId", whitePlayer.PlayerID,
	)
	return nil
}
