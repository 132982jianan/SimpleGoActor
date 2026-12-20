package manager

import (
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"
	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	roomactor "simplegoactor/server/room/modules/gomoku/actor"
	"simplegoactor/server/room/modules/gomoku/model"
)

// GomokuRoomManager 负责在 GomokuRoomActor 邮箱内串行驱动五子棋对弈、重连与结算
type GomokuRoomManager struct{}

// 功能：初始化纯内存对局房间并向双方下发开局全量棋盘快照
func (gomokuRoomManager *GomokuRoomManager) HandleRoomCreate(
	gomokuRoomActor *roomactor.GomokuRoomActor,
	roomCreateGomokuAsk *rpcpb.RoomCreateGomokuAsk,
) (*rpcpb.RoomCreateGomokuAnswer, error) {
	gomokuRoomActor.State.RoomID = roomCreateGomokuAsk.GetRoomId()
	gomokuRoomActor.State.Board = model.NewGomokuBoard()
	gomokuRoomActor.State.BlackPlayer = &roomactor.RoomPlayerSlot{
		PlayerID:   roomCreateGomokuAsk.GetBlackPlayerId(),
		GameNodeID: roomCreateGomokuAsk.GetBlackGameNodeId(),
		Brief:      roomCreateGomokuAsk.GetBlackBrief(),
		Color:      clientpb.GomokuColor_GOMOKU_COLOR_BLACK,
		Online:     true,
	}
	gomokuRoomActor.State.WhitePlayer = &roomactor.RoomPlayerSlot{
		PlayerID:   roomCreateGomokuAsk.GetWhitePlayerId(),
		GameNodeID: roomCreateGomokuAsk.GetWhiteGameNodeId(),
		Brief:      roomCreateGomokuAsk.GetWhiteBrief(),
		Color:      clientpb.GomokuColor_GOMOKU_COLOR_WHITE,
		Online:     true,
	}

	slog.Info("gomoku room created",
		"roomId", gomokuRoomActor.State.RoomID,
		"blackPlayerId", gomokuRoomActor.State.BlackPlayer.PlayerID,
		"whitePlayerId", gomokuRoomActor.State.WhitePlayer.PlayerID,
	)

	snapshotPush := gomokuRoomManager.buildRoomSnapshot(gomokuRoomActor.State, false)
	gomokuRoomManager.pushToSlot(gomokuRoomActor.State.BlackPlayer, clientpb.MsgId_GOMOKU_ROOM_SNAPSHOT_PUSH, snapshotPush)
	gomokuRoomManager.pushToSlot(gomokuRoomActor.State.WhitePlayer, clientpb.MsgId_GOMOKU_ROOM_SNAPSHOT_PUSH, snapshotPush)

	return &rpcpb.RoomCreateGomokuAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：处理玩家落子，校验并广播落子结果，若达成五连或满盘和棋则触发终局结算
func (gomokuRoomManager *GomokuRoomManager) HandleRoomMove(
	gomokuRoomActor *roomactor.GomokuRoomActor,
	roomPlayerMoveAsk *rpcpb.RoomPlayerMoveAsk,
) (*rpcpb.RoomPlayerMoveAnswer, error) {
	selfSlot, _ := gomokuRoomActor.State.FindPlayerSlot(roomPlayerMoveAsk.GetPlayerId())
	if selfSlot == nil {
		return &rpcpb.RoomPlayerMoveAnswer{Code: clientpb.ErrorCode_GOMOKU_NOT_IN_ROOM}, nil
	}

	errorCode := gomokuRoomActor.State.Board.PlaceStone(roomPlayerMoveAsk.GetRow(), roomPlayerMoveAsk.GetCol(), selfSlot.Color)
	if errorCode != clientpb.ErrorCode_ERROR_CODE_OK {
		return &rpcpb.RoomPlayerMoveAnswer{Code: errorCode}, nil
	}

	movePush := &clientpb.GomokuMovePush{
		RoomId:    gomokuRoomActor.State.RoomID,
		PlayerId:  selfSlot.PlayerID,
		Color:     selfSlot.Color,
		Row:       roomPlayerMoveAsk.GetRow(),
		Col:       roomPlayerMoveAsk.GetCol(),
		MoveCount: gomokuRoomActor.State.Board.MoveCount,
		NextTurn:  gomokuRoomActor.State.Board.CurrentTurn,
	}
	gomokuRoomManager.pushToSlot(gomokuRoomActor.State.BlackPlayer, clientpb.MsgId_GOMOKU_MOVE_PUSH, movePush)
	gomokuRoomManager.pushToSlot(gomokuRoomActor.State.WhitePlayer, clientpb.MsgId_GOMOKU_MOVE_PUSH, movePush)

	if gomokuRoomActor.State.Board.Finished {
		gomokuRoomManager.finishGame(gomokuRoomActor)
	}
	return &rpcpb.RoomPlayerMoveAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：处理玩家主动认输并立即触发终局结算
func (gomokuRoomManager *GomokuRoomManager) HandleRoomResign(
	gomokuRoomActor *roomactor.GomokuRoomActor,
	roomPlayerResignAsk *rpcpb.RoomPlayerResignAsk,
) (*rpcpb.RoomPlayerResignAnswer, error) {
	if gomokuRoomActor.State.Board.Finished {
		return &rpcpb.RoomPlayerResignAnswer{Code: clientpb.ErrorCode_GOMOKU_GAME_ALREADY_OVER}, nil
	}
	selfSlot, opponentSlot := gomokuRoomActor.State.FindPlayerSlot(roomPlayerResignAsk.GetPlayerId())
	if selfSlot == nil || opponentSlot == nil {
		return &rpcpb.RoomPlayerResignAnswer{Code: clientpb.ErrorCode_GOMOKU_NOT_IN_ROOM}, nil
	}

	gomokuRoomActor.State.Board.Finished = true
	gomokuRoomActor.State.Board.WinnerColor = opponentSlot.Color
	gomokuRoomActor.State.Board.EndReason = clientpb.GomokuEndReason_GOMOKU_END_RESIGN
	gomokuRoomManager.finishGame(gomokuRoomActor)

	return &rpcpb.RoomPlayerResignAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：处理玩家发起求和并向对手推送求和邀请
func (gomokuRoomManager *GomokuRoomManager) HandleRoomDrawOffer(
	gomokuRoomActor *roomactor.GomokuRoomActor,
	roomPlayerDrawOfferAsk *rpcpb.RoomPlayerDrawOfferAsk,
) (*rpcpb.RoomPlayerDrawOfferAnswer, error) {
	if gomokuRoomActor.State.Board.Finished {
		return &rpcpb.RoomPlayerDrawOfferAnswer{Code: clientpb.ErrorCode_GOMOKU_GAME_ALREADY_OVER}, nil
	}
	selfSlot, opponentSlot := gomokuRoomActor.State.FindPlayerSlot(roomPlayerDrawOfferAsk.GetPlayerId())
	if selfSlot == nil || opponentSlot == nil {
		return &rpcpb.RoomPlayerDrawOfferAnswer{Code: clientpb.ErrorCode_GOMOKU_NOT_IN_ROOM}, nil
	}
	if gomokuRoomActor.State.Board.PendingDrawFromID != 0 {
		return &rpcpb.RoomPlayerDrawOfferAnswer{Code: clientpb.ErrorCode_GOMOKU_DRAW_ALREADY_PENDING}, nil
	}

	gomokuRoomActor.State.Board.PendingDrawFromID = selfSlot.PlayerID
	drawOfferPush := &clientpb.GomokuDrawOfferPush{
		RoomId:       gomokuRoomActor.State.RoomID,
		FromPlayerId: selfSlot.PlayerID,
	}
	gomokuRoomManager.pushToSlot(opponentSlot, clientpb.MsgId_GOMOKU_DRAW_OFFER_PUSH, drawOfferPush)

	return &rpcpb.RoomPlayerDrawOfferAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：处理玩家回应求和，同意则触发和棋终局，拒绝则清除待回应状态继续对弈
func (gomokuRoomManager *GomokuRoomManager) HandleRoomDrawRespond(
	gomokuRoomActor *roomactor.GomokuRoomActor,
	roomPlayerDrawRespondAsk *rpcpb.RoomPlayerDrawRespondAsk,
) (*rpcpb.RoomPlayerDrawRespondAnswer, error) {
	if gomokuRoomActor.State.Board.Finished {
		return &rpcpb.RoomPlayerDrawRespondAnswer{Code: clientpb.ErrorCode_GOMOKU_GAME_ALREADY_OVER}, nil
	}
	selfSlot, _ := gomokuRoomActor.State.FindPlayerSlot(roomPlayerDrawRespondAsk.GetPlayerId())
	if selfSlot == nil {
		return &rpcpb.RoomPlayerDrawRespondAnswer{Code: clientpb.ErrorCode_GOMOKU_NOT_IN_ROOM}, nil
	}
	fromPlayerID := gomokuRoomActor.State.Board.PendingDrawFromID
	if fromPlayerID == 0 {
		return &rpcpb.RoomPlayerDrawRespondAnswer{Code: clientpb.ErrorCode_GOMOKU_DRAW_NOT_PENDING}, nil
	}
	if fromPlayerID == selfSlot.PlayerID {
		return &rpcpb.RoomPlayerDrawRespondAnswer{Code: clientpb.ErrorCode_GOMOKU_DRAW_CANNOT_RESPOND_SELF}, nil
	}

	gomokuRoomActor.State.Board.PendingDrawFromID = 0
	drawResultPush := &clientpb.GomokuDrawResultPush{
		RoomId:       gomokuRoomActor.State.RoomID,
		FromPlayerId: fromPlayerID,
		RespPlayerId: selfSlot.PlayerID,
		Accepted:     roomPlayerDrawRespondAsk.GetAccept(),
	}
	gomokuRoomManager.pushToSlot(gomokuRoomActor.State.BlackPlayer, clientpb.MsgId_GOMOKU_DRAW_RESULT_PUSH, drawResultPush)
	gomokuRoomManager.pushToSlot(gomokuRoomActor.State.WhitePlayer, clientpb.MsgId_GOMOKU_DRAW_RESULT_PUSH, drawResultPush)

	if roomPlayerDrawRespondAsk.GetAccept() {
		gomokuRoomActor.State.Board.Finished = true
		gomokuRoomActor.State.Board.WinnerColor = clientpb.GomokuColor_GOMOKU_COLOR_NONE
		gomokuRoomActor.State.Board.EndReason = clientpb.GomokuEndReason_GOMOKU_END_DRAW_AGREED
		gomokuRoomManager.finishGame(gomokuRoomActor)
	}

	return &rpcpb.RoomPlayerDrawRespondAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：标记玩家断线并仅向对手推送离线状态（绝不判负、绝不毁房）
func (gomokuRoomManager *GomokuRoomManager) HandleRoomPlayerOffline(
	gomokuRoomActor *roomactor.GomokuRoomActor,
	roomPlayerOfflineAsk *rpcpb.RoomPlayerOfflineAsk,
) (*rpcpb.RoomPlayerOfflineAnswer, error) {
	selfSlot, opponentSlot := gomokuRoomActor.State.FindPlayerSlot(roomPlayerOfflineAsk.GetPlayerId())
	if selfSlot == nil {
		return &rpcpb.RoomPlayerOfflineAnswer{Ok: false}, nil
	}
	selfSlot.Online = false
	slog.Info("gomoku room player offline", "roomId", gomokuRoomActor.State.RoomID, "playerId", selfSlot.PlayerID)

	if opponentSlot != nil && opponentSlot.Online {
		gomokuRoomManager.pushToSlot(opponentSlot, clientpb.MsgId_GOMOKU_PLAYER_STATUS_PUSH, &clientpb.GomokuPlayerStatusPush{
			RoomId:   gomokuRoomActor.State.RoomID,
			PlayerId: selfSlot.PlayerID,
			Online:   false,
		})
	}
	return &rpcpb.RoomPlayerOfflineAnswer{Ok: true}, nil
}

// 功能：玩家断线重连后更新最新 GameNodeId，向对手推送上线状态并向本人下发全量棋盘快照
func (gomokuRoomManager *GomokuRoomManager) HandleRoomPlayerReconnect(
	gomokuRoomActor *roomactor.GomokuRoomActor,
	roomPlayerReconnectAsk *rpcpb.RoomPlayerReconnectAsk,
) (*rpcpb.RoomPlayerReconnectAnswer, error) {
	if gomokuRoomActor.State.Board.Finished {
		return &rpcpb.RoomPlayerReconnectAnswer{Code: clientpb.ErrorCode_GOMOKU_ROOM_NOT_FOUND}, nil
	}
	selfSlot, opponentSlot := gomokuRoomActor.State.FindPlayerSlot(roomPlayerReconnectAsk.GetPlayerId())
	if selfSlot == nil {
		return &rpcpb.RoomPlayerReconnectAnswer{Code: clientpb.ErrorCode_GOMOKU_NOT_IN_ROOM}, nil
	}

	selfSlot.GameNodeID = roomPlayerReconnectAsk.GetGameNodeId()
	if roomPlayerReconnectAsk.GetBrief() != nil {
		selfSlot.Brief = roomPlayerReconnectAsk.GetBrief()
	}
	selfSlot.Online = true

	slog.Info("gomoku room player reconnected",
		"roomId", gomokuRoomActor.State.RoomID,
		"playerId", selfSlot.PlayerID,
		"newGameNodeId", selfSlot.GameNodeID,
	)

	if opponentSlot != nil && opponentSlot.Online {
		gomokuRoomManager.pushToSlot(opponentSlot, clientpb.MsgId_GOMOKU_PLAYER_STATUS_PUSH, &clientpb.GomokuPlayerStatusPush{
			RoomId:   gomokuRoomActor.State.RoomID,
			PlayerId: selfSlot.PlayerID,
			Online:   true,
		})
	}

	snapshotPush := gomokuRoomManager.buildRoomSnapshot(gomokuRoomActor.State, true)
	gomokuRoomManager.pushToSlot(selfSlot, clientpb.MsgId_GOMOKU_ROOM_SNAPSHOT_PUSH, snapshotPush)

	return &rpcpb.RoomPlayerReconnectAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：停服时关闭房间 Actor
func (gomokuRoomManager *GomokuRoomManager) HandleRoomShutdown(
	gomokuRoomActor *roomactor.GomokuRoomActor,
) (*rpcpb.RoomShutdownAnswer, error) {
	gomokuRoomActor.Close()
	return &rpcpb.RoomShutdownAnswer{}, nil
}

func (gomokuRoomManager *GomokuRoomManager) finishGame(gomokuRoomActor *roomactor.GomokuRoomActor) {
	board := gomokuRoomActor.State.Board
	var winnerPlayerID int64
	if board.WinnerColor == clientpb.GomokuColor_GOMOKU_COLOR_BLACK {
		winnerPlayerID = gomokuRoomActor.State.BlackPlayer.PlayerID
	} else if board.WinnerColor == clientpb.GomokuColor_GOMOKU_COLOR_WHITE {
		winnerPlayerID = gomokuRoomActor.State.WhitePlayer.PlayerID
	}

	slog.Info("gomoku game finished",
		"roomId", gomokuRoomActor.State.RoomID,
		"reason", board.EndReason.String(),
		"winnerColor", board.WinnerColor.String(),
		"winnerPlayerId", winnerPlayerID,
		"moveCount", board.MoveCount,
	)

	playerSlots := []*roomactor.RoomPlayerSlot{gomokuRoomActor.State.BlackPlayer, gomokuRoomActor.State.WhitePlayer}
	nowMillis := time.Now().UnixMilli()
	roomID := gomokuRoomActor.State.RoomID

	type playerSettleTask struct {
		playerID   int64
		gameNodeID int32
		online     bool
		scoreDelta int32
		resultType int32
		settleAsk  *rpcpb.GameGomokuSettleAsk
	}
	settleTasks := make([]playerSettleTask, 0, 2)
	for _, playerSlot := range playerSlots {
		if playerSlot == nil {
			continue
		}
		scoreDelta, resultType := gomokuRoomManager.computePlayerOutcome(playerSlot.Color, board.WinnerColor)
		settleTasks = append(settleTasks, playerSettleTask{
			playerID:   playerSlot.PlayerID,
			gameNodeID: playerSlot.GameNodeID,
			online:     playerSlot.Online,
			scoreDelta: scoreDelta,
			resultType: resultType,
			settleAsk: &rpcpb.GameGomokuSettleAsk{
				PlayerId:       playerSlot.PlayerID,
				RoomId:         roomID,
				Reason:         board.EndReason,
				WinnerColor:    board.WinnerColor,
				WinnerPlayerId: winnerPlayerID,
				WinningLine:    board.WinningLine,
				ScoreDelta:     scoreDelta,
				ResultType:     resultType,
			},
		})
	}

	// 异步编排严格因果顺序：先销毁 Center 房间路由，再回调双方 Game 结算并推送 GomokuGameOverPush
	rpc.PostAsync("FinishGomokuRoomSettle", func() {
		if _, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.GomokuRemoveRoute, &rpcpb.CenterGomokuRemoveRouteAsk{
			RoomId: roomID,
		}); err != nil {
			slog.Warn("remove gomoku room route from center failed", "roomId", roomID, "error", err)
		}

		for _, settleTask := range settleTasks {
			settledOnline := false
			if settleTask.online && settleTask.gameNodeID > 0 {
				settleAnswer, err := rpc.CallGame(settleTask.gameNodeID, rpcpb.GameRpcServiceClient.GomokuSettle, settleTask.settleAsk)
				if err == nil && settleAnswer.GetSettled() {
					settledOnline = true
				} else if err != nil {
					slog.Warn("online gomoku settle rpc failed, falling back to offline mongo update",
						"playerId", settleTask.playerID,
						"gameNodeId", settleTask.gameNodeID,
						"error", err,
					)
				}
			}
			if !settledOnline {
				if err := gomokuRoomManager.offlineSettlePlayer(settleTask.playerID, settleTask.scoreDelta, settleTask.resultType, nowMillis); err != nil {
					slog.Error("offline gomoku settle mongo update failed",
						"playerId", settleTask.playerID,
						"scoreDelta", settleTask.scoreDelta,
						"resultType", settleTask.resultType,
						"error", err,
					)
				} else {
					slog.Info("offline gomoku settle persisted to mongo",
						"playerId", settleTask.playerID,
						"scoreDelta", settleTask.scoreDelta,
						"resultType", settleTask.resultType,
					)
				}
			}
		}
	})

	// 销毁本房间 Actor
	gomokuRoomActor.Close()
}

// 功能：离线玩家终局结算原子落库（使用 MongoDB 5.0 聚合管道更新保证积分最低为 0）
func (gomokuRoomManager *GomokuRoomManager) offlineSettlePlayer(
	playerID int64,
	scoreDelta int32,
	resultType int32,
	nowMillis int64,
) error {
	var winIncrement, loseIncrement, drawIncrement int32
	switch resultType {
	case 1:
		winIncrement = 1
	case 2:
		loseIncrement = 1
	case 3:
		drawIncrement = 1
	}

	updatePipeline := mongodriver.Pipeline{
		{{Key: "$set", Value: bson.D{
			{Key: "score", Value: bson.D{{Key: "$max", Value: bson.A{
				int32(0),
				bson.D{{Key: "$add", Value: bson.A{"$score", scoreDelta}}},
			}}}},
			{Key: "win_count", Value: bson.D{{Key: "$add", Value: bson.A{"$win_count", winIncrement}}}},
			{Key: "lose_count", Value: bson.D{{Key: "$add", Value: bson.A{"$lose_count", loseIncrement}}}},
			{Key: "draw_count", Value: bson.D{{Key: "$add", Value: bson.A{"$draw_count", drawIncrement}}}},
			{Key: "updated_at", Value: nowMillis},
		}}},
	}

	_, err := mongo.Db.DbPlayer.UpdateOne(bson.M{"_id": playerID}, updatePipeline)
	return err
}

func (gomokuRoomManager *GomokuRoomManager) computePlayerOutcome(
	myColor clientpb.GomokuColor,
	winnerColor clientpb.GomokuColor,
) (scoreDelta int32, resultType int32) {
	if winnerColor == clientpb.GomokuColor_GOMOKU_COLOR_NONE {
		return 0, 3 // 平
	}
	if myColor == winnerColor {
		return config.Global().ScoreWinDelta, 1 // 胜
	}
	return -config.Global().ScoreLoseDelta, 2 // 负
}

func (gomokuRoomManager *GomokuRoomManager) buildRoomSnapshot(gomokuRoomActorState *roomactor.GomokuRoomActorState, isReconnect bool) *clientpb.GomokuRoomSnapshotPush {
	return &clientpb.GomokuRoomSnapshotPush{
		RoomId:            gomokuRoomActorState.RoomID,
		BoardSize:         model.BoardSize,
		Cells:             gomokuRoomActorState.Board.SnapshotCells(),
		CurrentTurn:       gomokuRoomActorState.Board.CurrentTurn,
		MoveCount:         gomokuRoomActorState.Board.MoveCount,
		LastMove:          gomokuRoomActorState.Board.LastMovePoint(),
		BlackPlayer:       toRoomPlayerPB(gomokuRoomActorState.BlackPlayer),
		WhitePlayer:       toRoomPlayerPB(gomokuRoomActorState.WhitePlayer),
		PendingDrawFromId: gomokuRoomActorState.Board.PendingDrawFromID,
		IsReconnect:       isReconnect,
	}
}

func toRoomPlayerPB(playerSlot *roomactor.RoomPlayerSlot) *clientpb.GomokuRoomPlayer {
	if playerSlot == nil {
		return nil
	}
	return &clientpb.GomokuRoomPlayer{
		Brief:  playerSlot.Brief,
		Color:  playerSlot.Color,
		Online: playerSlot.Online,
	}
}

func (gomokuRoomManager *GomokuRoomManager) pushToSlot(playerSlot *roomactor.RoomPlayerSlot, msgID clientpb.MsgId, pushMessage proto.Message) {
	if playerSlot == nil || !playerSlot.Online || playerSlot.GameNodeID <= 0 {
		return
	}
	bodyBytes, err := proto.Marshal(pushMessage)
	if err != nil {
		slog.Error("marshal room push msg failed", "msgId", msgID.String(), "error", err)
		return
	}
	rpc.PostGame(playerSlot.GameNodeID, rpcpb.GameRpcServiceClient.PushClientMsg, &rpcpb.GamePushClientMsgAsk{
		PlayerId: playerSlot.PlayerID,
		MsgId:    int32(msgID),
		Body:     bodyBytes,
	})
}
