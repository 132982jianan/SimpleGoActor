package actor

import "simplegoactor/server/common/datastructure/skiplist"

/*
跨服排行榜条目展示元数据
*/
type CrossRankMeta struct {
	EntityID  int64  //排行榜条目所属实体唯一 ID（玩家/联盟/区服）
	Name      string //实体、角色、联盟或赛季名称
	Tag       string //联盟简称标签
	SectorID  int32  //逻辑区服 ID（常规服 1~5）
	Score     int64  //排行榜或赛季积分
	Kills     int64  //累计击杀敌军战功数
	UpdatedAt int64  //记录最近更新时间戳（毫秒）
}

/*
单张跨服内存跳表榜单
*/
type CrossRankBoard struct {
	List *skiplist.SkipList[int64] //明细数据列表
	Meta map[int64]*CrossRankMeta  //排行榜实体展示元数据映射（实体 ID -> 名称/标签/区服）
}

/*
KvK 跨服三榜内存态（个人积分/联盟积分/区服阵营总分）
*/
type CrossRankActorState struct {
	Boards map[int32]*CrossRankBoard //各排行榜类型对应的内存跳表实例映射
}
