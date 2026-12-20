package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/room/modules/gomoku"
	roomactor "simplegoactor/server/room/modules/gomoku/actor"
)

// RegisterGomokuRoomActorHandlers 注册 Room 节点 GomokuRoomActor 全部消息处理器
func RegisterGomokuRoomActorHandlers() {
	actorManager := singleton.Get[*actor.ActorManager]()
	roomService := singleton.Get[*gomoku.GomokuRoomService]()
	builder := actor.Serve[roomactor.GomokuRoomActorID, *roomactor.GomokuRoomActorState](actorManager)

	// ==================== 玩家请求 ====================

	// 功能：（Room.GomokuRoomRpcImpl.PlayerMove -> Room.GomokuRoomActor）玩家落子并判定五连/满盘和棋
	actor.ProtoRequest[*rpcpb.RoomPlayerMoveAsk, *rpcpb.RoomPlayerMoveAnswer](builder, roomService.HandleRoomMove)

	// 功能：（Room.GomokuRoomRpcImpl.PlayerResign -> Room.GomokuRoomActor）玩家主动认输
	actor.ProtoRequest[*rpcpb.RoomPlayerResignAsk, *rpcpb.RoomPlayerResignAnswer](builder, roomService.HandleRoomResign)

	// 功能：（Room.GomokuRoomRpcImpl.PlayerDrawOffer -> Room.GomokuRoomActor）玩家发起求和
	actor.ProtoRequest[*rpcpb.RoomPlayerDrawOfferAsk, *rpcpb.RoomPlayerDrawOfferAnswer](builder, roomService.HandleRoomDrawOffer)

	// 功能：（Room.GomokuRoomRpcImpl.PlayerDrawRespond -> Room.GomokuRoomActor）玩家回应求和
	actor.ProtoRequest[*rpcpb.RoomPlayerDrawRespondAsk, *rpcpb.RoomPlayerDrawRespondAnswer](builder, roomService.HandleRoomDrawRespond)

	// ==================== 非玩家请求 ====================

	// 功能：（Room.GomokuRoomRpcImpl.CreateGomokuRoom -> Room.GomokuRoomActor）匹配成局创建五子棋纯内存对局房间
	actor.ProtoSpawn[*rpcpb.RoomCreateGomokuAsk, *rpcpb.RoomCreateGomokuAnswer](builder, roomService.HandleRoomCreate)

	// 功能：（Room.GomokuRoomRpcImpl.PlayerReconnect -> Room.GomokuRoomActor）玩家重连恢复路由并下发全量快照
	actor.ProtoRequest[*rpcpb.RoomPlayerReconnectAsk, *rpcpb.RoomPlayerReconnectAnswer](builder, roomService.HandleRoomPlayerReconnect)

	// 功能：（Room.GomokuRoomRpcImpl.PlayerOffline -> Room.GomokuRoomActor）玩家断线通知（仅同步状态不判负不毁房）
	actor.ProtoRequest[*rpcpb.RoomPlayerOfflineAsk, *rpcpb.RoomPlayerOfflineAnswer](builder, roomService.HandleRoomPlayerOffline)

	// 功能：（Room.GomokuRoomService.Stop -> Room.GomokuRoomActor）优雅停服关闭房间 Actor
	actor.ProtoRequest[*rpcpb.RoomShutdownAsk, *rpcpb.RoomShutdownAnswer](builder, roomService.HandleRoomShutdown)
}
