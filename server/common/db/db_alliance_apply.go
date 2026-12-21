package db

/*
入盟申请文档（位于 simplegoactor_alliance.db_alliance_apply）
*/
type DbAllianceApply struct {
	ID         string `bson:"_id" json:"id"`                 // allianceId:playerId
	AllianceID int64  `bson:"alliance_id" json:"allianceId"` //联盟唯一 ID
	PlayerID   int64  `bson:"player_id" json:"playerId"`     //玩家唯一 ID
	Nickname   string `bson:"nickname" json:"nickname"`      //玩家角色昵称
	Power      int64  `bson:"power" json:"power"`            //综合战力数值
	Message    string `bson:"message" json:"message"`        //入盟申请附言或提示消息
	AppliedAt  int64  `bson:"applied_at" json:"appliedAt"`   //提交入盟申请时间戳（毫秒）
}
