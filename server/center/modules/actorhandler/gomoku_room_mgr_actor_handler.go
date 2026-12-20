package actorhandler

import (
	"simplegoactor/server/center/modules/gomokuroommgr"
	roommgractor "simplegoactor/server/center/modules/gomokuroommgr/actor"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

// GomokuRoomMgrActorHandler Center 节点 GomokuRoomMgrActor 消息注册器（实现 di.ActorHandler）
type GomokuRoomMgrActorHandler struct {
	roomMgrService *gomokuroommgr.GomokuRoomMgrService `inject:""`
}

// RegisterActorHandlers 注册 GomokuRoomMgrActor 全部消息处理器
func (gomokuRoomMgrActorHandler *GomokuRoomMgrActorHandler) RegisterActorHandlers() {
	builder := actor.Serve[roommgractor.GomokuRoomMgrActorID, *roommgractor.GomokuRoomMgrActorState]()

	// ==================== 非玩家请求 ====================

	// 功能：（Center.GomokuMatchActor -> Center.GomokuRoomMgrActor）登记双人五子棋房间路由
	actor.ProtoRequestSpawn[*rpcpb.RoomMgrRegisterRouteAsk, *rpcpb.RoomMgrRegisterRouteAnswer](builder, gomokuRoomMgrActorHandler.roomMgrService.HandleRoomMgrRegisterRoute)

	// 功能：（Center.CenterRpcImpl.GomokuQueryRoute / Center.GomokuMatchActor -> Center.GomokuRoomMgrActor）查询玩家当前活跃房间路由
	actor.ProtoRequestSpawn[*rpcpb.CenterGomokuQueryRouteAsk, *rpcpb.CenterGomokuQueryRouteAnswer](builder, gomokuRoomMgrActorHandler.roomMgrService.HandleRoomMgrQueryRoute)

	// 功能：（Center.CenterRpcImpl.GomokuRemoveRoute -> Center.GomokuRoomMgrActor）销毁已终局房间的路由记录
	actor.ProtoRequestSpawn[*rpcpb.CenterGomokuRemoveRouteAsk, *rpcpb.CenterGomokuRemoveRouteAnswer](builder, gomokuRoomMgrActorHandler.roomMgrService.HandleRoomMgrRemoveRoute)

	// 功能：（Center.GomokuRoomMgrService.Stop -> Center.GomokuRoomMgrActor）优雅停服关闭路由管理单例 Actor
	actor.ProtoRequest[*rpcpb.CenterActorShutdownAsk, *rpcpb.CenterActorShutdownAnswer](builder, gomokuRoomMgrActorHandler.roomMgrService.HandleRoomMgrShutdown)
}
