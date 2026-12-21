package world

/*
出征时冻结的部队战斗属性快照
*/
type SlgBattleAttrSnapshot struct {
	Atk            int64 //基础攻击力属性
	Def            int64 //基础防御力属性
	HP             int64 //基础生命值属性
	DmgUpBps       int64 //增伤加成万分比
	DmgDownBps     int64 //免伤加成万分比
	RageGainBps    int64 //怒气获取效率加成万分比
	CritRateBps    int64 //暴击率万分比加成
	CritDmgBps     int64 //暴击伤害万分比加成
	MarchSpeedBps  int64 //行军速度加成万分比
	GatherSpeedBps int64 //采集速度万分比加成
	LoadCapBps     int64 //部队负重上限加成万分比
}
