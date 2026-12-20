package id

import (
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"

	"simplegoactor/server/common/mongo"
)

const (
	seqKeyPlayerID = "player_id"
	seqKeyRoomID   = "room_id"

	playerIDBase int64 = 10000
	roomIDBase   int64 = 100000
)

// IDService 基于 MongoDB db_id_seq 集合的原子自增 ID 分配服务（对齐 Kotlin / Java 版 IdService）
type IDService struct{}

// NewIDService 创建原子自增 ID 服务
func NewIDService() *IDService {
	return &IDService{}
}

func (idService *IDService) nextSeq(seqKey string) (int64, error) {
	dbIdSeq, err := mongo.Db.DbIdSeq.FindOneAndUpdate(
		bson.M{"_id": seqKey},
		bson.M{"$inc": bson.M{"seq": int64(1)}},
		true,
	)
	if err != nil {
		return 0, fmt.Errorf("allocate next sequence for %s failed: %w", seqKey, err)
	}
	return dbIdSeq.Seq, nil
}

// NextPlayerID 分配全局唯一玩家角色ID
func (idService *IDService) NextPlayerID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyPlayerID)
	if err != nil {
		return 0, err
	}
	return playerIDBase + seqValue, nil
}

// NextRoomID 分配全局唯一五子棋对局房间ID
func (idService *IDService) NextRoomID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyRoomID)
	if err != nil {
		return 0, err
	}
	return roomIDBase + seqValue, nil
}
