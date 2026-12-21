package manager

/*
战毕汇总回写载荷（单向 PostProto 回 SlgMapActor）
*/
type BattleFinishResult struct {
	BattleID        int64               //战局唯一 ID
	ServerID        int32               //战局所属游戏服 ID
	BattleKind      string              //战局类型（pve/pvp_field/city_siege/building_siege）
	TargetObjID     int64               //目标静态地图对象 ID（纯野战部队互殴时为 0）
	CenterX         int32               //战场中心点 X 瓦片坐标
	CenterY         int32               //战场中心点 Y 瓦片坐标
	WinnerSide      int32               //获胜阵营（0=平局/脱战，1=攻方胜，2=守方胜）
	Rounds          int32               //战斗总持续回合数（1Hz 拍数）
	RewardExp       int32               //击杀野怪等掉落的英雄经验奖励
	RewardItemID    int32               //战利品奖励道具配置 ID
	RewardItemCount int64               //战利品奖励道具数量
	Units           []BattleUnitOutcome //全部参战单位的伤亡与经验明细列表
	ReportJSON      string              //结构化战报 JSON 文本（供邮件与回放）
}
