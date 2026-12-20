package rpc

import (
	"context"

	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/room/modules/gomoku"
)

// GomokuRoomRpcImpl Room 对局服对外 gRPC 服务实现
type GomokuRoomRpcImpl struct {
	rpcpb.UnimplementedGomokuRoomRpcServiceServer
	roomService *gomoku.GomokuRoomService
}

// NewGomokuRoomRpcImpl 创建 Room gRPC 服务实现
func NewGomokuRoomRpcImpl(roomService *gomoku.GomokuRoomService) *GomokuRoomRpcImpl {
	return &GomokuRoomRpcImpl{roomService: roomService}
}

// 功能：接收 Center 请求创建纯内存五子棋房间
func (roomRpc *GomokuRoomRpcImpl) CreateGomokuRoom(
	ctx context.Context,
	ask *rpcpb.RoomCreateGomokuAsk,
) (*rpcpb.RoomCreateGomokuAnswer, error) {
	return roomRpc.roomService.RequestCreateRoom(ctx, ask)
}

// 功能：接收 Game 请求执行玩家断线重连恢复
func (roomRpc *GomokuRoomRpcImpl) PlayerReconnect(
	ctx context.Context,
	ask *rpcpb.RoomPlayerReconnectAsk,
) (*rpcpb.RoomPlayerReconnectAnswer, error) {
	return roomRpc.roomService.RequestPlayerReconnect(ctx, ask)
}

// 功能：接收 Game 通知玩家断线离线
func (roomRpc *GomokuRoomRpcImpl) PlayerOffline(
	ctx context.Context,
	ask *rpcpb.RoomPlayerOfflineAsk,
) (*rpcpb.RoomPlayerOfflineAnswer, error) {
	return roomRpc.roomService.RequestPlayerOffline(ctx, ask)
}

// 功能：接收 Game 转发的玩家落子操作
func (roomRpc *GomokuRoomRpcImpl) PlayerMove(
	ctx context.Context,
	ask *rpcpb.RoomPlayerMoveAsk,
) (*rpcpb.RoomPlayerMoveAnswer, error) {
	return roomRpc.roomService.RequestPlayerMove(ctx, ask)
}

// 功能：接收 Game 转发的玩家主动认输操作
func (roomRpc *GomokuRoomRpcImpl) PlayerResign(
	ctx context.Context,
	ask *rpcpb.RoomPlayerResignAsk,
) (*rpcpb.RoomPlayerResignAnswer, error) {
	return roomRpc.roomService.RequestPlayerResign(ctx, ask)
}

// 功能：接收 Game 转发的玩家发起求和操作
func (roomRpc *GomokuRoomRpcImpl) PlayerDrawOffer(
	ctx context.Context,
	ask *rpcpb.RoomPlayerDrawOfferAsk,
) (*rpcpb.RoomPlayerDrawOfferAnswer, error) {
	return roomRpc.roomService.RequestPlayerDrawOffer(ctx, ask)
}

// 功能：接收 Game 转发的玩家回应求和操作
func (roomRpc *GomokuRoomRpcImpl) PlayerDrawRespond(
	ctx context.Context,
	ask *rpcpb.RoomPlayerDrawRespondAsk,
) (*rpcpb.RoomPlayerDrawRespondAnswer, error) {
	return roomRpc.roomService.RequestPlayerDrawRespond(ctx, ask)
}
