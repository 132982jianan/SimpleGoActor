package model

/*
解除封禁请求载荷
*/
type RemoveBlockRequest struct {
	Reason string `json:"reason"` //解封原因说明
}
