package model

/*
战斗内生效的单个 Buff 实例
*/
type ActiveBuffInstance struct {
	BuffID       int32 //Buff 配置 ID
	SourceID     int64 //施加 Buff 的来源单位实体 ID
	Stacks       int32 //Buff 当前叠加层数
	RemainRounds int32 //Buff 剩余生效回合数
	IsDebuff     bool  //该 Buff 是否属于负面减益效果
	BuffType     int32 //Buff 类型（1属性 2DOT 3HOT 4沉默 5缴械 6眩晕）
	AttrType     int32 //Buff 影响的属性类型编号
	AttrValue    int64 //Buff 提供的单层属性增减数值
	TickFactor   int32 //DOT/HOT 类 Buff 每回合跳字系数（百分制）
	Dispellable  bool  //该 Buff 是否允许被驱散或净化
}
