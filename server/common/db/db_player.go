package db

// DbPlayer 玩家主档持久化文档（集合名：db_player），由 Game PlayerActor 串行维护资产与战绩
type DbPlayer struct {
	PlayerID     int64  `bson:"_id"`
	Account      string `bson:"account"`
	SectorID     int32  `bson:"sector_id"`
	Nickname     string `bson:"nickname"`
	Beans        int64  `bson:"beans"`
	Score        int32  `bson:"score"`
	WinCount     int32  `bson:"win_count"`
	LoseCount    int32  `bson:"lose_count"`
	DrawCount    int32  `bson:"draw_count"`
	LastClaimDay string `bson:"last_claim_day"`
	CreatedAt    int64  `bson:"created_at"`
	UpdatedAt    int64  `bson:"updated_at"`
}
