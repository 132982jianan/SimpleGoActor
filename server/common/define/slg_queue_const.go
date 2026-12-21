package define

const (
	// SLG 内城计时队列类型（playersub.SlgQueue.QueueType）
	SlgQueueTypeBuild int32 = 1 //内城建筑升级队列
	SlgQueueTypeTech  int32 = 2 //学院科技研发队列
	SlgQueueTypeTrain int32 = 3 //兵营多兵种训练队列
	SlgQueueTypeHeal  int32 = 4 //医院重伤兵治疗队列
)
