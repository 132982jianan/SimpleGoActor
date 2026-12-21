package actor

import "simplegoactor/server/game/modules/slgworld/model"

/*
大地图全局协调器内存状态（由唯一 goroutine 独占）
*/
type SlgWorldCoordActorState struct {
	Player2CityMap   map[int64]*model.CityRoute //全服玩家 ID 到大地图主城坐标路由信息的映射表
	ObjID2RegionMap  map[int64][2]int32         //静态实体 ID 到所属 Region 坐标的反向路由表
	PlayerSubRegions map[int64][][2]int32       //玩家当前订阅的 Region 列表（用于切换视口或切 LOD 时清理旧订阅）
	MacroWatchers    map[int64]bool             //处于远景战略沙盘层（zoom < 0.38, lod==2）的玩家集合
}
