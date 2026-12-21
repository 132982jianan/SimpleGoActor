package actor

/*
玩家主城在当前游戏服大地图上的路由索引
*/
type CityRoute struct {
	PlayerID int64 //玩家唯一 ID
	ObjID    int64 //大地图静态实体唯一 ID
	X        int32 //大地图瓦片 X 坐标
	Y        int32 //大地图瓦片 Y 坐标
	RX       int32 //大地图 Region 网格 X 坐标（0~5）
	RY       int32 //大地图 Region 网格 Y 坐标（0~5）
}

/*
大地图全局协调器内存状态（由唯一 goroutine 独占）
*/
type SlgWorldCoordActorState struct {
	Player2CityMap   map[int64]*CityRoute //全服玩家 ID 到大地图主城坐标路由信息的映射表
	ObjID2RegionMap  map[int64][2]int32   //静态实体 ID 到所属 Region 坐标的反向路由表
	PlayerSubRegions map[int64][][2]int32 // 玩家当前订阅的 Region 列表（用于切换视口或切 LOD 时清理旧订阅）
	MacroWatchers    map[int64]bool       // 处于远景战略沙盘层（zoom < 0.38, lod==2）的玩家集合
}
