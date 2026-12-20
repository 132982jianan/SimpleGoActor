package gomokumatch

import (
	"context"
	"time"

	matchactor "simplegoactor/server/center/modules/gomokumatch/actor"
	"simplegoactor/server/center/modules/gomokumatch/manager"
	"simplegoactor/server/center/modules/gomokuroommgr"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/db"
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
	idService *db.IDService,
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
func (matchService *GomokuMatchService) Init(_ context.Context) error {
	return nil
}

// Start 匹配服务就绪
func (matchService *GomokuMatchService) Start(_ context.Context) error {
	return nil
}

// Stop 优雅关闭匹配队列单例 Actor
func (matchService *GomokuMatchService) Stop(ctx context.Context) error {
	stopCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return actor.FinalizeProto[matchactor.GomokuMatchActorID](
		stopCtx,
		matchService.actorManager,
		&rpcpb.CenterActorShutdownAsk{},
	)
}

// 功能：向匹配 Actor 投递玩家加入队列请求
func (matchService *GomokuMatchService) RequestMatchStart(
	ctx context.Context,
	ask *rpcpb.CenterGomokuMatchStartAsk,
) (*rpcpb.CenterGomokuMatchStartAnswer, error) {
	return actor.CallProto[*rpcpb.CenterGomokuMatchStartAnswer](
		ctx,
		matchService.actorManager,
		matchactor.GomokuMatchActorID{},
		ask,
	)
}

// 功能：向匹配 Actor 投递玩家取消排队请求
func (matchService *GomokuMatchService) RequestMatchCancel(
	ctx context.Context,
	ask *rpcpb.CenterGomokuMatchCancelAsk,
) (*rpcpb.CenterGomokuMatchCancelAnswer, error) {
	return actor.CallProto[*rpcpb.CenterGomokuMatchCancelAnswer](
		ctx,
		matchService.actorManager,
		matchactor.GomokuMatchActorID{},
		ask,
	)
}

// 功能：Actor 邮箱内同步处理开始匹配
func (matchService *GomokuMatchService) HandleMatchStart(
	ctx context.Context,
	matchActor *matchactor.GomokuMatchActor,
	ask *rpcpb.CenterGomokuMatchStartAsk,
	_ bool,
) (*rpcpb.CenterGomokuMatchStartAnswer, error) {
	return matchService.matchManager.HandleMatchStart(ctx, matchActor, ask)
}

// 功能：Actor 邮箱内同步处理取消匹配
func (matchService *GomokuMatchService) HandleMatchCancel(
	_ context.Context,
	matchActor *matchactor.GomokuMatchActor,
	ask *rpcpb.CenterGomokuMatchCancelAsk,
	_ bool,
) (*rpcpb.CenterGomokuMatchCancelAnswer, error) {
	return matchService.matchManager.HandleMatchCancel(matchActor, ask)
}

// 功能：Actor 邮箱内同步处理停服关闭
func (matchService *GomokuMatchService) HandleMatchShutdown(
	_ context.Context,
	matchActor *matchactor.GomokuMatchActor,
	ask *rpcpb.CenterActorShutdownAsk,
) (*rpcpb.ActorAnswer, error) {
	return matchService.matchManager.HandleMatchShutdown(matchActor, ask)
}
