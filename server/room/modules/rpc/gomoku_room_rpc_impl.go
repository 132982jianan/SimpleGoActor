package rpc

import (
	"context"

	"google.golang.org/grpc"

	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/room/modules/gomoku"
)

// GomokuRoomRpcImpl Room 对局服对外 gRPC 服务实现（实现 di.GRPCRegistrar）
type GomokuRoomRpcImpl struct {
	rpcpb.UnimplementedGomokuRoomRpcServiceServer
	roomService *gomoku.GomokuRoomService `inject:""`
}

// RegisterGRPC 自动挂载 GomokuRoomRpcService 到节点 gRPC Server
func (gomokuRoomRpcImpl *GomokuRoomRpcImpl) RegisterGRPC(grpcServer *grpc.Server) {
	rpcpb.RegisterGomokuRoomRpcServiceServer(grpcServer, gomokuRoomRpcImpl)
}

// 功能：接收 Center 请求创建纯内存五子棋房间
func (gomokuRoomRpcImpl *GomokuRoomRpcImpl) CreateGomokuRoom(
	_ context.Context,
	roomCreateGomokuAsk *rpcpb.RoomCreateGomokuAsk,
) (*rpcpb.RoomCreateGomokuAnswer, error) {
	return gomokuRoomRpcImpl.roomService.RequestCreateRoom(roomCreateGomokuAsk)
}

// 功能：接收 Game 请求执行玩家断线重连恢复
func (gomokuRoomRpcImpl *GomokuRoomRpcImpl) PlayerReconnect(
	_ context.Context,
	roomPlayerReconnectAsk *rpcpb.RoomPlayerReconnectAsk,
) (*rpcpb.RoomPlayerReconnectAnswer, error) {
	return gomokuRoomRpcImpl.roomService.RequestPlayerReconnect(roomPlayerReconnectAsk)
}

// 功能：接收 Game 通知玩家断线离线
func (gomokuRoomRpcImpl *GomokuRoomRpcImpl) PlayerOffline(
	_ context.Context,
	roomPlayerOfflineAsk *rpcpb.RoomPlayerOfflineAsk,
) (*rpcpb.RoomPlayerOfflineAnswer, error) {
	return gomokuRoomRpcImpl.roomService.RequestPlayerOffline(roomPlayerOfflineAsk)
}

// 功能：接收 Game 转发的玩家落子操作
func (gomokuRoomRpcImpl *GomokuRoomRpcImpl) PlayerMove(
	_ context.Context,
	roomPlayerMoveAsk *rpcpb.RoomPlayerMoveAsk,
) (*rpcpb.RoomPlayerMoveAnswer, error) {
	return gomokuRoomRpcImpl.roomService.RequestPlayerMove(roomPlayerMoveAsk)
}

// 功能：接收 Game 转发的玩家主动认输操作
func (gomokuRoomRpcImpl *GomokuRoomRpcImpl) PlayerResign(
	_ context.Context,
	roomPlayerResignAsk *rpcpb.RoomPlayerResignAsk,
) (*rpcpb.RoomPlayerResignAnswer, error) {
	return gomokuRoomRpcImpl.roomService.RequestPlayerResign(roomPlayerResignAsk)
}

// 功能：接收 Game 转发的玩家发起求和操作
func (gomokuRoomRpcImpl *GomokuRoomRpcImpl) PlayerDrawOffer(
	_ context.Context,
	roomPlayerDrawOfferAsk *rpcpb.RoomPlayerDrawOfferAsk,
) (*rpcpb.RoomPlayerDrawOfferAnswer, error) {
	return gomokuRoomRpcImpl.roomService.RequestPlayerDrawOffer(roomPlayerDrawOfferAsk)
}

// 功能：接收 Game 转发的玩家回应求和操作
func (gomokuRoomRpcImpl *GomokuRoomRpcImpl) PlayerDrawRespond(
	_ context.Context,
	roomPlayerDrawRespondAsk *rpcpb.RoomPlayerDrawRespondAsk,
) (*rpcpb.RoomPlayerDrawRespondAnswer, error) {
	return gomokuRoomRpcImpl.roomService.RequestPlayerDrawRespond(roomPlayerDrawRespondAsk)
}
