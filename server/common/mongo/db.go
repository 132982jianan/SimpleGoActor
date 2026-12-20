package mongo

import (
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"

	"simplegoactor/server/common/db"
)

const (
	// CollectionAccount 账号占位集合名
	CollectionAccount = "db_account"
	// CollectionPlayer 玩家主档集合名
	CollectionPlayer = "db_player"
	// CollectionIDSeq 原子自增ID集合名
	CollectionIDSeq = "db_id_seq"
)

// DbRegistry 全局 MongoDB 集合统一注册入口（对齐 Kotlin / Java 版 Db）
type DbRegistry struct {
	DbAccount *DbCollection[string, db.DbAccount]
	DbPlayer  *DbCollection[int64, db.DbPlayer]
	DbIdSeq   *DbCollection[string, db.DbIdSeq]
}

// Db 全局 MongoDB 集合单例，在 MongoService.Init 阶段完成初始化
var Db = &DbRegistry{}

func initCollections(database *mongodriver.Database) error {
	Db.DbAccount = NewDbCollection[string, db.DbAccount](database, CollectionAccount)
	Db.DbPlayer = NewDbCollection[int64, db.DbPlayer](database, CollectionPlayer)
	Db.DbIdSeq = NewDbCollection[string, db.DbIdSeq](database, CollectionIDSeq)

	if err := Db.DbPlayer.CreateUniqueIndex("uniq_account_sector", bson.D{
		{Key: "account", Value: 1},
		{Key: "sector_id", Value: 1},
	}); err != nil {
		return fmt.Errorf("ensure mongodb indexes failed: %w", err)
	}
	return nil
}
