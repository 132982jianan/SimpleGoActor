package actor

import "fmt"

/*
空间分块 Actor 唯一标识 (ServerID, RX: 0..5, RY: 0..5)
*/
type SlgRegionActorID struct {
	ServerID int32 //游戏服业务服号（1~5 或 1001）
	RX       int32 //大地图 Region 网格 X 坐标（0~5）
	RY       int32 //大地图 Region 网格 Y 坐标（0~5）
}

/*
功能: String 返回当前标识或对象的可读字符串表示
*/
func (slgRegionActorID SlgRegionActorID) String() string {
	return fmt.Sprintf("SlgRegionActor(s%d:%d,%d)", slgRegionActorID.ServerID, slgRegionActorID.RX, slgRegionActorID.RY)
}
