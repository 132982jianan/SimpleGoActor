package model

/*
区服运维状态展示条目
*/
type SectorAdminItem struct {
	SectorID        int32  `json:"sectorId"`        //逻辑区服 ID（1~5）
	Name            string `json:"name"`            //区服名称
	Status          int32  `json:"status"`          //区服状态（1=流畅 2=繁忙 3=维护）
	AllowMigrateIn  bool   `json:"allowMigrateIn"`  //是否允许永久迁入
	OpenAtMillis    int64  `json:"openAtMillis"`    //开服时间戳（毫秒）
	RegisteredCount int32  `json:"registeredCount"` //累计注册人数
	OnlinePlayers   int32  `json:"onlinePlayers"`   //当前在线人数
	NodeHealthy     bool   `json:"nodeHealthy"`     //对应游戏服节点是否在线
	WsURL           string `json:"wsUrl"`           //对外 WebSocket 地址
}
