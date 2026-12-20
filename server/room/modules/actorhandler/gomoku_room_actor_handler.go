package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/room/modules/gomoku"
	roomactor "simplegoactor/server/room/modules/gomoku/actor"
)

// GomokuRoomActorHandler Room 节点 GomokuRoomActor 消息注册器（实现 di.ActorHandler）
type GomokuRoomActorHandler struct {
	roomService *gomoku.GomokuRoomService `inject:""`
}

// RegisterActorHandlers 注册 GomokuRoomActor 全部消息处理器
func (gomokuRoomActorHandler *GomokuRoomActorHandler) RegisterActorHandlers() {
	builder := actor.Serve[roomactor.GomokuRoomActorID, *roomactor.GomokuRoomActorState]()

	// ==================== 玩家请求 ====================

	// 功能：（Room.GomokuRoomRpcImpl.PlayerMove -> Room.GomokuRoomActor）玩家落子并判定五连/满盘和棋
	actor.ProtoRequest[*rpcpb.RoomPlayerMoveAsk, *rpcpb.RoomPlayerMoveAnswer](builder, gomokuRoomActorHandler.roomService.HandleRoomMove)

	// 功能：（Room.GomokuRoomRpcImpl.PlayerResign -> Room.GomokuRoomActor）玩家主动认输
	actor.ProtoRequest[*rpcpb.RoomPlayerResignAsk, *rpcpb.RoomPlayerResignAnswer](builder, gomokuRoomActorHandler.roomService.HandleRoomResign)

	// 功能：（Room.GomokuRoomRpcImpl.PlayerDrawOffer -> Room.GomokuRoomActor）玩家发起求和
	actor.ProtoRequest[*rpcpb.RoomPlayerDrawOfferAsk, *rpcpb.RoomPlayerDrawOfferAnswer](builder, gomokuRoomActorHandler.roomService.HandleRoomDrawOffer)

	// 功能：（Room.GomokuRoomRpcImpl.PlayerDrawRespond -> Room.GomokuRoomActor）玩家回应求和
	actor.ProtoRequest[*rpcpb.RoomPlayerDrawRespondAsk, *rpcpb.RoomPlayerDrawRespondAnswer](builder, gomokuRoomActorHandler.roomService.HandleRoomDrawRespond)

	// ==================== 非玩家请求 ====================

	// 功能：（Room.GomokuRoomRpcImpl.CreateGomokuRoom -> Room.GomokuRoomActor）匹配成局创建五子棋纯内存对局房间
	actor.ProtoSpawn[*rpcpb.RoomCreateGomokuAsk, *rpcpb.RoomCreateGomokuAnswer](builder, gomokuRoomActorHandler.roomService.HandleRoomCreate)

	// 功能：（Room.GomokuRoomRpcImpl.PlayerReconnect -> Room.GomokuRoomActor）玩家重连恢复路由并下发全量快照
	actor.ProtoRequest[*rpcpb.RoomPlayerReconnectAsk, *rpcpb.RoomPlayerReconnectAnswer](builder, gomokuRoomActorHandler.roomService.HandleRoomPlayerReconnect)

	// 功能：（Room.GomokuRoomRpcImpl.PlayerOffline -> Room.GomokuRoomActor）玩家断线通知（仅同步状态不判负不毁房）
	actor.ProtoRequest[*rpcpb.RoomPlayerOfflineAsk, *rpcpb.RoomPlayerOfflineAnswer](builder, gomokuRoomActorHandler.roomService.HandleRoomPlayerOffline)

	// 功能：（Room.GomokuRoomService.Stop -> Room.GomokuRoomActor）优雅停服关闭房间 Actor
	actor.ProtoRequest[*rpcpb.RoomShutdownAsk, *rpcpb.RoomShutdownAnswer](builder, gomokuRoomActorHandler.roomService.HandleRoomShutdown)
}
