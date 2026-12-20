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

// NewGomokuRoomManager 创建五子棋对局房间管理器
func NewGomokuRoomManager() *GomokuRoomManager {
	return &GomokuRoomManager{}
}

// 功能：初始化纯内存对局房间并向双方下发开局全量棋盘快照
func (roomManager *GomokuRoomManager) HandleRoomCreate(
	roomActor *roomactor.GomokuRoomActor,
	ask *rpcpb.RoomCreateGomokuAsk,
) (*rpcpb.RoomCreateGomokuAnswer, error) {
	roomActor.State.RoomID = ask.GetRoomId()
	roomActor.State.Board = model.NewGomokuBoard()
	roomActor.State.BlackPlayer = &roomactor.RoomPlayerSlot{
		PlayerID:   ask.GetBlackPlayerId(),
		GameNodeID: ask.GetBlackGameNodeId(),
		Brief:      ask.GetBlackBrief(),
		Color:      clientpb.GomokuColor_GOMOKU_COLOR_BLACK,
		Online:     true,
	}
	roomActor.State.WhitePlayer = &roomactor.RoomPlayerSlot{
		PlayerID:   ask.GetWhitePlayerId(),
		GameNodeID: ask.GetWhiteGameNodeId(),
		Brief:      ask.GetWhiteBrief(),
		Color:      clientpb.GomokuColor_GOMOKU_COLOR_WHITE,
		Online:     true,
	}

	slog.Info("gomoku room created",
		"roomId", roomActor.State.RoomID,
		"blackPlayerId", roomActor.State.BlackPlayer.PlayerID,
		"whitePlayerId", roomActor.State.WhitePlayer.PlayerID,
	)

	snapshotPush := roomManager.buildRoomSnapshot(roomActor.State, false)
	roomManager.pushToSlot(roomActor.State.BlackPlayer, clientpb.MsgId_GOMOKU_ROOM_SNAPSHOT_PUSH, snapshotPush)
	roomManager.pushToSlot(roomActor.State.WhitePlayer, clientpb.MsgId_GOMOKU_ROOM_SNAPSHOT_PUSH, snapshotPush)

	return &rpcpb.RoomCreateGomokuAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：处理玩家落子，校验并广播落子结果，若达成五连或满盘和棋则触发终局结算
func (roomManager *GomokuRoomManager) HandleRoomMove(
	roomActor *roomactor.GomokuRoomActor,
	ask *rpcpb.RoomPlayerMoveAsk,
) (*rpcpb.RoomPlayerMoveAnswer, error) {
	selfSlot, _ := roomActor.State.FindPlayerSlot(ask.GetPlayerId())
	if selfSlot == nil {
		return &rpcpb.RoomPlayerMoveAnswer{Code: clientpb.ErrorCode_GOMOKU_NOT_IN_ROOM}, nil
	}

	errorCode := roomActor.State.Board.PlaceStone(ask.GetRow(), ask.GetCol(), selfSlot.Color)
	if errorCode != clientpb.ErrorCode_ERROR_CODE_OK {
		return &rpcpb.RoomPlayerMoveAnswer{Code: errorCode}, nil
	}

	movePush := &clientpb.GomokuMovePush{
		RoomId:    roomActor.State.RoomID,
		PlayerId:  selfSlot.PlayerID,
		Color:     selfSlot.Color,
		Row:       ask.GetRow(),
		Col:       ask.GetCol(),
		MoveCount: roomActor.State.Board.MoveCount,
		NextTurn:  roomActor.State.Board.CurrentTurn,
	}
	roomManager.pushToSlot(roomActor.State.BlackPlayer, clientpb.MsgId_GOMOKU_MOVE_PUSH, movePush)
	roomManager.pushToSlot(roomActor.State.WhitePlayer, clientpb.MsgId_GOMOKU_MOVE_PUSH, movePush)

	if roomActor.State.Board.Finished {
		roomManager.finishGame(roomActor)
	}
	return &rpcpb.RoomPlayerMoveAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：处理玩家主动认输并立即触发终局结算
func (roomManager *GomokuRoomManager) HandleRoomResign(
	roomActor *roomactor.GomokuRoomActor,
	ask *rpcpb.RoomPlayerResignAsk,
) (*rpcpb.RoomPlayerResignAnswer, error) {
	if roomActor.State.Board.Finished {
		return &rpcpb.RoomPlayerResignAnswer{Code: clientpb.ErrorCode_GOMOKU_GAME_ALREADY_OVER}, nil
	}
	selfSlot, opponentSlot := roomActor.State.FindPlayerSlot(ask.GetPlayerId())
	if selfSlot == nil || opponentSlot == nil {
		return &rpcpb.RoomPlayerResignAnswer{Code: clientpb.ErrorCode_GOMOKU_NOT_IN_ROOM}, nil
	}

	roomActor.State.Board.Finished = true
	roomActor.State.Board.WinnerColor = opponentSlot.Color
	roomActor.State.Board.EndReason = clientpb.GomokuEndReason_GOMOKU_END_RESIGN
	roomManager.finishGame(roomActor)

	return &rpcpb.RoomPlayerResignAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：处理玩家发起求和并向对手推送求和邀请
func (roomManager *GomokuRoomManager) HandleRoomDrawOffer(
	roomActor *roomactor.GomokuRoomActor,
	ask *rpcpb.RoomPlayerDrawOfferAsk,
) (*rpcpb.RoomPlayerDrawOfferAnswer, error) {
	if roomActor.State.Board.Finished {
		return &rpcpb.RoomPlayerDrawOfferAnswer{Code: clientpb.ErrorCode_GOMOKU_GAME_ALREADY_OVER}, nil
	}
	selfSlot, opponentSlot := roomActor.State.FindPlayerSlot(ask.GetPlayerId())
	if selfSlot == nil || opponentSlot == nil {
		return &rpcpb.RoomPlayerDrawOfferAnswer{Code: clientpb.ErrorCode_GOMOKU_NOT_IN_ROOM}, nil
	}
	if roomActor.State.Board.PendingDrawFromID != 0 {
		return &rpcpb.RoomPlayerDrawOfferAnswer{Code: clientpb.ErrorCode_GOMOKU_DRAW_ALREADY_PENDING}, nil
	}

	roomActor.State.Board.PendingDrawFromID = selfSlot.PlayerID
	drawOfferPush := &clientpb.GomokuDrawOfferPush{
		RoomId:       roomActor.State.RoomID,
		FromPlayerId: selfSlot.PlayerID,
	}
	roomManager.pushToSlot(opponentSlot, clientpb.MsgId_GOMOKU_DRAW_OFFER_PUSH, drawOfferPush)

	return &rpcpb.RoomPlayerDrawOfferAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：处理玩家回应求和，同意则触发和棋终局，拒绝则清除待回应状态继续对弈
func (roomManager *GomokuRoomManager) HandleRoomDrawRespond(
	roomActor *roomactor.GomokuRoomActor,
	ask *rpcpb.RoomPlayerDrawRespondAsk,
) (*rpcpb.RoomPlayerDrawRespondAnswer, error) {
	if roomActor.State.Board.Finished {
		return &rpcpb.RoomPlayerDrawRespondAnswer{Code: clientpb.ErrorCode_GOMOKU_GAME_ALREADY_OVER}, nil
	}
	selfSlot, _ := roomActor.State.FindPlayerSlot(ask.GetPlayerId())
	if selfSlot == nil {
		return &rpcpb.RoomPlayerDrawRespondAnswer{Code: clientpb.ErrorCode_GOMOKU_NOT_IN_ROOM}, nil
	}
	fromPlayerID := roomActor.State.Board.PendingDrawFromID
	if fromPlayerID == 0 {
		return &rpcpb.RoomPlayerDrawRespondAnswer{Code: clientpb.ErrorCode_GOMOKU_DRAW_NOT_PENDING}, nil
	}
	if fromPlayerID == selfSlot.PlayerID {
		return &rpcpb.RoomPlayerDrawRespondAnswer{Code: clientpb.ErrorCode_GOMOKU_DRAW_CANNOT_RESPOND_SELF}, nil
	}

	roomActor.State.Board.PendingDrawFromID = 0
	drawResultPush := &clientpb.GomokuDrawResultPush{
		RoomId:       roomActor.State.RoomID,
		FromPlayerId: fromPlayerID,
		RespPlayerId: selfSlot.PlayerID,
		Accepted:     ask.GetAccept(),
	}
	roomManager.pushToSlot(roomActor.State.BlackPlayer, clientpb.MsgId_GOMOKU_DRAW_RESULT_PUSH, drawResultPush)
	roomManager.pushToSlot(roomActor.State.WhitePlayer, clientpb.MsgId_GOMOKU_DRAW_RESULT_PUSH, drawResultPush)

	if ask.GetAccept() {
		roomActor.State.Board.Finished = true
		roomActor.State.Board.WinnerColor = clientpb.GomokuColor_GOMOKU_COLOR_NONE
		roomActor.State.Board.EndReason = clientpb.GomokuEndReason_GOMOKU_END_DRAW_AGREED
		roomManager.finishGame(roomActor)
	}

	return &rpcpb.RoomPlayerDrawRespondAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：标记玩家断线并仅向对手推送离线状态（绝不判负、绝不毁房）
func (roomManager *GomokuRoomManager) HandleRoomPlayerOffline(
	roomActor *roomactor.GomokuRoomActor,
	ask *rpcpb.RoomPlayerOfflineAsk,
) (*rpcpb.RoomPlayerOfflineAnswer, error) {
	selfSlot, opponentSlot := roomActor.State.FindPlayerSlot(ask.GetPlayerId())
	if selfSlot == nil {
		return &rpcpb.RoomPlayerOfflineAnswer{Ok: false}, nil
	}
	selfSlot.Online = false
	slog.Info("gomoku room player offline", "roomId", roomActor.State.RoomID, "playerId", selfSlot.PlayerID)

	if opponentSlot != nil && opponentSlot.Online {
		roomManager.pushToSlot(opponentSlot, clientpb.MsgId_GOMOKU_PLAYER_STATUS_PUSH, &clientpb.GomokuPlayerStatusPush{
			RoomId:   roomActor.State.RoomID,
			PlayerId: selfSlot.PlayerID,
			Online:   false,
		})
	}
	return &rpcpb.RoomPlayerOfflineAnswer{Ok: true}, nil
}

// 功能：玩家断线重连后更新最新 GameNodeId，向对手推送上线状态并向本人下发全量棋盘快照
func (roomManager *GomokuRoomManager) HandleRoomPlayerReconnect(
	roomActor *roomactor.GomokuRoomActor,
	ask *rpcpb.RoomPlayerReconnectAsk,
) (*rpcpb.RoomPlayerReconnectAnswer, error) {
	if roomActor.State.Board.Finished {
		return &rpcpb.RoomPlayerReconnectAnswer{Code: clientpb.ErrorCode_GOMOKU_ROOM_NOT_FOUND}, nil
	}
	selfSlot, opponentSlot := roomActor.State.FindPlayerSlot(ask.GetPlayerId())
	if selfSlot == nil {
		return &rpcpb.RoomPlayerReconnectAnswer{Code: clientpb.ErrorCode_GOMOKU_NOT_IN_ROOM}, nil
	}

	selfSlot.GameNodeID = ask.GetGameNodeId()
	if ask.GetBrief() != nil {
		selfSlot.Brief = ask.GetBrief()
	}
	selfSlot.Online = true

	slog.Info("gomoku room player reconnected",
		"roomId", roomActor.State.RoomID,
		"playerId", selfSlot.PlayerID,
		"newGameNodeId", selfSlot.GameNodeID,
	)

	if opponentSlot != nil && opponentSlot.Online {
		roomManager.pushToSlot(opponentSlot, clientpb.MsgId_GOMOKU_PLAYER_STATUS_PUSH, &clientpb.GomokuPlayerStatusPush{
			RoomId:   roomActor.State.RoomID,
			PlayerId: selfSlot.PlayerID,
			Online:   true,
		})
	}

	snapshotPush := roomManager.buildRoomSnapshot(roomActor.State, true)
	roomManager.pushToSlot(selfSlot, clientpb.MsgId_GOMOKU_ROOM_SNAPSHOT_PUSH, snapshotPush)

	return &rpcpb.RoomPlayerReconnectAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：停服时关闭房间 Actor
func (roomManager *GomokuRoomManager) HandleRoomShutdown(
	roomActor *roomactor.GomokuRoomActor,
) (*rpcpb.RoomShutdownAnswer, error) {
	roomActor.Close()
	return &rpcpb.RoomShutdownAnswer{}, nil
}

func (roomManager *GomokuRoomManager) finishGame(roomActor *roomactor.GomokuRoomActor) {
	board := roomActor.State.Board
	var winnerPlayerID int64
	if board.WinnerColor == clientpb.GomokuColor_GOMOKU_COLOR_BLACK {
		winnerPlayerID = roomActor.State.BlackPlayer.PlayerID
	} else if board.WinnerColor == clientpb.GomokuColor_GOMOKU_COLOR_WHITE {
		winnerPlayerID = roomActor.State.WhitePlayer.PlayerID
	}

	slog.Info("gomoku game finished",
		"roomId", roomActor.State.RoomID,
		"reason", board.EndReason.String(),
		"winnerColor", board.WinnerColor.String(),
		"winnerPlayerId", winnerPlayerID,
		"moveCount", board.MoveCount,
	)

	playerSlots := []*roomactor.RoomPlayerSlot{roomActor.State.BlackPlayer, roomActor.State.WhitePlayer}
	nowMillis := time.Now().UnixMilli()
	roomID := roomActor.State.RoomID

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
		scoreDelta, resultType := roomManager.computePlayerOutcome(playerSlot.Color, board.WinnerColor)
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
				if err := roomManager.offlineSettlePlayer(settleTask.playerID, settleTask.scoreDelta, settleTask.resultType, nowMillis); err != nil {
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
	roomActor.Close()
}

// 功能：离线玩家终局结算原子落库（使用 MongoDB 5.0 聚合管道更新保证积分最低为 0）
func (roomManager *GomokuRoomManager) offlineSettlePlayer(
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

func (roomManager *GomokuRoomManager) computePlayerOutcome(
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

func (roomManager *GomokuRoomManager) buildRoomSnapshot(roomState *roomactor.GomokuRoomActorState, isReconnect bool) *clientpb.GomokuRoomSnapshotPush {
	return &clientpb.GomokuRoomSnapshotPush{
		RoomId:            roomState.RoomID,
		BoardSize:         model.BoardSize,
		Cells:             roomState.Board.SnapshotCells(),
		CurrentTurn:       roomState.Board.CurrentTurn,
		MoveCount:         roomState.Board.MoveCount,
		LastMove:          roomState.Board.LastMovePoint(),
		BlackPlayer:       toRoomPlayerPB(roomState.BlackPlayer),
		WhitePlayer:       toRoomPlayerPB(roomState.WhitePlayer),
		PendingDrawFromId: roomState.Board.PendingDrawFromID,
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

func (roomManager *GomokuRoomManager) pushToSlot(playerSlot *roomactor.RoomPlayerSlot, msgID clientpb.MsgId, pushMessage proto.Message) {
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
