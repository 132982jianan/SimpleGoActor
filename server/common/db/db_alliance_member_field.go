package db

/*
DbAllianceMember 强类型查询与更新字段集合
*/
type DbAllianceMemberFields struct {
	PlayerID        Field[DbAllianceMember, int64]  //玩家唯一 ID（主键 _id）
	AllianceID      Field[DbAllianceMember, int64]  //联盟唯一 ID
	SectorID        Field[DbAllianceMember, int32]  //逻辑区服 ID
	Nickname        Field[DbAllianceMember, string] //玩家角色昵称
	Rank            Field[DbAllianceMember, int32]  //联盟职级（1..5）
	OfficialType    Field[DbAllianceMember, int32]  //联盟官员职位编号
	Power           Field[DbAllianceMember, int64]  //综合战力数值
	DonatePoints    Field[DbAllianceMember, int64]  //累计捐献积分
	CurrentServerID Field[DbAllianceMember, int32]  //玩家当前所在活跃游戏服 ID
	JoinedAt        Field[DbAllianceMember, int64]  //加入联盟时间戳（毫秒）
}

// DbAllianceMemberField DbAllianceMember 强类型字段单例
var DbAllianceMemberField = DbAllianceMemberFields{
	PlayerID:        Field[DbAllianceMember, int64]{Name: "_id"},
	AllianceID:      Field[DbAllianceMember, int64]{Name: "AllianceID"},
	SectorID:        Field[DbAllianceMember, int32]{Name: "SectorID"},
	Nickname:        Field[DbAllianceMember, string]{Name: "Nickname"},
	Rank:            Field[DbAllianceMember, int32]{Name: "Rank"},
	OfficialType:    Field[DbAllianceMember, int32]{Name: "OfficialType"},
	Power:           Field[DbAllianceMember, int64]{Name: "Power"},
	DonatePoints:    Field[DbAllianceMember, int64]{Name: "DonatePoints"},
	CurrentServerID: Field[DbAllianceMember, int32]{Name: "CurrentServerID"},
	JoinedAt:        Field[DbAllianceMember, int64]{Name: "JoinedAt"},
}
