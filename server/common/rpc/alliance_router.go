package rpc

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const (
	DefaultAllianceShardCount int32 = 4  //默认联盟服固定分片槽位数（必须为 2^n，对齐 LF modCount）
	AllianceStandbyNodeMinID  int32 = 99 //编号 >= 99 的联盟服节点作为热备服，不计入正式分片基数（对齐 LF）
)

/*
联盟服固定槽位路由器（对齐 LF AllianceRemoteService）：
  - 固定 2^n 分片槽位，绝不按动态健康节点数取模，避免单节点宕机引发其他分片漂移与 Actor 双活脑裂
  - 支持基于 etcd replace_server 覆写表（格式 "slot;targetNodeId|..."）定向将故障槽位切至热备节点（如 99 号服）
*/
type AllianceRouter struct {
	mu         sync.RWMutex    //保护分片槽位覆写表的并发读写锁
	shardCount int32           //固定 2^n 分片槽位总数（对应 LF modCount）
	andMask    int32           //位运算取模掩码（shardCount - 1，对应 LF andValue）
	replaceRaw string          //规范化后的热备覆写表达式（对应 LF replace_server）
	replaceMap map[int32]int32 //槽位编号（0..shardCount-1）到接管目标联盟节点 ID 的覆写映射
}

/*
功能: NewAllianceRouter 创建固定 2^n 槽位联盟路由器（非法配置回退至默认 4 槽位）
*/
func NewAllianceRouter(shardCount int32) *AllianceRouter {
	if !isPowerOfTwoShardCount(shardCount) {
		shardCount = DefaultAllianceShardCount
	}
	return &AllianceRouter{
		shardCount: shardCount,
		andMask:    shardCount - 1,
		replaceMap: make(map[int32]int32),
	}
}

/*
功能: isPowerOfTwoShardCount 校验联盟分片槽位数是否为 2 的正整数次幂
*/
func isPowerOfTwoShardCount(shardCount int32) bool {
	return shardCount > 0 && (shardCount&(shardCount-1)) == 0
}

/*
功能: ParseAllianceReplaceSpec 解析并校验 LF 风格联盟热备覆写表达式（格式："0;99|1;3"，空串表示清空覆写）
*/
func ParseAllianceReplaceSpec(rawSpec string, shardCount int32) (map[int32]int32, string, error) {
	if !isPowerOfTwoShardCount(shardCount) {
		return nil, "", fmt.Errorf("invalid alliance shard count %d: must be power of two", shardCount)
	}
	trimmed := strings.TrimSpace(rawSpec)
	parsedMap := make(map[int32]int32)
	if trimmed == "" {
		return parsedMap, "", nil
	}

	// 1. 按 "|" 分隔多条槽位覆写规则，按 ";" 解析 slot 与 targetNodeId
	entries := strings.Split(trimmed, "|")
	for _, rawEntry := range entries {
		entry := strings.TrimSpace(rawEntry)
		if entry == "" {
			continue
		}
		parts := strings.Split(entry, ";")
		if len(parts) != 2 {
			return nil, "", fmt.Errorf("invalid replace entry %q: expected format \"slot;targetNodeId\"", entry)
		}
		slotVal, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 32)
		if err != nil {
			return nil, "", fmt.Errorf("invalid slot in replace entry %q: %w", entry, err)
		}
		targetNodeVal, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 32)
		if err != nil {
			return nil, "", fmt.Errorf("invalid targetNodeId in replace entry %q: %w", entry, err)
		}
		slot := int32(slotVal)
		targetNodeID := int32(targetNodeVal)
		if slot < 0 || slot >= shardCount {
			return nil, "", fmt.Errorf("slot %d out of range [0, %d)", slot, shardCount)
		}
		if targetNodeID <= 0 {
			return nil, "", fmt.Errorf("targetNodeId %d must be positive", targetNodeID)
		}
		parsedMap[slot] = targetNodeID
	}

	// 2. 按槽位升序生成规范化表达式便于日志追踪与幂等比较
	slots := make([]int32, 0, len(parsedMap))
	for slot := range parsedMap {
		slots = append(slots, slot)
	}
	sort.Slice(slots, func(leftIndex, rightIndex int) bool {
		return slots[leftIndex] < slots[rightIndex]
	})
	normalizedParts := make([]string, 0, len(slots))
	for _, slot := range slots {
		normalizedParts = append(normalizedParts, fmt.Sprintf("%d;%d", slot, parsedMap[slot]))
	}
	return parsedMap, strings.Join(normalizedParts, "|"), nil
}

/*
功能: ApplyReplaceSpec 解析并原子更新联盟服热备覆写路由表（内容未变化时跳过写锁返回 changed=false；解析失败时保留原有映射）
*/
func (allianceRouter *AllianceRouter) ApplyReplaceSpec(rawSpec string) (bool, error) {
	allianceRouter.mu.RLock()
	shardCount := allianceRouter.shardCount
	currentRaw := allianceRouter.replaceRaw
	allianceRouter.mu.RUnlock()

	parsedMap, normalized, err := ParseAllianceReplaceSpec(rawSpec, shardCount)
	if err != nil {
		return false, err
	}
	if normalized == currentRaw {
		return false, nil
	}

	allianceRouter.mu.Lock()
	if allianceRouter.replaceRaw == normalized {
		allianceRouter.mu.Unlock()
		return false, nil
	}
	allianceRouter.replaceMap = parsedMap
	allianceRouter.replaceRaw = normalized
	allianceRouter.mu.Unlock()
	return true, nil
}

/*
功能: ResolveNodeID 按固定 2^n 槽位与热备覆写表计算目标联盟节点 ID（绝不随在线节点数漂移）
*/
func (allianceRouter *AllianceRouter) ResolveNodeID(sectorID int32) (int32, error) {
	allianceRouter.mu.RLock()
	defer allianceRouter.mu.RUnlock()

	if allianceRouter.shardCount <= 0 {
		return 0, fmt.Errorf("alliance router shard count not initialized")
	}

	// 1. 计算静态分片槽位：slot = (sectorID - 1) & (shardCount - 1)
	slot := int32(0)
	if sectorID > 0 {
		slot = (sectorID - 1) & allianceRouter.andMask
	}

	// 2. 若运维配置了该槽位的热备覆写（replace_server），优先切至指定接管节点；否则映射至默认槽位节点 slot + 1
	if replacedNodeID, replaced := allianceRouter.replaceMap[slot]; replaced {
		return replacedNodeID, nil
	}
	return slot + 1, nil
}

/*
功能: ShardCount 返回当前固定的联盟服分片槽位数
*/
func (allianceRouter *AllianceRouter) ShardCount() int32 {
	allianceRouter.mu.RLock()
	defer allianceRouter.mu.RUnlock()
	return allianceRouter.shardCount
}

/*
功能: Snapshot 导出当前联盟服固定分片槽位与各槽位有效映射目标节点快照
*/
func (allianceRouter *AllianceRouter) Snapshot() AllianceRoutingSnapshot {
	allianceRouter.mu.RLock()
	defer allianceRouter.mu.RUnlock()

	slot2Node := make(map[int32]int32, allianceRouter.shardCount)
	for slot := int32(0); slot < allianceRouter.shardCount; slot++ {
		if replacedNodeID, replaced := allianceRouter.replaceMap[slot]; replaced {
			slot2Node[slot] = replacedNodeID
		} else {
			slot2Node[slot] = slot + 1
		}
	}
	return AllianceRoutingSnapshot{
		ShardCount:  allianceRouter.shardCount,
		ReplaceSpec: allianceRouter.replaceRaw,
		Slot2Node:   slot2Node,
	}
}
