package model

/*
Region 内 20×20 AOI 实体与穿格行军线双重索引桶（每 Region 含 5×5 = 25 桶）
*/
type SlgAoiCell struct {
	ObjIDs         map[int64]bool //当前 AOI 桶内包含的静态实体 ID 集合
	TroopIDs       map[int64]bool //当前 AOI 桶内包含的部队 ID 集合
	PassingLineIDs map[int64]bool //穿过当前 Region 视口的行军光轨 ID 集合
	Watchers       map[int64]bool //正在关注本桶的玩家 ID 集合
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
