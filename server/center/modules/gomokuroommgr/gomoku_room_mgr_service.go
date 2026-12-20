package gomokuroommgr

import (
	roommgractor "simplegoactor/server/center/modules/gomokuroommgr/actor"
	"simplegoactor/server/center/modules/gomokuroommgr/manager"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

// GomokuRoomMgrService 五子棋房间路由领域对外唯一服务入口
type GomokuRoomMgrService struct {
	roomMgrManager *manager.GomokuRoomMgrManager `inject:""`
}

// Name 返回服务名称
func (gomokuRoomMgrService *GomokuRoomMgrService) Name() string {
	return "GomokuRoomMgrService"
}

// Init 无阻塞初始化
func (gomokuRoomMgrService *GomokuRoomMgrService) Init() error {
	return nil
}

// Start 路由管理服务就绪
func (gomokuRoomMgrService *GomokuRoomMgrService) Start() error {
	return nil
}

// Stop 优雅关闭路由管理单例 Actor
func (gomokuRoomMgrService *GomokuRoomMgrService) Stop() error {
	return actor.FinalizeProto[roommgractor.GomokuRoomMgrActorID](
		&rpcpb.CenterActorShutdownAsk{},
	)
}

// 功能：向路由管理 Actor 投递登记房间路由请求
func (gomokuRoomMgrService *GomokuRoomMgrService) RequestRegisterRoute(
	roomMgrRegisterRouteAsk *rpcpb.RoomMgrRegisterRouteAsk,
) (*rpcpb.RoomMgrRegisterRouteAnswer, error) {
	return actor.CallProto[*rpcpb.RoomMgrRegisterRouteAnswer](
		roommgractor.GomokuRoomMgrActorID{},
		roomMgrRegisterRouteAsk,
	)
}

// 功能：向路由管理 Actor 投递查询玩家活跃房间路由请求
func (gomokuRoomMgrService *GomokuRoomMgrService) RequestQueryRoute(
	centerGomokuQueryRouteAsk *rpcpb.CenterGomokuQueryRouteAsk,
) (*rpcpb.CenterGomokuQueryRouteAnswer, error) {
	return actor.CallProto[*rpcpb.CenterGomokuQueryRouteAnswer](
		roommgractor.GomokuRoomMgrActorID{},
		centerGomokuQueryRouteAsk,
	)
}

// 功能：向路由管理 Actor 投递销毁房间路由请求
func (gomokuRoomMgrService *GomokuRoomMgrService) RequestRemoveRoute(
	centerGomokuRemoveRouteAsk *rpcpb.CenterGomokuRemoveRouteAsk,
) (*rpcpb.CenterGomokuRemoveRouteAnswer, error) {
	return actor.CallProto[*rpcpb.CenterGomokuRemoveRouteAnswer](
		roommgractor.GomokuRoomMgrActorID{},
		centerGomokuRemoveRouteAsk,
	)
}

// 功能：Actor 邮箱内同步登记房间路由
func (gomokuRoomMgrService *GomokuRoomMgrService) HandleRoomMgrRegisterRoute(
	gomokuRoomMgrActor *roommgractor.GomokuRoomMgrActor,
	roomMgrRegisterRouteAsk *rpcpb.RoomMgrRegisterRouteAsk,
) (*rpcpb.RoomMgrRegisterRouteAnswer, error) {
	return gomokuRoomMgrService.roomMgrManager.HandleRoomMgrRegisterRoute(gomokuRoomMgrActor, roomMgrRegisterRouteAsk)
}

// 功能：Actor 邮箱内同步查询玩家活跃房间路由
func (gomokuRoomMgrService *GomokuRoomMgrService) HandleRoomMgrQueryRoute(
	gomokuRoomMgrActor *roommgractor.GomokuRoomMgrActor,
	centerGomokuQueryRouteAsk *rpcpb.CenterGomokuQueryRouteAsk,
) (*rpcpb.CenterGomokuQueryRouteAnswer, error) {
	return gomokuRoomMgrService.roomMgrManager.HandleRoomMgrQueryRoute(gomokuRoomMgrActor, centerGomokuQueryRouteAsk)
}

// 功能：Actor 邮箱内同步销毁房间路由
func (gomokuRoomMgrService *GomokuRoomMgrService) HandleRoomMgrRemoveRoute(
	gomokuRoomMgrActor *roommgractor.GomokuRoomMgrActor,
	centerGomokuRemoveRouteAsk *rpcpb.CenterGomokuRemoveRouteAsk,
) (*rpcpb.CenterGomokuRemoveRouteAnswer, error) {
	return gomokuRoomMgrService.roomMgrManager.HandleRoomMgrRemoveRoute(gomokuRoomMgrActor, centerGomokuRemoveRouteAsk)
}

// 功能：Actor 邮箱内同步处理停服关闭
func (gomokuRoomMgrService *GomokuRoomMgrService) HandleRoomMgrShutdown(
	gomokuRoomMgrActor *roommgractor.GomokuRoomMgrActor,
) (*rpcpb.CenterActorShutdownAnswer, error) {
	return gomokuRoomMgrService.roomMgrManager.HandleRoomMgrShutdown(gomokuRoomMgrActor)
}
