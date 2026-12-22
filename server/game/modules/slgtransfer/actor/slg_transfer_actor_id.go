package actor

import "fmt"

/*
本服同构切服票据管理 SlgTransferActor 唯一 ID（每 Game 进程唯一）
*/
type SlgTransferActorID struct {
	ServerID int32 //当前游戏服业务服号（1~5 或 1001）
}

/*
功能: String 返回当前标识或对象的可读字符串表示
*/
func (slgTransferActorID SlgTransferActorID) String() string {
	return fmt.Sprintf("SlgTransferActor(%d)", slgTransferActorID.ServerID)
}
