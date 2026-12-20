package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/room/modules/gomoku"
)

// RegisterGomokuRoomActorHandlers 注册 Room 节点 GomokuRoomActor 全部消息处理器
func RegisterGomokuRoomActorHandlers() {
	actorManager := singleton.Get[*actor.ActorManager]()
	roomService := singleton.Get[*gomoku.GomokuRoomService]()

	// ==================== 玩家请求 ====================

	// 功能：（RoomRpc -> GomokuRoomActor）玩家落子并判定五连/满盘和棋
	actor.ProtoRequest(actorManager, roomService.HandleRoomMove)

	// 功能：（RoomRpc -> GomokuRoomActor）玩家主动认输
	actor.ProtoRequest(actorManager, roomService.HandleRoomResign)

	// 功能：（RoomRpc -> GomokuRoomActor）玩家发起求和
	actor.ProtoRequest(actorManager, roomService.HandleRoomDrawOffer)

	// 功能：（RoomRpc -> GomokuRoomActor）玩家回应求和
	actor.ProtoRequest(actorManager, roomService.HandleRoomDrawRespond)

	// ==================== 非玩家请求 ====================

	// 功能：（CenterRpc -> GomokuRoomActor）匹配成局创建五子棋纯内存对局房间
	actor.ProtoSpawn(actorManager, roomService.HandleRoomCreate)

	// 功能：（GameRpc -> GomokuRoomActor）玩家重连恢复路由并下发全量快照
	actor.ProtoRequest(actorManager, roomService.HandleRoomPlayerReconnect)

	// 功能：（GameRpc -> GomokuRoomActor）玩家断线通知（仅同步状态不判负不毁房）
	actor.ProtoRequest(actorManager, roomService.HandleRoomPlayerOffline)

	// 功能：（Lifecycle -> GomokuRoomActor）优雅停服关闭房间 Actor
	actor.ProtoRequest(actorManager, roomService.HandleRoomShutdown)
}
