package actor

/*
Center 节点排行榜单例 Actor 标识
*/
type RankActorID struct{}

/*
功能: String 返回当前标识的可读字符串表示
*/
func (RankActorID) String() string { return "RankActor" }
