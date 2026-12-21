package actor

import (
	"simplegoactor/server/common/datastructure/skiplist"
	"simplegoactor/server/common/db/subdoc"
)

/*
单张本服内存跳表榜单
*/
type LocalRankBoard struct {
	List  *skiplist.SkipList[int64]    //明细数据列表
	Meta  map[int64]*subdoc.SlgRankEntry //排行榜实体展示元数据映射（实体 ID -> 名称/标签/区服）
	Dirty bool                         //内存数据是否存在未持久化脏变更标记
}

/*
本服三榜（个人战力/击杀/联盟战力）内存状态
*/
type ServerRankActorState struct {
	Loaded bool                      //Actor 内存状态是否已从持久化库懒加载完成
	Boards map[int32]*LocalRankBoard //各排行榜类型对应的内存跳表实例映射
}
