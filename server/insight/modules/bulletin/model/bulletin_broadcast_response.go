package model

/*
滚屏公告手动立即播报回执
*/
type BulletinBroadcastResponse struct {
	BulletinID    int64 `json:"bulletinId"`    //公告 ID
	TargetServers int32 `json:"targetServers"` //本次推送覆盖的在线游戏服数量
}
