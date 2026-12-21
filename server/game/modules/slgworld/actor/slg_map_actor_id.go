package actor

import "fmt"

/*
游戏服大地图唯一权威 SlgMapActor 唯一标识（每服 1 个常驻大地图实例）
*/
type SlgMapActorID struct {
	ServerID int32 //当前游戏服业务服号（1~5 常规服或 1001 KvK 战场服）
}

/*
功能: String 返回 SlgMapActor 的全局唯一字符串路由键
*/
func (slgMapActorID SlgMapActorID) String() string {
	return fmt.Sprintf("slg_map:%d", slgMapActorID.ServerID)
}
