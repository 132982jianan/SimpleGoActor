package manager

import (
	"time"

	"simplegoactor/server/common/db"
	"simplegoactor/server/common/mongo"
	mapactor "simplegoactor/server/game/modules/slgworld/actor"
	maputil "simplegoactor/server/game/modules/slgworld/util"
)

const (
	mapPersistBaseInterval = 25 * time.Second //大地图异步写回基准周期（仿 LF_20250513 defaultSec=25）
	mapPersistJitterWindow = 5 * time.Second  //大地图异步写回随机错峰上限（仿 LF_20250513 scopeSec=5，错开实体与部队双表刷盘）
	mapPersistPageSize     = 100              //大地图单次 BulkWrite 分页大小（仿 LF_20250513 pageCount=100）
)

/*
大地图纯内存异步持久化无状态管理器（所有缓冲区句柄归属 SlgMapActorState 串行独占，零互斥锁）
*/
type SlgMapPersistManager struct{}

/*
功能: ensureBuffers 在 SlgMapActor 邮箱内无锁懒初始化静态实体与在外部队双异步写回缓冲区
*/
func (slgMapPersistManager *SlgMapPersistManager) ensureBuffers(
	mapState *mapactor.SlgMapActorState,
) (
	*mongo.AsyncPersistBuffer[int64, db.DbSlgMapObj],
	*mongo.AsyncPersistBuffer[int64, db.DbSlgTroop],
) {
	// 1. 若静态实体异步写回缓冲区尚未创建则在 SlgMapActor 状态内初始化
	if mapState.ObjBuffer == nil {
		mapState.ObjBuffer = mongo.NewAsyncPersistBuffer[int64, db.DbSlgMapObj](
			mongo.CollectionSlgMapObj,
			getSlgMapObjCollection,
			mapPersistBaseInterval,
			mapPersistJitterWindow,
			mapPersistPageSize,
		)
	}
	// 2. 若在外部队异步写回缓冲区尚未创建则在 SlgMapActor 状态内初始化并返回双句柄
	if mapState.TroopBuffer == nil {
		mapState.TroopBuffer = mongo.NewAsyncPersistBuffer[int64, db.DbSlgTroop](
			mongo.CollectionSlgTroop,
			getSlgTroopCollection,
			mapPersistBaseInterval,
			mapPersistJitterWindow,
			mapPersistPageSize,
		)
	}
	return mapState.ObjBuffer, mapState.TroopBuffer
}

/*
功能: getSlgMapObjCollection 延迟返回当前游戏服独占的静态地图实体集合句柄
*/
func getSlgMapObjCollection() *mongo.DbCollection[int64, db.DbSlgMapObj] {
	return mongo.Db.DbSlgMapObj
}

/*
功能: getSlgTroopCollection 延迟返回当前游戏服独占的在外部队集合句柄
*/
func getSlgTroopCollection() *mongo.DbCollection[int64, db.DbSlgTroop] {
	return mongo.Db.DbSlgTroop
}

/*
功能: Start 在 SlgMapActor 初始化阶段启动大地图双集合错峰定时 BulkWrite 异步落盘协程
*/
func (slgMapPersistManager *SlgMapPersistManager) Start(mapState *mapactor.SlgMapActorState) {
	if mapState == nil {
		return
	}
	objBuffer, troopBuffer := slgMapPersistManager.ensureBuffers(mapState)
	objBuffer.Start()
	troopBuffer.Start()
}

/*
功能: RecordObjInsert 登记新建静态地图实体快照（若落盘前被销毁可由 I+D 规则零 DB IO 直接抵消）
*/
func (slgMapPersistManager *SlgMapPersistManager) RecordObjInsert(mapState *mapactor.SlgMapActorState, mapObj *db.DbSlgMapObj, flushSoon bool) {
	if mapState == nil || mapObj == nil {
		return
	}
	objBuffer, _ := slgMapPersistManager.ensureBuffers(mapState)
	objBuffer.Insert(mapObj.ObjID, cloneMapObjSnapshot(mapObj))
	if flushSoon {
		objBuffer.TriggerFlushAsync()
	}
}

/*
功能: RecordObjUpdate 登记静态地图实体最新更新快照（同一主键多笔变更自动合并为单次 BulkWrite）
*/
func (slgMapPersistManager *SlgMapPersistManager) RecordObjUpdate(mapState *mapactor.SlgMapActorState, mapObj *db.DbSlgMapObj, flushSoon bool) {
	if mapState == nil || mapObj == nil {
		return
	}
	objBuffer, _ := slgMapPersistManager.ensureBuffers(mapState)
	objBuffer.Update(mapObj.ObjID, cloneMapObjSnapshot(mapObj))
	if flushSoon {
		objBuffer.TriggerFlushAsync()
	}
}

/*
功能: RecordObjDelete 登记静态地图实体删除操作（若本周期新建尚未落库则自动抵消为零 IO）
*/
func (slgMapPersistManager *SlgMapPersistManager) RecordObjDelete(mapState *mapactor.SlgMapActorState, objID int64, flushSoon bool) {
	if mapState == nil {
		return
	}
	objBuffer, _ := slgMapPersistManager.ensureBuffers(mapState)
	objBuffer.Delete(objID)
	if flushSoon {
		objBuffer.TriggerFlushAsync()
	}
}

/*
功能: RecordTroopInsert 登记新建出征部队快照（短命侦查/行军归城时可由 I+D 规则零 DB IO 抵消）
*/
func (slgMapPersistManager *SlgMapPersistManager) RecordTroopInsert(mapState *mapactor.SlgMapActorState, troop *db.DbSlgTroop) {
	if mapState == nil || troop == nil {
		return
	}
	_, troopBuffer := slgMapPersistManager.ensureBuffers(mapState)
	troopBuffer.Insert(troop.TroopID, cloneTroopSnapshot(troop))
}

/*
功能: RecordTroopUpdate 登记在外部队最新快照
*/
func (slgMapPersistManager *SlgMapPersistManager) RecordTroopUpdate(mapState *mapactor.SlgMapActorState, troop *db.DbSlgTroop) {
	if mapState == nil || troop == nil {
		return
	}
	_, troopBuffer := slgMapPersistManager.ensureBuffers(mapState)
	troopBuffer.Update(troop.TroopID, cloneTroopSnapshot(troop))
}

/*
功能: RecordTroopDelete 登记部队归城或全灭删除（若本周期新派出且未落库则自动抵消为零 IO）
*/
func (slgMapPersistManager *SlgMapPersistManager) RecordTroopDelete(mapState *mapactor.SlgMapActorState, troopID int64) {
	if mapState == nil {
		return
	}
	_, troopBuffer := slgMapPersistManager.ensureBuffers(mapState)
	troopBuffer.Delete(troopID)
}

/*
功能: SyncDirtyStateToBuffers 将 SlgMapActor 周期内标记的高频脏实体与脏部队一次性深拷贝入异步缓冲区（微秒级非阻塞）
*/
func (slgMapPersistManager *SlgMapPersistManager) SyncDirtyStateToBuffers(mapState *mapactor.SlgMapActorState, triggerFlush bool) {
	if mapState == nil {
		return
	}
	objBuffer, troopBuffer := slgMapPersistManager.ensureBuffers(mapState)

	// 1. 收集并投递高频变更的静态实体最新快照
	for objID := range mapState.DirtyObjIDs {
		if mapObj := mapState.ObjMap[objID]; mapObj != nil {
			objBuffer.Update(mapObj.ObjID, cloneMapObjSnapshot(mapObj))
		}
	}
	for objID := range mapState.DeletedObjIDs {
		objBuffer.Delete(objID)
	}

	// 2. 收集并投递 2Hz 行军高频变更的部队最新快照
	for troopID := range mapState.DirtyTroopIDs {
		if troop := mapState.TroopMap[troopID]; troop != nil {
			troopBuffer.Update(troop.TroopID, cloneTroopSnapshot(troop))
		}
	}
	for troopID := range mapState.DeletedTroopIDs {
		troopBuffer.Delete(troopID)
	}

	// 3. 清空 Actor 内存脏标记，并按需非阻塞唤醒后台 BulkWrite 协程
	mapState.DirtyObjIDs = make(map[int64]bool)
	mapState.DeletedObjIDs = make(map[int64]bool)
	mapState.DirtyTroopIDs = make(map[int64]bool)
	mapState.DeletedTroopIDs = make(map[int64]bool)
	if triggerFlush {
		objBuffer.TriggerFlushAsync()
		troopBuffer.TriggerFlushAsync()
	}
}

/*
功能: StopAndDrain 停服时在 SlgMapActor 邮箱内停止后台定时器并同步排空全部未落盘的实体与部队变更
*/
func (slgMapPersistManager *SlgMapPersistManager) StopAndDrain(mapState *mapactor.SlgMapActorState) {
	if mapState == nil {
		return
	}
	// 1. 在 SlgMapActor 单协程内无锁摘取并清空双缓冲区指针，防止重复停止
	objBuffer := mapState.ObjBuffer
	troopBuffer := mapState.TroopBuffer
	mapState.ObjBuffer = nil
	mapState.TroopBuffer = nil

	// 2. 依次停止后台错峰刷盘协程并同步排空剩余未落盘变更
	if objBuffer != nil {
		_ = objBuffer.Stop()
	}
	if troopBuffer != nil {
		_ = troopBuffer.Stop()
	}
}

/*
功能: cloneMapObjSnapshot 深拷贝静态地图实体值对象，确保后台 BulkWrite 与 Actor 内存完全隔离
*/
func cloneMapObjSnapshot(mapObj *db.DbSlgMapObj) *db.DbSlgMapObj {
	copiedObj := *mapObj
	return &copiedObj
}

/*
功能: cloneTroopSnapshot 深拷贝在外部队实体及其切片/映射字段，确保后台 BulkWrite 零数据竞态
*/
func cloneTroopSnapshot(troop *db.DbSlgTroop) *db.DbSlgTroop {
	// 1. 浅拷贝部队结构体标量字段，并深拷贝英雄列表、兵种分布与航点切片
	copiedTroop := *troop
	if len(troop.HeroIDs) > 0 {
		copiedTroop.HeroIDs = append([]int32(nil), troop.HeroIDs...)
	}
	if len(troop.Units) > 0 {
		copiedTroop.Units = maputil.CloneInt32Map(troop.Units)
	}
	if len(troop.InitialUnits) > 0 {
		copiedTroop.InitialUnits = maputil.CloneInt32Map(troop.InitialUnits)
	}
	if len(troop.WoundedUnits) > 0 {
		copiedTroop.WoundedUnits = maputil.CloneInt32Map(troop.WoundedUnits)
	}
	if len(troop.Waypoints) > 0 {
		copiedTroop.Waypoints = append(troop.Waypoints[:0:0], troop.Waypoints...)
	}
	// 2. 深拷贝商队运输资源与战利品奖励映射，彻底隔离后台落盘并发访问
	if len(troop.TradeResMap) > 0 {
		copiedTroop.TradeResMap = make(map[int32]int64, len(troop.TradeResMap))
		for itemID, amount := range troop.TradeResMap {
			copiedTroop.TradeResMap[itemID] = amount
		}
	}
	if len(troop.RewardItems) > 0 {
		copiedTroop.RewardItems = make(map[int32]int64, len(troop.RewardItems))
		for itemID, amount := range troop.RewardItems {
			copiedTroop.RewardItems[itemID] = amount
		}
	}
	return &copiedTroop
}
