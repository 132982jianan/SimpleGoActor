package model

/*
Insight GM 玩家发奖执行结果响应
*/
type PlayerGrantResponse struct {
	Ok       bool   `json:"ok"`       //是否发放成功
	ServerID int32  `json:"serverId"` //实际执行发奖的目标游戏服号
	Message  string `json:"message"`  //执行结果说明
}
