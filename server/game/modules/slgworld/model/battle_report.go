package model

/*
结构化 SLG 实时战斗战报 JSON 载荷（投递至 center.MailActor 归档，前端 SlgBattleReportCard 渲染）
*/
type SlgBattleReport struct {
	BattleID   int64                 `json:"battleId"`            //战局唯一 ID
	ServerID   int32                 `json:"serverId"`            //游戏服业务服号（1~5 或 1001）
	BattleKind string                `json:"battleKind"`          //战局类型（pve / pvp_field / city_siege / building_siege）
	CenterX    int32                 `json:"centerX"`             //战场中心 X 瓦片坐标
	CenterY    int32                 `json:"centerY"`             //战场中心 Y 瓦片坐标
	Rounds     int32                 `json:"rounds"`              //战局总回合数
	WinnerSide int32                 `json:"winnerSide"`          //获胜方（1=攻方胜 2=守方胜 0=平/脱战）
	LootItems  map[int32]int64       `json:"lootItems,omitempty"` //行军劫掠或探索获取的战利品道具映射
	Units      []SlgBattleReportUnit `json:"units"`               //参战双方各单位伤亡与技能统计明细
	Timestamp  int64                 `json:"timestamp"`           //战报生成时间戳（毫秒）
}
