package actor

import (
	"simplegoactor/server/common/datastructure/skiplist"
	ranksub "simplegoactor/server/common/db/subdoc/rank"
)

/*
单张本服内存跳表榜单
*/
type LocalRankBoard struct {
	List  *skiplist.SkipList[int64]       //内存跳表有序排名结构
	Meta  map[int64]*ranksub.SlgRankEntry //排行榜实体展示元数据映射（实体 ID -> 名称/标签/区服）
	Dirty bool                            //内存数据是否存在未持久化脏变更标记
}
