package db

import playersub "simplegoactor/server/common/db/subdoc/player"

/*
玩家主档持久化文档（位于 simplegoactor_s<serverId>.db_player，一服一库独占）
*/
type DbPlayer struct {
	PlayerID        int64 `bson:"_id"`      //玩家唯一 ID
	Account         string                  //玩家登录账号名
	Nickname        string                  //玩家角色昵称
	HomeSectorID    int32                   //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	CurrentServerID int32                   //玩家当前所在活跃游戏服 ID（含 KvK 1001）
	InCrossServer   int32                   // 0=在本服，1001=身处 KvK 战场
	AllianceID      int64                   //联盟唯一 ID
	AllianceTag     string                  //联盟简称标签（如 KNT）
	SlgCityObjID    int64                   //玩家主城在大地图的实体 ID
	SlgCityX        int32                   //玩家主城大地图 X 瓦片坐标
	SlgCityY        int32                   //玩家主城大地图 Y 瓦片坐标
	CrossCityObjID  int64                   //跨服主城在大地图的实体 ID
	CrossCityX      int32                   //跨服主城大地图 X 瓦片坐标
	CrossCityY      int32                   //跨服主城大地图 Y 瓦片坐标
	LastMigrateAtMs int64                   //玩家上次永久迁服时间戳（毫秒，用于冷却校验）
	Items           map[int32]int64         //玩家背包道具数量映射表（道具 ID -> 数量）
	SlgData         playersub.SlgPlayerData //玩家全部 SLG 内城、兵营、科技、英雄与城池扩展数据
	CreatedAt       int64                   //记录创建时间戳（毫秒）
	UpdatedAt       int64                   //记录最近更新时间戳（毫秒）
}
