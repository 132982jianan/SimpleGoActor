package rank

/*
单条排行榜持久条目
*/
type SlgRankEntry struct {
	EntityID  int64  //排行榜条目所属实体唯一 ID（玩家/联盟/区服）
	Name      string //实体、角色、联盟或区服名称
	Tag       string //联盟简称标签
	SectorID  int32  //逻辑区服 ID（常规服 1~5）
	Score     int64  //排行榜或赛季积分
	UpdatedAt int64  //记录最近更新时间戳（毫秒）
}
