package db

/*
联盟成员关系文档（位于 simplegoactor_alliance.db_alliance_member）
*/
type DbAllianceMember struct {
	PlayerID        int64  `bson:"_id" json:"playerId"`                      //玩家唯一 ID
	AllianceID      int64  `bson:"alliance_id" json:"allianceId"`            //联盟唯一 ID
	SectorID        int32  `bson:"sector_id" json:"sectorId"`                //逻辑区服 ID（常规服 1~5）
	Nickname        string `bson:"nickname" json:"nickname"`                 //玩家角色昵称
	Rank            int32  `bson:"rank" json:"rank"`                         // 1..5（5=盟主）
	OfficialType    int32  `bson:"official_type" json:"officialType"`        //联盟官员职位编号（0=普通，1~4=官员）
	Power           int64  `bson:"power" json:"power"`                       //综合战力数值
	DonatePoints    int64  `bson:"donate_points" json:"donatePoints"`        //成员累计联盟科技捐献积分
	CurrentServerID int32  `bson:"current_server_id" json:"currentServerId"` //玩家当前所在活跃游戏服 ID（含 KvK 1001）
	JoinedAt        int64  `bson:"joined_at" json:"joinedAt"`                //加入联盟时间戳（毫秒）
}
