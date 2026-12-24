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
)

/*
玩家领域对外唯一服务入口（负责在线玩家路由、5分钟定时刷盘、1秒队列到期检查与广播）
*/
type PlayerService struct {
	playerManager *manager.PlayerManager `inject:""` //执行玩家上线初始化、离线队列结算、存盘与属性重算逻辑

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
	// 1. 解析配置的玩家脏数据存盘周期，非法值时回退为默认 300 秒
	saveIntervalSeconds := int(config.Global().PlayerSaveIntervalSec)
	if saveIntervalSeconds <= 0 {
		saveIntervalSeconds = 300
	}
	// 2. 启动后台定时协程，周期通过 BroadcastProto 触发各 PlayerActor 刷盘与队列到期检查
	go func() {
		saveTicker := time.NewTicker(time.Duration(saveIntervalSeconds) * time.Second)
		queueTicker := time.NewTicker(1 * time.Second)
		defer saveTicker.Stop()
		defer queueTicker.Stop()
		for {
			select {
			case <-playerService.stopCh:
				return
			case <-saveTicker.C:
				actor.BroadcastProto[playeractor.PlayerActorID](&rpcpb.PlayerSaveTickAsk{})
			case <-queueTicker.C:
				actor.BroadcastProto[playeractor.PlayerActorID](&rpcpb.PlayerQueueTickAsk{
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
	return actor.FinalizeProto[playeractor.PlayerActorID](&rpcpb.PlayerShutdownAsk{})
}

/*
功能: PostPlayerActorPushProto 异步向指定在线 PlayerActor 投递客户端 Protobuf 推送消息（通过 PlayerActor 邮箱串行路由至当前会话）
*/
func (playerService *PlayerService) PostPlayerActorPushProto(playerID int64, messageID clientpb.MsgId, message proto.Message) {
	if playerID <= 0 || message == nil {
		return
	}
	bodyBytes, err := proto.Marshal(message)
	if err != nil {
		return
	}
	playerService.PostPlayerActorPushRaw(playerID, int32(messageID), bodyBytes)
}

/*
功能: PostPlayerActorPushRaw 异步向指定在线 PlayerActor 投递已序列化消息字节（非拉起投递，玩家离线时直接返回 false）
*/
func (playerService *PlayerService) PostPlayerActorPushRaw(playerID int64, messageID int32, body []byte) bool {
	if playerID <= 0 || !actor.HasDefaultActorManager() {
		return false
	}
	err := actor.PostProto(
		playeractor.PlayerActorID{PlayerID: playerID},
		&rpcpb.PlayerPushRawAsk{
			MsgId: messageID,
			Body:  body,
		},
	)
	return err == nil
}

/*
功能: BroadcastPlayerActorPushRaw 实现 OnlineBroadcaster 接口，通过 BroadcastProto 向本服全部在线 PlayerActor 广播消息
*/
func (playerService *PlayerService) BroadcastPlayerActorPushRaw(messageID int32, body []byte) int32 {
	if !actor.HasDefaultActorManager() {
		return 0
	}
	onlineCount := playerService.OnlineCount()
	if onlineCount <= 0 {
		return 0
	}
	if err := actor.BroadcastProto[playeractor.PlayerActorID](&rpcpb.PlayerPushRawAsk{
		MsgId: messageID,
		Body:  body,
	}); err != nil {
		return 0
	}
	return onlineCount
}

/*
功能: SendToActor 向当前 PlayerActor 绑定会话发包（供同节点业务 Handler 在 PlayerActor 邮箱内直接回复）
*/
func (playerService *PlayerService) SendToActor(playerActor *playeractor.PlayerActor, messageID clientpb.MsgId, message proto.Message) {
	playerService.playerManager.SendProtoToActor(playerActor, messageID, message)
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
func (playerService *PlayerService) SettleFinishedQueues(playerActor *playeractor.PlayerActor, nowMillis int64, pushClient bool) int {
	return playerService.playerManager.SettleFinishedQueues(playerActor, nowMillis, pushClient)
}

/*
功能: OnlineCount 返回本服当前活跃在线 PlayerActor 总数
*/
func (playerService *PlayerService) OnlineCount() int32 {
	if !actor.HasDefaultActorManager() {
		return 0
	}
	return int32(actor.ActiveCount[playeractor.PlayerActorID]())
}

/*
功能: IsPlayerOnline 判断指定玩家当前是否在本服在线
*/
func (playerService *PlayerService) IsPlayerOnline(playerID int64) bool {
	return actor.IsActive(playeractor.PlayerActorID{PlayerID: playerID})
}

// ==================== ActorHandler 路由回调 ====================

/*
功能: HandlePlayerOnline 处理玩家登录绑定 Session、补算离线队列与推送初始全量快照
*/
func (playerService *PlayerService) HandlePlayerOnline(playerActor *playeractor.PlayerActor, playerOnlineAsk *rpcpb.PlayerOnlineAsk) (*rpcpb.PlayerOnlineAnswer, error) {
	return playerService.playerManager.HandlePlayerOnline(playerActor, playerOnlineAsk)
}

/*
功能: HandlePlayerClientMsg 在 PlayerActor 邮箱内按 MsgId 分发玩家业务上行协议
*/
func (playerService *PlayerService) HandlePlayerClientMsg(playerActor *playeractor.PlayerActor, playerClientMsgAsk *rpcpb.PlayerClientMsgAsk) (*rpcpb.PlayerClientMsgAnswer, error) {
	return playerService.playerManager.HandlePlayerClientMsg(playerActor, playerClientMsgAsk)
}

/*
功能: HandlePlayerOffline 处理玩家离线状态清理、最后存盘并通知联盟服在线状态变更
*/
func (playerService *PlayerService) HandlePlayerOffline(playerActor *playeractor.PlayerActor, playerOfflineAsk *rpcpb.PlayerOfflineAsk) (*rpcpb.PlayerOfflineAnswer, error) {
	return playerService.playerManager.HandlePlayerOffline(playerActor, playerOfflineAsk)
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
func (playerService *PlayerService) HandlePlayerQueueTick(playerActor *playeractor.PlayerActor, playerQueueTickAsk *rpcpb.PlayerQueueTickAsk) (*rpcpb.PlayerQueueTickAnswer, error) {
	return playerService.playerManager.HandlePlayerQueueTick(playerActor, playerQueueTickAsk)
}

/*
功能: HandlePlayerPushRaw 向玩家当前绑定的在线 Session 转发已编码下行推送消息
*/
func (playerService *PlayerService) HandlePlayerPushRaw(playerActor *playeractor.PlayerActor, playerPushRawAsk *rpcpb.PlayerPushRawAsk) (*rpcpb.PlayerPushRawAnswer, error) {
	return playerService.playerManager.HandlePlayerPushRaw(playerActor, playerPushRawAsk)
}

/*
功能: HandlePlayerAllianceNotify 在 PlayerActor 内接收独立联盟服主动推送的帮助减时、科技升级或入退盟事件
*/
func (playerService *PlayerService) HandlePlayerAllianceNotify(playerActor *playeractor.PlayerActor, playerAllianceNotifyAsk *rpcpb.PlayerAllianceNotifyInternalAsk) (*rpcpb.PlayerAllianceNotifyInternalAnswer, error) {
	return playerService.playerManager.HandlePlayerAllianceNotify(playerActor, playerAllianceNotifyAsk)
}

/*
功能: HandlePlayerMarchReturn 在 PlayerActor 内处理行军归城部队兵力、重伤兵、采集资源与英雄经验入账
*/
func (playerService *PlayerService) HandlePlayerMarchReturn(playerActor *playeractor.PlayerActor, playerMarchReturnAsk *rpcpb.PlayerMarchReturnAsk) (*rpcpb.PlayerMarchReturnAnswer, error) {
	return playerService.playerManager.HandlePlayerMarchReturn(playerActor, playerMarchReturnAsk)
}

/*
功能: HandlePlayerCityAttacked 在 PlayerActor 内处理主城遇袭回写、伤兵入医院与失火状态更新
*/
func (playerService *PlayerService) HandlePlayerCityAttacked(playerActor *playeractor.PlayerActor, playerCityAttackedAsk *rpcpb.PlayerCityAttackedAsk) (*rpcpb.PlayerCityAttackedAnswer, error) {
	return playerService.playerManager.HandlePlayerCityAttacked(playerActor, playerCityAttackedAsk)
}

/*
功能: HandlePlayerCityForcedRelocate 在 PlayerActor 内处理城防归零被攻破打飞后的坐标更新与满城防重置
*/
func (playerService *PlayerService) HandlePlayerCityForcedRelocate(playerActor *playeractor.PlayerActor, playerCityForcedRelocateAsk *rpcpb.PlayerCityForcedRelocateAsk) (*rpcpb.PlayerCityForcedRelocateAnswer, error) {
	return playerService.playerManager.HandlePlayerCityForcedRelocate(playerActor, playerCityForcedRelocateAsk)
}

/*
功能: HandlePlayerForceReturnKvk 在 PlayerActor 内执行 KvK 赛季结束强制召回并迁回原服
*/
func (playerService *PlayerService) HandlePlayerForceReturnKvk(playerActor *playeractor.PlayerActor, playerForceReturnKvkAsk *rpcpb.PlayerForceReturnKvkAsk) (*rpcpb.PlayerForceReturnKvkAnswer, error) {
	return playerService.playerManager.HandlePlayerForceReturnKvk(playerActor, playerForceReturnKvkAsk)
}

/*
功能: HandlePlayerGmGrant 处理 GM 调试指令发放资源、道具、加速或修改玩家数据
*/
func (playerService *PlayerService) HandlePlayerGmGrant(playerActor *playeractor.PlayerActor, playerGmGrantAsk *rpcpb.PlayerGmGrantInternalAsk) (*rpcpb.PlayerGmGrantInternalAnswer, error) {
	return playerService.playerManager.HandlePlayerGmGrant(playerActor, playerGmGrantAsk)
}

/*
功能: HandlePlayerShutdown 优雅停服时强制持久化玩家数据并关闭 PlayerActor
*/
func (playerService *PlayerService) HandlePlayerShutdown(playerActor *playeractor.PlayerActor, _ *rpcpb.PlayerShutdownAsk) (*rpcpb.PlayerShutdownAnswer, error) {
	return playerService.playerManager.HandlePlayerShutdown(playerActor)
}
