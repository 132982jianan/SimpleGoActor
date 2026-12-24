package model

/*
白名单账号名下角色简要摘要
*/
type WhitelistRoleBrief struct {
	PlayerID        int64  `json:"playerId"`        //玩家 ID
	Nickname        string `json:"nickname"`        //角色昵称
	HomeSectorID    int32  `json:"homeSectorId"`    //归属区服 ID
	CurrentServerID int32  `json:"currentServerId"` //当前所在服 ID
	CastleLevel     int32  `json:"castleLevel"`     //主城等级
}
