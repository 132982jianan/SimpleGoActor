package actor

import worldsub "simplegoactor/server/common/db/subdoc/world"

/*
实时战场中的单个参战单位（玩家部队 / 野怪 / 城防守军）
*/
type BattleParticipant struct {
	UnitEntityID    int64                          //参战单位实体唯一 ID（部队 ID 或静态对象 ID）
	IsStaticObj     bool                           //参战单位是否为城池、据点或野怪等静态地图对象
	Side            int32                          //参战阵营（1=攻方 2=守方）
	OwnerPlayerID   int64                          //归属玩家唯一 ID
	Name            string                         //参战单位展示名称
	AllianceID      int64                          //所属联盟唯一 ID
	HomeSectorID    int32                          //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	LeadHeroID      int32                          //主将统帅配置 ID
	HeroIDs         []int32                        //部队或集结携带的统帅 ID 列表（首位为主将）
	UnitClass       int32                          //主导兵种类别（1步 2骑 3弓 4法）
	CounterClass    int32                          //克制的敌方兵种类别编号
	CounterBonusPct int32                          //兵种克制额外增伤百分比
	BodyRadiusX100  int32                          //单位物理碰撞半径（百分制瓦片单位，用于非重叠接战与追击停靠）
	AttackRangeX100 int32                          //攻击射程（步骑 150，弓 450，法 500）
	MoveSpeedTiles  float64                        //战局内空间移动速度（瓦片/秒）
	X100            int32                          //大地图百分制精确 X 坐标
	Y100            int32                          //大地图百分制精确 Y 坐标
	HomeX100        int32                          //野怪原始出生点百分制 X 坐标（用于拉脱判定）
	HomeY100        int32                          //野怪出生点百分制 Y 坐标（用于拉脱回血判定）
	LeashRadiusX100 int32                          //野怪仇恨追击最大半径（百分制瓦片单位，超出拉脱回血）
	InitialUnits    map[int32]int32                //部队出发或开战时的初始各兵种数量映射
	CurrentTroops   int32                          //当前在战或存活兵力总数
	MaxTroops       int32                          //最大兵力容量或开战初始兵力
	LightWounded    int32                          //轻伤兵力数（战毕回城自愈）
	HeavyWounded    int32                          //重伤兵力数（归城后进入医院等待治疗）
	DeadTroops      int32                          //战损永久阵亡兵力数
	ShieldPool      int32                          //参战单位当前吸收护盾池余额
	Rage            int32                          //当前怒气值（0..1000）
	LockTargetID    int64                          //当前战局中锁定的敌方单位实体 ID
	MoveTargetX100  int32                          //战中主动拉扯走位目标百分制 X 坐标（0 表示自动追击锁定目标）
	MoveTargetY100  int32                          //战中主动拉扯走位目标百分制 Y 坐标
	Attr            worldsub.SlgBattleAttrSnapshot //参战单位实时战斗属性快照
	SkillIDs        []int32                        //参战单位装配的技能配置 ID 列表
	SkillCDMap      map[int32]int32                //技能冷却就绪回合映射（skillId -> readyRound）
	Buffs           []*ActiveBuffInstance          //单位当前挂载的生效状态 Buff 列表
	TotalDamage     int64                          //参战单位本场战斗累计造成总伤害
	TotalHeal       int64                          //参战单位本场战斗累计治疗总兵力
	SkillCasts      map[string]int                 //本场战斗各技能释放次数统计映射
	Retreated       bool                           //参战单位是否已提前脱战撤军
	RewardExp       int32                          //击杀目标掉落的英雄经验奖励
	RewardItemID    int32                          //奖励道具配置 ID
	RewardItemCount int64                          //奖励道具数量
}
