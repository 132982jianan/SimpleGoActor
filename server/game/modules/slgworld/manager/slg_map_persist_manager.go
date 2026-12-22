package manager

import (
	"sync"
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
大地图纯内存异步持久化管理器（基于 LF_20250513 策略：主键写合并 + I/D 零写抵消 + 错峰定时分页 BulkWrite + 失败回填 + 优雅停服排空）
*/
type SlgMapPersistManager struct {
	initMu      sync.Mutex                                       //保护双表异步写回缓冲区的懒初始化与启停状态
	objBuffer   *mongo.AsyncPersistBuffer[int64, db.DbSlgMapObj] //静态地图实体（城池/矿点/野怪/奇观）异步写回缓冲区
	troopBuffer *mongo.AsyncPersistBuffer[int64, db.DbSlgTroop]  //在外部队（行军/采集/战斗/驻防）异步写回缓冲区
}

/*
功能: ensureBuffers 懒初始化静态实体与在外部队两个独立的异步写回缓冲区
*/
func (slgMapPersistManager *SlgMapPersistManager) ensureBuffers() (
	*mongo.AsyncPersistBuffer[int64, db.DbSlgMapObj],
	*mongo.AsyncPersistBuffer[int64, db.DbSlgTroop],
) {
	// 1. 加锁保证静态实体与在外部队两个异步缓冲区仅初始化一次
	slgMapPersistManager.initMu.Lock()
	defer slgMapPersistManager.initMu.Unlock()
	if slgMapPersistManager.objBuffer == nil {
		slgMapPersistManager.objBuffer = mongo.NewAsyncPersistBuffer[int64, db.DbSlgMapObj](
			mongo.CollectionSlgMapObj,
			getSlgMapObjCollection,
			mapPersistBaseInterval,
			mapPersistJitterWindow,
			mapPersistPageSize,
		)
	}
	// 2. 懒初始化在外部队异步写回缓冲区并返回双缓冲区句柄
	if slgMapPersistManager.troopBuffer == nil {
		slgMapPersistManager.troopBuffer = mongo.NewAsyncPersistBuffer[int64, db.DbSlgTroop](
			mongo.CollectionSlgTroop,
			getSlgTroopCollection,
			mapPersistBaseInterval,
			mapPersistJitterWindow,
			mapPersistPageSize,
		)
	}
	return slgMapPersistManager.objBuffer, slgMapPersistManager.troopBuffer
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
功能: Start 启动大地图双集合错峰定时 BulkWrite 异步落盘协程
*/
func (slgMapPersistManager *SlgMapPersistManager) Start() {
	objBuffer, troopBuffer := slgMapPersistManager.ensureBuffers()
	objBuffer.Start()
	troopBuffer.Start()
}

/*
功能: RecordObjInsert 登记新建静态地图实体快照（若落盘前被销毁可由 I+D 规则零 DB IO 直接抵消）
*/
func (slgMapPersistManager *SlgMapPersistManager) RecordObjInsert(mapObj *db.DbSlgMapObj, flushSoon bool) {
	if mapObj == nil {
		return
	}
	objBuffer, _ := slgMapPersistManager.ensureBuffers()
	objBuffer.Insert(mapObj.ObjID, cloneMapObjSnapshot(mapObj))
	if flushSoon {
		objBuffer.TriggerFlushAsync()
	}
}

/*
功能: RecordObjUpdate 登记静态地图实体最新更新快照（同一主键多笔变更自动合并为单次 BulkWrite）
*/
func (slgMapPersistManager *SlgMapPersistManager) RecordObjUpdate(mapObj *db.DbSlgMapObj, flushSoon bool) {
	if mapObj == nil {
		return
	}
	objBuffer, _ := slgMapPersistManager.ensureBuffers()
	objBuffer.Update(mapObj.ObjID, cloneMapObjSnapshot(mapObj))
	if flushSoon {
		objBuffer.TriggerFlushAsync()
	}
}

/*
功能: RecordObjDelete 登记静态地图实体删除操作（若本周期新建尚未落库则自动抵消为零 IO）
*/
func (slgMapPersistManager *SlgMapPersistManager) RecordObjDelete(objID int64, flushSoon bool) {
	objBuffer, _ := slgMapPersistManager.ensureBuffers()
	objBuffer.Delete(objID)
	if flushSoon {
		objBuffer.TriggerFlushAsync()
	}
}

/*
功能: RecordTroopInsert 登记新建出征部队快照（短命侦查/行军归城时可由 I+D 规则零 DB IO 抵消）
*/
func (slgMapPersistManager *SlgMapPersistManager) RecordTroopInsert(troop *db.DbSlgTroop) {
	if troop == nil {
		return
	}
	_, troopBuffer := slgMapPersistManager.ensureBuffers()
	troopBuffer.Insert(troop.TroopID, cloneTroopSnapshot(troop))
}

/*
功能: RecordTroopUpdate 登记在外部队最新快照
*/
func (slgMapPersistManager *SlgMapPersistManager) RecordTroopUpdate(troop *db.DbSlgTroop) {
	if troop == nil {
		return
	}
	_, troopBuffer := slgMapPersistManager.ensureBuffers()
	troopBuffer.Update(troop.TroopID, cloneTroopSnapshot(troop))
}

/*
功能: RecordTroopDelete 登记部队归城或全灭删除（若本周期新派出且未落库则自动抵消为零 IO）
*/
func (slgMapPersistManager *SlgMapPersistManager) RecordTroopDelete(troopID int64) {
	_, troopBuffer := slgMapPersistManager.ensureBuffers()
	troopBuffer.Delete(troopID)
}

/*
功能: SyncDirtyStateToBuffers 将 SlgMapActor 周期内标记的高频脏实体与脏部队一次性深拷贝入异步缓冲区（微秒级非阻塞）
*/
func (slgMapPersistManager *SlgMapPersistManager) SyncDirtyStateToBuffers(mapState *mapactor.SlgMapActorState, triggerFlush bool) {
	objBuffer, troopBuffer := slgMapPersistManager.ensureBuffers()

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
功能: StopAndDrain 停服时停止后台定时器并同步排空全部未落盘的实体与部队变更
*/
func (slgMapPersistManager *SlgMapPersistManager) StopAndDrain() {
	// 1. 加锁摘取并清空双缓冲区指针，防止重复停止
	slgMapPersistManager.initMu.Lock()
	objBuffer := slgMapPersistManager.objBuffer
	troopBuffer := slgMapPersistManager.troopBuffer
	slgMapPersistManager.objBuffer = nil
	slgMapPersistManager.troopBuffer = nil
	slgMapPersistManager.initMu.Unlock()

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
