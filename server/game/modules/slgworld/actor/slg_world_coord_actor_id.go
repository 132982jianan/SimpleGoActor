package actor

import "fmt"

/*
大地图全局协调单例 ID
*/
type SlgWorldCoordActorID struct {
	ServerID int32 //游戏服业务服号（1~5 或 1001）
}

/*
功能: String 返回当前标识或对象的可读字符串表示
*/
func (slgWorldCoordActorID SlgWorldCoordActorID) String() string {
	return fmt.Sprintf("SlgWorldCoordActor(s%d)", slgWorldCoordActorID.ServerID)
}
