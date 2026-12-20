package gomokumatch

import (
	matchactor "simplegoactor/server/center/modules/gomokumatch/actor"
	"simplegoactor/server/center/modules/gomokumatch/manager"
	"simplegoactor/server/center/modules/gomokuroommgr"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/rpcpb"
)

// GomokuMatchService 五子棋全局匹配领域对外唯一服务入口
type GomokuMatchService struct {
	actorManager *actor.ActorManager
	matchManager *manager.GomokuMatchManager
}

// NewGomokuMatchService 创建五子棋全局匹配领域服务
func NewGomokuMatchService(
	actorManager *actor.ActorManager,
	roomMgrService *gomokuroommgr.GomokuRoomMgrService,
	idService *id.IDService,
) *GomokuMatchService {
	return &GomokuMatchService{
		actorManager: actorManager,
		matchManager: manager.NewGomokuMatchManager(roomMgrService, idService),
	}
}

// Name 返回服务名称
func (matchService *GomokuMatchService) Name() string {
	return "GomokuMatchService"
}

// Init 无阻塞初始化
func (matchService *GomokuMatchService) Init() error {
	return nil
}

// Start 匹配服务就绪
func (matchService *GomokuMatchService) Start() error {
	return nil
}

// Stop 优雅关闭匹配队列单例 Actor
func (matchService *GomokuMatchService) Stop() error {
	return actor.FinalizeProto[matchactor.GomokuMatchActorID](
		matchService.actorManager,
		&rpcpb.CenterActorShutdownAsk{},
	)
}

// 功能：向匹配 Actor 投递玩家加入队列请求
func (matchService *GomokuMatchService) RequestMatchStart(
	ask *rpcpb.CenterGomokuMatchStartAsk,
) (*rpcpb.CenterGomokuMatchStartAnswer, error) {
	return actor.CallProto[*rpcpb.CenterGomokuMatchStartAnswer](
		matchService.actorManager,
		matchactor.GomokuMatchActorID{},
		ask,
	)
}

// 功能：向匹配 Actor 投递玩家取消排队请求
func (matchService *GomokuMatchService) RequestMatchCancel(
	ask *rpcpb.CenterGomokuMatchCancelAsk,
) (*rpcpb.CenterGomokuMatchCancelAnswer, error) {
	return actor.CallProto[*rpcpb.CenterGomokuMatchCancelAnswer](
		matchService.actorManager,
		matchactor.GomokuMatchActorID{},
		ask,
	)
}

// 功能：Actor 邮箱内同步处理开始匹配
func (matchService *GomokuMatchService) HandleMatchStart(
	matchActor *matchactor.GomokuMatchActor,
	ask *rpcpb.CenterGomokuMatchStartAsk,
) (*rpcpb.CenterGomokuMatchStartAnswer, error) {
	return matchService.matchManager.HandleMatchStart(matchActor, ask)
}

// 功能：Actor 邮箱内同步处理取消匹配
func (matchService *GomokuMatchService) HandleMatchCancel(
	matchActor *matchactor.GomokuMatchActor,
	ask *rpcpb.CenterGomokuMatchCancelAsk,
) (*rpcpb.CenterGomokuMatchCancelAnswer, error) {
	return matchService.matchManager.HandleMatchCancel(matchActor, ask)
}

// 功能：Actor 邮箱内同步处理停服关闭
func (matchService *GomokuMatchService) HandleMatchShutdown(
	matchActor *matchactor.GomokuMatchActor,
) (*rpcpb.CenterActorShutdownAnswer, error) {
	return matchService.matchManager.HandleMatchShutdown(matchActor)
}
