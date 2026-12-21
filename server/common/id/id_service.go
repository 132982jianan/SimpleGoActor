package id

import (
	"fmt"
	"sync/atomic"

	"go.mongodb.org/mongo-driver/v2/bson"

	"simplegoactor/server/common/mongo"
)

const (
	seqKeyPlayerID   = "player_id"
	seqKeyAllianceID = "alliance_id"
	seqKeyMapObjID   = "map_obj_id"
	seqKeyTroopID    = "troop_id"
	seqKeyBattleID   = "battle_id"
	seqKeyRallyID    = "rally_id"
	seqKeyMailID     = "mail_id"

	playerIDBase   int64 = 10000
	allianceIDBase int64 = 20000
	mapObjIDBase   int64 = 100000
	troopIDBase    int64 = 500000
	battleIDBase   int64 = 700000
	rallyIDBase    int64 = 800000
	mailIDBase     int64 = 900000
)

/*
基于全局库 simplegoactor_global.db_id_seq 的原子自增 ID 分配服务 在无 MongoDB 的纯单元测试环境下自动降级为进程内原子递增发号。
*/
type IDService struct {
	memFallback atomic.Int64 //纯单测无 MongoDB 环境下的内存降级存储表
}

/*
功能: nextSeq 以原子自增方式生成单进程内唯一递增序列号
*/
func (idService *IDService) nextSeq(seqKey string) (int64, error) {
	if mongo.Db.DbIdSeq == nil {
		return idService.memFallback.Add(1), nil
	}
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

/*
功能: NextPlayerID 分配全局唯一玩家角色 ID
*/
func (idService *IDService) NextPlayerID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyPlayerID)
	if err != nil {
		return 0, err
	}
	return playerIDBase + seqValue, nil
}

/*
功能: NextAllianceID 分配全局唯一联盟 ID
*/
func (idService *IDService) NextAllianceID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyAllianceID)
	if err != nil {
		return 0, err
	}
	return allianceIDBase + seqValue, nil
}

/*
功能: NextMapObjID 分配全局唯一大地图静态实体 ID
*/
func (idService *IDService) NextMapObjID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyMapObjID)
	if err != nil {
		return 0, err
	}
	return mapObjIDBase + seqValue, nil
}

/*
功能: NextTroopID 分配全局唯一在外部队 ID
*/
func (idService *IDService) NextTroopID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyTroopID)
	if err != nil {
		return 0, err
	}
	return troopIDBase + seqValue, nil
}

/*
功能: NextBattleID 分配全局唯一实时战斗 ID
*/
func (idService *IDService) NextBattleID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyBattleID)
	if err != nil {
		return 0, err
	}
	return battleIDBase + seqValue, nil
}

/*
功能: NextRallyID 分配全局唯一联盟集结 ID
*/
func (idService *IDService) NextRallyID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyRallyID)
	if err != nil {
		return 0, err
	}
	return rallyIDBase + seqValue, nil
}

/*
功能: NextMailID 分配全局唯一邮件 ID
*/
func (idService *IDService) NextMailID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyMailID)
	if err != nil {
		return 0, err
	}
	return mailIDBase + seqValue, nil
}
