package gomokumatch

import (
	matchactor "simplegoactor/server/center/modules/gomokumatch/actor"
	"simplegoactor/server/center/modules/gomokumatch/manager"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

// GomokuMatchService 五子棋全局匹配领域对外唯一服务入口
type GomokuMatchService struct {
	matchManager *manager.GomokuMatchManager `inject:""`
}

// Name 返回服务名称
func (gomokuMatchService *GomokuMatchService) Name() string {
	return "GomokuMatchService"
}

// Init 无阻塞初始化
func (gomokuMatchService *GomokuMatchService) Init() error {
	return nil
}

// Start 匹配服务就绪
func (gomokuMatchService *GomokuMatchService) Start() error {
	return nil
}

// Stop 优雅关闭匹配队列单例 Actor
func (gomokuMatchService *GomokuMatchService) Stop() error {
	return actor.FinalizeProto[matchactor.GomokuMatchActorID](
		&rpcpb.CenterActorShutdownAsk{},
	)
}

// 功能：向匹配 Actor 投递玩家加入队列请求
func (gomokuMatchService *GomokuMatchService) RequestMatchStart(
	centerGomokuMatchStartAsk *rpcpb.CenterGomokuMatchStartAsk,
) (*rpcpb.CenterGomokuMatchStartAnswer, error) {
	return actor.CallProto[*rpcpb.CenterGomokuMatchStartAnswer](
		matchactor.GomokuMatchActorID{},
		centerGomokuMatchStartAsk,
	)
}

// 功能：向匹配 Actor 投递玩家取消排队请求
func (gomokuMatchService *GomokuMatchService) RequestMatchCancel(
	centerGomokuMatchCancelAsk *rpcpb.CenterGomokuMatchCancelAsk,
) (*rpcpb.CenterGomokuMatchCancelAnswer, error) {
	return actor.CallProto[*rpcpb.CenterGomokuMatchCancelAnswer](
		matchactor.GomokuMatchActorID{},
		centerGomokuMatchCancelAsk,
	)
}

// 功能：Actor 邮箱内同步处理开始匹配
func (gomokuMatchService *GomokuMatchService) HandleMatchStart(
	gomokuMatchActor *matchactor.GomokuMatchActor,
	centerGomokuMatchStartAsk *rpcpb.CenterGomokuMatchStartAsk,
) (*rpcpb.CenterGomokuMatchStartAnswer, error) {
	return gomokuMatchService.matchManager.HandleMatchStart(gomokuMatchActor, centerGomokuMatchStartAsk)
}

// 功能：Actor 邮箱内同步处理取消匹配
func (gomokuMatchService *GomokuMatchService) HandleMatchCancel(
	gomokuMatchActor *matchactor.GomokuMatchActor,
	centerGomokuMatchCancelAsk *rpcpb.CenterGomokuMatchCancelAsk,
) (*rpcpb.CenterGomokuMatchCancelAnswer, error) {
	return gomokuMatchService.matchManager.HandleMatchCancel(gomokuMatchActor, centerGomokuMatchCancelAsk)
}

// 功能：Actor 邮箱内同步处理停服关闭
func (gomokuMatchService *GomokuMatchService) HandleMatchShutdown(
	gomokuMatchActor *matchactor.GomokuMatchActor,
) (*rpcpb.CenterActorShutdownAnswer, error) {
	return gomokuMatchService.matchManager.HandleMatchShutdown(gomokuMatchActor)
}
