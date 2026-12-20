package manager

import (
	"context"
	"log/slog"
	"math/rand/v2"

	matchactor "simplegoactor/server/center/modules/gomokumatch/actor"
	"simplegoactor/server/center/modules/gomokumatch/model"
	"simplegoactor/server/center/modules/gomokuroommgr"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
)

// GomokuMatchManager 负责在 GomokuMatchActor 邮箱内串行管理全局 FIFO 匹配队列与成局建房
type GomokuMatchManager struct {
	roomMgrService *gomokuroommgr.GomokuRoomMgrService
	idService      *db.IDService
}

// NewGomokuMatchManager 创建五子棋匹配管理器
func NewGomokuMatchManager(
	roomMgrService *gomokuroommgr.GomokuRoomMgrService,
	idService *db.IDService,
) *GomokuMatchManager {
	return &GomokuMatchManager{
		roomMgrService: roomMgrService,
		idService:      idService,
	}
}

// 功能：在邮箱内处理玩家入队请求，满 2 人立即随机黑白并轮询选健康 Room 建房
func (matchManager *GomokuMatchManager) HandleMatchStart(
	matchActor *matchactor.GomokuMatchActor,
	ask *rpcpb.CenterGomokuMatchStartAsk,
) (*rpcpb.CenterGomokuMatchStartAnswer, error) {
	ctx := matchActor.Context()
	matchActor.State.EnsureInitialized()
	playerID := ask.GetPlayerId()
	if playerID <= 0 {
		return &rpcpb.CenterGomokuMatchStartAnswer{Code: clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM}, nil
	}
	if _, alreadyQueued := matchActor.State.PlayerID2EntryMap[playerID]; alreadyQueued {
		return &rpcpb.CenterGomokuMatchStartAnswer{Code: clientpb.ErrorCode_GOMOKU_ALREADY_MATCHING}, nil
	}

	// 防重校验：确认玩家当前没有未结束对局
	routeAnswer, err := matchManager.roomMgrService.RequestQueryRoute(ctx, &rpcpb.CenterGomokuQueryRouteAsk{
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
		GameNodeID: ask.GetGameNodeId(),
		Brief:      ask.GetBrief(),
	}
	matchActor.State.Queue = append(matchActor.State.Queue, matchEntry)
	matchActor.State.PlayerID2EntryMap[playerID] = matchEntry

	slog.Info("player joined gomoku match queue",
		"playerId", playerID,
		"gameNodeId", ask.GetGameNodeId(),
		"queueLen", len(matchActor.State.Queue),
	)

	// 凑满 2 人立即成局
	if len(matchActor.State.Queue) >= 2 {
		firstEntry := matchActor.State.Queue[0]
		secondEntry := matchActor.State.Queue[1]
		matchActor.State.Queue = matchActor.State.Queue[2:]
		delete(matchActor.State.PlayerID2EntryMap, firstEntry.PlayerID)
		delete(matchActor.State.PlayerID2EntryMap, secondEntry.PlayerID)

		if err := matchManager.createMatchedRoom(ctx, firstEntry, secondEntry); err != nil {
			slog.Error("create matched gomoku room failed",
				"firstPlayerId", firstEntry.PlayerID,
				"secondPlayerId", secondEntry.PlayerID,
				"error", err,
			)
			// 将先排队的玩家放回队首，当前触发者返回错误由 Game 原地退豆
			matchActor.State.Queue = append([]*model.MatchEntry{firstEntry}, matchActor.State.Queue...)
			matchActor.State.PlayerID2EntryMap[firstEntry.PlayerID] = firstEntry
			return &rpcpb.CenterGomokuMatchStartAnswer{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE}, nil
		}
	}

	return &rpcpb.CenterGomokuMatchStartAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：在邮箱内将玩家从匹配队列移除（仅移出成功返回 removed=true，供 Game 决定是否退豆）
func (matchManager *GomokuMatchManager) HandleMatchCancel(
	matchActor *matchactor.GomokuMatchActor,
	ask *rpcpb.CenterGomokuMatchCancelAsk,
) (*rpcpb.CenterGomokuMatchCancelAnswer, error) {
	matchActor.State.EnsureInitialized()
	playerID := ask.GetPlayerId()
	if _, exists := matchActor.State.PlayerID2EntryMap[playerID]; !exists {
		return &rpcpb.CenterGomokuMatchCancelAnswer{
			Code:    clientpb.ErrorCode_GOMOKU_NOT_MATCHING,
			Removed: false,
		}, nil
	}

	delete(matchActor.State.PlayerID2EntryMap, playerID)
	remainingQueue := matchActor.State.Queue[:0]
	for _, entry := range matchActor.State.Queue {
		if entry.PlayerID != playerID {
			remainingQueue = append(remainingQueue, entry)
		}
	}
	matchActor.State.Queue = remainingQueue

	slog.Info("player cancelled gomoku match",
		"playerId", playerID,
		"queueLen", len(matchActor.State.Queue),
	)
	return &rpcpb.CenterGomokuMatchCancelAnswer{
		Code:    clientpb.ErrorCode_ERROR_CODE_OK,
		Removed: true,
	}, nil
}

// 功能：停服时关闭匹配队列单例 Actor
func (matchManager *GomokuMatchManager) HandleMatchShutdown(
	matchActor *matchactor.GomokuMatchActor,
) (*rpcpb.CenterActorShutdownAnswer, error) {
	matchActor.Close()
	return &rpcpb.CenterActorShutdownAnswer{}, nil
}

func (matchManager *GomokuMatchManager) createMatchedRoom(
	ctx context.Context,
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
	roomID, err := matchManager.idService.NextRoomID(ctx)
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
		return context.DeadlineExceeded
	}

	// 登记双向房间路由，支撑断线重连
	_, err = matchManager.roomMgrService.RequestRegisterRoute(ctx, &rpcpb.RoomMgrRegisterRouteAsk{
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
