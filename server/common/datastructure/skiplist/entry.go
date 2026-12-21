package skiplist

import "cmp"

/*
跳表存储的排行条目（按 Score DESC, UpdatedAt ASC, Key ASC 严格全序排列）
*/
type Entry[K cmp.Ordered] struct {
	Key       K     //跳表排序主键
	Score     int64 //排行榜或赛季积分
	UpdatedAt int64 //记录最近更新时间戳（毫秒）
}

/*
功能: less 定义严格全序：分高靠前 -> 同分先达靠前 -> Key 升序兜底
*/
func less[K cmp.Ordered](left Entry[K], right Entry[K]) bool {
	if left.Score != right.Score {
		return left.Score > right.Score
	}
	if left.UpdatedAt != right.UpdatedAt {
		return left.UpdatedAt < right.UpdatedAt
	}
	return left.Key < right.Key
}
