package actor

/*
玩家主城在当前游戏服大地图上的路由索引
*/
type CityRoute struct {
	PlayerID int64 //玩家唯一 ID
	ObjID    int64 //大地图主城静态实体唯一 ID
	X        int32 //大地图瓦片 X 坐标
	Y        int32 //大地图瓦片 Y 坐标
	RX       int32 //大地图 Region 网格 X 坐标（0~5）
	RY       int32 //大地图 Region 网格 Y 坐标（0~5）
}
