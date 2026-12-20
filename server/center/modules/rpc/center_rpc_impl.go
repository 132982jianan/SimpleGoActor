package rpc

import (
	"context"

	"google.golang.org/grpc"

	"simplegoactor/server/center/modules/gomokumatch"
	"simplegoactor/server/center/modules/gomokuroommgr"
	"simplegoactor/server/common/proto/rpcpb"
)

// CenterRpcImpl Center 中心服对外 gRPC 服务实现（实现 di.GRPCRegistrar）
type CenterRpcImpl struct {
	rpcpb.UnimplementedCenterRpcServiceServer
	matchService   *gomokumatch.GomokuMatchService     `inject:""`
	roomMgrService *gomokuroommgr.GomokuRoomMgrService `inject:""`
}

// RegisterGRPC 自动挂载 CenterRpcService 到节点 gRPC Server
func (centerRpcImpl *CenterRpcImpl) RegisterGRPC(grpcServer *grpc.Server) {
	rpcpb.RegisterCenterRpcServiceServer(grpcServer, centerRpcImpl)
}

// 功能：接收 Game 请求将玩家加入五子棋匹配队列
func (centerRpcImpl *CenterRpcImpl) GomokuMatchStart(
	_ context.Context,
	centerGomokuMatchStartAsk *rpcpb.CenterGomokuMatchStartAsk,
) (*rpcpb.CenterGomokuMatchStartAnswer, error) {
	return centerRpcImpl.matchService.RequestMatchStart(centerGomokuMatchStartAsk)
}

// 功能：接收 Game 请求移出玩家匹配队列并返回 removed 状态
func (centerRpcImpl *CenterRpcImpl) GomokuMatchCancel(
	_ context.Context,
	centerGomokuMatchCancelAsk *rpcpb.CenterGomokuMatchCancelAsk,
) (*rpcpb.CenterGomokuMatchCancelAnswer, error) {
	return centerRpcImpl.matchService.RequestMatchCancel(centerGomokuMatchCancelAsk)
}

// 功能：接收 Game 查询玩家当前活跃房间路由
func (centerRpcImpl *CenterRpcImpl) GomokuQueryRoute(
	_ context.Context,
	centerGomokuQueryRouteAsk *rpcpb.CenterGomokuQueryRouteAsk,
) (*rpcpb.CenterGomokuQueryRouteAnswer, error) {
	return centerRpcImpl.roomMgrService.RequestQueryRoute(centerGomokuQueryRouteAsk)
}

// 功能：接收 Room 通知销毁已终局的房间路由
func (centerRpcImpl *CenterRpcImpl) GomokuRemoveRoute(
	_ context.Context,
	centerGomokuRemoveRouteAsk *rpcpb.CenterGomokuRemoveRouteAsk,
) (*rpcpb.CenterGomokuRemoveRouteAnswer, error) {
	return centerRpcImpl.roomMgrService.RequestRemoveRoute(centerGomokuRemoveRouteAsk)
}
