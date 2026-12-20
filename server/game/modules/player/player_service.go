package player

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/network"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/player/manager"
	"simplegoactor/server/game/modules/session"
)

// PlayerService 玩家领域对外唯一服务入口（含 5 分钟后台定时存盘触发器）
type PlayerService struct {
	actorManager    *actor.ActorManager
	playerManager   *manager.PlayerManager
	saveIntervalSec int
	stopTickerCh    chan struct{}
}

// NewPlayerService 创建玩家领域服务
func NewPlayerService(
	selfGameNodeID int32,
	gomokuConfig config.GomokuConfig,
	actorManager *actor.ActorManager,
	dispatcher *network.ClientMsgDispatcher,
	playerRepo *db.PlayerRepository,
	sessionService *session.SessionService,
) *PlayerService {
	saveIntervalSec := gomokuConfig.PlayerSaveIntervalSec
	if saveIntervalSec <= 0 {
		saveIntervalSec = 300
	}
	return &PlayerService{
		actorManager: actorManager,
		playerManager: manager.NewPlayerManager(
			selfGameNodeID,
			gomokuConfig,
			dispatcher,
			playerRepo,
			sessionService,
		),
		saveIntervalSec: saveIntervalSec,
		stopTickerCh:    make(chan struct{}),
	}
}

// Name 返回服务名称
func (playerService *PlayerService) Name() string {
	return "PlayerService"
}

// Init 无阻塞初始化
func (playerService *PlayerService) Init(_ context.Context) error {
	return nil
}

// Start 启动每 5 分钟向所有存活 PlayerActor 广播 PlayerSaveTickAsk 的定时协程
func (playerService *PlayerService) Start(_ context.Context) error {
	go playerService.saveTickLoop()
	return nil
}

// Stop 先停止定时存盘触发器，再优雅刷盘并关闭全部 PlayerActor
func (playerService *PlayerService) Stop(ctx context.Context) error {
	select {
	case <-playerService.stopTickerCh:
	default:
		close(playerService.stopTickerCh)
	}
	stopCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return actor.FinalizeProto[playeractor.PlayerActorID](
		stopCtx,
		playerService.actorManager,
		&rpcpb.PlayerShutdownAsk{},
	)
}

func (playerService *PlayerService) saveTickLoop() {
	saveTicker := time.NewTicker(time.Duration(playerService.saveIntervalSec) * time.Second)
	defer saveTicker.Stop()

	for {
		select {
		case <-playerService.stopTickerCh:
			return
		case <-saveTicker.C:
			if err := actor.BroadcastProto[playeractor.PlayerActorID](playerService.actorManager, &rpcpb.PlayerSaveTickAsk{}); err != nil {
				slog.Warn("broadcast PlayerSaveTickAsk failed", "error", err)
			}
		}
	}
}

// 功能：向目标 PlayerActor 投递角色登录并创建 Actor 请求
func (playerService *PlayerService) RequestPlayerLogin(
	ctx context.Context,
	playerID int64,
	account string,
	sessionID int64,
	sectorID int32,
) (*rpcpb.PlayerLoginAnswer, error) {
	return actor.CallProto[*rpcpb.PlayerLoginAnswer](
		ctx,
		playerService.actorManager,
		playeractor.PlayerActorID{PlayerID: playerID},
		&rpcpb.PlayerLoginAsk{
			PlayerId:  playerID,
			Account:   account,
			SessionId: sessionID,
			SectorId:  sectorID,
		},
	)
}

// 功能：向目标 PlayerActor 同步投递玩家下线请求（确保先刷盘再返回，供 AccountActor 释放占位）
func (playerService *PlayerService) RequestPlayerLogout(ctx context.Context, playerID int64, reason string) error {
	_, err := actor.CallProto[*rpcpb.PlayerLogoutAnswer](
		ctx,
		playerService.actorManager,
		playeractor.PlayerActorID{PlayerID: playerID},
		&rpcpb.PlayerLogoutAsk{Reason: reason},
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return nil
	}
	return err
}

// 功能：将客户端上行消息异步投递至目标 PlayerActor 邮箱
func (playerService *PlayerService) NotifyPlayerClientMsg(
	playerID int64,
	sessionID int64,
	msgID int32,
	seq int32,
	body []byte,
) {
	if playerID <= 0 {
		return
	}
	_ = playerService.actorManager.PostProto(
		playeractor.PlayerActorID{PlayerID: playerID},
		&rpcpb.PlayerClientMsgAsk{
			SessionId: sessionID,
			MsgId:     msgID,
			Seq:       seq,
			Body:      body,
		},
	)
}

// 功能：在 PlayerActor 邮箱内路由分发客户端上行请求（DailyClaim / Gomoku*）
func (playerService *PlayerService) HandlePlayerClientMsg(playerActor *playeractor.PlayerActor, ask *rpcpb.PlayerClientMsgAsk) (*rpcpb.PlayerClientMsgAnswer, error) {
	return playerService.playerManager.HandlePlayerClientMsg(playerActor, ask)
}

// 功能：向在线玩家转发下行推送消息
func (playerService *PlayerService) RequestPushClientMsg(
	ctx context.Context,
	ask *rpcpb.GamePushClientMsgAsk,
) (*rpcpb.GamePushClientMsgAnswer, error) {
	pushAnswer, err := actor.CallProto[*rpcpb.PlayerPushClientMsgAnswer](
		ctx,
		playerService.actorManager,
		playeractor.PlayerActorID{PlayerID: ask.GetPlayerId()},
		&rpcpb.PlayerPushClientMsgAsk{
			MsgId: ask.GetMsgId(),
			Body:  ask.GetBody(),
		},
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.GamePushClientMsgAnswer{Delivered: false}, nil
	}
	if err != nil {
		return nil, err
	}
	return &rpcpb.GamePushClientMsgAnswer{Delivered: pushAnswer.GetDelivered()}, nil
}

// 功能：Actor 邮箱内同步处理角色登录
func (playerService *PlayerService) HandlePlayerLogin(playerActor *playeractor.PlayerActor, ask *rpcpb.PlayerLoginAsk) (*rpcpb.PlayerLoginAnswer, error) {
	return playerService.playerManager.HandlePlayerLogin(playerActor, ask)
}

// 功能：Actor 邮箱内同步处理每日领豆
func (playerService *PlayerService) HandleDailyClaim(playerActor *playeractor.PlayerActor) {
	playerService.playerManager.HandleDailyClaim(playerActor)
}

// 功能：Actor 邮箱内同步处理定时脏数据存盘
func (playerService *PlayerService) HandlePlayerSaveTick(playerActor *playeractor.PlayerActor) (*rpcpb.PlayerSaveTickAnswer, error) {
	return playerService.playerManager.HandlePlayerSaveTick(playerActor)
}

// 功能：Actor 邮箱内同步转发下行客户端推送
func (playerService *PlayerService) HandlePlayerPushClientMsg(playerActor *playeractor.PlayerActor, ask *rpcpb.PlayerPushClientMsgAsk) (*rpcpb.PlayerPushClientMsgAnswer, error) {
	return playerService.playerManager.HandlePlayerPushClientMsg(playerActor, ask)
}

// 功能：Actor 邮箱内同步处理玩家下线
func (playerService *PlayerService) HandlePlayerLogout(playerActor *playeractor.PlayerActor, ask *rpcpb.PlayerLogoutAsk) (*rpcpb.PlayerLogoutAnswer, error) {
	return playerService.playerManager.HandlePlayerLogout(playerActor, ask)
}

// 功能：Actor 邮箱内同步处理停服关闭
func (playerService *PlayerService) HandlePlayerShutdown(playerActor *playeractor.PlayerActor) (*rpcpb.PlayerShutdownAnswer, error) {
	return playerService.playerManager.HandlePlayerShutdown(playerActor)
}
