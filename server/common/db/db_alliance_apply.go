package db

/*
入盟申请文档（位于 simplegoactor_alliance.db_alliance_apply）
*/
type DbAllianceApply struct {
	ID         string `bson:"_id"` // allianceId:playerId
	AllianceID int64               //联盟唯一 ID
	PlayerID   int64               //玩家唯一 ID
	Nickname   string              //玩家角色昵称
	Power      int64               //综合战力数值
	Message    string              //入盟申请附言或提示消息
	AppliedAt  int64               //提交入盟申请时间戳（毫秒）
}
