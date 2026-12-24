package model

/*
跨服玩家查询单条详情摘要（经 global.db_account 路由 + rpc.CallGame 实时拉取）
*/
type PlayerSummaryItem struct {
	PlayerID        int64           `json:"playerId"`        //玩家唯一 ID
	Account         string          `json:"account"`         //所属账号名
	Nickname        string          `json:"nickname"`        //角色昵称
	HomeSectorID    int32           `json:"homeSectorId"`    //常驻归属服号
	CurrentServerID int32           `json:"currentServerId"` //当前活跃所在服号（含 KvK 1001）
	InCrossServer   int32           `json:"inCrossServer"`   //是否身处跨服（0=本服，1001=KvK）
	Online          bool            `json:"online"`          //当前是否在线
	CastleLevel     int32           `json:"castleLevel"`     //主城等级
	Power           int64           `json:"power"`           //综合战力
	AllianceID      int64           `json:"allianceId"`      //所属联盟 ID
	AllianceTag     string          `json:"allianceTag"`     //所属联盟简称
	CityX           int32           `json:"cityX"`           //主城大地图 X 坐标
	CityY           int32           `json:"cityY"`           //主城大地图 Y 坐标
	Stamina         int32           `json:"stamina"`         //当前体力值
	UpdatedAt       int64           `json:"updatedAt"`       //最近更新时间戳（毫秒）
	Items           map[int32]int64 `json:"items"`           //道具与资源快照
	IdleTroops      map[int32]int32 `json:"idleTroops"`      //城内待命兵力快照
}
