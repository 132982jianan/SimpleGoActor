package mongo

import (
	"fmt"

	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"

	"simplegoactor/server/common/db"
	"simplegoactor/server/common/etcd"
)

const (
	// 全局库 simplegoactor_global 集合名
	CollectionSector      = "db_sector"       //区服元数据与注册人数集合
	CollectionAccount     = "db_account"      //全局账号、多服角色索引与在线路由集合
	CollectionIDSeq       = "db_id_seq"       //全局分布式原子发号器序列集合
	CollectionKvkState    = "db_kvk_state"    //KvK 跨服赛季五阶段状态集合
	CollectionMail        = "db_mail"         //跨服全局战报、侦查与系统邮件集合
	CollectionGlobalClock = "db_global_clock" //全集群分布式逻辑时钟偏移量持久化集合
	CollectionGmBulletin  = "db_gm_bulletin"  //登录公告与滚屏公告全局配置集合
	CollectionGmBlock     = "db_gm_block"     //账号/角色/IP 封禁与禁言全局集合
	CollectionGmWhitelist = "db_gm_whitelist" //维护期放行白名单全局集合

	// 联盟独立库 simplegoactor_alliance 集合名
	CollectionAlliance       = "db_alliance"        //联盟主档、科技等级与领地配额集合
	CollectionAllianceMember = "db_alliance_member" //联盟成员职级、当前所在服与战力集合
	CollectionAllianceApply  = "db_alliance_apply"  //入盟待审批申请记录集合
	CollectionAllianceHelp   = "db_alliance_help"   //联盟互助队列记录集合
	CollectionAllianceLog    = "db_alliance_log"    //联盟成员变动与事件日志集合

	// 单服独占库 simplegoactor_s<serverId> 集合名
	CollectionPlayer    = "db_player"      //单服玩家完整角色与内城养成主档集合
	CollectionSlgMapObj = "db_slg_map_obj" //单服大地图城池、矿点、野怪与奇观集合
	CollectionSlgTroop  = "db_slg_troop"   //单服大地图在途行军与驻守部队集合
	CollectionSlgRank   = "db_slg_rank"    //单服内存跳表排行榜持久化快照集合

	// 运维后台独占库 simplegoactor_insight 集合名
	CollectionGmUser         = "db_gm_user"          //GM 后台账号主档集合
	CollectionGmSession      = "db_gm_session"       //GM 后台在线会话吊销表集合
	CollectionGmOperationLog = "db_gm_operation_log" //GM 后台关键操作审计日志集合
	CollectionGmMailTask     = "db_gm_mail_task"     //GM 定时/定向/全服系统邮件调度任务集合
	CollectionCfgNamespace   = "db_cfg_namespace"    //配置中心命名空间主档集合
	CollectionCfgItem        = "db_cfg_item"         //配置中心配置项元数据集合
	CollectionCfgHistory     = "db_cfg_history"      //配置中心完整发布历史快照集合
)

/*
全局三层严格逻辑分库集合注册表 按当前进程 NodeKind 仅挂载有权访问的集合句柄，从代码层彻底杜绝跨服直写！
*/
type DbRegistry struct {
	// 层 1：simplegoactor_global
	DbSector      *DbCollection[int32, db.DbSector]       //DbSector 字段数据
	DbAccount     *DbCollection[string, db.DbAccount]     //DbAccount 字段数据
	DbIdSeq       *DbCollection[string, db.DbIdSeq]       //DbIdSeq 字段数据
	DbKvkState    *DbCollection[int32, db.DbKvkState]     //DbKvkState 字段数据
	DbMail        *DbCollection[int64, db.DbMail]         //DbMail 字段数据
	DbGlobalClock *DbCollection[string, db.DbGlobalClock] //DbGlobalClock 字段数据
	DbGmBulletin  *DbCollection[int64, db.DbGmBulletin]   //全局公告配置集合句柄
	DbGmBlock     *DbCollection[int64, db.DbGmBlock]      //全局封禁与禁言记录集合句柄
	DbGmWhitelist *DbCollection[int64, db.DbGmWhitelist]  //全局白名单集合句柄

	// 层 2：simplegoactor_alliance（仅 alliance 节点挂载）
	DbAlliance       *DbCollection[int64, db.DbAlliance]       //DbAlliance 字段数据
	DbAllianceMember *DbCollection[int64, db.DbAllianceMember] //DbAllianceMember 字段数据
	DbAllianceApply  *DbCollection[string, db.DbAllianceApply] //DbAllianceApply 字段数据
	DbAllianceHelp   *DbCollection[string, db.DbAllianceHelp]  //DbAllianceHelp 字段数据
	DbAllianceLog    *DbCollection[string, db.DbAllianceLog]   //DbAllianceLog 字段数据

	// 层 3：simplegoactor_s<serverId>（仅对应 serverId 的 game 节点挂载）
	DbPlayer    *DbCollection[int64, db.DbPlayer]    //DbPlayer 字段数据
	DbSlgMapObj *DbCollection[int64, db.DbSlgMapObj] //DbSlgMapObj 字段数据
	DbSlgTroop  *DbCollection[int64, db.DbSlgTroop]  //DbSlgTroop 字段数据
	DbSlgRank   *DbCollection[int32, db.DbSlgRank]   //DbSlgRank 字段数据

	// 层 4：simplegoactor_insight（仅 insight 运维节点挂载）
	DbGmUser         *DbCollection[string, db.DbGmUser]       //GM 后台账号集合句柄
	DbGmSession      *DbCollection[string, db.DbGmSession]    //GM 后台在线会话集合句柄
	DbGmOperationLog *DbCollection[int64, db.DbGmOperationLog] //GM 后台操作审计日志集合句柄
	DbGmMailTask     *DbCollection[int64, db.DbGmMailTask]     //GM 系统邮件调度任务集合句柄
	DbCfgNamespace   *DbCollection[string, db.DbCfgNamespace] //配置中心命名空间集合句柄
	DbCfgItem        *DbCollection[string, db.DbCfgItem]      //配置中心配置项元数据集合句柄
	DbCfgHistory     *DbCollection[int64, db.DbCfgHistory]    //配置中心发布历史快照集合句柄
}

// Db 全局 MongoDB 集合单例，在 MongoService.Init 阶段按节点角色完成分库挂载
var Db = &DbRegistry{}

/*
功能: initScopedCollections 按当前节点类型严格绑定授权的 MongoDB 逻辑分库集合句柄
*/
func initScopedCollections(
	nodeKind etcd.NodeKind,
	globalDB *mongodriver.Database,
	allianceDB *mongodriver.Database,
	serverDB *mongodriver.Database,
	insightDB *mongodriver.Database,
) error {
	// 重置句柄避免旧状态残留
	*Db = DbRegistry{}

	// 1. 挂载全局库集合（按节点权限精确开放）
	Db.DbIdSeq = NewDbCollection[string, db.DbIdSeq](globalDB, CollectionIDSeq)
	switch nodeKind {
	case etcd.NodeKindPortal:
		Db.DbSector = NewDbCollection[int32, db.DbSector](globalDB, CollectionSector)
		Db.DbAccount = NewDbCollection[string, db.DbAccount](globalDB, CollectionAccount)
		Db.DbGmBulletin = NewDbCollection[int64, db.DbGmBulletin](globalDB, CollectionGmBulletin)
		Db.DbGmBlock = NewDbCollection[int64, db.DbGmBlock](globalDB, CollectionGmBlock)
		Db.DbGmWhitelist = NewDbCollection[int64, db.DbGmWhitelist](globalDB, CollectionGmWhitelist)
	case etcd.NodeKindCenter:
		Db.DbSector = NewDbCollection[int32, db.DbSector](globalDB, CollectionSector)
		Db.DbAccount = NewDbCollection[string, db.DbAccount](globalDB, CollectionAccount)
		Db.DbKvkState = NewDbCollection[int32, db.DbKvkState](globalDB, CollectionKvkState)
		Db.DbMail = NewDbCollection[int64, db.DbMail](globalDB, CollectionMail)
		Db.DbGlobalClock = NewDbCollection[string, db.DbGlobalClock](globalDB, CollectionGlobalClock)
		dbMail := Schema[db.DbMail]()
		if err := Db.DbMail.CreateIndex("idx_receiver_created", SortBy(
			Asc(dbMail, &dbMail.ReceiverID),
			Desc(dbMail, &dbMail.CreatedAt),
		)); err != nil {
			return err
		}
	case etcd.NodeKindGame:
		Db.DbSector = NewDbCollection[int32, db.DbSector](globalDB, CollectionSector)
		Db.DbAccount = NewDbCollection[string, db.DbAccount](globalDB, CollectionAccount)
		Db.DbGmBlock = NewDbCollection[int64, db.DbGmBlock](globalDB, CollectionGmBlock)
		Db.DbGmWhitelist = NewDbCollection[int64, db.DbGmWhitelist](globalDB, CollectionGmWhitelist)
	case etcd.NodeKindAlliance:
		// alliance 仅需全局发号表 db_id_seq（已在上方挂载）
	case etcd.NodeKindInsight:
		Db.DbSector = NewDbCollection[int32, db.DbSector](globalDB, CollectionSector)
		Db.DbAccount = NewDbCollection[string, db.DbAccount](globalDB, CollectionAccount)
		Db.DbKvkState = NewDbCollection[int32, db.DbKvkState](globalDB, CollectionKvkState)
		Db.DbMail = NewDbCollection[int64, db.DbMail](globalDB, CollectionMail)
		Db.DbGlobalClock = NewDbCollection[string, db.DbGlobalClock](globalDB, CollectionGlobalClock)
		Db.DbGmBulletin = NewDbCollection[int64, db.DbGmBulletin](globalDB, CollectionGmBulletin)
		Db.DbGmBlock = NewDbCollection[int64, db.DbGmBlock](globalDB, CollectionGmBlock)
		Db.DbGmWhitelist = NewDbCollection[int64, db.DbGmWhitelist](globalDB, CollectionGmWhitelist)

		dbGmBulletin := Schema[db.DbGmBulletin]()
		if err := Db.DbGmBulletin.CreateIndex("idx_bulletin_type_weight", SortBy(
			Asc(dbGmBulletin, &dbGmBulletin.Type),
			Desc(dbGmBulletin, &dbGmBulletin.Weight),
			Desc(dbGmBulletin, &dbGmBulletin.BeginTime),
		)); err != nil {
			return err
		}
		dbGmBlock := Schema[db.DbGmBlock]()
		if err := Db.DbGmBlock.CreateIndex("idx_block_target_active", SortBy(
			Asc(dbGmBlock, &dbGmBlock.TargetType),
			Asc(dbGmBlock, &dbGmBlock.TargetValue),
			Asc(dbGmBlock, &dbGmBlock.BlockType),
			Asc(dbGmBlock, &dbGmBlock.Removed),
		)); err != nil {
			return err
		}
		if err := Db.DbGmBlock.CreateIndex("idx_block_created", SortBy(
			Desc(dbGmBlock, &dbGmBlock.CreatedAt),
		)); err != nil {
			return err
		}
		dbGmWhitelist := Schema[db.DbGmWhitelist]()
		if err := Db.DbGmWhitelist.CreateUniqueIndex("uniq_whitelist_target", SortBy(
			Asc(dbGmWhitelist, &dbGmWhitelist.TargetType),
			Asc(dbGmWhitelist, &dbGmWhitelist.TargetValue),
		)); err != nil {
			return err
		}
	}

	// 2. 挂载联盟独立库（仅 alliance 节点独占读写）
	if nodeKind == etcd.NodeKindAlliance {
		if allianceDB == nil {
			return fmt.Errorf("alliance database handle is nil")
		}
		Db.DbAlliance = NewDbCollection[int64, db.DbAlliance](allianceDB, CollectionAlliance)
		Db.DbAllianceMember = NewDbCollection[int64, db.DbAllianceMember](allianceDB, CollectionAllianceMember)
		Db.DbAllianceApply = NewDbCollection[string, db.DbAllianceApply](allianceDB, CollectionAllianceApply)
		Db.DbAllianceHelp = NewDbCollection[string, db.DbAllianceHelp](allianceDB, CollectionAllianceHelp)
		Db.DbAllianceLog = NewDbCollection[string, db.DbAllianceLog](allianceDB, CollectionAllianceLog)

		dbAlliance := Schema[db.DbAlliance]()
		dbAllianceMember := Schema[db.DbAllianceMember]()
		dbAllianceApply := Schema[db.DbAllianceApply]()
		dbAllianceHelp := Schema[db.DbAllianceHelp]()
		dbAllianceLog := Schema[db.DbAllianceLog]()

		if err := Db.DbAlliance.CreateUniqueIndex("uniq_sector_name", SortBy(
			Asc(dbAlliance, &dbAlliance.SectorID),
			Asc(dbAlliance, &dbAlliance.Name),
		)); err != nil {
			return err
		}
		if err := Db.DbAlliance.CreateUniqueIndex("uniq_sector_tag", SortBy(
			Asc(dbAlliance, &dbAlliance.SectorID),
			Asc(dbAlliance, &dbAlliance.Tag),
		)); err != nil {
			return err
		}
		if err := Db.DbAllianceMember.CreateIndex("idx_alliance_id", SortBy(
			Asc(dbAllianceMember, &dbAllianceMember.AllianceID),
		)); err != nil {
			return err
		}
		if err := Db.DbAllianceApply.CreateIndex("idx_apply_alliance", SortBy(
			Asc(dbAllianceApply, &dbAllianceApply.AllianceID),
		)); err != nil {
			return err
		}
		if err := Db.DbAllianceHelp.CreateIndex("idx_help_alliance", SortBy(
			Asc(dbAllianceHelp, &dbAllianceHelp.AllianceID),
		)); err != nil {
			return err
		}
		if err := Db.DbAllianceLog.CreateIndex("idx_log_alliance_time", SortBy(
			Asc(dbAllianceLog, &dbAllianceLog.AllianceID),
			Desc(dbAllianceLog, &dbAllianceLog.CreatedAt),
		)); err != nil {
			return err
		}
	}

	// 3. 挂载本服独占库 simplegoactor_s<serverId>（仅对应 game 节点独占读写）
	if nodeKind == etcd.NodeKindGame {
		if serverDB == nil {
			return fmt.Errorf("game server database handle is nil")
		}
		Db.DbPlayer = NewDbCollection[int64, db.DbPlayer](serverDB, CollectionPlayer)
		Db.DbSlgMapObj = NewDbCollection[int64, db.DbSlgMapObj](serverDB, CollectionSlgMapObj)
		Db.DbSlgTroop = NewDbCollection[int64, db.DbSlgTroop](serverDB, CollectionSlgTroop)
		Db.DbSlgRank = NewDbCollection[int32, db.DbSlgRank](serverDB, CollectionSlgRank)

		dbPlayer := Schema[db.DbPlayer]()
		dbSlgMapObj := Schema[db.DbSlgMapObj]()
		dbSlgTroop := Schema[db.DbSlgTroop]()

		if err := Db.DbPlayer.CreateIndex("idx_player_account", SortBy(
			Asc(dbPlayer, &dbPlayer.Account),
		)); err != nil {
			return err
		}
		if err := Db.DbSlgMapObj.CreateIndex("idx_map_obj_region", SortBy(
			Asc(dbSlgMapObj, &dbSlgMapObj.RegionX),
			Asc(dbSlgMapObj, &dbSlgMapObj.RegionY),
		)); err != nil {
			return err
		}
		// 仅对玩家主城（ObjType == 1）建立唯一部分索引，硬性杜绝同服双城！
		if err := Db.DbSlgMapObj.CreatePartialUniqueIndex("uniq_owner_city", SortBy(
			Asc(dbSlgMapObj, &dbSlgMapObj.OwnerPlayerID),
			Asc(dbSlgMapObj, &dbSlgMapObj.ObjType),
		), Eq(dbSlgMapObj, &dbSlgMapObj.ObjType, int32(1))); err != nil {
			return err
		}
		if err := Db.DbSlgTroop.CreateIndex("idx_troop_region", SortBy(
			Asc(dbSlgTroop, &dbSlgTroop.RegionX),
			Asc(dbSlgTroop, &dbSlgTroop.RegionY),
		)); err != nil {
			return err
		}
		if err := Db.DbSlgTroop.CreateIndex("idx_troop_owner", SortBy(
			Asc(dbSlgTroop, &dbSlgTroop.OwnerPlayerID),
		)); err != nil {
			return err
		}
	}

	// 4. 挂载运维后台独占库 simplegoactor_insight（仅 insight 节点独占读写）
	if nodeKind == etcd.NodeKindInsight {
		if insightDB == nil {
			return fmt.Errorf("insight database handle is nil")
		}
		Db.DbGmUser = NewDbCollection[string, db.DbGmUser](insightDB, CollectionGmUser)
		Db.DbGmSession = NewDbCollection[string, db.DbGmSession](insightDB, CollectionGmSession)
		Db.DbGmOperationLog = NewDbCollection[int64, db.DbGmOperationLog](insightDB, CollectionGmOperationLog)
		Db.DbGmMailTask = NewDbCollection[int64, db.DbGmMailTask](insightDB, CollectionGmMailTask)
		Db.DbCfgNamespace = NewDbCollection[string, db.DbCfgNamespace](insightDB, CollectionCfgNamespace)
		Db.DbCfgItem = NewDbCollection[string, db.DbCfgItem](insightDB, CollectionCfgItem)
		Db.DbCfgHistory = NewDbCollection[int64, db.DbCfgHistory](insightDB, CollectionCfgHistory)

		dbGmSession := Schema[db.DbGmSession]()
		dbGmOperationLog := Schema[db.DbGmOperationLog]()
		dbGmMailTask := Schema[db.DbGmMailTask]()
		dbCfgItem := Schema[db.DbCfgItem]()
		dbCfgHistory := Schema[db.DbCfgHistory]()
		if err := Db.DbGmSession.CreateIndex("idx_gm_session_user", SortBy(
			Asc(dbGmSession, &dbGmSession.Username),
		)); err != nil {
			return err
		}
		if err := Db.DbGmSession.CreateIndex("idx_gm_session_expires", SortBy(
			Asc(dbGmSession, &dbGmSession.ExpiresAt),
		)); err != nil {
			return err
		}
		if err := Db.DbGmOperationLog.CreateIndex("idx_gm_audit_created", SortBy(
			Desc(dbGmOperationLog, &dbGmOperationLog.CreatedAt),
		)); err != nil {
			return err
		}
		if err := Db.DbGmOperationLog.CreateIndex("idx_gm_audit_module_created", SortBy(
			Asc(dbGmOperationLog, &dbGmOperationLog.Module),
			Desc(dbGmOperationLog, &dbGmOperationLog.CreatedAt),
		)); err != nil {
			return err
		}
		if err := Db.DbGmMailTask.CreateIndex("idx_mail_task_status_planned", SortBy(
			Asc(dbGmMailTask, &dbGmMailTask.Status),
			Asc(dbGmMailTask, &dbGmMailTask.PlannedAt),
		)); err != nil {
			return err
		}
		if err := Db.DbCfgItem.CreateIndex("idx_ns_group_dataid", SortBy(
			Asc(dbCfgItem, &dbCfgItem.Namespace),
			Asc(dbCfgItem, &dbCfgItem.Group),
			Asc(dbCfgItem, &dbCfgItem.DataID),
		)); err != nil {
			return err
		}
		if err := Db.DbCfgHistory.CreateIndex("idx_cfg_hist_lookup", SortBy(
			Asc(dbCfgHistory, &dbCfgHistory.Namespace),
			Asc(dbCfgHistory, &dbCfgHistory.Group),
			Asc(dbCfgHistory, &dbCfgHistory.DataID),
			Desc(dbCfgHistory, &dbCfgHistory.Version),
		)); err != nil {
			return err
		}
		if err := Db.DbCfgHistory.CreateIndex("idx_cfg_hist_created", SortBy(
			Desc(dbCfgHistory, &dbCfgHistory.CreatedAt),
		)); err != nil {
			return err
		}
	}

	return nil
}
