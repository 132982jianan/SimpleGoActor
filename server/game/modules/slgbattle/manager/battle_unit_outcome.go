package manager

/*
战毕单个参战单位回写给 Region 的结算结果
*/
type BattleUnitOutcome struct {
	UnitEntityID  int64           //参战单位实体唯一 ID（部队 ID 或地图对象 ID）
	IsStaticObj   bool            //是否为城池、据点或野怪等静态地图对象
	Side          int32           //参战阵营标识（1=攻方，2=守方）
	OwnerPlayerID int64           //所属玩家 ID（野怪或无主据点为 0）
	RemainTroops  int32           //战毕剩余仍可作战的兵力总数
	LightWounded  int32           //轻伤兵力数（战毕归城后自动恢复）
	HeavyWounded  int32           //重伤兵力数（回城后进入医院等待治疗）
	DeadTroops    int32           //阵亡兵力数（永久损耗）
	SurvivedUnits map[int32]int32 //按兵种拆分的存活兵力映射（含轻伤自愈）
	WoundedUnits  map[int32]int32 //按兵种拆分的重伤进医院兵力映射
	Retreated     bool            //该单位是否已提前脱战撤军
	HeroExpGain   int32           //胜方统帅本次战斗可获得的英雄经验
	KillsGain     int64           //本次战斗记入排行榜的击杀战功增量
}
