package skiplist

import "cmp"

/*
内存跳表单层索引节点结构
*/
type skipNode[K cmp.Ordered] struct {
	entry   Entry[K]       //数据条目载荷
	forward []*skipNode[K] //跳表节点在各层的前向指针数组
	span    []int          //当前节点到 forward[lvl] 跨越的节点步数，用于 O(log N) 查名次
}
