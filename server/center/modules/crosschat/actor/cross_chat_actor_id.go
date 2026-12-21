package actor

/*
跨服聊天单例 ID
*/
type CrossChatActorID struct{}

/*
功能: String 返回当前标识或对象的可读字符串表示
*/
func (CrossChatActorID) String() string { return "CrossChatActor" }
