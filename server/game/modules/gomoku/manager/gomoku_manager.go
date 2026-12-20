package manager

import (
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/session"
)

// GomokuManager 负责在 PlayerActor 邮箱内串行处理五子棋无锁扣退豆、匹配接入、对局转发与终局结算
type GomokuManager struct {
	selfGameNodeID int32
	gomokuConfig   config.GomokuConfig
	sessionService *session.SessionService
}

// NewGomokuManager 创建 Game 侧五子棋领域管理器
func NewGomokuManager(
	selfGameNodeID int32,
	gomokuConfig config.GomokuConfig,
	sessionService *session.SessionService,
) *GomokuManager {
	return &GomokuManager{
		selfGameNodeID: selfGameNodeID,
		gomokuConfig:   gomokuConfig,
		sessionService: sessionService,
	}
}

// 功能：在 PlayerActor 邮箱内串行校验余额与状态，预扣 50 豆并调用 Center 入队（失败立即回滚）
func (gomokuManager *GomokuManager) HandleMatchStart(
	playerActor *playeractor.PlayerActor,
	_ *clientpb.GomokuMatchStartReq,
) {
	playerModel := playerActor.State.Player
	if playerActor.State.Matching {
		gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_MATCH_START_RESP, &clientpb.GomokuMatchStartResp{
			Code:  clientpb.ErrorCode_GOMOKU_ALREADY_MATCHING,
			Beans: playerModel.Beans,
		})
		return
	}
	if playerActor.State.RoomID > 0 {
		gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_MATCH_START_RESP, &clientpb.GomokuMatchStartResp{
			Code:  clientpb.ErrorCode_GOMOKU_ALREADY_IN_ROOM,
			Beans: playerModel.Beans,
		})
		return
	}
	entryFee := gomokuManager.gomokuConfig.MatchEntryFee
	if playerModel.Beans < entryFee {
		gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_MATCH_START_RESP, &clientpb.GomokuMatchStartResp{
			Code:  clientpb.ErrorCode_BEANS_NOT_ENOUGH,
			Beans: playerModel.Beans,
		})
		return
	}

	// 串行预扣入场欢乐豆
	playerModel.Beans -= entryFee
	playerModel.UpdatedAt = time.Now().UnixMilli()
	playerActor.State.Matching = true
	playerActor.State.Dirty = true

	matchAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.GomokuMatchStart, &rpcpb.CenterGomokuMatchStartAsk{
		PlayerId:   playerModel.PlayerID,
		GameNodeId: gomokuManager.selfGameNodeID,
		Brief:      playerModel.ToBrief(),
	})
	if err != nil || matchAnswer.GetCode() != clientpb.ErrorCode_ERROR_CODE_OK {
		// 远端入队失败立即原地回滚预扣欢乐豆
		playerModel.Beans += entryFee
		playerModel.UpdatedAt = time.Now().UnixMilli()
		playerActor.State.Matching = false

		errorCode := clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE
		if err == nil && matchAnswer.GetCode() != clientpb.ErrorCode_ERROR_CODE_OK {
			errorCode = matchAnswer.GetCode()
		}
		slog.Warn("center gomoku match start failed, rolled back entry fee",
			"playerId", playerModel.PlayerID,
			"code", errorCode.String(),
			"error", err,
		)
		gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_MATCH_START_RESP, &clientpb.GomokuMatchStartResp{
			Code:  errorCode,
			Beans: playerModel.Beans,
		})
		gomokuManager.pushPlayerInfo(playerActor.State)
		return
	}

	gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_MATCH_START_RESP, &clientpb.GomokuMatchStartResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		EntryFee: entryFee,
		Beans:    playerModel.Beans,
	})
	gomokuManager.pushPlayerInfo(playerActor.State)
}

// 功能：在 PlayerActor 邮箱内取消匹配，仅当 Center 确认 removed == true 时才退还 50 豆
func (gomokuManager *GomokuManager) HandleMatchCancel(
	playerActor *playeractor.PlayerActor,
	_ *clientpb.GomokuMatchCancelReq,
) {
	playerModel := playerActor.State.Player
	if !playerActor.State.Matching {
		gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_MATCH_CANCEL_RESP, &clientpb.GomokuMatchCancelResp{
			Code:     clientpb.ErrorCode_GOMOKU_NOT_MATCHING,
			Refunded: false,
			Beans:    playerModel.Beans,
		})
		return
	}

	cancelAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.GomokuMatchCancel, &rpcpb.CenterGomokuMatchCancelAsk{
		PlayerId: playerModel.PlayerID,
	})
	if err != nil {
		slog.Warn("center gomoku match cancel rpc failed", "playerId", playerModel.PlayerID, "error", err)
		gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_MATCH_CANCEL_RESP, &clientpb.GomokuMatchCancelResp{
			Code:     clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
			Refunded: false,
			Beans:    playerModel.Beans,
		})
		return
	}

	playerActor.State.Matching = false
	if cancelAnswer.GetRemoved() {
		entryFee := gomokuManager.gomokuConfig.MatchEntryFee
		playerModel.Beans += entryFee
		playerModel.UpdatedAt = time.Now().UnixMilli()
		playerActor.State.Dirty = true
		gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_MATCH_CANCEL_RESP, &clientpb.GomokuMatchCancelResp{
			Code:        clientpb.ErrorCode_ERROR_CODE_OK,
			Refunded:    true,
			RefundBeans: entryFee,
			Beans:       playerModel.Beans,
		})
	} else {
		// Center 未移出说明已成局出队，严禁退豆
		gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_MATCH_CANCEL_RESP, &clientpb.GomokuMatchCancelResp{
			Code:     clientpb.ErrorCode_GOMOKU_NOT_MATCHING,
			Refunded: false,
			Beans:    playerModel.Beans,
		})
	}
	gomokuManager.pushPlayerInfo(playerActor.State)
}

// 功能：接收 Center 匹配成功通知，绑定本地房间路由并向客户端推送 GomokuMatchSuccessPush
func (gomokuManager *GomokuManager) HandlePlayerMatchSuccess(
	playerActor *playeractor.PlayerActor,
	ask *rpcpb.PlayerGomokuMatchSuccessAsk,
) (*rpcpb.PlayerGomokuMatchSuccessAnswer, error) {
	playerActor.State.Matching = false
	playerActor.State.RoomID = ask.GetRoomId()
	playerActor.State.RoomNodeID = ask.GetRoomNodeId()

	gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_MATCH_SUCCESS_PUSH, &clientpb.GomokuMatchSuccessPush{
		RoomId:  ask.GetRoomId(),
		MyColor: ask.GetMyColor(),
	})
	gomokuManager.pushPlayerInfo(playerActor.State)
	return &rpcpb.PlayerGomokuMatchSuccessAnswer{Accepted: true}, nil
}

// 功能：转发玩家落子请求至对应 Room 节点
func (gomokuManager *GomokuManager) HandleMove(
	playerActor *playeractor.PlayerActor,
	request *clientpb.GomokuMoveReq,
) {
	if playerActor.State.RoomID <= 0 || playerActor.State.RoomID != request.GetRoomId() || playerActor.State.RoomNodeID <= 0 {
		gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_MOVE_RESP, &clientpb.GomokuMoveResp{
			Code: clientpb.ErrorCode_GOMOKU_NOT_IN_ROOM,
		})
		return
	}

	moveAnswer, err := rpc.CallGomokuRoom(playerActor.State.RoomNodeID, rpcpb.GomokuRoomRpcServiceClient.PlayerMove, &rpcpb.RoomPlayerMoveAsk{
		RoomId:   playerActor.State.RoomID,
		PlayerId: playerActor.State.Player.PlayerID,
		Row:      request.GetRow(),
		Col:      request.GetCol(),
	})
	errorCode := gomokuManager.resolveRoomCallCode(playerActor.State, err, func() clientpb.ErrorCode { return moveAnswer.GetCode() })
	gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_MOVE_RESP, &clientpb.GomokuMoveResp{
		Code: errorCode,
	})
}

// 功能：转发玩家主动认输请求至对应 Room 节点
func (gomokuManager *GomokuManager) HandleResign(
	playerActor *playeractor.PlayerActor,
	request *clientpb.GomokuResignReq,
) {
	if playerActor.State.RoomID <= 0 || playerActor.State.RoomID != request.GetRoomId() || playerActor.State.RoomNodeID <= 0 {
		gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_RESIGN_RESP, &clientpb.GomokuResignResp{
			Code: clientpb.ErrorCode_GOMOKU_NOT_IN_ROOM,
		})
		return
	}

	resignAnswer, err := rpc.CallGomokuRoom(playerActor.State.RoomNodeID, rpcpb.GomokuRoomRpcServiceClient.PlayerResign, &rpcpb.RoomPlayerResignAsk{
		RoomId:   playerActor.State.RoomID,
		PlayerId: playerActor.State.Player.PlayerID,
	})
	errorCode := gomokuManager.resolveRoomCallCode(playerActor.State, err, func() clientpb.ErrorCode { return resignAnswer.GetCode() })
	gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_RESIGN_RESP, &clientpb.GomokuResignResp{
		Code: errorCode,
	})
}

// 功能：转发玩家发起求和请求至对应 Room 节点
func (gomokuManager *GomokuManager) HandleDrawOffer(
	playerActor *playeractor.PlayerActor,
	request *clientpb.GomokuDrawOfferReq,
) {
	if playerActor.State.RoomID <= 0 || playerActor.State.RoomID != request.GetRoomId() || playerActor.State.RoomNodeID <= 0 {
		gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_DRAW_OFFER_RESP, &clientpb.GomokuDrawOfferResp{
			Code: clientpb.ErrorCode_GOMOKU_NOT_IN_ROOM,
		})
		return
	}

	drawOfferAnswer, err := rpc.CallGomokuRoom(playerActor.State.RoomNodeID, rpcpb.GomokuRoomRpcServiceClient.PlayerDrawOffer, &rpcpb.RoomPlayerDrawOfferAsk{
		RoomId:   playerActor.State.RoomID,
		PlayerId: playerActor.State.Player.PlayerID,
	})
	errorCode := gomokuManager.resolveRoomCallCode(playerActor.State, err, func() clientpb.ErrorCode { return drawOfferAnswer.GetCode() })
	gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_DRAW_OFFER_RESP, &clientpb.GomokuDrawOfferResp{
		Code: errorCode,
	})
}

// 功能：转发玩家回应求和请求至对应 Room 节点
func (gomokuManager *GomokuManager) HandleDrawRespond(
	playerActor *playeractor.PlayerActor,
	request *clientpb.GomokuDrawRespondReq,
) {
	if playerActor.State.RoomID <= 0 || playerActor.State.RoomID != request.GetRoomId() || playerActor.State.RoomNodeID <= 0 {
		gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_DRAW_RESPOND_RESP, &clientpb.GomokuDrawRespondResp{
			Code: clientpb.ErrorCode_GOMOKU_NOT_IN_ROOM,
		})
		return
	}

	drawRespondAnswer, err := rpc.CallGomokuRoom(playerActor.State.RoomNodeID, rpcpb.GomokuRoomRpcServiceClient.PlayerDrawRespond, &rpcpb.RoomPlayerDrawRespondAsk{
		RoomId:   playerActor.State.RoomID,
		PlayerId: playerActor.State.Player.PlayerID,
		Accept:   request.GetAccept(),
	})
	errorCode := gomokuManager.resolveRoomCallCode(playerActor.State, err, func() clientpb.ErrorCode { return drawRespondAnswer.GetCode() })
	gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_DRAW_RESPOND_RESP, &clientpb.GomokuDrawRespondResp{
		Code: errorCode,
	})
}

// 功能：在 PlayerActor 邮箱内串行执行终局战绩与积分结算，并推送 GomokuGameOverPush + PlayerInfoPush
func (gomokuManager *GomokuManager) HandlePlayerGomokuSettle(
	playerActor *playeractor.PlayerActor,
	ask *rpcpb.PlayerGomokuSettleAsk,
) (*rpcpb.PlayerGomokuSettleAnswer, error) {
	playerModel := playerActor.State.Player
	if playerActor.State.RoomID == ask.GetRoomId() {
		playerActor.State.RoomID = 0
		playerActor.State.RoomNodeID = 0
	}
	playerActor.State.Matching = false

	newScore := playerModel.Score + ask.GetScoreDelta()
	if newScore < 0 {
		newScore = 0
	}
	playerModel.Score = newScore
	switch ask.GetResultType() {
	case 1:
		playerModel.WinCount++
	case 2:
		playerModel.LoseCount++
	case 3:
		playerModel.DrawCount++
	}
	playerModel.UpdatedAt = time.Now().UnixMilli()
	playerActor.State.Dirty = true

	gomokuManager.sendMsg(playerActor.State.SessionID, clientpb.MsgId_GOMOKU_GAME_OVER_PUSH, &clientpb.GomokuGameOverPush{
		RoomId:         ask.GetRoomId(),
		Reason:         ask.GetReason(),
		WinnerColor:    ask.GetWinnerColor(),
		WinnerPlayerId: ask.GetWinnerPlayerId(),
		WinningLine:    ask.GetWinningLine(),
		MyScoreDelta:   ask.GetScoreDelta(),
		MyNewScore:     playerModel.Score,
		MyBeans:        playerModel.Beans,
	})
	gomokuManager.pushPlayerInfo(playerActor.State)

	slog.Info("player settled gomoku game online",
		"playerId", playerModel.PlayerID,
		"roomId", ask.GetRoomId(),
		"scoreDelta", ask.GetScoreDelta(),
		"newScore", playerModel.Score,
	)
	return &rpcpb.PlayerGomokuSettleAnswer{Settled: true}, nil
}

func (gomokuManager *GomokuManager) resolveRoomCallCode(
	playerState *playeractor.PlayerActorState,
	err error,
	extractCode func() clientpb.ErrorCode,
) clientpb.ErrorCode {
	if err != nil {
		return clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE
	}
	errorCode := extractCode()
	if errorCode == clientpb.ErrorCode_GOMOKU_ROOM_NOT_FOUND {
		playerState.RoomID = 0
		playerState.RoomNodeID = 0
		gomokuManager.pushPlayerInfo(playerState)
	}
	return errorCode
}

func (gomokuManager *GomokuManager) pushPlayerInfo(playerState *playeractor.PlayerActorState) {
	if playerState.Player == nil || playerState.SessionID <= 0 {
		return
	}
	gomokuManager.sessionService.NotifySendProto(
		playerState.SessionID,
		clientpb.MsgId_PLAYER_INFO_PUSH,
		playerState.Player.ToPlayerInfoPush(playerState.Matching, playerState.RoomID),
	)
}

func (gomokuManager *GomokuManager) sendMsg(sessionID int64, msgID clientpb.MsgId, protoMessage proto.Message) {
	if sessionID <= 0 {
		return
	}
	gomokuManager.sessionService.NotifySendProto(sessionID, msgID, protoMessage)
}
