package actor

import (
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/proto/clientpb"
)

/*
Region 内 20×20 AOI 实体与穿格行军线双重索引桶（每 Region 含 5×5 = 25 桶）
*/
type SlgAoiCell struct {
	ObjIDs         map[int64]bool //当前 AOI 桶内包含的静态实体 ID 集合
	TroopIDs       map[int64]bool //当前 AOI 桶内包含的部队 ID 集合
	PassingLineIDs map[int64]bool //穿过当前 Region 视口的行军光轨 ID 集合
	Watchers       map[int64]bool // 正在关注本桶的玩家 ID 集合
}

/*
功能: NewSlgAoiCell 创建空 AOI 桶
*/
func NewSlgAoiCell() *SlgAoiCell {
	return &SlgAoiCell{
		ObjIDs:         make(map[int64]bool),
		TroopIDs:       make(map[int64]bool),
		PassingLineIDs: make(map[int64]bool),
		Watchers:       make(map[int64]bool),
	}
}

/*
单个 100×100 Region 分块的全部内存状态（单 goroutine 串行独占，零锁）
*/
type SlgRegionActorState struct {
	Initialized     bool                             //Initialized 字段数据
	ServerID        int32                            //游戏服业务服号（1~5 或 1001）
	RX              int32                            //大地图 Region 网格 X 坐标（0~5）
	RY              int32                            //大地图 Region 网格 Y 坐标（0~5）
	Tile2ObjID      map[int64]int64                  // (x<<16 | y) -> objID
	ObjMap          map[int64]*db.DbSlgMapObj        //当前 Region 内全部存活静态地图对象映射表
	ObjGatherTroop  map[int64]int64                  // resourceObjID -> gatheringTroopID
	ObjBattleID     map[int64]int64                  // objID -> activeBattleID
	TroopMap        map[int64]*db.DbSlgTroop         //当前 Region 内全部存活行军部队映射表
	TroopBattleID   map[int64]int64                  // troopID -> activeBattleID
	PassingLines    map[int64]*clientpb.SlgMarchLine //穿过当前 Region 视口的维度二行军光轨映射表
	AoiCells        [5][5]*SlgAoiCell                //当前 Region 内 5×5 AOI 空间分桶二维数组
	WatcherCells    map[int64]map[[2]int32]bool      // playerID -> subscribed (cx, cy) within this Region
	DirtyObjIDs     map[int64]bool                   //DirtyObjIDs 字段数据
	DeletedObjIDs   map[int64]bool                   //DeletedObjIDs 字段数据
	DirtyTroopIDs   map[int64]bool                   //DirtyTroopIDs 字段数据
	DeletedTroopIDs map[int64]bool                   //DeletedTroopIDs 字段数据
}
