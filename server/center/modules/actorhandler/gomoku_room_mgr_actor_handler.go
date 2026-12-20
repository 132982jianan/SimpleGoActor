package actorhandler

import (
	"simplegoactor/server/center/modules/gomokuroommgr"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/singleton"
)

// RegisterGomokuRoomMgrActorHandlers 注册 Center 节点 GomokuRoomMgrActor 全部消息处理器
func RegisterGomokuRoomMgrActorHandlers() {
	actorManager := singleton.Get[*actor.ActorManager]()
	roomMgrService := singleton.Get[*gomokuroommgr.GomokuRoomMgrService]()

	// ==================== 非玩家请求 ====================

	// 功能：（MatchActor -> RoomMgrActor）登记双人五子棋房间路由
	actor.ProtoRequestSpawn(actorManager, roomMgrService.HandleRoomMgrRegisterRoute)

	// 功能：（CenterRpc / MatchActor -> RoomMgrActor）查询玩家当前活跃房间路由
	actor.ProtoRequestSpawn(actorManager, roomMgrService.HandleRoomMgrQueryRoute)

	// 功能：（CenterRpc -> RoomMgrActor）销毁已终局房间的路由记录
	actor.ProtoRequestSpawn(actorManager, roomMgrService.HandleRoomMgrRemoveRoute)

	// 功能：（Lifecycle -> RoomMgrActor）优雅停服关闭路由管理单例 Actor
	actor.ProtoRequest(actorManager, roomMgrService.HandleRoomMgrShutdown)
}
