package subdoc

/*
持久化寻路折点
*/
type SlgTilePos struct {
	X int32 `bson:"x" json:"x"` //大地图瓦片 X 坐标
	Y int32 `bson:"y" json:"y"` //大地图瓦片 Y 坐标
}

/*
出征时冻结的部队战斗属性快照
*/
type SlgBattleAttrSnapshot struct {
	Atk            int64 `bson:"atk" json:"atk"`                         //基础攻击力属性
	Def            int64 `bson:"def" json:"def"`                         //基础防御力属性
	HP             int64 `bson:"hp" json:"hp"`                           //基础生命值属性
	DmgUpBps       int64 `bson:"dmg_up_bps" json:"dmgUpBps"`             //增伤加成万分比
	DmgDownBps     int64 `bson:"dmg_down_bps" json:"dmgDownBps"`         //免伤加成万分比
	RageGainBps    int64 `bson:"rage_gain_bps" json:"rageGainBps"`       //怒气获取效率加成万分比
	CritRateBps    int64 `bson:"crit_rate_bps" json:"critRateBps"`       //暴击率万分比加成
	CritDmgBps     int64 `bson:"crit_dmg_bps" json:"critDmgBps"`         //暴击伤害万分比加成
	MarchSpeedBps  int64 `bson:"march_speed_bps" json:"marchSpeedBps"`   //行军速度加成万分比
	GatherSpeedBps int64 `bson:"gather_speed_bps" json:"gatherSpeedBps"` //采集速度万分比加成
	LoadCapBps     int64 `bson:"load_cap_bps" json:"loadCapBps"`         //部队负重上限加成万分比
}
