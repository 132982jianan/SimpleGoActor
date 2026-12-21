package actor

import "simplegoactor/server/center/modules/rank/model"

/*
Center 节点 KvK 三榜内存态（个人积分/联盟积分/区服阵营总分）
*/
type RankActorState struct {
	Boards map[int32]*model.RankBoard //各排行榜类型对应的内存跳表实例映射
}
