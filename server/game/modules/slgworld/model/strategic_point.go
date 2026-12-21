package model

/*
地图固定战略据点定义（关隘/圣坛/帝国王座）
*/
type StrategicPoint struct {
	ObjType   int32  //大地图静态实体类型（主城/矿点/野怪/Boss/遗迹/关隘/圣坛/王座/旗帜）
	ConfigID  int32  //策划表配置 ID
	Name      string //战略据点名称
	X         int32  //大地图瓦片 X 坐标
	Y         int32  //大地图瓦片 Y 坐标
	Footprint int32  //地图静态对象占地边长格数（如王座 4×4、关隘 2×2）
}
