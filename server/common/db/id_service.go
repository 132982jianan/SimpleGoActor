package db

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	seqKeyPlayerID = "player_id"
	seqKeyRoomID   = "room_id"

	playerIDBase int64 = 10000
	roomIDBase   int64 = 100000
)

type idSeqDoc struct {
	Key string `bson:"_id"`
	Seq int64  `bson:"seq"`
}

// IDService 基于 MongoDB db_id_seq 集合的原子自增 ID 分配服务
type IDService struct {
	mongoService *MongoService
}

// NewIDService 创建原子自增 ID 服务
func NewIDService(mongoService *MongoService) *IDService {
	return &IDService{mongoService: mongoService}
}

func (idService *IDService) collection() *mongo.Collection {
	return idService.mongoService.Collection(CollectionIDSeq)
}

func (idService *IDService) nextSeq(ctx context.Context, seqKey string) (int64, error) {
	var seqDoc idSeqDoc
	findOptions := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)
	err := idService.collection().FindOneAndUpdate(
		ctx,
		bson.M{"_id": seqKey},
		bson.M{"$inc": bson.M{"seq": int64(1)}},
		findOptions,
	).Decode(&seqDoc)
	if err != nil {
		return 0, fmt.Errorf("allocate next sequence for %s failed: %w", seqKey, err)
	}
	return seqDoc.Seq, nil
}

// NextPlayerID 分配全局唯一玩家角色ID
func (idService *IDService) NextPlayerID(ctx context.Context) (int64, error) {
	seqValue, err := idService.nextSeq(ctx, seqKeyPlayerID)
	if err != nil {
		return 0, err
	}
	return playerIDBase + seqValue, nil
}

// NextRoomID 分配全局唯一五子棋对局房间ID
func (idService *IDService) NextRoomID(ctx context.Context) (int64, error) {
	seqValue, err := idService.nextSeq(ctx, seqKeyRoomID)
	if err != nil {
		return 0, err
	}
	return roomIDBase + seqValue, nil
}
