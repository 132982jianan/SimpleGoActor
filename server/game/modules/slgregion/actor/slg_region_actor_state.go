package actor

import (
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/slgregion/model"
)

/*
单个 100×100 Region 分块的全部内存状态（单 goroutine 串行独占，零锁）
*/
type SlgRegionActorState struct {
	Initialized     bool                             //当前 Region 是否已完成启动恢复与刷野初始化
	ServerID        int32                            //游戏服业务服号（1~5 或 1001）
	RX              int32                            //大地图 Region 网格 X 坐标（0~5）
	RY              int32                            //大地图 Region 网格 Y 坐标（0~5）
	Tile2ObjID      map[int64]int64                  //瓦片坐标键（x<<16 | y）到静态对象 ID 的占位映射
	ObjMap          map[int64]*db.DbSlgMapObj        //当前 Region 内全部存活静态地图对象映射表
	ObjGatherTroop  map[int64]int64                  //资源矿点 ID 到当前采集部队 ID 的映射
	ObjBattleID     map[int64]int64                  //静态对象 ID 到当前进行中战局 ID 的映射
	TroopMap        map[int64]*db.DbSlgTroop         //当前 Region 内全部存活行军部队映射表
	TroopBattleID   map[int64]int64                  //部队 ID 到当前进行中战局 ID 的映射
	PassingLines    map[int64]*clientpb.SlgMarchLine //穿过当前 Region 视口的维度二行军光轨映射表
	AoiCells        [5][5]*model.SlgAoiCell          //当前 Region 内 5×5 AOI 空间分桶二维数组
	WatcherCells    map[int64]map[[2]int32]bool      //玩家 ID 到其在本块订阅的 AOI 桶坐标集合映射
	DirtyObjIDs     map[int64]bool                   //待落盘持久化的脏静态对象 ID 集合
	DeletedObjIDs   map[int64]bool                   //待从 MongoDB 删除的静态对象 ID 集合
	DirtyTroopIDs   map[int64]bool                   //待落盘持久化的脏部队 ID 集合
	DeletedTroopIDs map[int64]bool                   //待从 MongoDB 删除的部队 ID 集合
}
