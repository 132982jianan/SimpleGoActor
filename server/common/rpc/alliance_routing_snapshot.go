package rpc

/*
联盟服固定分片槽位与热备覆写路由表快照（用于 GM 运维观测与测试校验）
*/
type AllianceRoutingSnapshot struct {
	ShardCount  int32           `json:"shardCount"`  //联盟服固定分片槽位总数（2^n，对齐 LF modCount）
	ReplaceSpec string          `json:"replaceSpec"` //当前生效的热备覆写表达式（格式如 "0;99|1;3"）
	Slot2Node   map[int32]int32 `json:"slot2Node"`   //每个槽位（0..shardCount-1）当前映射的目标联盟节点 ID
}
