package actor

import (
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/slgworld/model"
)

/*
单张 600×600 SLG 大地图运行期权威状态（由单一 SlgMapActor 串行无锁独占，内含 30×30 内存九宫格 AOI 桶）
*/
type SlgMapActorState struct {
	ServerID    int32 //当前游戏服业务服号（1~5 或 1001）
	Initialized bool  //是否已完成启动恢复与野外生态初始化

	Tile2ObjID       map[int64]int64                  //瓦片占位索引（TileKey(x,y) -> objID）
	ObjMap           map[int64]*db.DbSlgMapObj        //全图所有静态地图实体映射（objID -> DbSlgMapObj）
	Player2CityObjID map[int64]int64                  //玩家主城唯一索引（playerID -> cityObjID）
	ObjGatherTroop   map[int64]int64                  //资源矿点当前正在采集的部队索引（objID -> troopID）
	ObjBattleID      map[int64]int64                  //静态实体当前绑定的活跃战局索引（objID -> battleID）
	TroopMap         map[int64]*db.DbSlgTroop         //全图所有在外部队映射（troopID -> DbSlgTroop）
	TroopBattleID    map[int64]int64                  //在外部队当前绑定的活跃战局索引（troopID -> battleID）
	PassingLines     map[int64]*clientpb.SlgMarchLine //全图活跃行军光轨快照（troopID -> SlgMarchLine）
	LineCells        map[int64][][2]int32             //每条行军光轨当前占用的全局 AOI 桶列表（troopID -> [(cx,cy)...]）

	AoiCells       [model.DefaultAoiGrid][model.DefaultAoiGrid]*model.SlgAoiCell //全图 30×30（每桶 20×20 格）纯内存九宫格 AOI 空间桶
	WatcherCells   map[int64]map[[2]int32]bool                                   //在线观察者当前订阅的全局 AOI 桶集合（playerID -> cellSet）
	MacroWatchers  map[int64]bool                                                //处于宏观缩放 LOD3 层的在线观察者集合
	ReplenishSlice int32                                                         //时间片轮巡生态补刷分区游标（0..35）

	DirtyObjIDs     map[int64]bool                                   //待定时落盘的脏静态实体 ID 集合
	DeletedObjIDs   map[int64]bool                                   //待从数据库删除的静态实体 ID 集合
	DirtyTroopIDs   map[int64]bool                                   //待定时落盘的脏部队 ID 集合
	DeletedTroopIDs map[int64]bool                                   //待从数据库删除的部队 ID 集合
	ObjBuffer       *mongo.AsyncPersistBuffer[int64, db.DbSlgMapObj] //静态地图实体（城池/矿点/野怪/奇观）异步写回缓冲区
	TroopBuffer     *mongo.AsyncPersistBuffer[int64, db.DbSlgTroop]  //在外部队（行军/采集/战斗/驻防）异步写回缓冲区
}
