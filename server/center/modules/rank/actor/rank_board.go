package actor

import "simplegoactor/server/common/datastructure/skiplist"

/*
Center 节点单张内存跳表排行榜
*/
type RankBoard struct {
	List *skiplist.SkipList[int64] //内存跳表排名有序结构
	Meta map[int64]*RankMeta       //排行榜实体展示元数据映射（实体 ID -> 名称/标签/区服）
}
