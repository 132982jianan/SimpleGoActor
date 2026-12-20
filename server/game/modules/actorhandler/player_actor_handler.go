package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/gomoku"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

// PlayerActorHandler Game 节点 PlayerActor 消息注册器（实现 di.ActorHandler）
type PlayerActorHandler struct {
	playerService *player.PlayerService `inject:""`
	gomokuService *gomoku.GomokuService `inject:""`
}

// RegisterActorHandlers 注册 PlayerActor 全部消息处理器
func (playerActorHandler *PlayerActorHandler) RegisterActorHandlers() {
	builder := actor.Serve[playeractor.PlayerActorID, *playeractor.PlayerActorState]()

	// ==================== 玩家请求 ====================

	// 功能：（Game.AccountActor -> Game.PlayerActor）角色登录建档、同步档案并检查五子棋断线重连
	actor.ProtoSpawn[*rpcpb.PlayerLoginAsk, *rpcpb.PlayerLoginAnswer](builder, playerActorHandler.playerService.HandlePlayerLogin)

	// 功能：（Game.AccountActor -> Game.PlayerActor）分发路由到 PlayerActor 的全部客户端请求（每日领豆 / 五子棋匹配与对弈）
	actor.ProtoRequest[*rpcpb.PlayerClientMsgAsk, *rpcpb.PlayerClientMsgAnswer](builder, playerActorHandler.playerService.HandlePlayerClientMsg)

	// ==================== 非玩家请求 ====================

	// 功能：（Game.GameRpcImpl.PushClientMsg -> Game.PlayerActor）转发 Room/Center 下行客户端推送
	actor.ProtoRequest[*rpcpb.PlayerPushClientMsgAsk, *rpcpb.PlayerPushClientMsgAnswer](builder, playerActorHandler.playerService.HandlePlayerPushClientMsg)

	// 功能：（Game.GameRpcImpl.GomokuMatchSuccess -> Game.PlayerActor）接收 Center 匹配成功通知并绑定房间路由
	actor.ProtoRequest[*rpcpb.PlayerGomokuMatchSuccessAsk, *rpcpb.PlayerGomokuMatchSuccessAnswer](builder, playerActorHandler.gomokuService.HandlePlayerMatchSuccess)

	// 功能：（Game.GameRpcImpl.GomokuSettle -> Game.PlayerActor）接收 Room 终局结算回调并推送战绩与积分变化
	actor.ProtoRequest[*rpcpb.PlayerGomokuSettleAsk, *rpcpb.PlayerGomokuSettleAnswer](builder, playerActorHandler.gomokuService.HandlePlayerGomokuSettle)

	// 功能：（Game.PlayerService.saveTickLoop -> Game.PlayerActor）每 5 分钟检查脏标记并存盘 MongoDB
	actor.ProtoRequest[*rpcpb.PlayerSaveTickAsk, *rpcpb.PlayerSaveTickAnswer](builder, playerActorHandler.playerService.HandlePlayerSaveTick)

	// 功能：（Game.AccountActor -> Game.PlayerActor）玩家正常/被踢下线时取消匹配/通知离线并强制存盘
	actor.ProtoRequest[*rpcpb.PlayerLogoutAsk, *rpcpb.PlayerLogoutAnswer](builder, playerActorHandler.playerService.HandlePlayerLogout)

	// 功能：（Game.PlayerService.Stop -> Game.PlayerActor）优雅停服强制存盘并关闭 PlayerActor
	actor.ProtoRequest[*rpcpb.PlayerShutdownAsk, *rpcpb.PlayerShutdownAnswer](builder, playerActorHandler.playerService.HandlePlayerShutdown)
}
