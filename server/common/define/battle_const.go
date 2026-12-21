package define

const (
	// 实时战斗帧事件类型（clientpb.SlgBattleEventFrame.EventType）
	BattleEventNormalAttack   int32 = 1 //普通攻击或连击命中
	BattleEventCounterAttack  int32 = 2 //近战射程内反击命中
	BattleEventDotDamage      int32 = 3 //持续流血/灼烧 DOT 结算伤害
	BattleEventSkillDamage    int32 = 4 //统帅主动/被动技能伤害（含真伤）
	BattleEventHeal           int32 = 5 //轻伤治疗或 HOT 兵力恢复
	BattleEventShield         int32 = 6 //生成伤害吸收护盾池
	BattleEventBuff           int32 = 7 //状态 Buff 挂载或刷新
	BattleEventRetreatOrReset int32 = 8 //脱战撤军或野怪超出仇恨半径脱战回血

	// 技能效果覆写目标与驱散模式常量
	SkillEffectTargetOverrideSelf int32 = 1 //单条技能效果覆写为仅对施法者自身生效
	SkillEffectDispelEnemyBuff    int32 = 1 //驱散敌方正向增益 Buff
	SkillEffectCleanseSelfDebuff  int32 = 2 //净化己方负面减益 Debuff

	// 参战单位默认射程（瓦片坐标放大 100 倍）
	BattleDefaultMeleeRangeX100  int32 = 150 //近战步兵/骑兵默认射程（1.5 格）
	BattleDefaultArcherRangeX100 int32 = 450 //弓兵默认远程射程（4.5 格）
	BattleDefaultMageRangeX100   int32 = 500 //法师默认远程射程（5.0 格）
)
