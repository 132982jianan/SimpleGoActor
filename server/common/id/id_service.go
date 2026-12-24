package id

import (
	"fmt"
	"sync/atomic"

	"simplegoactor/server/common/db"
	"simplegoactor/server/common/mongo"
)

const (
	seqKeyPlayerID   = "player_id"   //玩家 ID 自增序列键名
	seqKeyAllianceID = "alliance_id" //联盟 ID 自增序列键名
	seqKeyMapObjID   = "map_obj_id"  //大地图静态对象 ID 自增序列键名
	seqKeyTroopID    = "troop_id"    //大地图行军部队 ID 自增序列键名
	seqKeyBattleID   = "battle_id"   //实时团战战局 ID 自增序列键名
	seqKeyRallyID    = "rally_id"    //联盟集结房间 ID 自增序列键名
	seqKeyMailID      = "mail_id"      //跨服邮件 ID 自增序列键名
	seqKeyAuditLogID  = "audit_log_id" //GM 审计日志 ID 自增序列键名
	seqKeyBulletinID  = "bulletin_id"  //GM 公告 ID 自增序列键名
	seqKeyBlockID     = "block_id"     //GM 封禁记录 ID 自增序列键名
	seqKeyWhitelistID  = "whitelist_id"   //GM 白名单 ID 自增序列键名
	seqKeyMailTaskID   = "mail_task_id"   //GM 邮件调度任务 ID 自增序列键名
	seqKeyCfgHistoryID = "cfg_history_id" //配置中心历史快照 ID 自增序列键名

	playerIDBase     int64 = 10000   //玩家 ID 起始偏移基数
	allianceIDBase   int64 = 20000   //联盟 ID 起始偏移基数
	mapObjIDBase     int64 = 100000  //大地图静态对象 ID 起始偏移基数
	troopIDBase      int64 = 500000  //大地图行军部队 ID 起始偏移基数
	battleIDBase     int64 = 700000  //实时团战战局 ID 起始偏移基数
	rallyIDBase      int64 = 800000  //联盟集结房间 ID 起始偏移基数
	mailIDBase       int64 = 900000  //跨服邮件 ID 起始偏移基数
	auditLogIDBase   int64 = 1000000 //GM 审计日志 ID 起始偏移基数
	bulletinIDBase   int64 = 2000000 //GM 公告 ID 起始偏移基数
	blockIDBase      int64 = 3000000 //GM 封禁记录 ID 起始偏移基数
	whitelistIDBase  int64 = 4000000 //GM 白名单 ID 起始偏移基数
	mailTaskIDBase   int64 = 5000000 //GM 邮件调度任务 ID 起始偏移基数
	cfgHistoryIDBase int64 = 6000000 //配置中心历史快照 ID 起始偏移基数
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
	// 1. 纯单元测试无 MongoDB 环境时降级使用进程内原子递增发号
	if mongo.Db.DbIdSeq == nil {
		return idService.memFallback.Add(1), nil
	}

	// 2. 通过 MongoDB FindOneAndUpdate 原子自增全局序列号并返回最新值
	dbIdSeqSchema := mongo.Schema[db.DbIdSeq]()
	dbIdSeq, err := mongo.Db.DbIdSeq.FindOneAndUpdate(
		mongo.Eq(dbIdSeqSchema, &dbIdSeqSchema.Key, seqKey),
		mongo.Inc(mongo.Assign(dbIdSeqSchema, &dbIdSeqSchema.Seq, 1)),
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

/*
功能: NextAuditLogID 分配全局唯一 GM 审计日志 ID
*/
func (idService *IDService) NextAuditLogID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyAuditLogID)
	if err != nil {
		return 0, err
	}
	return auditLogIDBase + seqValue, nil
}

/*
功能: NextBulletinID 分配全局唯一 GM 公告 ID
*/
func (idService *IDService) NextBulletinID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyBulletinID)
	if err != nil {
		return 0, err
	}
	return bulletinIDBase + seqValue, nil
}

/*
功能: NextBlockID 分配全局唯一 GM 封禁记录 ID
*/
func (idService *IDService) NextBlockID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyBlockID)
	if err != nil {
		return 0, err
	}
	return blockIDBase + seqValue, nil
}

/*
功能: NextWhitelistID 分配全局唯一 GM 白名单 ID
*/
func (idService *IDService) NextWhitelistID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyWhitelistID)
	if err != nil {
		return 0, err
	}
	return whitelistIDBase + seqValue, nil
}

/*
功能: NextMailTaskID 分配全局唯一 GM 邮件调度任务 ID
*/
func (idService *IDService) NextMailTaskID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyMailTaskID)
	if err != nil {
		return 0, err
	}
	return mailTaskIDBase + seqValue, nil
}

/*
功能: NextCfgHistoryID 分配全局唯一配置中心发布历史快照 ID
*/
func (idService *IDService) NextCfgHistoryID() (int64, error) {
	seqValue, err := idService.nextSeq(seqKeyCfgHistoryID)
	if err != nil {
		return 0, err
	}
	return cfgHistoryIDBase + seqValue, nil
}
