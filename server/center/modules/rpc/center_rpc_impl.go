package rpc

import (
	"context"

	"simplegoactor/server/center/modules/gomokumatch"
	"simplegoactor/server/center/modules/gomokuroommgr"
	"simplegoactor/server/common/proto/rpcpb"
)

// CenterRpcImpl Center 中心服对外 gRPC 服务实现
type CenterRpcImpl struct {
	rpcpb.UnimplementedCenterRpcServiceServer
	matchService   *gomokumatch.GomokuMatchService
	roomMgrService *gomokuroommgr.GomokuRoomMgrService
}

// NewCenterRpcImpl 创建 Center gRPC 服务实现
func NewCenterRpcImpl(
	matchService *gomokumatch.GomokuMatchService,
	roomMgrService *gomokuroommgr.GomokuRoomMgrService,
) *CenterRpcImpl {
	return &CenterRpcImpl{
		matchService:   matchService,
		roomMgrService: roomMgrService,
	}
}

// 功能：接收 Game 请求将玩家加入五子棋匹配队列
func (centerRpc *CenterRpcImpl) GomokuMatchStart(
	ctx context.Context,
	ask *rpcpb.CenterGomokuMatchStartAsk,
) (*rpcpb.CenterGomokuMatchStartAnswer, error) {
	return centerRpc.matchService.RequestMatchStart(ctx, ask)
}

// 功能：接收 Game 请求移出玩家匹配队列并返回 removed 状态
func (centerRpc *CenterRpcImpl) GomokuMatchCancel(
	ctx context.Context,
	ask *rpcpb.CenterGomokuMatchCancelAsk,
) (*rpcpb.CenterGomokuMatchCancelAnswer, error) {
	return centerRpc.matchService.RequestMatchCancel(ctx, ask)
}

// 功能：接收 Game 查询玩家当前活跃房间路由
func (centerRpc *CenterRpcImpl) GomokuQueryRoute(
	ctx context.Context,
	ask *rpcpb.CenterGomokuQueryRouteAsk,
) (*rpcpb.CenterGomokuQueryRouteAnswer, error) {
	return centerRpc.roomMgrService.RequestQueryRoute(ctx, ask)
}

// 功能：接收 Room 通知销毁已终局的房间路由
func (centerRpc *CenterRpcImpl) GomokuRemoveRoute(
	ctx context.Context,
	ask *rpcpb.CenterGomokuRemoveRouteAsk,
) (*rpcpb.CenterGomokuRemoveRouteAnswer, error) {
	return centerRpc.roomMgrService.RequestRemoveRoute(ctx, ask)
}
