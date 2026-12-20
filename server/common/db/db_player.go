package db

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// PlayerDoc 玩家主档文档（db_player）
type PlayerDoc struct {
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

// PlayerRepository 玩家主档集合数据访问层
type PlayerRepository struct {
	mongoService *MongoService
}

// NewPlayerRepository 创建玩家主档数据访问层
func NewPlayerRepository(mongoService *MongoService) *PlayerRepository {
	return &PlayerRepository{mongoService: mongoService}
}

func (playerRepo *PlayerRepository) collection() *mongo.Collection {
	return playerRepo.mongoService.Collection(CollectionPlayer)
}

// FindByPlayerID 根据角色ID查询玩家主档
func (playerRepo *PlayerRepository) FindByPlayerID(ctx context.Context, playerID int64) (*PlayerDoc, error) {
	var playerDoc PlayerDoc
	err := playerRepo.collection().FindOne(ctx, bson.M{"_id": playerID}).Decode(&playerDoc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find player %d failed: %w", playerID, err)
	}
	return &playerDoc, nil
}

// FindByAccountAndSector 根据账号与区服查询玩家主档
func (playerRepo *PlayerRepository) FindByAccountAndSector(ctx context.Context, account string, sectorID int32) (*PlayerDoc, error) {
	var playerDoc PlayerDoc
	err := playerRepo.collection().FindOne(ctx, bson.M{"account": account, "sector_id": sectorID}).Decode(&playerDoc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find player by account %s sector %d failed: %w", account, sectorID, err)
	}
	return &playerDoc, nil
}

// InsertPlayer 首次建档立即插入玩家主档
func (playerRepo *PlayerRepository) InsertPlayer(ctx context.Context, playerDoc *PlayerDoc) error {
	if _, err := playerRepo.collection().InsertOne(ctx, playerDoc); err != nil {
		return fmt.Errorf("insert player %d failed: %w", playerDoc.PlayerID, err)
	}
	return nil
}

// SavePlayer 保存玩家主档全量状态
func (playerRepo *PlayerRepository) SavePlayer(ctx context.Context, playerDoc *PlayerDoc) error {
	replaceOptions := options.Replace().SetUpsert(true)
	if _, err := playerRepo.collection().ReplaceOne(ctx, bson.M{"_id": playerDoc.PlayerID}, playerDoc, replaceOptions); err != nil {
		return fmt.Errorf("save player %d failed: %w", playerDoc.PlayerID, err)
	}
	return nil
}

// OfflineSettlePlayer 离线玩家终局结算原子落库（使用 MongoDB 5.0 聚合管道更新保证积分最低为 0）
// resultType: 1=胜, 2=负, 3=平
func (playerRepo *PlayerRepository) OfflineSettlePlayer(
	ctx context.Context,
	playerID int64,
	scoreDelta int32,
	resultType int32,
	nowMillis int64,
) error {
	var winIncrement, loseIncrement, drawIncrement int32
	switch resultType {
	case 1:
		winIncrement = 1
	case 2:
		loseIncrement = 1
	case 3:
		drawIncrement = 1
	}

	updatePipeline := mongo.Pipeline{
		{{Key: "$set", Value: bson.D{
			{Key: "score", Value: bson.D{{Key: "$max", Value: bson.A{
				int32(0),
				bson.D{{Key: "$add", Value: bson.A{"$score", scoreDelta}}},
			}}}},
			{Key: "win_count", Value: bson.D{{Key: "$add", Value: bson.A{"$win_count", winIncrement}}}},
			{Key: "lose_count", Value: bson.D{{Key: "$add", Value: bson.A{"$lose_count", loseIncrement}}}},
			{Key: "draw_count", Value: bson.D{{Key: "$add", Value: bson.A{"$draw_count", drawIncrement}}}},
			{Key: "updated_at", Value: nowMillis},
		}}},
	}

	if _, err := playerRepo.collection().UpdateOne(ctx, bson.M{"_id": playerID}, updatePipeline); err != nil {
		return fmt.Errorf("offline settle player %d failed: %w", playerID, err)
	}
	return nil
}
