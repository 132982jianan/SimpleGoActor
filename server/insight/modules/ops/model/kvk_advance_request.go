package model

/*
KvK 赛程阶段推进请求参数
*/
type KvkAdvanceRequest struct {
	TargetPhase *int32 `json:"targetPhase"` //可选目标阶段（空则按状态机顺推下一阶段）
}
