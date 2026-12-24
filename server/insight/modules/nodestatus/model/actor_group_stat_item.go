package model

/*
单个 ActorGroup 分组的运行指标条目
*/
type ActorGroupStatItem struct {
	ActorType      string  `json:"actorType"`      //ActorID 类型名称
	ActiveCount    int32   `json:"activeCount"`    //存活实例数
	MailboxDepth   int64   `json:"mailboxDepth"`   //当前邮箱积压消息总数
	ProcessedCount int64   `json:"processedCount"` //累计已处理消息总数
	AvgCostMs      float64 `json:"avgCostMs"`      //单条消息平均处理耗时（毫秒）
	MaxCostMs      float64 `json:"maxCostMs"`      //单条消息最大处理耗时（毫秒）
}
