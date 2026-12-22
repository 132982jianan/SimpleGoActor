package slgrallymgr

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	rallymgractor "simplegoactor/server/game/modules/slgrallymgr/actor"
	"simplegoactor/server/game/modules/slgrallymgr/manager"
)

/*
联盟集结索引领域对外唯一服务入口（由 SlgRallyMgrActor 串行无锁维护 allianceID -> activeRallyIDs）
*/
type SlgRallyMgrService struct {
	slgRallyMgrManager *manager.SlgRallyMgrManager `inject:""` //在 SlgRallyMgrActor 内串行维护单联盟活跃集结索引
}

/*
功能: Name 返回当前生命周期服务名称用于日志与停服追踪
*/
func (slgRallyMgrService *SlgRallyMgrService) Name() string { return "SlgRallyMgrService" }

/*
功能: Init 初始化当前服务的运行期内部数据结构与前置状态
*/
func (slgRallyMgrService *SlgRallyMgrService) Init() error { return nil }

/*
功能: Start 启动当前服务的后台协程、监听端口或定时任务
*/
func (slgRallyMgrService *SlgRallyMgrService) Start() error { return nil }

/*
功能: Stop 优雅停止当前服务并关闭全部活跃 SlgRallyMgrActor
*/
func (slgRallyMgrService *SlgRallyMgrService) Stop() error {
	return actor.FinalizeProto[rallymgractor.SlgRallyMgrActorID](&rpcpb.SlgRallyMgrShutdownAsk{})
}

/*
功能: CallSlgRallyMgrActorRegister 同步向目标联盟集结索引 SlgRallyMgrActor 登记新创建的集结 ID
*/
func (slgRallyMgrService *SlgRallyMgrService) CallSlgRallyMgrActorRegister(allianceID int64, rallyID int64) error {
	if allianceID <= 0 || rallyID <= 0 || !actor.HasDefaultActorManager() {
		return nil
	}
	_, err := actor.CallProto[*rpcpb.SlgRallyMgrRegisterAnswer](
		rallymgractor.SlgRallyMgrActorID{AllianceID: allianceID},
		&rpcpb.SlgRallyMgrRegisterAsk{RallyId: rallyID},
	)
	return err
}

/*
功能: PostSlgRallyMgrActorUnregister 异步非阻塞通知目标联盟集结索引 SlgRallyMgrActor 移除已结束的集结 ID
*/
func (slgRallyMgrService *SlgRallyMgrService) PostSlgRallyMgrActorUnregister(allianceID int64, rallyID int64) {
	if allianceID <= 0 || rallyID <= 0 || !actor.HasDefaultActorManager() {
		return
	}
	_ = actor.PostProto(
		rallymgractor.SlgRallyMgrActorID{AllianceID: allianceID},
		&rpcpb.SlgRallyMgrUnregisterAsk{RallyId: rallyID},
	)
}

/*
功能: CallSlgRallyMgrActorList 同步查询指定联盟 SlgRallyMgrActor 当前登记的全部活跃集结 ID（无活跃集结时不拉起空 Actor）
*/
func (slgRallyMgrService *SlgRallyMgrService) CallSlgRallyMgrActorList(allianceID int64) []int64 {
	if allianceID <= 0 || !actor.HasDefaultActorManager() {
		return nil
	}
	slgRallyMgrListAnswer, err := actor.CallProto[*rpcpb.SlgRallyMgrListAnswer](
		rallymgractor.SlgRallyMgrActorID{AllianceID: allianceID},
		&rpcpb.SlgRallyMgrListAsk{},
	)
	if err != nil || slgRallyMgrListAnswer == nil || !slgRallyMgrListAnswer.GetOk() {
		return nil
	}
	return slgRallyMgrListAnswer.GetRallyIds()
}

// ==================== ActorHandler 路由回调 ====================

/*
功能: HandleRegisterRally Actor 邮箱回调：向联盟集结索引登记新活跃集结 ID
*/
func (slgRallyMgrService *SlgRallyMgrService) HandleRegisterRally(
	slgRallyMgrActor *rallymgractor.SlgRallyMgrActor,
	slgRallyMgrRegisterAsk *rpcpb.SlgRallyMgrRegisterAsk,
) (*rpcpb.SlgRallyMgrRegisterAnswer, error) {
	return slgRallyMgrService.slgRallyMgrManager.HandleRegisterRally(slgRallyMgrActor, slgRallyMgrRegisterAsk)
}

/*
功能: HandleUnregisterRally Actor 邮箱回调：从联盟集结索引移除已结束集结 ID
*/
func (slgRallyMgrService *SlgRallyMgrService) HandleUnregisterRally(
	slgRallyMgrActor *rallymgractor.SlgRallyMgrActor,
	slgRallyMgrUnregisterAsk *rpcpb.SlgRallyMgrUnregisterAsk,
) (*rpcpb.SlgRallyMgrUnregisterAnswer, error) {
	return slgRallyMgrService.slgRallyMgrManager.HandleUnregisterRally(slgRallyMgrActor, slgRallyMgrUnregisterAsk)
}

/*
功能: HandleListAllianceRallies Actor 邮箱回调：查询当前联盟登记的全部活跃集结 ID 列表
*/
func (slgRallyMgrService *SlgRallyMgrService) HandleListAllianceRallies(
	slgRallyMgrActor *rallymgractor.SlgRallyMgrActor,
	slgRallyMgrListAsk *rpcpb.SlgRallyMgrListAsk,
) (*rpcpb.SlgRallyMgrListAnswer, error) {
	return slgRallyMgrService.slgRallyMgrManager.HandleListAllianceRallies(slgRallyMgrActor, slgRallyMgrListAsk)
}

/*
功能: HandleShutdownRallyMgr Actor 邮箱回调：优雅停服关闭 SlgRallyMgrActor
*/
func (slgRallyMgrService *SlgRallyMgrService) HandleShutdownRallyMgr(
	slgRallyMgrActor *rallymgractor.SlgRallyMgrActor,
	_ *rpcpb.SlgRallyMgrShutdownAsk,
) (*rpcpb.SlgRallyMgrShutdownAnswer, error) {
	return slgRallyMgrService.slgRallyMgrManager.HandleShutdownRallyMgr(slgRallyMgrActor)
}
