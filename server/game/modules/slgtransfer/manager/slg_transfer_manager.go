package manager

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	dbaccount "simplegoactor/server/common/db/account"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/rank"
	sessionactor "simplegoactor/server/game/modules/session/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
统一同构切服状态机（对齐 LF ChangeServerType）： 承接任意常规服间永久迁服、进入 KvK 战场、主动退出与赛终批量强制返乡
*/
type SlgTransferManager struct {
	appConfig       *config.AppConfig         `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	playerService   *player.PlayerService     `inject:""` //调度 PlayerActor 回发客户端消息、更新数据与持久化主档
	slgWorldService *slgworld.SlgWorldService `inject:""` //协调大地图落城、摘城、迁城、视口订阅、出征与部队召回
	rankService     *rank.RankService         `inject:""` //维护本服内存跳表三榜并代理查询 KvK 跨服三榜

	tokenMu  sync.Mutex                     //保护跨服切服 Token 缓存表并发读写的互斥锁
	tokenMap map[string]*TransferTokenEntry //跨服切服一次性登录 Token 缓存表（token -> 凭证条目）
}

/*
功能: ensureTokenMap 确保跨服切服一次性 Token 映射表已初始化
*/
func (slgTransferManager *SlgTransferManager) ensureTokenMap() {
	if slgTransferManager.tokenMap == nil {
		slgTransferManager.tokenMap = make(map[string]*TransferTokenEntry)
	}
}

/*
功能: IssueTransferToken 签发 30 秒一次性安全切服票据
*/
func (slgTransferManager *SlgTransferManager) IssueTransferToken(account string, playerID int64, homeSectorID int32) string {
	// 1. 生成 128 位随机十六进制一次性切服票据
	var buf [16]byte
	_, _ = rand.Read(buf[:])
	token := hex.EncodeToString(buf[:])

	// 2. 加锁惰性清理过期票据并登记新票据（30 秒有效期）
	slgTransferManager.tokenMu.Lock()
	slgTransferManager.ensureTokenMap()
	nowMs := clock.NowMillis()
	for k, v := range slgTransferManager.tokenMap {
		if v.ExpireAtMs < nowMs {
			delete(slgTransferManager.tokenMap, k)
		}
	}
	slgTransferManager.tokenMap[token] = &TransferTokenEntry{
		Token:        token,
		Account:      account,
		PlayerID:     playerID,
		HomeSectorID: homeSectorID,
		ExpireAtMs:   nowMs + 30_000,
	}
	slgTransferManager.tokenMu.Unlock()
	return token
}

/*
功能: PeekTransferToken 只读查询跨服切服票据（用于解析真实账号路由，不核销票据）
*/
func (slgTransferManager *SlgTransferManager) PeekTransferToken(token string) (*TransferTokenEntry, bool) {
	// 1. 校验票据非空并在锁保护下查找缓存条目
	if token == "" {
		return nil, false
	}
	slgTransferManager.tokenMu.Lock()
	defer slgTransferManager.tokenMu.Unlock()
	if slgTransferManager.tokenMap == nil {
		return nil, false
	}
	entry, ok := slgTransferManager.tokenMap[token]
	if !ok {
		return nil, false
	}
	// 2. 过期时清理并返回无效，有效时返回只读副本不核销原票据
	if entry.ExpireAtMs < clock.NowMillis() {
		delete(slgTransferManager.tokenMap, token)
		return nil, false
	}
	copied := *entry
	return &copied, true
}

/*
功能: ConsumeTransferToken 原子核销一次性切服票据（仅允许消费一次，过期无效）
*/
func (slgTransferManager *SlgTransferManager) ConsumeTransferToken(token string) (*TransferTokenEntry, bool) {
	// 1. 校验票据非空并在锁保护下查找缓存条目
	if token == "" {
		return nil, false
	}
	slgTransferManager.tokenMu.Lock()
	defer slgTransferManager.tokenMu.Unlock()
	if slgTransferManager.tokenMap == nil {
		return nil, false
	}
	entry, ok := slgTransferManager.tokenMap[token]
	if !ok {
		return nil, false
	}
	// 2. 立即删除实现一次性原子核销并校验未过期
	delete(slgTransferManager.tokenMap, token)
	if entry.ExpireAtMs < clock.NowMillis() {
		return nil, false
	}
	return entry, true
}

// ==================== 目标服接收迁入（GameRpc.TransferPlayerIn） ====================

/*
功能: HandleTransferPlayerIn 目标同构 game 节点接收跨服快照迁入（永久迁服 / 进 KvK / 出 KvK 返乡统一入口）
*/
func (slgTransferManager *SlgTransferManager) HandleTransferPlayerIn(ask *rpcpb.GameTransferPlayerInAsk) (*rpcpb.GameTransferPlayerInAnswer, error) {
	// 1. 反序列化跨服投递的完整玩家主档快照并读取本服节点信息
	var doc db.DbPlayer
	if err := json.Unmarshal(ask.GetPlayerJson(), &doc); err != nil {
		return &rpcpb.GameTransferPlayerInAnswer{
			Ok:        false,
			ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM),
			Message:   "unmarshal player snapshot failed",
		}, nil
	}

	selfServerID := slgTransferManager.appConfig.Node.EffectiveServerID()
	isKvk := slgTransferManager.appConfig.Node.IsKvkMode()
	nowMs := clock.NowMillis()

	// 2. 按切服类型分支落城/解虚影、覆盖落库、同步跳表并按需签发一次性登录票据
	switch ask.GetChangeType() {
	case rpcpb.ChangeServerType_CHANGE_SERVER_MIGRATE:
		// 永久迁服：在目标服落盘新主档并在安全区随机落点建城
		doc.HomeSectorID = selfServerID
		doc.CurrentServerID = selfServerID
		doc.InCrossServer = 0
		doc.SlgCityObjID = 0
		doc.SlgCityX = 0
		doc.SlgCityY = 0
		doc.LastMigrateAtMs = nowMs
		doc.UpdatedAt = nowMs

		cityObjID, newX, newY, ok := slgTransferManager.slgWorldService.EnsurePlayerCity(
			doc.PlayerID, doc.Nickname, doc.AllianceID, doc.AllianceTag,
			doc.HomeSectorID, doc.SlgData.Buildings[1], doc.SlgData.Power, 0,
		)
		if !ok {
			return &rpcpb.GameTransferPlayerInAnswer{
				Ok:        false,
				ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED),
				Message:   "目标服落城失败",
			}, nil
		}
		doc.SlgCityObjID = cityObjID
		doc.SlgCityX = newX
		doc.SlgCityY = newY
		if mongo.Db.DbPlayer != nil {
			if err := mongo.Db.DbPlayer.Replace(doc.PlayerID, &doc); err != nil {
				return &rpcpb.GameTransferPlayerInAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN), Message: err.Error()}, nil
			}
		}
		slgTransferManager.rankService.PostUpdateScore(clientpb.RankType_RANK_TYPE_SLG_POWER, doc.PlayerID, doc.Nickname, doc.AllianceTag, doc.HomeSectorID, doc.SlgData.Power)
		slgTransferManager.rankService.PostUpdateScore(clientpb.RankType_RANK_TYPE_SLG_KILL, doc.PlayerID, doc.Nickname, doc.AllianceTag, doc.HomeSectorID, doc.SlgData.TotalKills)

		var token string
		if ask.GetIssueRedirectTok() {
			token = slgTransferManager.IssueTransferToken(doc.Account, doc.PlayerID, doc.HomeSectorID)
		}
		return &rpcpb.GameTransferPlayerInAnswer{
			Ok:            true,
			TargetWsUrl:   slgTransferManager.appConfig.Node.PublicWSURL(),
			TransferToken: token,
			CityObjId:     cityObjID,
			NewX:          newX,
			NewY:          newY,
		}, nil

	case rpcpb.ChangeServerType_CHANGE_SERVER_CROSS_FIGHT_ENTER:
		// 进入 KvK 跨服战场（game1001）：保留 homeSectorId 与联盟，按阵营分东西两区建临时主城
		if !isKvk {
			return &rpcpb.GameTransferPlayerInAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_KVK_NOT_FIGHTING)}, nil
		}
		doc.CurrentServerID = selfServerID
		doc.InCrossServer = selfServerID
		doc.CrossCityObjID = 0
		doc.UpdatedAt = nowMs

		cityObjID, newX, newY, ok := slgTransferManager.slgWorldService.EnsurePlayerCity(
			doc.PlayerID, doc.Nickname, doc.AllianceID, doc.AllianceTag,
			doc.HomeSectorID, doc.SlgData.Buildings[1], doc.SlgData.Power, 0,
		)
		if !ok {
			return &rpcpb.GameTransferPlayerInAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)}, nil
		}
		doc.CrossCityObjID = cityObjID
		doc.CrossCityX = newX
		doc.CrossCityY = newY
		if mongo.Db.DbPlayer != nil {
			if err := mongo.Db.DbPlayer.Replace(doc.PlayerID, &doc); err != nil {
				return &rpcpb.GameTransferPlayerInAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN), Message: err.Error()}, nil
			}
		}

		var token string
		if ask.GetIssueRedirectTok() {
			token = slgTransferManager.IssueTransferToken(doc.Account, doc.PlayerID, doc.HomeSectorID)
		}
		return &rpcpb.GameTransferPlayerInAnswer{
			Ok:            true,
			TargetWsUrl:   slgTransferManager.appConfig.Node.PublicWSURL(),
			TransferToken: token,
			CityObjId:     cityObjID,
			NewX:          newX,
			NewY:          newY,
		}, nil

	case rpcpb.ChangeServerType_CHANGE_SERVER_CROSS_FIGHT_EXIT:
		// 离开或赛终返乡（game1001 -> homeSectorId）：最新完整内城快照覆盖回写本服库 + 解除原服主城虚影！
		doc.CurrentServerID = selfServerID
		doc.InCrossServer = 0
		doc.CrossCityObjID = 0
		doc.CrossCityX = 0
		doc.CrossCityY = 0
		doc.UpdatedAt = nowMs

		// 确保原服主城存在并解除 CROSS_WAR_SHADOW 虚影
		cityObjID, homeX, homeY, ok := slgTransferManager.slgWorldService.EnsurePlayerCity(
			doc.PlayerID, doc.Nickname, doc.AllianceID, doc.AllianceTag,
			doc.HomeSectorID, doc.SlgData.Buildings[1], doc.SlgData.Power, doc.SlgCityObjID,
		)
		if ok {
			doc.SlgCityObjID = cityObjID
			doc.SlgCityX = homeX
			doc.SlgCityY = homeY
			slgTransferManager.slgWorldService.SetCityCrossShadow(doc.PlayerID, false)
		}
		if mongo.Db.DbPlayer != nil {
			if err := mongo.Db.DbPlayer.Replace(doc.PlayerID, &doc); err != nil {
				return &rpcpb.GameTransferPlayerInAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN), Message: err.Error()}, nil
			}
		}
		slgTransferManager.rankService.PostUpdateScore(clientpb.RankType_RANK_TYPE_SLG_POWER, doc.PlayerID, doc.Nickname, doc.AllianceTag, doc.HomeSectorID, doc.SlgData.Power)
		slgTransferManager.rankService.PostUpdateScore(clientpb.RankType_RANK_TYPE_SLG_KILL, doc.PlayerID, doc.Nickname, doc.AllianceTag, doc.HomeSectorID, doc.SlgData.TotalKills)

		var token string
		if ask.GetIssueRedirectTok() {
			token = slgTransferManager.IssueTransferToken(doc.Account, doc.PlayerID, doc.HomeSectorID)
		}
		return &rpcpb.GameTransferPlayerInAnswer{
			Ok:            true,
			TargetWsUrl:   slgTransferManager.appConfig.Node.PublicWSURL(),
			TransferToken: token,
			CityObjId:     doc.SlgCityObjID,
			NewX:          doc.SlgCityX,
			NewY:          doc.SlgCityY,
		}, nil
	}

	return &rpcpb.GameTransferPlayerInAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM)}, nil
}

// ==================== 客户端永久迁服预览与执行 ====================

/*
功能: HandleMigratePreview 永久迁服前置条件预检（已退盟/无行军/不在KvK/移民令足够/冷却完毕/可选目标服列表）
*/
func (slgTransferManager *SlgTransferManager) HandleMigratePreview(playerActor *playeractor.PlayerActor) {
	// 1. 计算迁服冷却剩余秒数、在外部队数与移民令库存
	player := playerActor.State.Player
	globalCfg := config.Global()
	nowMs := clock.NowMillis()
	cdRemain := int64(0)
	if player.Doc.LastMigrateAtMs > 0 {
		elapsedSec := (nowMs - player.Doc.LastMigrateAtMs) / 1000
		if elapsedSec < int64(globalCfg.SlgMigrateCooldownSec) {
			cdRemain = int64(globalCfg.SlgMigrateCooldownSec) - elapsedSec
		}
	}

	activeTroops := slgTransferManager.slgWorldService.CountActiveTroops(player.Doc.PlayerID)
	itemCount := player.ItemCount(globalCfg.SlgMigrateItemId)

	// 2. 加载账号各服角色分布与 etcd 在线常规游戏服节点，筛选可选目标区服列表
	var dbAcc *db.DbAccount
	if mongo.Db.DbAccount != nil {
		dbAcc, _ = mongo.Db.DbAccount.FindOne(player.Doc.Account)
	}

	healthyGames := rpc.ListHealthyNodes(etcd.NodeKindGame)
	healthyNormalMap := make(map[int32]etcd.NodeInfo, len(healthyGames))
	for _, gameNode := range healthyGames {
		if strings.EqualFold(gameNode.ServerMode, config.ServerModeKvk) {
			continue
		}
		healthyNormalMap[gameNode.RoutingID()] = gameNode
	}

	sectors := slgTransferManager.loadNormalSectors(healthyNormalMap)
	targets := make([]*clientpb.SlgMigrateTargetSector, 0, len(sectors))
	for _, sectorDoc := range sectors {
		if sectorDoc.SectorID == player.Doc.HomeSectorID {
			continue
		}
		hasRole := dbAcc != nil && slgTransferManager.hasRoleInHomeSector(dbAcc.Players, sectorDoc.SectorID)
		_, isHealthyNormal := healthyNormalMap[sectorDoc.SectorID]
		targets = append(targets, &clientpb.SlgMigrateTargetSector{
			SectorId:       sectorDoc.SectorID,
			SectorName:     sectorDoc.Name,
			Status:         sectorDoc.Status,
			AllowMigrateIn: sectorDoc.AllowMigrateIn && isHealthyNormal && !hasRole,
			HasRole:        hasRole,
		})
	}

	// 3. 回发永久迁服前置条件预检与可选目标服列表
	slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MIGRATE_PREVIEW_RESP, &clientpb.SlgMigratePreviewResp{
		Code:              clientpb.ErrorCode_ERROR_CODE_OK,
		CurrentSectorId:   player.Doc.HomeSectorID,
		MigrateItemCount:  itemCount,
		CooldownRemainSec: cdRemain,
		NoAllianceOk:      player.Doc.AllianceID == 0,
		NoMarchOk:         activeTroops == 0,
		NotInKvkOk:        !slgTransferManager.appConfig.Node.IsKvkMode(),
		ItemEnoughOk:      itemCount >= 1,
		Targets:           targets,
	})
}

/*
功能: loadNormalSectors 从全局 db_sector 动态加载常规区服元数据（无库记录时回退至 etcd 在线常规服列表）
*/
func (slgTransferManager *SlgTransferManager) loadNormalSectors(healthyNormalMap map[int32]etcd.NodeInfo) []*db.DbSector {
	// 1. 优先从全局 db_sector 表读取常规区服配置，空表时回退为当前 etcd 在线常规节点
	var sectors []*db.DbSector
	if mongo.Db.DbSector != nil {
		if docs, err := mongo.Db.DbSector.FindMany(mongo.All[db.DbSector](), mongo.NoSort[db.DbSector](), 200); err == nil && len(docs) > 0 {
			sectors = docs
		}
	}
	if len(sectors) == 0 {
		sectors = make([]*db.DbSector, 0, len(healthyNormalMap))
		for serverID := range healthyNormalMap {
			sectors = append(sectors, &db.DbSector{
				SectorID:       serverID,
				Name:           fmt.Sprintf("%d服", serverID),
				Status:         1,
				AllowMigrateIn: true,
			})
		}
	}
	// 2. 按区服 ID 升序排列后返回
	sort.Slice(sectors, func(leftIndex, rightIndex int) bool {
		return sectors[leftIndex].SectorID < sectors[rightIndex].SectorID
	})
	return sectors
}

/*
功能: hasRoleInHomeSector 判断账号角色摘要列表中是否已在指定归属区服存在角色
*/
func (slgTransferManager *SlgTransferManager) hasRoleInHomeSector(roles []dbaccount.AccountRole, homeSectorID int32) bool {
	for index := range roles {
		if roles[index].HomeSectorID == homeSectorID {
			return true
		}
	}
	return false
}

/*
功能: replyMigrateError 向客户端下发永久迁服失败错误码
*/
func (slgTransferManager *SlgTransferManager) replyMigrateError(playerActor *playeractor.PlayerActor, code clientpb.ErrorCode) {
	slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MIGRATE_SERVER_RESP, &clientpb.SlgMigrateServerResp{Code: code})
}

/*
功能: rollbackMigrateOut 永久迁服失败时返还移民令、解除冻结并下发错误码
*/
func (slgTransferManager *SlgTransferManager) rollbackMigrateOut(playerActor *playeractor.PlayerActor, itemID int32, code clientpb.ErrorCode) {
	playerActor.State.Player.AddItem(itemID, 1)
	playerActor.State.Transferring = false
	slgTransferManager.replyMigrateError(playerActor, code)
}

/*
功能: replyKvkEnterError 向客户端下发进入 KvK 战场失败错误码
*/
func (slgTransferManager *SlgTransferManager) replyKvkEnterError(playerActor *playeractor.PlayerActor, code clientpb.ErrorCode) {
	slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_KVK_ENTER_RESP, &clientpb.SlgKvkEnterResp{Code: code})
}

/*
功能: HandleMigrateServer 执行永久迁服（任意常规服间严格跨库搬迁：冻结 -> 校验 -> 扣令 -> 摘城 -> 跨服快照落库建城 -> 更新账号索引 -> 删源档 -> 推送自动重连）
*/
func (slgTransferManager *SlgTransferManager) HandleMigrateServer(playerActor *playeractor.PlayerActor, req *clientpb.SlgMigrateServerReq) {
	player := playerActor.State.Player
	targetSectorID := req.GetTargetSectorId()
	globalCfg := config.Global()
	nowMs := clock.NowMillis()

	if slgTransferManager.appConfig.Node.IsKvkMode() {
		slgTransferManager.replyMigrateError(playerActor, clientpb.ErrorCode_SLG_MIGRATE_FORBIDDEN_IN_KVK)
		return
	}
	if targetSectorID <= 0 || targetSectorID == player.Doc.HomeSectorID {
		slgTransferManager.replyMigrateError(playerActor, clientpb.ErrorCode_SLG_MIGRATE_SAME_SECTOR)
		return
	}
	if player.Doc.AllianceID > 0 {
		slgTransferManager.replyMigrateError(playerActor, clientpb.ErrorCode_SLG_MIGRATE_NEED_LEAVE_ALLIANCE)
		return
	}
	if player.Doc.LastMigrateAtMs > 0 && (nowMs-player.Doc.LastMigrateAtMs)/1000 < int64(globalCfg.SlgMigrateCooldownSec) {
		slgTransferManager.replyMigrateError(playerActor, clientpb.ErrorCode_SLG_MIGRATE_COOLDOWN)
		return
	}
	targetNode, healthy := rpc.GetHealthyGameNode(targetSectorID)
	if !healthy || strings.EqualFold(targetNode.ServerMode, config.ServerModeKvk) {
		slgTransferManager.replyMigrateError(playerActor, clientpb.ErrorCode_SLG_MIGRATE_TARGET_UNAVAILABLE)
		return
	}
	if mongo.Db.DbSector != nil {
		targetSector, err := mongo.Db.DbSector.FindOne(targetSectorID)
		if err != nil || targetSector == nil || !targetSector.AllowMigrateIn {
			slgTransferManager.replyMigrateError(playerActor, clientpb.ErrorCode_SLG_MIGRATE_TARGET_UNAVAILABLE)
			return
		}
	}
	if mongo.Db.DbAccount != nil {
		if dbAcc, _ := mongo.Db.DbAccount.FindOne(player.Doc.Account); dbAcc != nil && slgTransferManager.hasRoleInHomeSector(dbAcc.Players, targetSectorID) {
			slgTransferManager.replyMigrateError(playerActor, clientpb.ErrorCode_SLG_MIGRATE_TARGET_HAS_ROLE)
			return
		}
	}
	if !player.ConsumeItem(globalCfg.SlgMigrateItemId, 1) {
		slgTransferManager.replyMigrateError(playerActor, clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH)
		return
	}

	// 1. 冻结 PlayerActor 内城/出征操作并二次校验无在外部队后摘除源服主城
	playerActor.State.Transferring = true
	oldCityObjID := player.Doc.SlgCityObjID
	if ok, code := slgTransferManager.slgWorldService.RemoveCityForTransfer(player.Doc.PlayerID, oldCityObjID, true); !ok {
		slgTransferManager.rollbackMigrateOut(playerActor, globalCfg.SlgMigrateItemId, code)
		return
	}

	// 2. 导出完整 DbPlayer JSON 快照并跨服 gRPC 迁入目标游戏服
	snapshotBytes, _ := json.Marshal(player.Doc)
	ans, err := rpc.CallGame(targetSectorID, rpcpb.GameRpcServiceClient.TransferPlayerIn, &rpcpb.GameTransferPlayerInAsk{
		ChangeType:       rpcpb.ChangeServerType_CHANGE_SERVER_MIGRATE,
		FromServerId:     player.Doc.HomeSectorID,
		PlayerId:         player.Doc.PlayerID,
		Account:          player.Doc.Account,
		HomeSectorId:     targetSectorID,
		PlayerJson:       snapshotBytes,
		IssueRedirectTok: true,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		_, _, _, _ = slgTransferManager.slgWorldService.EnsurePlayerCity(
			player.Doc.PlayerID, player.Doc.Nickname, player.Doc.AllianceID, player.Doc.AllianceTag,
			player.Doc.HomeSectorID, player.CastleLevel(), player.Doc.SlgData.Power, oldCityObjID,
		)
		code := clientpb.ErrorCode_SLG_MIGRATE_TARGET_UNAVAILABLE
		if ans != nil && ans.GetErrorCode() > 0 {
			code = clientpb.ErrorCode(ans.GetErrorCode())
		}
		slgTransferManager.rollbackMigrateOut(playerActor, globalCfg.SlgMigrateItemId, code)
		return
	}

	// 3. 更新 global.db_account 角色归属服、删除源服旧档与源服跳表
	fromSector := player.Doc.HomeSectorID
	if mongo.Db.DbAccount != nil {
		dbAccountSchema := mongo.Schema[db.DbAccount]()
		accountRoleSchema := mongo.Schema[dbaccount.AccountRole]()
		_, _ = mongo.Db.DbAccount.UpdateOne(
			mongo.And(
				mongo.Eq(dbAccountSchema, &dbAccountSchema.Account, player.Doc.Account),
				mongo.EqElem(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.PlayerID, player.Doc.PlayerID),
			),
			mongo.Set(
				mongo.AssignPos(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.HomeSectorID, targetSectorID),
				mongo.AssignPos(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.CurrentServerID, targetSectorID),
				mongo.Assign(dbAccountSchema, &dbAccountSchema.OnlineServerID, targetSectorID),
				mongo.Assign(dbAccountSchema, &dbAccountSchema.UpdatedAt, clock.NowMillis()),
			),
		)
	}
	if mongo.Db.DbPlayer != nil {
		_, _ = mongo.Db.DbPlayer.DeleteOne(player.Doc.PlayerID)
	}
	slgTransferManager.rankService.PostRemovePlayer(player.Doc.PlayerID)
	rpc.PostCenter(rpcpb.CenterRpcServiceClient.NotifyPlayerMigrated, &rpcpb.CenterNotifyMigratedAsk{
		PlayerId:   player.Doc.PlayerID,
		FromSector: fromSector,
		ToSector:   targetSectorID,
	})

	// 4. 推送无感自动重连重定向包并优雅关闭旧服会话与旧 PlayerActor
	slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MIGRATE_SERVER_RESP, &clientpb.SlgMigrateServerResp{
		Code:           clientpb.ErrorCode_ERROR_CODE_OK,
		TargetServerId: targetSectorID,
		TargetWsUrl:    ans.GetTargetWsUrl(),
		TransferToken:  ans.GetTransferToken(),
		NewX:           ans.GetNewX(),
		NewY:           ans.GetNewY(),
	})
	slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_SERVER_REDIRECT_PUSH, &clientpb.SlgServerRedirectPush{
		Reason:         clientpb.RedirectReason_REDIRECT_MIGRATE,
		FromServerId:   fromSector,
		TargetServerId: targetSectorID,
		TargetWsUrl:    ans.GetTargetWsUrl(),
		TransferToken:  ans.GetTransferToken(),
		NewX:           ans.GetNewX(),
		NewY:           ans.GetNewY(),
		Notice:         fmt.Sprintf("已成功迁入 %d 服，正在穿云无感切换服务器...", targetSectorID),
	})

	oldSessionID := playerActor.State.SessionID
	playerActor.State.SessionID = 0
	playerActor.Close()
	if oldSessionID > 0 {
		_ = actor.PostProto(
			sessionactor.SessionActorID{SessionID: oldSessionID},
			&rpcpb.SessionForceCloseAsk{
				LogoutReason: int32(clientpb.LogoutReason_LOGOUT_SERVER_TRANSFER),
				Message:      "迁服切换完成",
			},
		)
	}
}

// ==================== KvK 跨服战场查询、进入、主动退出与赛终批量返乡 ====================

/*
功能: HandleKvkInfo 查询当前 KvK 赛季阶段、倒计时与阵营积分概览
*/
func (slgTransferManager *SlgTransferManager) HandleKvkInfo(playerActor *playeractor.PlayerActor) {
	// 1. 组装本服 KvK 基础状态与玩家跨服传送令库存
	player := playerActor.State.Player
	globalCfg := config.Global()
	resp := &clientpb.SlgKvkInfoResp{
		Code:              clientpb.ErrorCode_ERROR_CODE_OK,
		KvkServerId:       globalCfg.SlgKvkServerId,
		InKvkServer:       slgTransferManager.appConfig.Node.IsKvkMode(),
		TeleportItemCount: player.ItemCount(globalCfg.SlgKvkTeleportItemId),
	}
	// 2. 跨服向 Center 拉取当前赛季阶段、倒计时、个人积分与各区服总分并回发客户端
	if ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.KvkGetInfo, &rpcpb.CenterKvkGetInfoAsk{PlayerId: player.Doc.PlayerID}); err == nil && ans != nil {
		var centerInfo clientpb.SlgKvkInfoResp
		if proto.Unmarshal(ans.GetSectorScoresRaw(), &centerInfo) == nil {
			resp.SeasonId = centerInfo.GetSeasonId()
			resp.SeasonName = centerInfo.GetSeasonName()
			resp.Phase = centerInfo.GetPhase()
			resp.PhaseEndTimeMs = centerInfo.GetPhaseEndTimeMs()
			resp.MyKvkScore = centerInfo.GetMyKvkScore()
			resp.SectorScores = centerInfo.GetSectorScores()
		}
	}
	slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_KVK_INFO_RESP, resp)
}

/*
功能: HandleKvkEnter 进入 KvK 跨服战场（game1/2 -> game1001：原服主城置 CROSS_WAR_SHADOW 免战虚影，内城快照同步至 game1001 照常养成）
*/
func (slgTransferManager *SlgTransferManager) HandleKvkEnter(playerActor *playeractor.PlayerActor) {
	player := playerActor.State.Player
	globalCfg := config.Global()
	kvkServerID := globalCfg.SlgKvkServerId
	if kvkServerID <= 0 {
		kvkServerID = 1001
	}

	if slgTransferManager.appConfig.Node.IsKvkMode() {
		slgTransferManager.replyKvkEnterError(playerActor, clientpb.ErrorCode_SLG_KVK_ALREADY_IN)
		return
	}
	// 1. 校验 Center 当前是否处于激战期（Phase == 3）且无在外部队并扣除传送令
	kvkInfo, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.KvkGetInfo, &rpcpb.CenterKvkGetInfoAsk{PlayerId: player.Doc.PlayerID})
	if err != nil || kvkInfo == nil || kvkInfo.GetPhase() != 3 {
		slgTransferManager.replyKvkEnterError(playerActor, clientpb.ErrorCode_SLG_KVK_NOT_FIGHTING)
		return
	}
	if slgTransferManager.slgWorldService.CountActiveTroops(player.Doc.PlayerID) > 0 {
		slgTransferManager.replyKvkEnterError(playerActor, clientpb.ErrorCode_SLG_MIGRATE_HAS_ACTIVE_MARCH)
		return
	}
	if !player.ConsumeItem(globalCfg.SlgKvkTeleportItemId, 1) {
		slgTransferManager.replyKvkEnterError(playerActor, clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH)
		return
	}

	// 2. 原服主城置为 CROSS_WAR_SHADOW 虚影并跨服投递完整快照至 1001 战场
	playerActor.State.Transferring = true
	slgTransferManager.slgWorldService.SetCityCrossShadow(player.Doc.PlayerID, true)

	snapshotBytes, _ := json.Marshal(player.Doc)
	ans, err := rpc.CallGame(kvkServerID, rpcpb.GameRpcServiceClient.TransferPlayerIn, &rpcpb.GameTransferPlayerInAsk{
		ChangeType:       rpcpb.ChangeServerType_CHANGE_SERVER_CROSS_FIGHT_ENTER,
		FromServerId:     player.Doc.HomeSectorID,
		PlayerId:         player.Doc.PlayerID,
		Account:          player.Doc.Account,
		HomeSectorId:     player.Doc.HomeSectorID,
		PlayerJson:       snapshotBytes,
		IssueRedirectTok: true,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		slgTransferManager.slgWorldService.SetCityCrossShadow(player.Doc.PlayerID, false)
		player.AddItem(globalCfg.SlgKvkTeleportItemId, 1)
		playerActor.State.Transferring = false
		slgTransferManager.replyKvkEnterError(playerActor, clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE)
		return
	}

	// 冻结并保存本服主档标记 inCrossServer=1001，同时更新 global.db_account.currentServerId=1001
	player.Doc.InCrossServer = kvkServerID
	player.Doc.CurrentServerID = kvkServerID
	slgTransferManager.playerService.PersistActor(playerActor)
	if mongo.Db.DbAccount != nil {
		dbAccountSchema := mongo.Schema[db.DbAccount]()
		accountRoleSchema := mongo.Schema[dbaccount.AccountRole]()
		_, _ = mongo.Db.DbAccount.UpdateOne(
			mongo.And(
				mongo.Eq(dbAccountSchema, &dbAccountSchema.Account, player.Doc.Account),
				mongo.EqElem(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.PlayerID, player.Doc.PlayerID),
			),
			mongo.Set(
				mongo.AssignPos(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.CurrentServerID, kvkServerID),
				mongo.Assign(dbAccountSchema, &dbAccountSchema.OnlineServerID, kvkServerID),
				mongo.Assign(dbAccountSchema, &dbAccountSchema.UpdatedAt, clock.NowMillis()),
			),
		)
	}

	slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_KVK_ENTER_RESP, &clientpb.SlgKvkEnterResp{
		Code:          clientpb.ErrorCode_ERROR_CODE_OK,
		KvkServerId:   kvkServerID,
		TargetWsUrl:   ans.GetTargetWsUrl(),
		TransferToken: ans.GetTransferToken(),
		NewX:          ans.GetNewX(),
		NewY:          ans.GetNewY(),
	})
	slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_SERVER_REDIRECT_PUSH, &clientpb.SlgServerRedirectPush{
		Reason:         clientpb.RedirectReason_REDIRECT_KVK_ENTER,
		FromServerId:   player.Doc.HomeSectorID,
		TargetServerId: kvkServerID,
		TargetWsUrl:    ans.GetTargetWsUrl(),
		TransferToken:  ans.GetTransferToken(),
		NewX:           ans.GetNewX(),
		NewY:           ans.GetNewY(),
		Notice:         "正在穿梭时空裂隙进入 KvK 跨服王座战场...",
	})

	oldSessionID := playerActor.State.SessionID
	playerActor.State.SessionID = 0
	playerActor.Close()
	if oldSessionID > 0 {
		_ = actor.PostProto(
			sessionactor.SessionActorID{SessionID: oldSessionID},
			&rpcpb.SessionForceCloseAsk{
				LogoutReason: int32(clientpb.LogoutReason_LOGOUT_SERVER_TRANSFER),
				Message:      "进入 KvK 战场",
			},
		)
	}
}

/*
功能: HandleKvkExit 主动退出 KvK 战场返回本服
*/
func (slgTransferManager *SlgTransferManager) HandleKvkExit(playerActor *playeractor.PlayerActor) {
	if !slgTransferManager.appConfig.Node.IsKvkMode() {
		slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_KVK_EXIT_RESP, &clientpb.SlgKvkExitResp{
			Code: clientpb.ErrorCode_SLG_KVK_NOT_IN,
		})
		return
	}
	if !slgTransferManager.RunPlayerKvkExit(playerActor, true) {
		slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_KVK_EXIT_RESP, &clientpb.SlgKvkExitResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
	}
}

/*
功能: RunPlayerKvkExit 在 PlayerActor 邮箱内执行 KvK 退出/赛终返乡（强召回在外部队 -> 销毁1001临时城 -> 快照回写本服 -> 清理s1001 -> 在线重定向）
*/
func (slgTransferManager *SlgTransferManager) RunPlayerKvkExit(playerActor *playeractor.PlayerActor, onlineRedirect bool) bool {
	// 1. 冻结玩家操作、强召回战场全部在外部队并销毁 1001 临时主城
	player := playerActor.State.Player
	if player == nil {
		return false
	}
	playerActor.State.Transferring = true
	slgTransferManager.slgWorldService.ForceRecallAllTroops(player.Doc.PlayerID)
	_, _ = slgTransferManager.slgWorldService.RemoveCityForTransfer(player.Doc.PlayerID, player.Doc.CrossCityObjID, false)

	// 2. 序列化最新完整内城快照并跨服 gRPC 迁回原归属服（同时解除原服虚影）
	homeSector := player.Doc.HomeSectorID
	if homeSector <= 0 {
		homeSector = 1
	}
	snapshotBytes, _ := json.Marshal(player.Doc)
	ans, err := rpc.CallGame(homeSector, rpcpb.GameRpcServiceClient.TransferPlayerIn, &rpcpb.GameTransferPlayerInAsk{
		ChangeType:       rpcpb.ChangeServerType_CHANGE_SERVER_CROSS_FIGHT_EXIT,
		FromServerId:     slgTransferManager.appConfig.Node.EffectiveServerID(),
		PlayerId:         player.Doc.PlayerID,
		Account:          player.Doc.Account,
		HomeSectorId:     homeSector,
		PlayerJson:       snapshotBytes,
		IssueRedirectTok: onlineRedirect && playerActor.State.SessionID > 0,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		playerActor.State.Transferring = false
		return false
	}

	// 3. 清理 s1001.db_player 临时主档并恢复 global.db_account 当前所在服为原服
	if mongo.Db.DbPlayer != nil {
		_, _ = mongo.Db.DbPlayer.DeleteOne(player.Doc.PlayerID)
	}
	if mongo.Db.DbAccount != nil {
		dbAccountSchema := mongo.Schema[db.DbAccount]()
		accountRoleSchema := mongo.Schema[dbaccount.AccountRole]()
		_, _ = mongo.Db.DbAccount.UpdateOne(
			mongo.And(
				mongo.Eq(dbAccountSchema, &dbAccountSchema.Account, player.Doc.Account),
				mongo.EqElem(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.PlayerID, player.Doc.PlayerID),
			),
			mongo.Set(
				mongo.AssignPos(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.CurrentServerID, homeSector),
				mongo.Assign(dbAccountSchema, &dbAccountSchema.OnlineServerID, homeSector),
				mongo.Assign(dbAccountSchema, &dbAccountSchema.UpdatedAt, clock.NowMillis()),
			),
		)
	}

	// 4. 若玩家在线则推送无感切服重定向并关闭旧会话，最后关闭当前战场 PlayerActor
	if onlineRedirect && playerActor.State.SessionID > 0 {
		slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_KVK_EXIT_RESP, &clientpb.SlgKvkExitResp{
			Code:          clientpb.ErrorCode_ERROR_CODE_OK,
			HomeServerId:  homeSector,
			TargetWsUrl:   ans.GetTargetWsUrl(),
			TransferToken: ans.GetTransferToken(),
			HomeX:         ans.GetNewX(),
			HomeY:         ans.GetNewY(),
		})
		slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_SERVER_REDIRECT_PUSH, &clientpb.SlgServerRedirectPush{
			Reason:         clientpb.RedirectReason_REDIRECT_KVK_EXIT,
			FromServerId:   slgTransferManager.appConfig.Node.EffectiveServerID(),
			TargetServerId: homeSector,
			TargetWsUrl:    ans.GetTargetWsUrl(),
			TransferToken:  ans.GetTransferToken(),
			NewX:           ans.GetNewX(),
			NewY:           ans.GetNewY(),
			Notice:         fmt.Sprintf("已安全离开 KvK 战场，正在返回 %d 服主城...", homeSector),
		})
		oldSessionID := playerActor.State.SessionID
		playerActor.State.SessionID = 0
		playerActor.Close()
		_ = actor.PostProto(
			sessionactor.SessionActorID{SessionID: oldSessionID},
			&rpcpb.SessionForceCloseAsk{
				LogoutReason: int32(clientpb.LogoutReason_LOGOUT_SERVER_TRANSFER),
				Message:      "KvK 返乡完成",
			},
		)
	} else {
		playerActor.Close()
	}
	return true
}

/*
功能: HandleForceKvkReturnBatch 响应 Center 赛终防雪崩节流批量强制返乡指令（每批最多 50 人，同时处理在线和离线战场玩家）
*/
func (slgTransferManager *SlgTransferManager) HandleForceKvkReturnBatch(ask *rpcpb.GameForceKvkReturnAsk) (*rpcpb.GameForceKvkReturnAnswer, error) {
	// 1. 校验本节点为 KvK 战场服并分页拉取本批次待返乡玩家主档
	if !slgTransferManager.appConfig.Node.IsKvkMode() || mongo.Db.DbPlayer == nil {
		return &rpcpb.GameForceKvkReturnAnswer{Ok: true}, nil
	}
	batchSize := int64(ask.GetBatchSize())
	if batchSize <= 0 || batchSize > 100 {
		batchSize = 50
	}
	docs, err := mongo.Db.DbPlayer.FindMany(mongo.All[db.DbPlayer](), mongo.NoSort[db.DbPlayer](), batchSize+1)
	if err != nil {
		return &rpcpb.GameForceKvkReturnAnswer{Ok: false}, nil
	}
	// 2. 逐人优先通知在线 PlayerActor 执行返乡，离线玩家则直接回写快照、摘城并清理 s1001
	var returned int32
	for idx, doc := range docs {
		if int64(idx) >= batchSize {
			break
		}
		// 优先尝试显式通知在线 PlayerActor 执行 KvK 返乡
		forceAns, forceErr := actor.CallProto[*rpcpb.PlayerForceReturnKvkAnswer](
			playeractor.PlayerActorID{PlayerID: doc.PlayerID},
			&rpcpb.PlayerForceReturnKvkAsk{OnlineRedirect: true},
		)
		if forceErr == nil && forceAns != nil && forceAns.GetOk() {
			returned++
			continue
		}
		// 离线战场玩家直接执行快照回写本服库 + 摘除临时城 + 清理 s1001
		slgTransferManager.slgWorldService.ForceRecallAllTroops(doc.PlayerID)
		_, _ = slgTransferManager.slgWorldService.RemoveCityForTransfer(doc.PlayerID, doc.CrossCityObjID, false)
		raw, _ := json.Marshal(doc)
		ans, callErr := rpc.CallGame(doc.HomeSectorID, rpcpb.GameRpcServiceClient.TransferPlayerIn, &rpcpb.GameTransferPlayerInAsk{
			ChangeType:       rpcpb.ChangeServerType_CHANGE_SERVER_CROSS_FIGHT_EXIT,
			FromServerId:     slgTransferManager.appConfig.Node.EffectiveServerID(),
			PlayerId:         doc.PlayerID,
			Account:          doc.Account,
			HomeSectorId:     doc.HomeSectorID,
			PlayerJson:       raw,
			IssueRedirectTok: false,
		})
		if callErr == nil && ans != nil && ans.GetOk() {
			_, _ = mongo.Db.DbPlayer.DeleteOne(doc.PlayerID)
			if mongo.Db.DbAccount != nil {
				dbAccountSchema := mongo.Schema[db.DbAccount]()
				accountRoleSchema := mongo.Schema[dbaccount.AccountRole]()
				_, _ = mongo.Db.DbAccount.UpdateOne(
					mongo.And(
						mongo.Eq(dbAccountSchema, &dbAccountSchema.Account, doc.Account),
						mongo.EqElem(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.PlayerID, doc.PlayerID),
					),
					mongo.Set(
						mongo.AssignPos(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.CurrentServerID, doc.HomeSectorID),
					),
				)
			}
			returned++
		} else {
			slog.Warn("offline kvk return failed", "playerId", doc.PlayerID, "error", callErr)
		}
	}
	// 3. 统计是否仍有未处理余量并返回本批次执行结果
	remaining := int32(0)
	if int64(len(docs)) > batchSize {
		remaining = int32(len(docs)) - returned
	}
	return &rpcpb.GameForceKvkReturnAnswer{
		Ok:             true,
		ReturnedCount:  returned,
		RemainingCount: remaining,
	}, nil
}
