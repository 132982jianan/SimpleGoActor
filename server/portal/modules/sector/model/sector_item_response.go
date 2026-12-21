package model

/*
Portal 选服列表接口返回的单区服状态与直连网关视图
*/
type SectorItemResponse struct {
	SectorID        int32  `json:"sectorId"`              //逻辑区服 ID（常规服 1~5）
	Name            string `json:"name"`                  //区服显示名称
	Status          int32  `json:"status"`                //区服状态码（1 正常）
	AllowMigrateIn  bool   `json:"allowMigrateIn"`        //是否允许外服玩家永久迁入本服
	RegisteredCount int32  `json:"registeredCount"`       //该区服累计注册玩家数
	Healthy         bool   `json:"healthy"`               //当前直连目标游戏服节点是否健康在线
	HasRole         bool   `json:"hasRole"`               //当前登录账号在该区服是否已有角色
	PlayerID        string `json:"playerId,omitempty"`    //玩家唯一 ID
	Nickname        string `json:"nickname,omitempty"`    //玩家角色昵称
	CastleLevel     int32  `json:"castleLevel,omitempty"` //主城建筑等级
	Power           int64  `json:"power,omitempty"`       //角色综合战力数值
	CurrentServerID int32  `json:"currentServerId"`       //玩家当前所在活跃游戏服 ID（含 KvK 1001）
	InKvk           bool   `json:"inKvk"`                 //玩家当前是否身处 KvK 跨服战场
	ConnectWsURL    string `json:"connectWsUrl"`          //客户端直连目标游戏服 WebSocket 地址
}
