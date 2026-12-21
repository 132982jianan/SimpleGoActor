package model

/*
20×20 瓦片的纯内存空间 AOI 桶（全图 600×600 共 30×30 = 900 个桶，零边界割裂）
*/
type SlgAoiCell struct {
	Watchers       map[int64]bool //当前视口覆盖该桶的在线玩家 ID 集合
	ObjIDs         map[int64]bool //落在该桶内的静态地图实体 ID 集合
	TroopIDs       map[int64]bool //落在该桶内的在外部队 ID 集合
	PassingLineIDs map[int64]bool //DDA 穿过该桶的行军光轨对应部队 ID 集合
}

/*
功能: NewSlgAoiCell 初始化一个新的 20×20 瓦片 AOI 空间桶实例
*/
func NewSlgAoiCell() *SlgAoiCell {
	return &SlgAoiCell{
		Watchers:       make(map[int64]bool),
		ObjIDs:         make(map[int64]bool),
		TroopIDs:       make(map[int64]bool),
		PassingLineIDs: make(map[int64]bool),
	}
}
