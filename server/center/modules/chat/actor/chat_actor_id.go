package actor

/*
Center 节点聊天单例 Actor 标识
*/
type ChatActorID struct{}

/*
功能: String 返回当前标识的可读字符串表示
*/
func (ChatActorID) String() string { return "ChatActor" }
