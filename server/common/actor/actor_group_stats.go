package actor

/*
单类 ActorGroup 的运行时监控指标快照（供 Insight 节点监控与 Actor 统计面板展示）
*/
type ActorGroupStats struct {
	ActorType      string //ActorID 反射类型名称
	ActiveCount    int32  //当前存活的 Actor 实例总数
	MailboxDepth   int64  //当前全部存活实例邮箱中的待处理消息总数
	ProcessedCount int64  //累计已处理完成的消息总数
	TotalCostUs    int64  //累计消息处理耗时（微秒）
	MaxCostUs      int64  //单条消息最大处理耗时（微秒）
}
