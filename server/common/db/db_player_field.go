package db

import playersub "simplegoactor/server/common/db/subdoc/player"

/*
DbPlayer 强类型查询与更新字段集合
*/
type DbPlayerFields struct {
	PlayerID        Field[DbPlayer, int64]                   //玩家唯一 ID（主键 _id）
	Account         Field[DbPlayer, string]                  //玩家登录账号名
	Nickname        Field[DbPlayer, string]                  //玩家角色昵称
	HomeSectorID    Field[DbPlayer, int32]                   //玩家归属常驻区服 ID
	CurrentServerID Field[DbPlayer, int32]                   //玩家当前所在活跃游戏服 ID
	InCrossServer   Field[DbPlayer, int32]                   //跨服战场状态（0=本服，1001=KvK）
	AllianceID      Field[DbPlayer, int64]                   //联盟唯一 ID
	AllianceTag     Field[DbPlayer, string]                  //联盟简称标签
	SlgCityObjID    Field[DbPlayer, int64]                   //玩家主城大地图实体 ID
	SlgCityX        Field[DbPlayer, int32]                   //玩家主城大地图 X 坐标
	SlgCityY        Field[DbPlayer, int32]                   //玩家主城大地图 Y 坐标
	CrossCityObjID  Field[DbPlayer, int64]                   //跨服主城大地图实体 ID
	CrossCityX      Field[DbPlayer, int32]                   //跨服主城大地图 X 坐标
	CrossCityY      Field[DbPlayer, int32]                   //跨服主城大地图 Y 坐标
	LastMigrateAtMs Field[DbPlayer, int64]                   //上次永久迁服时间戳（毫秒）
	Items           Field[DbPlayer, map[int32]int64]         //玩家背包道具数量映射
	SlgData         Field[DbPlayer, playersub.SlgPlayerData] //玩家 SLG 内城与养成数据
	CreatedAt       Field[DbPlayer, int64]                   //记录创建时间戳（毫秒）
	UpdatedAt       Field[DbPlayer, int64]                   //记录最近更新时间戳（毫秒）
}

// DbPlayerField DbPlayer 强类型字段单例
var DbPlayerField = DbPlayerFields{
	PlayerID:        Field[DbPlayer, int64]{Name: "_id"},
	Account:         Field[DbPlayer, string]{Name: "Account"},
	Nickname:        Field[DbPlayer, string]{Name: "Nickname"},
	HomeSectorID:    Field[DbPlayer, int32]{Name: "HomeSectorID"},
	CurrentServerID: Field[DbPlayer, int32]{Name: "CurrentServerID"},
	InCrossServer:   Field[DbPlayer, int32]{Name: "InCrossServer"},
	AllianceID:      Field[DbPlayer, int64]{Name: "AllianceID"},
	AllianceTag:     Field[DbPlayer, string]{Name: "AllianceTag"},
	SlgCityObjID:    Field[DbPlayer, int64]{Name: "SlgCityObjID"},
	SlgCityX:        Field[DbPlayer, int32]{Name: "SlgCityX"},
	SlgCityY:        Field[DbPlayer, int32]{Name: "SlgCityY"},
	CrossCityObjID:  Field[DbPlayer, int64]{Name: "CrossCityObjID"},
	CrossCityX:      Field[DbPlayer, int32]{Name: "CrossCityX"},
	CrossCityY:      Field[DbPlayer, int32]{Name: "CrossCityY"},
	LastMigrateAtMs: Field[DbPlayer, int64]{Name: "LastMigrateAtMs"},
	Items:           Field[DbPlayer, map[int32]int64]{Name: "Items"},
	SlgData:         Field[DbPlayer, playersub.SlgPlayerData]{Name: "SlgData"},
	CreatedAt:       Field[DbPlayer, int64]{Name: "CreatedAt"},
	UpdatedAt:       Field[DbPlayer, int64]{Name: "UpdatedAt"},
}
