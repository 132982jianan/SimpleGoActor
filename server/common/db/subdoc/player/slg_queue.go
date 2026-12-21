package player

/*
内城队列存档结构（建筑/科技/造兵/治疗）
*/
type SlgQueue struct {
	QueueID       string                          //内城队列唯一 ID
	QueueType     int32                           //队列类型（1=建筑 2=科技 3=造兵 4=治疗）
	TargetID      int32                           //队列目标配置 ID（建筑/科技/兵种）
	TargetLevel   int32                           //队列升级目标等级或训练数量
	HealTroops    map[int32]int32 `bson:",omitempty"` //治疗队列中各兵种数量映射
	StartTimeMs   int64                           //队列开始时间戳（毫秒）
	FinishTimeMs  int64                           //队列预计完成时间戳（毫秒）
	HelpCount     int32                           //队列当前已获得的盟友加速帮助次数
	MaxHelpCount  int32                           //队列允许接受联盟加速帮助的最大次数
	HelpRequested bool                            //该队列是否已向联盟发起过加速帮助
}
