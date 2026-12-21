package actor

import "simplegoactor/server/common/db/subdoc"

/*
战斗内生效的单个 Buff 实例
*/
type ActiveBuffInstance struct {
	BuffID       int32 //Buff 配置 ID
	SourceID     int64 //施加 Buff 的来源单位实体 ID
	Stacks       int32 //Buff 当前叠加层数
	RemainRounds int32 //Buff 剩余生效回合数
	IsDebuff     bool  //该 Buff 是否属于负面减益效果
	BuffType     int32 // 1属性 2DOT 3HOT 4沉默 5缴械 6眩晕
	AttrType     int32 //Buff 影响的属性类型编号
	AttrValue    int64 //Buff 提供的单层属性增减数值
	TickFactor   int32 //DOT/HOT 类 Buff 每回合跳字系数（百分制）
	Dispellable  bool  //该 Buff 是否允许被驱散或净化
}

/*
实时战场中的单个参战单位（玩家部队 / 野怪 / 城防守军）
*/
type BattleParticipant struct {
	UnitEntityID    int64                        //参战单位实体唯一 ID（部队 ID 或静态对象 ID）
	IsStaticObj     bool                         //参战单位是否为城池、据点或野怪等静态地图对象
	Side            int32                        // 1=攻方 2=守方
	OwnerPlayerID   int64                        //归属玩家唯一 ID
	Name            string                       //实体、角色、联盟或赛季名称
	AllianceID      int64                        //联盟唯一 ID
	HomeSectorID    int32                        //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	LeadHeroID      int32                        //主将统帅配置 ID
	HeroIDs         []int32                      //部队或集结携带的统帅 ID 列表（首位为主将）
	UnitClass       int32                        // 1步 2骑 3弓 4法
	CounterClass    int32                        //CounterClass 字段数据
	CounterBonusPct int32                        //兵种克制额外增伤百分比
	BodyRadiusX100  int32                        //单位物理碰撞半径（百分制瓦片单位，用于非重叠接战与追击停靠）
	AttackRangeX100 int32                        // 步骑 150，弓 450，法 500
	MoveSpeedTiles  float64                      //战局内空间移动速度（瓦片/秒）
	X100            int32                        //大地图百分制精确 X 坐标
	Y100            int32                        //大地图百分制精确 Y 坐标
	HomeX100        int32                        // 野怪原始出生点（用于 leashRadius 仇恨拉脱）
	HomeY100        int32                        //野怪出生点百分制 Y 坐标（用于拉脱回血判定）
	LeashRadiusX100 int32                        //野怪仇恨追击最大半径（百分制瓦片单位，超出拉脱回血）
	InitialUnits    map[int32]int32              //部队出发或开战时的初始各兵种数量映射
	CurrentTroops   int32                        //当前在战或存活兵力总数
	MaxTroops       int32                        //最大兵力容量或开战初始兵力
	LightWounded    int32                        //轻伤兵力数（战毕回城自愈）
	HeavyWounded    int32                        //重伤兵力数（归城后进入医院等待治疗）
	DeadTroops      int32                        //战损永久阵亡兵力数
	ShieldPool      int32                        //参战单位当前吸收护盾池余额
	Rage            int32                        // 0..1000
	LockTargetID    int64                        //当前战局中锁定的敌方单位实体 ID
	MoveTargetX100  int32                        // 战中拉扯走位目标（0 表示自动追击锁定目标）
	MoveTargetY100  int32                        //战中主动拉扯走位目标百分制 Y 坐标
	Attr            subdoc.SlgBattleAttrSnapshot //参战单位实时战斗属性快照
	SkillIDs        []int32                      //参战单位装配的技能配置 ID 列表
	SkillCDMap      map[int32]int32              // skillId -> readyRound
	Buffs           []*ActiveBuffInstance        //单位当前挂载的生效状态 Buff 列表
	TotalDamage     int64                        //参战单位本场战斗累计造成总伤害
	TotalHeal       int64                        //参战单位本场战斗累计治疗总兵力
	SkillCasts      map[string]int               //本场战斗各技能释放次数统计映射
	Retreated       bool                         //参战单位是否已提前脱战撤军
	RewardExp       int32                        //击杀目标掉落的英雄经验奖励
	RewardItemID    int32                        //奖励道具配置 ID
	RewardItemCount int64                        //奖励道具数量
}

/*
单场大地图实时战斗状态（由 SlgBattleActor 主循环独占读写）
*/
type SlgBattleActorState struct {
	BattleID      int64                        //战局唯一 ID
	ServerID      int32                        //游戏服业务服号（1~5 或 1001）
	OriginRX      int32                        //战局归属的大地图 Region X 索引
	OriginRY      int32                        //战局归属的大地图 Region Y 索引
	BattleKind    string                       // pve / pvp_field / city_siege / building_siege
	TargetObjID   int64                        //目标静态地图实体 ID
	CenterX       int32                        //战场或区域中心 X 瓦片坐标
	CenterY       int32                        //战场或区域中心 Y 瓦片坐标
	HalfTickCount int32                        // 每 500ms +1，偶数拍触发 1Hz 权威回合结算
	Round         int32                        //战局当前已执行的 1Hz 权威回合数
	Finished      bool                         //战局是否已结束结算
	Units         map[int64]*BattleParticipant //各兵种配置 ID 到当前兵力数量的映射表
	UnitOrder     []int64                      //战局内参战单位确定性结算顺序 ID 列表
}
