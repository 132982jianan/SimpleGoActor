package subdoc

/*
内城队列存档结构（建筑/科技/造兵/治疗）
*/
type SlgQueue struct {
	QueueID       string          `bson:"queue_id" json:"queueId"`                           //内城队列唯一 ID
	QueueType     int32           `bson:"queue_type" json:"queueType"`                       // 1=建筑 2=科技 3=造兵 4=治疗
	TargetID      int32           `bson:"target_id" json:"targetId"`                         //队列目标配置 ID（建筑/科技/兵种）
	TargetLevel   int32           `bson:"target_level" json:"targetLevel"`                   //队列升级目标等级或训练数量
	HealTroops    map[int32]int32 `bson:"heal_troops,omitempty" json:"healTroops,omitempty"` //治疗队列中各兵种数量映射
	StartTimeMs   int64           `bson:"start_time_ms" json:"startTimeMs"`                  //队列或行军开始时间戳（毫秒）
	FinishTimeMs  int64           `bson:"finish_time_ms" json:"finishTimeMs"`                //队列或任务预计完成时间戳（毫秒）
	HelpCount     int32           `bson:"help_count" json:"helpCount"`                       //队列当前已获得的盟友加速帮助次数
	MaxHelpCount  int32           `bson:"max_help_count" json:"maxHelpCount"`                //队列允许接受联盟加速帮助的最大次数
	HelpRequested bool            `bson:"help_requested" json:"helpRequested"`               //该队列是否已向联盟发起过加速帮助
}
