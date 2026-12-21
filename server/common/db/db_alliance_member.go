package db

/*
联盟成员关系文档（位于 simplegoactor_alliance.db_alliance_member）
*/
type DbAllianceMember struct {
	PlayerID        int64 `bson:"_id"` //玩家唯一 ID
	AllianceID      int64              //联盟唯一 ID
	SectorID        int32              //逻辑区服 ID（常规服 1~5）
	Nickname        string             //玩家角色昵称
	Rank            int32              // 1..5（5=盟主）
	OfficialType    int32              //联盟官员职位编号（0=普通，1~4=官员）
	Power           int64              //综合战力数值
	DonatePoints    int64              //成员累计联盟科技捐献积分
	CurrentServerID int32              //玩家当前所在活跃游戏服 ID（含 KvK 1001）
	JoinedAt        int64              //加入联盟时间戳（毫秒）
}
