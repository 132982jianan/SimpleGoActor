package player

import (
	"errors"
	"log/slog"
	"time"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/rpcpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/player/manager"
)

// PlayerService 玩家领域对外唯一服务入口（含 5 分钟后台定时存盘触发器）
type PlayerService struct {
	playerManager *manager.PlayerManager `inject:""`

	saveIntervalSec int
	stopTickerCh    chan struct{}
}

// Name 返回服务名称
func (playerService *PlayerService) Name() string {
	return "PlayerService"
}

// Order 返回玩家服务启动优先级（先于 Account/Session 启动，停服时在 Account 释放占位之后最终兜底刷盘）
func (playerService *PlayerService) Order() int {
	return di.OrderPlayer
}

// Init 读取 Luban 定时存盘间隔并初始化停止信号通道
func (playerService *PlayerService) Init() error {
	saveIntervalSec := int(config.Global().PlayerSaveIntervalSec)
	if saveIntervalSec <= 0 {
		saveIntervalSec = 300
	}
	playerService.saveIntervalSec = saveIntervalSec
	playerService.stopTickerCh = make(chan struct{})
	return nil
}

// Start 启动每 5 分钟向所有存活 PlayerActor 广播 PlayerSaveTickAsk 的定时协程
func (playerService *PlayerService) Start() error {
	go playerService.saveTickLoop()
	return nil
}

// Stop 先停止定时存盘触发器，再优雅刷盘并关闭全部 PlayerActor
func (playerService *PlayerService) Stop() error {
	select {
	case <-playerService.stopTickerCh:
	default:
		close(playerService.stopTickerCh)
	}
	return actor.FinalizeProto[playeractor.PlayerActorID](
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
			if err := actor.BroadcastProto[playeractor.PlayerActorID](&rpcpb.PlayerSaveTickAsk{}); err != nil {
				slog.Warn("broadcast PlayerSaveTickAsk failed", "error", err)
			}
		}
	}
}

// 功能：向目标 PlayerActor 投递角色登录并创建 Actor 请求
func (playerService *PlayerService) RequestPlayerLogin(
	playerID int64,
	account string,
	sessionID int64,
	sectorID int32,
) (*rpcpb.PlayerLoginAnswer, error) {
	return actor.CallProto[*rpcpb.PlayerLoginAnswer](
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
func (playerService *PlayerService) RequestPlayerLogout(playerID int64, reason string) error {
	_, err := actor.CallProto[*rpcpb.PlayerLogoutAnswer](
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
	_ = actor.PostProto(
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
func (playerService *PlayerService) HandlePlayerClientMsg(playerActor *playeractor.PlayerActor, playerClientMsgAsk *rpcpb.PlayerClientMsgAsk) (*rpcpb.PlayerClientMsgAnswer, error) {
	return playerService.playerManager.HandlePlayerClientMsg(playerActor, playerClientMsgAsk)
}

// 功能：向在线玩家转发下行推送消息
func (playerService *PlayerService) RequestPushClientMsg(
	gamePushClientMsgAsk *rpcpb.GamePushClientMsgAsk,
) (*rpcpb.GamePushClientMsgAnswer, error) {
	pushAnswer, err := actor.CallProto[*rpcpb.PlayerPushClientMsgAnswer](
		playeractor.PlayerActorID{PlayerID: gamePushClientMsgAsk.GetPlayerId()},
		&rpcpb.PlayerPushClientMsgAsk{
			MsgId: gamePushClientMsgAsk.GetMsgId(),
			Body:  gamePushClientMsgAsk.GetBody(),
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
func (playerService *PlayerService) HandlePlayerLogin(playerActor *playeractor.PlayerActor, playerLoginAsk *rpcpb.PlayerLoginAsk) (*rpcpb.PlayerLoginAnswer, error) {
	return playerService.playerManager.HandlePlayerLogin(playerActor, playerLoginAsk)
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
func (playerService *PlayerService) HandlePlayerPushClientMsg(playerActor *playeractor.PlayerActor, playerPushClientMsgAsk *rpcpb.PlayerPushClientMsgAsk) (*rpcpb.PlayerPushClientMsgAnswer, error) {
	return playerService.playerManager.HandlePlayerPushClientMsg(playerActor, playerPushClientMsgAsk)
}

// 功能：Actor 邮箱内同步处理玩家下线
func (playerService *PlayerService) HandlePlayerLogout(playerActor *playeractor.PlayerActor, playerLogoutAsk *rpcpb.PlayerLogoutAsk) (*rpcpb.PlayerLogoutAnswer, error) {
	return playerService.playerManager.HandlePlayerLogout(playerActor, playerLogoutAsk)
}

// 功能：Actor 邮箱内同步处理停服关闭
func (playerService *PlayerService) HandlePlayerShutdown(playerActor *playeractor.PlayerActor) (*rpcpb.PlayerShutdownAnswer, error) {
	return playerService.playerManager.HandlePlayerShutdown(playerActor)
}
