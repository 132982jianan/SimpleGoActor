package manager

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/game/modules/network"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/player/model"
	"simplegoactor/server/game/modules/session"
)

// PlayerManager 负责在 PlayerActor 邮箱内串行处理角色建档、每日领豆、定时存盘与下线/重连联动
type PlayerManager struct {
	selfGameNodeID int32
	gomokuConfig   config.GomokuConfig
	dispatcher     *network.ClientMsgDispatcher
	playerRepo     *db.PlayerRepository
	sessionService *session.SessionService
}

// NewPlayerManager 创建玩家领域管理器
func NewPlayerManager(
	selfGameNodeID int32,
	gomokuConfig config.GomokuConfig,
	dispatcher *network.ClientMsgDispatcher,
	playerRepo *db.PlayerRepository,
	sessionService *session.SessionService,
) *PlayerManager {
	return &PlayerManager{
		selfGameNodeID: selfGameNodeID,
		gomokuConfig:   gomokuConfig,
		dispatcher:     dispatcher,
		playerRepo:     playerRepo,
		sessionService: sessionService,
	}
}

// 功能：角色登录初始化 PlayerActor（首次建档立即入库，登录完成检查 Center 活跃房间自动重连）
func (playerManager *PlayerManager) HandlePlayerLogin(
	playerActor *playeractor.PlayerActor,
	ask *rpcpb.PlayerLoginAsk,
) (*rpcpb.PlayerLoginAnswer, error) {
	ctx := playerActor.Context()
	playerID := ask.GetPlayerId()
	playerDoc, err := playerManager.playerRepo.FindByPlayerID(ctx, playerID)
	if err != nil {
		return nil, err
	}

	nowMillis := time.Now().UnixMilli()
	if playerDoc == nil {
		playerDoc = &db.PlayerDoc{
			PlayerID:     playerID,
			Account:      ask.GetAccount(),
			SectorID:     ask.GetSectorId(),
			Nickname:     fmt.Sprintf("棋手%d", playerID),
			Beans:        playerManager.gomokuConfig.InitBeans,
			Score:        playerManager.gomokuConfig.InitScore,
			WinCount:     0,
			LoseCount:    0,
			DrawCount:    0,
			LastClaimDay: "",
			CreatedAt:    nowMillis,
			UpdatedAt:    nowMillis,
		}
		// 首次建档立即落盘 MongoDB
		if err := playerManager.playerRepo.InsertPlayer(ctx, playerDoc); err != nil {
			return nil, err
		}
		slog.Info("new player created and persisted",
			"playerId", playerID,
			"account", ask.GetAccount(),
			"beans", playerDoc.Beans,
			"score", playerDoc.Score,
		)
	}

	playerActor.State.Player = model.FromDoc(playerDoc)
	playerActor.State.SessionID = ask.GetSessionId()
	playerActor.State.Dirty = false
	playerActor.State.Matching = false
	playerActor.State.RoomID = 0
	playerActor.State.RoomNodeID = 0

	// 兜底退出钩子：确保任何退出路径都能将脏主档刷入 MongoDB
	playerActor.OnClose(func(closeCtx context.Context) {
		playerManager.saveIfDirty(closeCtx, playerActor.State, false)
	})

	// 1. 推送最新玩家档案
	playerManager.pushPlayerInfo(playerActor.State)

	// 2. 查询 Center 是否存在未结束对局，支持跨 Game 节点断线重连
	hasActiveRoom := false
	var activeRoomID int64

	routeAnswer, routeErr := rpc.CallCenter(rpcpb.CenterRpcServiceClient.GomokuQueryRoute, &rpcpb.CenterGomokuQueryRouteAsk{
		PlayerId: playerID,
	})
	if routeErr != nil {
		slog.Warn("query gomoku active room route failed during login", "playerId", playerID, "error", routeErr)
	} else if routeAnswer.GetInRoom() {
		reconnectAnswer, reconnectErr := rpc.CallGomokuRoom(routeAnswer.GetRoomNodeId(), rpcpb.GomokuRoomRpcServiceClient.PlayerReconnect, &rpcpb.RoomPlayerReconnectAsk{
			RoomId:     routeAnswer.GetRoomId(),
			PlayerId:   playerID,
			GameNodeId: playerManager.selfGameNodeID,
			Brief:      playerActor.State.Player.ToBrief(),
		})
		if reconnectErr == nil && reconnectAnswer.GetCode() == clientpb.ErrorCode_ERROR_CODE_OK {
			hasActiveRoom = true
			activeRoomID = routeAnswer.GetRoomId()
			playerActor.State.RoomID = routeAnswer.GetRoomId()
			playerActor.State.RoomNodeID = routeAnswer.GetRoomNodeId()
			// 更新带 roomId 的最新档案
			playerManager.pushPlayerInfo(playerActor.State)
			slog.Info("player reconnected to active gomoku room",
				"playerId", playerID,
				"roomId", activeRoomID,
				"roomNodeId", playerActor.State.RoomNodeID,
			)
		} else {
			slog.Warn("active gomoku room no longer reachable on reconnect, cleaning stale route",
				"playerId", playerID,
				"roomId", routeAnswer.GetRoomId(),
				"roomNodeId", routeAnswer.GetRoomNodeId(),
				"error", reconnectErr,
			)
			rpc.PostCenter(rpcpb.CenterRpcServiceClient.GomokuRemoveRoute, &rpcpb.CenterGomokuRemoveRouteAsk{
				RoomId: routeAnswer.GetRoomId(),
			})
		}
	}

	// 3. 推送角色登录完成通知
	playerManager.sessionService.NotifySendProto(
		playerActor.State.SessionID,
		clientpb.MsgId_PLAYER_LOGIN_FINISH_PUSH,
		&clientpb.PlayerLoginFinishPush{
			PlayerId:      playerID,
			HasActiveRoom: hasActiveRoom,
			ActiveRoomId:  activeRoomID,
		},
	)

	return &rpcpb.PlayerLoginAnswer{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		PlayerId: playerID,
	}, nil
}

// 功能：在 PlayerActor 邮箱内分发客户端上行请求（归属 PlayerActor 的业务协议由本层执行）
func (playerManager *PlayerManager) HandlePlayerClientMsg(
	playerActor *playeractor.PlayerActor,
	ask *rpcpb.PlayerClientMsgAsk,
) (*rpcpb.PlayerClientMsgAnswer, error) {
	if ask.GetSessionId() != playerActor.State.SessionID {
		return &rpcpb.PlayerClientMsgAnswer{}, nil
	}
	msgID := clientpb.MsgId(ask.GetMsgId())
	if !network.Dispatch(playerManager.dispatcher, playerActor, msgID, ask.GetBody()) {
		slog.Warn("unhandled client msg id in player actor",
			"playerId", playerActor.ID.PlayerID,
			"sessionId", playerActor.State.SessionID,
			"msgId", msgID.String(),
		)
	}
	return &rpcpb.PlayerClientMsgAnswer{}, nil
}

// 功能：在 PlayerActor 邮箱内按上海时区自然日串行校验并发放每日免费欢乐豆
func (playerManager *PlayerManager) HandleDailyClaim(playerActor *playeractor.PlayerActor) {
	todayDay := model.ShanghaiTodayString()
	playerModel := playerActor.State.Player
	if playerModel.LastClaimDay == todayDay {
		playerManager.sessionService.NotifySendProto(
			playerActor.State.SessionID,
			clientpb.MsgId_DAILY_CLAIM_RESP,
			&clientpb.DailyClaimResp{
				Code:       clientpb.ErrorCode_DAILY_ALREADY_CLAIMED,
				ClaimBeans: 0,
				TotalBeans: playerModel.Beans,
				ClaimDay:   todayDay,
			},
		)
		return
	}

	playerModel.Beans += playerManager.gomokuConfig.DailyClaimBeans
	playerModel.LastClaimDay = todayDay
	playerModel.UpdatedAt = time.Now().UnixMilli()
	playerActor.State.Dirty = true

	playerManager.sessionService.NotifySendProto(
		playerActor.State.SessionID,
		clientpb.MsgId_DAILY_CLAIM_RESP,
		&clientpb.DailyClaimResp{
			Code:       clientpb.ErrorCode_ERROR_CODE_OK,
			ClaimBeans: playerManager.gomokuConfig.DailyClaimBeans,
			TotalBeans: playerModel.Beans,
			ClaimDay:   todayDay,
		},
	)
	playerManager.pushPlayerInfo(playerActor.State)

	slog.Info("player claimed daily beans",
		"playerId", playerModel.PlayerID,
		"claimDay", todayDay,
		"claimBeans", playerManager.gomokuConfig.DailyClaimBeans,
		"totalBeans", playerModel.Beans,
	)
}

// 功能：接收后台每 5 分钟定时存盘广播，仅对脏数据写库
func (playerManager *PlayerManager) HandlePlayerSaveTick(
	playerActor *playeractor.PlayerActor,
) (*rpcpb.PlayerSaveTickAnswer, error) {
	playerManager.saveIfDirty(playerActor.Context(), playerActor.State, false)
	return &rpcpb.PlayerSaveTickAnswer{}, nil
}

// 功能：向在线玩家所属会话转发下行推送消息
func (playerManager *PlayerManager) HandlePlayerPushClientMsg(
	playerActor *playeractor.PlayerActor,
	ask *rpcpb.PlayerPushClientMsgAsk,
) (*rpcpb.PlayerPushClientMsgAnswer, error) {
	if playerActor.State.SessionID <= 0 {
		return &rpcpb.PlayerPushClientMsgAnswer{Delivered: false}, nil
	}
	playerManager.sessionService.NotifySendRaw(playerActor.State.SessionID, ask.GetMsgId(), ask.GetBody())
	return &rpcpb.PlayerPushClientMsgAnswer{Delivered: true}, nil
}

// 功能：处理玩家下线（排队中自动向 Center 取消并按 removed 退豆、在房中通知 Room 离线、强制落盘后关闭 Actor）
func (playerManager *PlayerManager) HandlePlayerLogout(
	playerActor *playeractor.PlayerActor,
	ask *rpcpb.PlayerLogoutAsk,
) (*rpcpb.PlayerLogoutAnswer, error) {
	playerManager.performLogoutCleanup(playerActor.Context(), playerActor, ask.GetReason())
	playerActor.Close()
	return &rpcpb.PlayerLogoutAnswer{}, nil
}

// 功能：停服保存玩家主档并关闭 PlayerActor
func (playerManager *PlayerManager) HandlePlayerShutdown(
	playerActor *playeractor.PlayerActor,
) (*rpcpb.PlayerShutdownAnswer, error) {
	playerManager.performLogoutCleanup(playerActor.Context(), playerActor, "server_shutdown")
	playerActor.Close()
	return &rpcpb.PlayerShutdownAnswer{}, nil
}

func (playerManager *PlayerManager) performLogoutCleanup(
	ctx context.Context,
	playerActor *playeractor.PlayerActor,
	reason string,
) {
	playerModel := playerActor.State.Player
	if playerModel == nil {
		return
	}

	// 1. 若处于匹配排队中，先向 Center 确认移出；仅当 removed == true 才退还入场豆
	if playerActor.State.Matching {
		cancelAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.GomokuMatchCancel, &rpcpb.CenterGomokuMatchCancelAsk{
			PlayerId: playerModel.PlayerID,
		})
		playerActor.State.Matching = false
		if err == nil && cancelAnswer.GetRemoved() {
			playerModel.Beans += playerManager.gomokuConfig.MatchEntryFee
			playerModel.UpdatedAt = time.Now().UnixMilli()
			playerActor.State.Dirty = true
			slog.Info("refunded match entry fee on logout cancel",
				"playerId", playerModel.PlayerID,
				"refundBeans", playerManager.gomokuConfig.MatchEntryFee,
				"reason", reason,
			)
		}
	}

	// 2. 若正在五子棋对局房间中，异步通知 Room 标记玩家离线（绝不判负、绝不毁房）
	if playerActor.State.RoomID > 0 && playerActor.State.RoomNodeID > 0 {
		rpc.PostGomokuRoom(playerActor.State.RoomNodeID, rpcpb.GomokuRoomRpcServiceClient.PlayerOffline, &rpcpb.RoomPlayerOfflineAsk{
			RoomId:   playerActor.State.RoomID,
			PlayerId: playerModel.PlayerID,
		})
	}

	// 3. 强制保存最终主档到 MongoDB
	playerManager.saveIfDirty(ctx, playerActor.State, true)
	slog.Info("player logged out and persisted",
		"playerId", playerModel.PlayerID,
		"reason", reason,
	)
}

func (playerManager *PlayerManager) saveIfDirty(ctx context.Context, playerState *playeractor.PlayerActorState, forceSave bool) {
	if playerState.Player == nil {
		return
	}
	if !forceSave && !playerState.Dirty {
		return
	}
	saveCtx := ctx
	if saveCtx == nil || saveCtx.Err() != nil {
		var cancel context.CancelFunc
		saveCtx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
	}
	playerState.Player.UpdatedAt = time.Now().UnixMilli()
	if err := playerManager.playerRepo.SavePlayer(saveCtx, playerState.Player.ToDoc()); err != nil {
		slog.Error("save player doc to mongodb failed",
			"playerId", playerState.Player.PlayerID,
			"error", err,
		)
		return
	}
	playerState.Dirty = false
}

func (playerManager *PlayerManager) pushPlayerInfo(playerState *playeractor.PlayerActorState) {
	if playerState.Player == nil || playerState.SessionID <= 0 {
		return
	}
	playerManager.sessionService.NotifySendProto(
		playerState.SessionID,
		clientpb.MsgId_PLAYER_INFO_PUSH,
		playerState.Player.ToPlayerInfoPush(playerState.Matching, playerState.RoomID),
	)
}
