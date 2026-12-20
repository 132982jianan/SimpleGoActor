package gomokuroommgr

import (
	"context"
	"time"

	roommgractor "simplegoactor/server/center/modules/gomokuroommgr/actor"
	"simplegoactor/server/center/modules/gomokuroommgr/manager"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

// GomokuRoomMgrService 五子棋房间路由领域对外唯一服务入口
type GomokuRoomMgrService struct {
	actorManager   *actor.ActorManager
	roomMgrManager *manager.GomokuRoomMgrManager
}

// NewGomokuRoomMgrService 创建五子棋房间路由领域服务
func NewGomokuRoomMgrService(actorManager *actor.ActorManager) *GomokuRoomMgrService {
	return &GomokuRoomMgrService{
		actorManager:   actorManager,
		roomMgrManager: manager.NewGomokuRoomMgrManager(),
	}
}

// Name 返回服务名称
func (roomMgrService *GomokuRoomMgrService) Name() string {
	return "GomokuRoomMgrService"
}

// Init 无阻塞初始化
func (roomMgrService *GomokuRoomMgrService) Init(_ context.Context) error {
	return nil
}

// Start 路由管理服务就绪
func (roomMgrService *GomokuRoomMgrService) Start(_ context.Context) error {
	return nil
}

// Stop 优雅关闭路由管理单例 Actor
func (roomMgrService *GomokuRoomMgrService) Stop(ctx context.Context) error {
	stopCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return actor.FinalizeProto[roommgractor.GomokuRoomMgrActorID](
		stopCtx,
		roomMgrService.actorManager,
		&rpcpb.CenterActorShutdownAsk{},
	)
}

// 功能：向路由管理 Actor 投递登记房间路由请求
func (roomMgrService *GomokuRoomMgrService) RequestRegisterRoute(
	ctx context.Context,
	ask *rpcpb.RoomMgrRegisterRouteAsk,
) (*rpcpb.RoomMgrRegisterRouteAnswer, error) {
	return actor.CallProto[*rpcpb.RoomMgrRegisterRouteAnswer](
		ctx,
		roomMgrService.actorManager,
		roommgractor.GomokuRoomMgrActorID{},
		ask,
	)
}

// 功能：向路由管理 Actor 投递查询玩家活跃房间路由请求
func (roomMgrService *GomokuRoomMgrService) RequestQueryRoute(
	ctx context.Context,
	ask *rpcpb.CenterGomokuQueryRouteAsk,
) (*rpcpb.CenterGomokuQueryRouteAnswer, error) {
	return actor.CallProto[*rpcpb.CenterGomokuQueryRouteAnswer](
		ctx,
		roomMgrService.actorManager,
		roommgractor.GomokuRoomMgrActorID{},
		ask,
	)
}

// 功能：向路由管理 Actor 投递销毁房间路由请求
func (roomMgrService *GomokuRoomMgrService) RequestRemoveRoute(
	ctx context.Context,
	ask *rpcpb.CenterGomokuRemoveRouteAsk,
) (*rpcpb.CenterGomokuRemoveRouteAnswer, error) {
	return actor.CallProto[*rpcpb.CenterGomokuRemoveRouteAnswer](
		ctx,
		roomMgrService.actorManager,
		roommgractor.GomokuRoomMgrActorID{},
		ask,
	)
}

// 功能：Actor 邮箱内同步登记房间路由
func (roomMgrService *GomokuRoomMgrService) HandleRoomMgrRegisterRoute(
	_ context.Context,
	roomMgrActor *roommgractor.GomokuRoomMgrActor,
	ask *rpcpb.RoomMgrRegisterRouteAsk,
	_ bool,
) (*rpcpb.RoomMgrRegisterRouteAnswer, error) {
	return roomMgrService.roomMgrManager.HandleRoomMgrRegisterRoute(roomMgrActor, ask)
}

// 功能：Actor 邮箱内同步查询玩家活跃房间路由
func (roomMgrService *GomokuRoomMgrService) HandleRoomMgrQueryRoute(
	_ context.Context,
	roomMgrActor *roommgractor.GomokuRoomMgrActor,
	ask *rpcpb.CenterGomokuQueryRouteAsk,
	_ bool,
) (*rpcpb.CenterGomokuQueryRouteAnswer, error) {
	return roomMgrService.roomMgrManager.HandleRoomMgrQueryRoute(roomMgrActor, ask)
}

// 功能：Actor 邮箱内同步销毁房间路由
func (roomMgrService *GomokuRoomMgrService) HandleRoomMgrRemoveRoute(
	_ context.Context,
	roomMgrActor *roommgractor.GomokuRoomMgrActor,
	ask *rpcpb.CenterGomokuRemoveRouteAsk,
	_ bool,
) (*rpcpb.CenterGomokuRemoveRouteAnswer, error) {
	return roomMgrService.roomMgrManager.HandleRoomMgrRemoveRoute(roomMgrActor, ask)
}

// 功能：Actor 邮箱内同步处理停服关闭
func (roomMgrService *GomokuRoomMgrService) HandleRoomMgrShutdown(
	_ context.Context,
	roomMgrActor *roommgractor.GomokuRoomMgrActor,
	ask *rpcpb.CenterActorShutdownAsk,
) (*rpcpb.ActorAnswer, error) {
	return roomMgrService.roomMgrManager.HandleRoomMgrShutdown(roomMgrActor, ask)
}
