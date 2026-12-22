package manager

import (
	"sort"

	"simplegoactor/server/common/proto/rpcpb"
	rallymgractor "simplegoactor/server/game/modules/slgrallymgr/actor"
)

/*
在 SlgRallyMgrActor 邮箱内串行无锁维护单个联盟的活跃集结 ID 索引表
*/
type SlgRallyMgrManager struct{}

/*
功能: HandleRegisterRally 向当前联盟集结索引登记新创建的活跃集结 ID
*/
func (slgRallyMgrManager *SlgRallyMgrManager) HandleRegisterRally(
	slgRallyMgrActor *rallymgractor.SlgRallyMgrActor,
	slgRallyMgrRegisterAsk *rpcpb.SlgRallyMgrRegisterAsk,
) (*rpcpb.SlgRallyMgrRegisterAnswer, error) {
	// 1. 懒初始化当前联盟的集结索引集合
	if slgRallyMgrActor.State.RallyIDSet == nil {
		slgRallyMgrActor.State.RallyIDSet = make(map[int64]bool)
	}
	// 2. 登记活跃集结 ID 并返回成功
	rallyID := slgRallyMgrRegisterAsk.GetRallyId()
	if rallyID > 0 {
		slgRallyMgrActor.State.RallyIDSet[rallyID] = true
	}
	return &rpcpb.SlgRallyMgrRegisterAnswer{Ok: true}, nil
}

/*
功能: HandleUnregisterRally 从当前联盟集结索引移除已结束的集结 ID，索引清空时自动关闭空闲 Actor
*/
func (slgRallyMgrManager *SlgRallyMgrManager) HandleUnregisterRally(
	slgRallyMgrActor *rallymgractor.SlgRallyMgrActor,
	slgRallyMgrUnregisterAsk *rpcpb.SlgRallyMgrUnregisterAsk,
) (*rpcpb.SlgRallyMgrUnregisterAnswer, error) {
	// 1. 移除目标集结 ID
	delete(slgRallyMgrActor.State.RallyIDSet, slgRallyMgrUnregisterAsk.GetRallyId())
	// 2. 若当前联盟已无进行中的集结则关闭索引 Actor 释放内存与协程
	if len(slgRallyMgrActor.State.RallyIDSet) == 0 {
		slgRallyMgrActor.Close()
	}
	return &rpcpb.SlgRallyMgrUnregisterAnswer{Ok: true}, nil
}

/*
功能: HandleListAllianceRallies 返回当前联盟已登记的全部活跃集结 ID 快照（升序稳定输出）
*/
func (slgRallyMgrManager *SlgRallyMgrManager) HandleListAllianceRallies(
	slgRallyMgrActor *rallymgractor.SlgRallyMgrActor,
	_ *rpcpb.SlgRallyMgrListAsk,
) (*rpcpb.SlgRallyMgrListAnswer, error) {
	// 1. 收集当前联盟登记的全部集结 ID
	rallyIDs := make([]int64, 0, len(slgRallyMgrActor.State.RallyIDSet))
	for rallyID := range slgRallyMgrActor.State.RallyIDSet {
		rallyIDs = append(rallyIDs, rallyID)
	}
	// 2. 按集结 ID 升序排列后返回稳定列表
	sort.Slice(rallyIDs, func(leftIndex, rightIndex int) bool {
		return rallyIDs[leftIndex] < rallyIDs[rightIndex]
	})
	return &rpcpb.SlgRallyMgrListAnswer{
		Ok:       true,
		RallyIds: rallyIDs,
	}, nil
}

/*
功能: HandleShutdownRallyMgr 优雅停服关闭当前联盟集结索引 SlgRallyMgrActor
*/
func (slgRallyMgrManager *SlgRallyMgrManager) HandleShutdownRallyMgr(
	slgRallyMgrActor *rallymgractor.SlgRallyMgrActor,
) (*rpcpb.SlgRallyMgrShutdownAnswer, error) {
	slgRallyMgrActor.Close()
	return &rpcpb.SlgRallyMgrShutdownAnswer{Ok: true}, nil
}
