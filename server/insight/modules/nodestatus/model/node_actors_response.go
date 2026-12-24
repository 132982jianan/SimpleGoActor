package model

/*
指定节点的 Actor 分组统计详情响应
*/
type NodeActorsResponse struct {
	Kind              string               `json:"kind"`              //节点类型
	RoutingID         int32                `json:"routingId"`         //节点路由 ID
	UptimeMs          int64                `json:"uptimeMs"`          //运行时长（毫秒）
	AllocMB           float64              `json:"allocMB"`           //堆分配内存（MB）
	Goroutines        int32                `json:"goroutines"`        //Goroutine 数量
	TotalActors       int32                `json:"totalActors"`       //存活 Actor 总数
	TotalMailboxDepth int64                `json:"totalMailboxDepth"` //邮箱积压总数
	ActorGroups       []ActorGroupStatItem `json:"actorGroups"`       //各 Actor 分组统计明细
}
