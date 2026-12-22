package actor

/*
单个联盟的活跃集结索引内存状态（由 SlgRallyMgrActor 串行无锁独占）
*/
type SlgRallyMgrActorState struct {
	RallyIDSet map[int64]bool //当前联盟进行中的活跃集结 ID 集合
}
