package skiplist

import (
	"cmp"
	"math/rand/v2"
)

const (
	maxLevel    = 16   //跳表索引最大层高
	probability = 0.25 //跳表节点逐层晋升的随机概率
)

/*
通用泛型内存跳表排行榜引擎（借鉴 LF SkipList 设计，零 Redis、支持 O(log N) 更新/删除/查排名与 O(log N + K) Top-K） 注意：非并发安全，需由单线程 Actor 邮箱独占访问。
*/
type SkipList[K cmp.Ordered] struct {
	head     *skipNode[K]       //无锁 MPSC 队列或跳表的头哨兵节点指针
	level    int                //跳表当前最大有效索引层高
	length   int                //跳表当前存储的元素总个数
	key2Node map[K]*skipNode[K] //etcd 键路径到已发现节点元数据的本地缓存映射
	rng      *rand.Rand         //随机数生成器实例
}

/*
功能: New 创建新的泛型内存跳表实例
*/
func New[K cmp.Ordered]() *SkipList[K] {
	head := &skipNode[K]{
		forward: make([]*skipNode[K], maxLevel),
		span:    make([]int, maxLevel),
	}
	return &SkipList[K]{
		head:     head,
		level:    1,
		key2Node: make(map[K]*skipNode[K]),
		rng:      rand.New(rand.NewPCG(0x5160a101, 0x9e3779b9)),
	}
}

/*
功能: Len 返回当前跳表内元素总数
*/
func (skipList *SkipList[K]) Len() int {
	return skipList.length
}

/*
功能: Upsert 插入或更新指定键的分值，若已存在则先删后插保证严格有序
*/
func (skipList *SkipList[K]) Upsert(key K, score int64, updatedAt int64) {
	if existing, ok := skipList.key2Node[key]; ok {
		if existing.entry.Score == score && existing.entry.UpdatedAt == updatedAt {
			return
		}
		skipList.Delete(key)
	}

	entry := Entry[K]{
		Key:       key,
		Score:     score,
		UpdatedAt: updatedAt,
	}

	var update [maxLevel]*skipNode[K]
	var rank [maxLevel]int

	curr := skipList.head
	for lvl := skipList.level - 1; lvl >= 0; lvl-- {
		if lvl == skipList.level-1 {
			rank[lvl] = 0
		} else {
			rank[lvl] = rank[lvl+1]
		}
		for curr.forward[lvl] != nil && less(curr.forward[lvl].entry, entry) {
			rank[lvl] += curr.span[lvl]
			curr = curr.forward[lvl]
		}
		update[lvl] = curr
	}

	newLevel := skipList.randomLevel()
	if newLevel > skipList.level {
		for lvl := skipList.level; lvl < newLevel; lvl++ {
			rank[lvl] = 0
			update[lvl] = skipList.head
			update[lvl].span[lvl] = skipList.length
		}
		skipList.level = newLevel
	}

	newNode := &skipNode[K]{
		entry:   entry,
		forward: make([]*skipNode[K], newLevel),
		span:    make([]int, newLevel),
	}

	for lvl := 0; lvl < newLevel; lvl++ {
		newNode.forward[lvl] = update[lvl].forward[lvl]
		update[lvl].forward[lvl] = newNode

		newNode.span[lvl] = update[lvl].span[lvl] - (rank[0] - rank[lvl])
		update[lvl].span[lvl] = (rank[0] - rank[lvl]) + 1
	}
	for lvl := newLevel; lvl < skipList.level; lvl++ {
		update[lvl].span[lvl]++
	}

	skipList.length++
	skipList.key2Node[key] = newNode
}

/*
功能: Delete 删除指定键（存在返回 true，不存在返回 false）
*/
func (skipList *SkipList[K]) Delete(key K) bool {
	target, ok := skipList.key2Node[key]
	if !ok {
		return false
	}

	var update [maxLevel]*skipNode[K]
	curr := skipList.head
	for lvl := skipList.level - 1; lvl >= 0; lvl-- {
		for curr.forward[lvl] != nil && less(curr.forward[lvl].entry, target.entry) {
			curr = curr.forward[lvl]
		}
		update[lvl] = curr
	}

	node := curr.forward[0]
	if node == nil || node.entry.Key != key {
		return false
	}

	for lvl := 0; lvl < skipList.level; lvl++ {
		if update[lvl].forward[lvl] == node {
			update[lvl].span[lvl] += node.span[lvl] - 1
			update[lvl].forward[lvl] = node.forward[lvl]
		} else {
			update[lvl].span[lvl]--
		}
	}

	for skipList.level > 1 && skipList.head.forward[skipList.level-1] == nil {
		skipList.level--
	}

	skipList.length--
	delete(skipList.key2Node, key)
	return true
}

/*
功能: GetRank 查询指定键的 1-based 排名与条目（不在榜返回 rank=0, ok=false），时间复杂度 O(log N)
*/
func (skipList *SkipList[K]) GetRank(key K) (int, Entry[K], bool) {
	target, ok := skipList.key2Node[key]
	if !ok {
		var zero Entry[K]
		return 0, zero, false
	}

	rank := 0
	curr := skipList.head
	for lvl := skipList.level - 1; lvl >= 0; lvl-- {
		for curr.forward[lvl] != nil && less(curr.forward[lvl].entry, target.entry) {
			rank += curr.span[lvl]
			curr = curr.forward[lvl]
		}
	}
	if curr.forward[0] != nil && curr.forward[0].entry.Key == key {
		rank += curr.span[0]
		return rank, curr.forward[0].entry, true
	}

	var zero Entry[K]
	return 0, zero, false
}

/*
功能: TopN 返回前 limit 名（按排名升序），时间复杂度 O(K)
*/
func (skipList *SkipList[K]) TopN(limit int) []Entry[K] {
	if limit <= 0 || skipList.length == 0 {
		return nil
	}
	if limit > skipList.length {
		limit = skipList.length
	}
	result := make([]Entry[K], 0, limit)
	curr := skipList.head.forward[0]
	for curr != nil && len(result) < limit {
		result = append(result, curr.entry)
		curr = curr.forward[0]
	}
	return result
}

/*
功能: All 返回全量有序切片（适用于定时刷盘持久化）
*/
func (skipList *SkipList[K]) All() []Entry[K] {
	return skipList.TopN(skipList.length)
}

/*
功能: randomLevel 按权重或区间随机生成野外矿点与野怪等级
*/
func (skipList *SkipList[K]) randomLevel() int {
	lvl := 1
	for lvl < maxLevel && skipList.rng.Float64() < probability {
		lvl++
	}
	return lvl
}
