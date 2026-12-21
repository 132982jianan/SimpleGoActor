package clock

import (
	"sync/atomic"
	"time"
)

var globalOffsetMillis atomic.Int64

/*
功能: NowMillis 返回全集群统一分布式逻辑时间戳（毫秒）：真实时间 + 全局偏移量
*/
func NowMillis() int64 {
	return time.Now().UnixMilli() + globalOffsetMillis.Load()
}

/*
功能: Now 返回当前逻辑时间对应的 time.Time
*/
func Now() time.Time {
	return time.UnixMilli(NowMillis())
}

/*
功能: OffsetMillis 返回当前逻辑时钟偏移量（毫秒）
*/
func OffsetMillis() int64 {
	return globalOffsetMillis.Load()
}

/*
功能: SetOffsetMillis 原子设置当前节点的逻辑时钟偏移量（毫秒）
*/
func SetOffsetMillis(offsetMillis int64) {
	globalOffsetMillis.Store(offsetMillis)
}

/*
功能: AdvanceMillis 将当前逻辑时钟偏移量向前推进 deltaMillis 毫秒并返回最新偏移量
*/
func AdvanceMillis(deltaMillis int64) int64 {
	return globalOffsetMillis.Add(deltaMillis)
}

/*
功能: Reset 重置逻辑时钟偏移量为 0
*/
func Reset() {
	globalOffsetMillis.Store(0)
}
