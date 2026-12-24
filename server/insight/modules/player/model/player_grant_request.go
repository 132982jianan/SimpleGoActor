package model

/*
Insight GM 向玩家发放资源、道具、兵力与体力请求参数
*/
type PlayerGrantRequest struct {
	Account    string          `json:"account"`    //目标玩家账号（与 playerId 二选一）
	PlayerID   int64           `json:"playerId"`   //目标玩家 ID
	ServerID   int32           `json:"serverId"`   //目标游戏服 ID（0 时自动按 global.db_account 定位）
	Items      map[int32]int64 `json:"items"`      //自定义发放道具/资源（空且兵力/体力均为空时发默认测试礼包）
	Troops     map[int32]int32 `json:"troops"`     //自定义发放兵力
	AddStamina int32           `json:"addStamina"` //额外增加体力值
}
