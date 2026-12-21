package model

/*
Portal GM 推进 KvK 赛程阶段接口请求载荷
*/
type GmKvkAdvanceRequest struct {
	TargetPhase *int32 `json:"targetPhase"` //可选目标 KvK 阶段号（为空则顺序推进至下一阶段）
}
