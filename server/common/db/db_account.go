package db

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// AccountDoc 账号占位文档（db_account）
type AccountDoc struct {
	Account    string `bson:"_id"`
	GameNodeID int32  `bson:"game_node_id"`
	PlayerID   int64  `bson:"player_id"`
	LoginAt    int64  `bson:"login_at"`
}

// AccountRepository 账号集合数据访问层
type AccountRepository struct {
	mongoService *MongoService
}

// NewAccountRepository 创建账号数据访问层
func NewAccountRepository(mongoService *MongoService) *AccountRepository {
	return &AccountRepository{mongoService: mongoService}
}

func (accountRepo *AccountRepository) collection() *mongo.Collection {
	return accountRepo.mongoService.Collection(CollectionAccount)
}

// FindByAccount 按账号主键查询文档
func (accountRepo *AccountRepository) FindByAccount(ctx context.Context, account string) (*AccountDoc, error) {
	var accountDoc AccountDoc
	err := accountRepo.collection().FindOne(ctx, bson.M{"_id": account}).Decode(&accountDoc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find account %s failed: %w", account, err)
	}
	return &accountDoc, nil
}

// ClaimAccount 原子占位或抢占空闲账号
// 返回 (accountDoc, claimed, err)：
// - claimed == true：本节点原子占位成功，accountDoc 为最新文档；
// - claimed == false：账号已被其他节点占用，accountDoc 为当前占用文档（包含旧 game_node_id 与 login_at）。
func (accountRepo *AccountRepository) ClaimAccount(
	ctx context.Context,
	account string,
	gameNodeID int32,
	nowMillis int64,
) (*AccountDoc, bool, error) {
	// 1. 尝试原子抢占已存在且空闲（game_node_id == 0）的账号记录
	var updatedDoc AccountDoc
	findOptions := options.FindOneAndUpdate().SetReturnDocument(options.After)
	err := accountRepo.collection().FindOneAndUpdate(
		ctx,
		bson.M{"_id": account, "game_node_id": int32(0)},
		bson.M{"$set": bson.M{
			"game_node_id": gameNodeID,
			"login_at":     nowMillis,
		}},
		findOptions,
	).Decode(&updatedDoc)
	if err == nil {
		return &updatedDoc, true, nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, false, fmt.Errorf("claim existing account %s failed: %w", account, err)
	}

	// 2. 若文档不存在则尝试原子插入新账号占位
	newAccountDoc := &AccountDoc{
		Account:    account,
		GameNodeID: gameNodeID,
		PlayerID:   0,
		LoginAt:    nowMillis,
	}
	if _, insertErr := accountRepo.collection().InsertOne(ctx, newAccountDoc); insertErr == nil {
		return newAccountDoc, true, nil
	} else if !mongo.IsDuplicateKeyError(insertErr) {
		return nil, false, fmt.Errorf("insert account %s failed: %w", account, insertErr)
	}

	// 3. 主键冲突说明文档存在且 game_node_id != 0，读取最新占用信息供跨服互踢使用
	existingDoc, findErr := accountRepo.FindByAccount(ctx, account)
	if findErr != nil {
		return nil, false, findErr
	}
	return existingDoc, false, nil
}

// ClearStaleAccount 原子清理失联节点的过期占位（CAS 校验 game_node_id 与 login_at）
func (accountRepo *AccountRepository) ClearStaleAccount(
	ctx context.Context,
	account string,
	expectedNodeID int32,
	expectedLoginAt int64,
) (bool, error) {
	updateResult, err := accountRepo.collection().UpdateOne(
		ctx,
		bson.M{
			"_id":          account,
			"game_node_id": expectedNodeID,
			"login_at":     expectedLoginAt,
		},
		bson.M{
			"$set": bson.M{"game_node_id": int32(0)},
		},
	)
	if err != nil {
		return false, fmt.Errorf("clear stale account %s failed: %w", account, err)
	}
	return updateResult.ModifiedCount > 0, nil
}

// ReleaseAccount 仅当占位仍属于本 Game 节点时释放占位
func (accountRepo *AccountRepository) ReleaseAccount(ctx context.Context, account string, gameNodeID int32) error {
	_, err := accountRepo.collection().UpdateOne(
		ctx,
		bson.M{"_id": account, "game_node_id": gameNodeID},
		bson.M{"$set": bson.M{"game_node_id": int32(0)}},
	)
	if err != nil {
		return fmt.Errorf("release account %s failed: %w", account, err)
	}
	return nil
}

// BindPlayerID 记录账号绑定的 1 服角色ID
func (accountRepo *AccountRepository) BindPlayerID(ctx context.Context, account string, playerID int64) error {
	_, err := accountRepo.collection().UpdateOne(
		ctx,
		bson.M{"_id": account},
		bson.M{"$set": bson.M{"player_id": playerID}},
	)
	if err != nil {
		return fmt.Errorf("bind playerId %d to account %s failed: %w", playerID, account, err)
	}
	return nil
}
