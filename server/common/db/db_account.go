package db

// DbAccount 账号持久化文档（集合名：db_account），用于 Game 跨服原子占位与互踢
type DbAccount struct {
	Account    string `bson:"_id"`
	GameNodeID int32  `bson:"game_node_id"`
	PlayerID   int64  `bson:"player_id"`
	LoginAt    int64  `bson:"login_at"`
}
