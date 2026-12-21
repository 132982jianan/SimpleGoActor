package model

/*
Portal GM 玩家发奖接口请求载荷
*/
type GmPlayerGrantRequest struct {
	ServerID   int32           `json:"serverId"`   //目标游戏服 ID（为空时按账号当前在线服自动路由）
	PlayerID   int64           `json:"playerId"`   //目标玩家 ID
	Account    string          `json:"account"`    //目标玩家账号名
	Items      map[int32]int64 `json:"items"`      //待发放道具或资源配置 ID 到数量的映射
	Troops     map[int32]int32 `json:"troops"`     //待发放兵种配置 ID 到数量的映射
	AddStamina int32           `json:"addStamina"` //待增加的领主体力值
}
