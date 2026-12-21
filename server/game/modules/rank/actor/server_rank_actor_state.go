package actor

/*
本服三榜（个人战力/击杀/联盟战力）内存状态
*/
type ServerRankActorState struct {
	Loaded bool                      //Actor 内存状态是否已从持久化库懒加载完成
	Boards map[int32]*LocalRankBoard //各排行榜类型对应的内存跳表实例映射
}
