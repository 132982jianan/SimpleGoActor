package actor

/*
KvK 跨服排行榜单例 ID
*/
type CrossRankActorID struct{}

/*
功能: String 返回当前标识或对象的可读字符串表示
*/
func (CrossRankActorID) String() string { return "CrossRankActor" }
