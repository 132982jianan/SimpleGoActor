package model

/*
Portal GM 玩家发奖接口响应载荷
*/
type GmPlayerGrantResponse struct {
	Ok       bool   `json:"ok"`       //发奖操作是否成功
	ServerID int32  `json:"serverId"` //实际执行发奖的目标游戏服 ID
	Message  string `json:"message"`  //发奖结果说明
}
