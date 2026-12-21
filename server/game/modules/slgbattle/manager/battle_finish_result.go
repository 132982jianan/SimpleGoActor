package manager

/*
战毕汇总回写载荷（单向 PostProto 回 Region）
*/
type BattleFinishResult struct {
	BattleID        int64               `json:"battleId"`        //战局唯一 ID
	ServerID        int32               `json:"serverId"`        //战局所属游戏服 ID
	OriginRX        int32               `json:"originRx"`        //发起战局的归属 Region X 坐标
	OriginRY        int32               `json:"originRy"`        //发起战局的归属 Region Y 坐标
	BattleKind      string              `json:"battleKind"`      //战局类型（pve/pvp_field/city_siege/building_siege）
	TargetObjID     int64               `json:"targetObjId"`     //目标静态地图对象 ID（纯野战部队互殴时为 0）
	CenterX         int32               `json:"centerX"`         //战场中心点 X 瓦片坐标
	CenterY         int32               `json:"centerY"`         //战场中心点 Y 瓦片坐标
	WinnerSide      int32               `json:"winnerSide"`      //获胜阵营（0=平局/脱战，1=攻方胜，2=守方胜）
	Rounds          int32               `json:"rounds"`          //战斗总持续回合数（1Hz 拍数）
	RewardExp       int32               `json:"rewardExp"`       //击杀野怪等掉落的英雄经验奖励
	RewardItemID    int32               `json:"rewardItemId"`    //战利品奖励道具配置 ID
	RewardItemCount int64               `json:"rewardItemCount"` //战利品奖励道具数量
	Units           []BattleUnitOutcome `json:"units"`           //全部参战单位的伤亡与经验明细列表
	ReportJSON      string              `json:"reportJson"`      //结构化战报 JSON 文本（供邮件与回放）
}
