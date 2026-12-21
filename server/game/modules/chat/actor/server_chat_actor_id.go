package actor

import "fmt"

/*
本服世界聊天单例 ID
*/
type ServerChatActorID struct {
	ServerID int32 //游戏服业务服号（1~5 或 1001）
}

/*
功能: String 返回当前标识或对象的可读字符串表示
*/
func (serverChatActorID ServerChatActorID) String() string {
	return fmt.Sprintf("ServerChatActor(%d)", serverChatActorID.ServerID)
}
