package player

import (
	"time"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/player/manager"
	"simplegoactor/server/game/modules/session"
)

/*
玩家领域对外唯一服务入口（负责在线玩家路由、5分钟定时刷盘、1秒队列到期检查与广播）
*/
type PlayerService struct {
	actorManager   *actor.ActorManager     `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	playerManager  *manager.PlayerManager  `inject:""` //执行玩家上线初始化、离线队列结算、存盘与属性重算逻辑
	sessionService *session.SessionService `inject:""` //向在线客户端 Session 下发加密协议帧或执行强制断线

	stopCh chan struct{} //通知后台常驻协程优雅退出的关闭信号通道
}

/*
功能: Name 返回当前生命周期服务名称用于日志与停服追踪
*/
func (playerService *PlayerService) Name() string { return "PlayerService" }

/*
功能: Order 返回当前服务在 Lifecycle 中的启动优先级顺序
*/
func (playerService *PlayerService) Order() int { return di.OrderPlayer }

/*
功能: Init 初始化当前服务的运行期内部数据结构与前置状态
*/
func (playerService *PlayerService) Init() error {
	playerService.stopCh = make(chan struct{})
	return nil
}

/*
功能: Start 启动 5 分钟脏数据定时刷盘与 1 秒内城队列完工驱动定时器（绝不直接读写状态，严格通过 BroadcastProto 投递邮箱）
*/
func (playerService *PlayerService) Start() error {
	saveIntervalSec := int(config.Global().PlayerSaveIntervalSec)
	if saveIntervalSec <= 0 {
		saveIntervalSec = 300
	}
	go func() {
		saveTicker := time.NewTicker(time.Duration(saveIntervalSec) * time.Second)
		queueTicker := time.NewTicker(1 * time.Second)
		defer saveTicker.Stop()
		defer queueTicker.Stop()
		for {
			select {
			case <-playerService.stopCh:
				return
			case <-saveTicker.C:
				actor.BroadcastProtoWith[playeractor.PlayerActorID](playerService.actorManager, &rpcpb.PlayerSaveTickAsk{})
			case <-queueTicker.C:
				actor.BroadcastProtoWith[playeractor.PlayerActorID](playerService.actorManager, &rpcpb.PlayerQueueTickAsk{
					NowMs: clock.NowMillis(),
				})
			}
		}
	}()
	return nil
}

/*
功能: Stop 优雅停止当前服务并释放网络连接、定时任务与 Actor 资源
*/
func (playerService *PlayerService) Stop() error {
	if playerService.stopCh != nil {
		select {
		case <-playerService.stopCh:
		default:
			close(playerService.stopCh)
		}
	}
	return actor.FinalizeProtoWith[playeractor.PlayerActorID](playerService.actorManager, &rpcpb.PlayerShutdownAsk{})
}

/*
功能: RequestPlayerOnline 触发玩家上线初始化（跨服互踢/登录/切服票据接管调用）
*/
func (playerService *PlayerService) RequestPlayerOnline(playerID int64, ask *rpcpb.PlayerOnlineAsk) (*rpcpb.PlayerOnlineAnswer, error) {
	return actor.CallProtoWith[*rpcpb.PlayerOnlineAnswer](playerService.actorManager, playeractor.PlayerActorID{PlayerID: playerID}, ask)
}

/*
功能: PostPlayerClientMsg 将客户端上行业务请求投递至 PlayerActor 邮箱
*/
func (playerService *PlayerService) PostPlayerClientMsg(playerID int64, sessionID int64, msgID int32, seq int32, body []byte) {
	_ = playerService.actorManager.PostProto(playeractor.PlayerActorID{PlayerID: playerID}, &rpcpb.PlayerClientMsgAsk{
		SessionId: sessionID,
		MsgId:     msgID,
		Seq:       seq,
		Body:      body,
	})
}

/*
功能: RequestPlayerOffline 通知玩家会话断开保存并释放 PlayerActor
*/
func (playerService *PlayerService) RequestPlayerOffline(playerID int64, sessionID int64, reason string) {
	_, _ = actor.CallProtoWith[*rpcpb.PlayerOfflineAnswer](playerService.actorManager, playeractor.PlayerActorID{PlayerID: playerID}, &rpcpb.PlayerOfflineAsk{
		SessionId: sessionID,
		Reason:    reason,
	})
}

/*
功能: PushProtoToPlayer 向指定在线玩家推送客户端 Protobuf 消息（若在线直推 Session，零多余开销）
*/
func (playerService *PlayerService) PushProtoToPlayer(playerID int64, msgID clientpb.MsgId, msg proto.Message) {
	sessionID := playerService.playerManager.GetOnlineSessionID(playerID)
	if sessionID <= 0 {
		return
	}
	playerService.sessionService.NotifySendProto(sessionID, msgID, msg)
}

/*
功能: PushRawToPlayer 向指定在线玩家推送已序列化消息字节
*/
func (playerService *PlayerService) PushRawToPlayer(playerID int64, msgID int32, body []byte) bool {
	sessionID := playerService.playerManager.GetOnlineSessionID(playerID)
	if sessionID <= 0 {
		return false
	}
	playerService.sessionService.NotifySendRaw(sessionID, msgID, body)
	return true
}

/*
功能: BroadcastRawToOnlinePlayers 实现 OnlineBroadcaster 接口，向本服全部在线玩家广播消息
*/
func (playerService *PlayerService) BroadcastRawToOnlinePlayers(msgID int32, body []byte) int32 {
	sessions := playerService.playerManager.AllOnlineSessions()
	for _, sid := range sessions {
		playerService.sessionService.NotifySendRaw(sid, msgID, body)
	}
	return int32(len(sessions))
}

/*
功能: SendToActor 向当前 PlayerActor 绑定会话发包（供同节点业务 Handler 在 PlayerActor 邮箱内直接回复）
*/
func (playerService *PlayerService) SendToActor(playerActor *playeractor.PlayerActor, msgID clientpb.MsgId, msg proto.Message) {
	playerService.playerManager.SendProtoToActor(playerActor, msgID, msg)
}

/*
功能: PersistActor 在 PlayerActor 邮箱内立即持久化主档
*/
func (playerService *PlayerService) PersistActor(playerActor *playeractor.PlayerActor) {
	playerService.playerManager.PersistPlayer(playerActor)
}

/*
功能: SyncPowerAndCityMeta 在 PlayerActor 邮箱内同步战力、本服跳表、大地图主城与联盟战力
*/
func (playerService *PlayerService) SyncPowerAndCityMeta(playerActor *playeractor.PlayerActor) {
	playerService.playerManager.SyncPowerAndCityMeta(playerActor)
}

/*
功能: SettleFinishedQueues 在 PlayerActor 邮箱内主动结算到期队列
*/
func (playerService *PlayerService) SettleFinishedQueues(playerActor *playeractor.PlayerActor, nowMs int64, pushClient bool) int {
	return playerService.playerManager.SettleFinishedQueues(playerActor, nowMs, pushClient)
}

/*
功能: OnlineCount 返回本服当前在线玩家数
*/
func (playerService *PlayerService) OnlineCount() int32 {
	return playerService.playerManager.OnlinePlayerCount()
}

/*
功能: PostAllianceNotify 将独立联盟服主动推送通知投递至对应 PlayerActor 邮箱
*/
func (playerService *PlayerService) PostAllianceNotify(playerID int64, ask *rpcpb.PlayerAllianceNotifyInternalAsk) {
	_ = playerService.actorManager.PostProto(playeractor.PlayerActorID{PlayerID: playerID}, ask)
}

/*
功能: PostMarchReturn 异步投递大地图部队归城入账（严禁在 Region/Battle 中 CallProto Player）
*/
func (playerService *PlayerService) PostMarchReturn(playerID int64, ask *rpcpb.PlayerMarchReturnAsk) {
	_ = playerService.actorManager.PostProto(playeractor.PlayerActorID{PlayerID: playerID}, ask)
}

/*
功能: RequestCityAttacked 同步/异步结算主城遭攻城掠夺
*/
func (playerService *PlayerService) RequestCityAttacked(playerID int64, ask *rpcpb.PlayerCityAttackedAsk) (*rpcpb.PlayerCityAttackedAnswer, error) {
	return actor.CallProtoWith[*rpcpb.PlayerCityAttackedAnswer](playerService.actorManager, playeractor.PlayerActorID{PlayerID: playerID}, ask)
}

/*
功能: RequestGmGrant 向玩家邮箱投递 GM 发奖
*/
func (playerService *PlayerService) RequestGmGrant(playerID int64, ask *rpcpb.PlayerGmGrantInternalAsk) (*rpcpb.PlayerGmGrantInternalAnswer, error) {
	return actor.CallProtoWith[*rpcpb.PlayerGmGrantInternalAnswer](playerService.actorManager, playeractor.PlayerActorID{PlayerID: playerID}, ask)
}

/*
功能: RequestForceReturnKvk 向 KvK 战场在线玩家下发强制返乡指令
*/
func (playerService *PlayerService) RequestForceReturnKvk(playerID int64, onlineRedirect bool) bool {
	ans, err := actor.CallProtoWith[*rpcpb.PlayerForceReturnKvkAnswer](playerService.actorManager, playeractor.PlayerActorID{PlayerID: playerID}, &rpcpb.PlayerForceReturnKvkAsk{
		OnlineRedirect: onlineRedirect,
	})
	return err == nil && ans != nil && ans.GetOk()
}

// ==================== ActorHandler 路由回调 ====================

/*
功能: HandlePlayerOnline 处理玩家登录绑定 Session、补算离线队列与推送初始全量快照
*/
func (playerService *PlayerService) HandlePlayerOnline(a *playeractor.PlayerActor, ask *rpcpb.PlayerOnlineAsk) (*rpcpb.PlayerOnlineAnswer, error) {
	return playerService.playerManager.HandlePlayerOnline(a, ask)
}

/*
功能: HandlePlayerClientMsg 在 PlayerActor 邮箱内按 MsgId 分发玩家业务上行协议
*/
func (playerService *PlayerService) HandlePlayerClientMsg(a *playeractor.PlayerActor, ask *rpcpb.PlayerClientMsgAsk) (*rpcpb.PlayerClientMsgAnswer, error) {
	return playerService.playerManager.HandlePlayerClientMsg(a, ask)
}

/*
功能: HandlePlayerOffline 处理玩家离线状态清理、最后存盘并通知联盟服在线状态变更
*/
func (playerService *PlayerService) HandlePlayerOffline(a *playeractor.PlayerActor, ask *rpcpb.PlayerOfflineAsk) (*rpcpb.PlayerOfflineAnswer, error) {
	return playerService.playerManager.HandlePlayerOffline(a, ask)
}

/*
功能: HandlePlayerSaveTick 定时将脏标记的玩家主档持久化写回 MongoDB
*/
func (playerService *PlayerService) HandlePlayerSaveTick(playerActor *playeractor.PlayerActor, _ *rpcpb.PlayerSaveTickAsk) (*rpcpb.PlayerSaveTickAnswer, error) {
	return playerService.playerManager.HandlePlayerSaveTick(playerActor)
}

/*
功能: HandlePlayerQueueTick 定时巡检并结算已完成的内城建筑、科技、练兵与治疗队列
*/
func (playerService *PlayerService) HandlePlayerQueueTick(a *playeractor.PlayerActor, ask *rpcpb.PlayerQueueTickAsk) (*rpcpb.PlayerQueueTickAnswer, error) {
	return playerService.playerManager.HandlePlayerQueueTick(a, ask)
}

/*
功能: HandlePlayerPushRaw 向玩家当前绑定的在线 Session 转发已编码下行推送消息
*/
func (playerService *PlayerService) HandlePlayerPushRaw(a *playeractor.PlayerActor, ask *rpcpb.PlayerPushRawAsk) (*rpcpb.PlayerPushRawAnswer, error) {
	return playerService.playerManager.HandlePlayerPushRaw(a, ask)
}

/*
功能: HandlePlayerAllianceNotify 在 PlayerActor 内接收独立联盟服主动推送的帮助减时、科技升级或入退盟事件
*/
func (playerService *PlayerService) HandlePlayerAllianceNotify(a *playeractor.PlayerActor, ask *rpcpb.PlayerAllianceNotifyInternalAsk) (*rpcpb.PlayerAllianceNotifyInternalAnswer, error) {
	return playerService.playerManager.HandlePlayerAllianceNotify(a, ask)
}

/*
功能: HandlePlayerMarchReturn 在 PlayerActor 内处理行军归城部队兵力、重伤兵、采集资源与英雄经验入账
*/
func (playerService *PlayerService) HandlePlayerMarchReturn(a *playeractor.PlayerActor, ask *rpcpb.PlayerMarchReturnAsk) (*rpcpb.PlayerMarchReturnAnswer, error) {
	return playerService.playerManager.HandlePlayerMarchReturn(a, ask)
}

/*
功能: HandlePlayerCityAttacked 在 PlayerActor 内处理主城遇袭回写、伤兵入医院与失火状态更新
*/
func (playerService *PlayerService) HandlePlayerCityAttacked(a *playeractor.PlayerActor, ask *rpcpb.PlayerCityAttackedAsk) (*rpcpb.PlayerCityAttackedAnswer, error) {
	return playerService.playerManager.HandlePlayerCityAttacked(a, ask)
}

/*
功能: HandlePlayerForceReturnKvk 在 PlayerActor 内执行 KvK 赛季结束强制召回并迁回原服
*/
func (playerService *PlayerService) HandlePlayerForceReturnKvk(a *playeractor.PlayerActor, ask *rpcpb.PlayerForceReturnKvkAsk) (*rpcpb.PlayerForceReturnKvkAnswer, error) {
	return playerService.playerManager.HandlePlayerForceReturnKvk(a, ask)
}

/*
功能: HandlePlayerGmGrant 处理 GM 调试指令发放资源、道具、加速或修改玩家数据
*/
func (playerService *PlayerService) HandlePlayerGmGrant(a *playeractor.PlayerActor, ask *rpcpb.PlayerGmGrantInternalAsk) (*rpcpb.PlayerGmGrantInternalAnswer, error) {
	return playerService.playerManager.HandlePlayerGmGrant(a, ask)
}

/*
功能: HandlePlayerShutdown 优雅停服时强制持久化玩家数据并关闭 PlayerActor
*/
func (playerService *PlayerService) HandlePlayerShutdown(playerActor *playeractor.PlayerActor, _ *rpcpb.PlayerShutdownAsk) (*rpcpb.PlayerShutdownAnswer, error) {
	return playerService.playerManager.HandlePlayerShutdown(playerActor)
}
