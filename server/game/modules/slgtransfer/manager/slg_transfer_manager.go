package manager

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strings"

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
	transferactor "simplegoactor/server/game/modules/slgtransfer/actor"
	"simplegoactor/server/game/modules/slgtransfer/model"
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
}

/*
功能: transferActorID 构造本服唯一切服票据管理 SlgTransferActorID
*/
func (slgTransferManager *SlgTransferManager) transferActorID() transferactor.SlgTransferActorID {
	if slgTransferManager.appConfig == nil {
		return transferactor.SlgTransferActorID{ServerID: 0}
	}
	return transferactor.SlgTransferActorID{ServerID: slgTransferManager.appConfig.Node.EffectiveServerID()}
}

/*
功能: CallSlgTransferActorIssueToken 同步调用 SlgTransferActor 串行签发 30 秒一次性安全切服票据
*/
func (slgTransferManager *SlgTransferManager) CallSlgTransferActorIssueToken(account string, playerID int64, homeSectorID int32) string {
	// 1. 校验 Actor 运行时可用并同步向 SlgTransferActor 请求签发一次性票据
	if !actor.HasDefaultActorManager() {
		return ""
	}
	slgTransferTokenIssueAnswer, err := actor.CallProto[*rpcpb.SlgTransferTokenIssueAnswer](
		slgTransferManager.transferActorID(),
		&rpcpb.SlgTransferTokenIssueAsk{
			Account:      account,
			PlayerId:     playerID,
			HomeSectorId: homeSectorID,
		},
	)
	if err != nil || slgTransferTokenIssueAnswer == nil || !slgTransferTokenIssueAnswer.GetOk() {
		return ""
	}
	// 2. 返回签发的一次性切服票据字符串
	return slgTransferTokenIssueAnswer.GetToken()
}

/*
功能: CallSlgTransferActorPeekToken 同步调用 SlgTransferActor 只读查询跨服切服票据（用于解析真实账号路由，不核销票据）
*/
func (slgTransferManager *SlgTransferManager) CallSlgTransferActorPeekToken(token string) (*model.TransferTokenEntry, bool) {
	// 1. 校验票据非空并向 SlgTransferActor 发起只读查询（不拉起空闲 Actor）
	if token == "" || !actor.HasDefaultActorManager() {
		return nil, false
	}
	slgTransferTokenPeekAnswer, err := actor.CallProto[*rpcpb.SlgTransferTokenPeekAnswer](
		slgTransferManager.transferActorID(),
		&rpcpb.SlgTransferTokenPeekAsk{Token: token},
	)
	if err != nil || slgTransferTokenPeekAnswer == nil || !slgTransferTokenPeekAnswer.GetOk() {
		return nil, false
	}
	// 2. 组装只读凭证条目副本并返回
	return &model.TransferTokenEntry{
		Token:        slgTransferTokenPeekAnswer.GetToken(),
		Account:      slgTransferTokenPeekAnswer.GetAccount(),
		PlayerID:     slgTransferTokenPeekAnswer.GetPlayerId(),
		HomeSectorID: slgTransferTokenPeekAnswer.GetHomeSectorId(),
		ExpireAtMs:   slgTransferTokenPeekAnswer.GetExpireAtMs(),
	}, true
}

/*
功能: CallSlgTransferActorConsumeToken 同步调用 SlgTransferActor 原子核销一次性切服票据（仅允许消费一次，过期无效）
*/
func (slgTransferManager *SlgTransferManager) CallSlgTransferActorConsumeToken(token string) (*model.TransferTokenEntry, bool) {
	// 1. 校验票据非空并向 SlgTransferActor 请求原子核销（不拉起空闲 Actor）
	if token == "" || !actor.HasDefaultActorManager() {
		return nil, false
	}
	slgTransferTokenConsumeAnswer, err := actor.CallProto[*rpcpb.SlgTransferTokenConsumeAnswer](
		slgTransferManager.transferActorID(),
		&rpcpb.SlgTransferTokenConsumeAsk{Token: token},
	)
	if err != nil || slgTransferTokenConsumeAnswer == nil || !slgTransferTokenConsumeAnswer.GetOk() {
		return nil, false
	}
	// 2. 组装核销后的凭证条目并返回
	return &model.TransferTokenEntry{
		Token:        slgTransferTokenConsumeAnswer.GetToken(),
		Account:      slgTransferTokenConsumeAnswer.GetAccount(),
		PlayerID:     slgTransferTokenConsumeAnswer.GetPlayerId(),
		HomeSectorID: slgTransferTokenConsumeAnswer.GetHomeSectorId(),
		ExpireAtMs:   slgTransferTokenConsumeAnswer.GetExpireAtMs(),
	}, true
}

/*
功能: HandleIssueTransferToken 在 SlgTransferActor 邮箱内串行签发 30 秒一次性切服票据并惰性清理过期条目
*/
func (slgTransferManager *SlgTransferManager) HandleIssueTransferToken(
	slgTransferActor *transferactor.SlgTransferActor,
	slgTransferTokenIssueAsk *rpcpb.SlgTransferTokenIssueAsk,
) (*rpcpb.SlgTransferTokenIssueAnswer, error) {
	// 1. 生成 128 位随机十六进制一次性切服票据并懒初始化票据缓存表
	var randomBytes [16]byte
	_, _ = rand.Read(randomBytes[:])
	token := hex.EncodeToString(randomBytes[:])

	if slgTransferActor.State.TokenMap == nil {
		slgTransferActor.State.TokenMap = make(map[string]*model.TransferTokenEntry)
	}
	// 2. 串行惰性清理过期票据并登记新票据（30 秒有效期）
	nowMillis := clock.NowMillis()
	for cachedToken, tokenEntry := range slgTransferActor.State.TokenMap {
		if tokenEntry.ExpireAtMs < nowMillis {
			delete(slgTransferActor.State.TokenMap, cachedToken)
		}
	}
	slgTransferActor.State.TokenMap[token] = &model.TransferTokenEntry{
		Token:        token,
		Account:      slgTransferTokenIssueAsk.GetAccount(),
		PlayerID:     slgTransferTokenIssueAsk.GetPlayerId(),
		HomeSectorID: slgTransferTokenIssueAsk.GetHomeSectorId(),
		ExpireAtMs:   nowMillis + 30_000,
	}
	return &rpcpb.SlgTransferTokenIssueAnswer{Ok: true, Token: token}, nil
}

/*
功能: HandlePeekTransferToken 在 SlgTransferActor 邮箱内只读查询一次性切服票据（不核销）
*/
func (slgTransferManager *SlgTransferManager) HandlePeekTransferToken(
	slgTransferActor *transferactor.SlgTransferActor,
	slgTransferTokenPeekAsk *rpcpb.SlgTransferTokenPeekAsk,
) (*rpcpb.SlgTransferTokenPeekAnswer, error) {
	// 1. 校验票据存在性
	token := slgTransferTokenPeekAsk.GetToken()
	if token == "" || slgTransferActor.State.TokenMap == nil {
		return &rpcpb.SlgTransferTokenPeekAnswer{Ok: false}, nil
	}
	tokenEntry, ok := slgTransferActor.State.TokenMap[token]
	if !ok {
		return &rpcpb.SlgTransferTokenPeekAnswer{Ok: false}, nil
	}
	// 2. 过期时清理并返回无效，有效时返回只读字段不核销原票据
	if tokenEntry.ExpireAtMs < clock.NowMillis() {
		delete(slgTransferActor.State.TokenMap, token)
		return &rpcpb.SlgTransferTokenPeekAnswer{Ok: false}, nil
	}
	return &rpcpb.SlgTransferTokenPeekAnswer{
		Ok:           true,
		Token:        tokenEntry.Token,
		Account:      tokenEntry.Account,
		PlayerId:     tokenEntry.PlayerID,
		HomeSectorId: tokenEntry.HomeSectorID,
		ExpireAtMs:   tokenEntry.ExpireAtMs,
	}, nil
}

/*
功能: HandleConsumeTransferToken 在 SlgTransferActor 邮箱内原子核销一次性切服票据
*/
func (slgTransferManager *SlgTransferManager) HandleConsumeTransferToken(
	slgTransferActor *transferactor.SlgTransferActor,
	slgTransferTokenConsumeAsk *rpcpb.SlgTransferTokenConsumeAsk,
) (*rpcpb.SlgTransferTokenConsumeAnswer, error) {
	// 1. 校验票据存在性
	token := slgTransferTokenConsumeAsk.GetToken()
	if token == "" || slgTransferActor.State.TokenMap == nil {
		return &rpcpb.SlgTransferTokenConsumeAnswer{Ok: false}, nil
	}
	tokenEntry, ok := slgTransferActor.State.TokenMap[token]
	if !ok {
		return &rpcpb.SlgTransferTokenConsumeAnswer{Ok: false}, nil
	}
	// 2. 立即删除实现一次性原子核销并校验未过期
	delete(slgTransferActor.State.TokenMap, token)
	if tokenEntry.ExpireAtMs < clock.NowMillis() {
		return &rpcpb.SlgTransferTokenConsumeAnswer{Ok: false}, nil
	}
	return &rpcpb.SlgTransferTokenConsumeAnswer{
		Ok:           true,
		Token:        tokenEntry.Token,
		Account:      tokenEntry.Account,
		PlayerId:     tokenEntry.PlayerID,
		HomeSectorId: tokenEntry.HomeSectorID,
		ExpireAtMs:   tokenEntry.ExpireAtMs,
	}, nil
}

/*
功能: HandleShutdownTransfer 优雅停服关闭 SlgTransferActor
*/
func (slgTransferManager *SlgTransferManager) HandleShutdownTransfer(
	slgTransferActor *transferactor.SlgTransferActor,
) (*rpcpb.SlgTransferShutdownAnswer, error) {
	slgTransferActor.Close()
	return &rpcpb.SlgTransferShutdownAnswer{Ok: true}, nil
}

// ==================== 目标服接收迁入（GameRpc.TransferPlayerIn） ====================

/*
功能: HandleTransferPlayerIn 目标同构 game 节点接收跨服快照迁入（永久迁服 / 进 KvK / 出 KvK 返乡统一入口）
*/
func (slgTransferManager *SlgTransferManager) HandleTransferPlayerIn(gameTransferPlayerInAsk *rpcpb.GameTransferPlayerInAsk) (*rpcpb.GameTransferPlayerInAnswer, error) {
	// 1. 反序列化跨服投递的完整玩家主档快照并读取本服节点信息
	var playerDoc db.DbPlayer
	if err := json.Unmarshal(gameTransferPlayerInAsk.GetPlayerJson(), &playerDoc); err != nil {
		return &rpcpb.GameTransferPlayerInAnswer{
			Ok:        false,
			ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM),
			Message:   "unmarshal player snapshot failed",
		}, nil
	}

	selfServerID := slgTransferManager.appConfig.Node.EffectiveServerID()
	isKvk := slgTransferManager.appConfig.Node.IsKvkMode()
	nowMillis := clock.NowMillis()

	// 2. 按切服类型分支落城/解虚影、覆盖落库、同步跳表并按需签发一次性登录票据
	switch gameTransferPlayerInAsk.GetChangeType() {
	case rpcpb.ChangeServerType_CHANGE_SERVER_MIGRATE:
		// 永久迁服：在目标服落盘新主档并在安全区随机落点建城
		playerDoc.HomeSectorID = selfServerID
		playerDoc.CurrentServerID = selfServerID
		playerDoc.InCrossServer = 0
		playerDoc.SlgCityObjID = 0
		playerDoc.SlgCityX = 0
		playerDoc.SlgCityY = 0
		playerDoc.LastMigrateAtMs = nowMillis
		playerDoc.UpdatedAt = nowMillis

		cityObjID, newX, newY, ok := slgTransferManager.slgWorldService.CallSlgMapActorEnsureCity(
			playerDoc.PlayerID, playerDoc.Nickname, playerDoc.AllianceID, playerDoc.AllianceTag,
			playerDoc.HomeSectorID, playerDoc.SlgData.Buildings[1], playerDoc.SlgData.Power, 0,
		)
		if !ok {
			return &rpcpb.GameTransferPlayerInAnswer{
				Ok:        false,
				ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED),
				Message:   "目标服落城失败",
			}, nil
		}
		playerDoc.SlgCityObjID = cityObjID
		playerDoc.SlgCityX = newX
		playerDoc.SlgCityY = newY
		if mongo.Db.DbPlayer != nil {
			if err := mongo.Db.DbPlayer.Replace(playerDoc.PlayerID, &playerDoc); err != nil {
				return &rpcpb.GameTransferPlayerInAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN), Message: err.Error()}, nil
			}
		}
		slgTransferManager.rankService.PostServerRankActorUpsert(clientpb.RankType_RANK_TYPE_SLG_POWER, playerDoc.PlayerID, playerDoc.Nickname, playerDoc.AllianceTag, playerDoc.HomeSectorID, playerDoc.SlgData.Power)
		slgTransferManager.rankService.PostServerRankActorUpsert(clientpb.RankType_RANK_TYPE_SLG_KILL, playerDoc.PlayerID, playerDoc.Nickname, playerDoc.AllianceTag, playerDoc.HomeSectorID, playerDoc.SlgData.TotalKills)

		var transferToken string
		if gameTransferPlayerInAsk.GetIssueRedirectTok() {
			transferToken = slgTransferManager.CallSlgTransferActorIssueToken(playerDoc.Account, playerDoc.PlayerID, playerDoc.HomeSectorID)
		}
		return &rpcpb.GameTransferPlayerInAnswer{
			Ok:            true,
			TargetWsUrl:   slgTransferManager.appConfig.Node.PublicWSURL(),
			TransferToken: transferToken,
			CityObjId:     cityObjID,
			NewX:          newX,
			NewY:          newY,
		}, nil

	case rpcpb.ChangeServerType_CHANGE_SERVER_CROSS_FIGHT_ENTER:
		// 进入 KvK 跨服战场（game1001）：保留 homeSectorId 与联盟，按阵营分东西两区建临时主城
		if !isKvk {
			return &rpcpb.GameTransferPlayerInAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_KVK_NOT_FIGHTING)}, nil
		}
		playerDoc.CurrentServerID = selfServerID
		playerDoc.InCrossServer = selfServerID
		playerDoc.CrossCityObjID = 0
		playerDoc.UpdatedAt = nowMillis

		cityObjID, newX, newY, ok := slgTransferManager.slgWorldService.CallSlgMapActorEnsureCity(
			playerDoc.PlayerID, playerDoc.Nickname, playerDoc.AllianceID, playerDoc.AllianceTag,
			playerDoc.HomeSectorID, playerDoc.SlgData.Buildings[1], playerDoc.SlgData.Power, 0,
		)
		if !ok {
			return &rpcpb.GameTransferPlayerInAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)}, nil
		}
		playerDoc.CrossCityObjID = cityObjID
		playerDoc.CrossCityX = newX
		playerDoc.CrossCityY = newY
		if mongo.Db.DbPlayer != nil {
			if err := mongo.Db.DbPlayer.Replace(playerDoc.PlayerID, &playerDoc); err != nil {
				return &rpcpb.GameTransferPlayerInAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN), Message: err.Error()}, nil
			}
		}

		var transferToken string
		if gameTransferPlayerInAsk.GetIssueRedirectTok() {
			transferToken = slgTransferManager.CallSlgTransferActorIssueToken(playerDoc.Account, playerDoc.PlayerID, playerDoc.HomeSectorID)
		}
		return &rpcpb.GameTransferPlayerInAnswer{
			Ok:            true,
			TargetWsUrl:   slgTransferManager.appConfig.Node.PublicWSURL(),
			TransferToken: transferToken,
			CityObjId:     cityObjID,
			NewX:          newX,
			NewY:          newY,
		}, nil

	case rpcpb.ChangeServerType_CHANGE_SERVER_CROSS_FIGHT_EXIT:
		// 离开或赛终返乡（game1001 -> homeSectorId）：最新完整内城快照覆盖回写本服库 + 解除原服主城虚影！
		playerDoc.CurrentServerID = selfServerID
		playerDoc.InCrossServer = 0
		playerDoc.CrossCityObjID = 0
		playerDoc.CrossCityX = 0
		playerDoc.CrossCityY = 0
		playerDoc.UpdatedAt = nowMillis

		// 确保原服主城存在并解除 CROSS_WAR_SHADOW 虚影
		cityObjID, homeX, homeY, ok := slgTransferManager.slgWorldService.CallSlgMapActorEnsureCity(
			playerDoc.PlayerID, playerDoc.Nickname, playerDoc.AllianceID, playerDoc.AllianceTag,
			playerDoc.HomeSectorID, playerDoc.SlgData.Buildings[1], playerDoc.SlgData.Power, playerDoc.SlgCityObjID,
		)
		if ok {
			playerDoc.SlgCityObjID = cityObjID
			playerDoc.SlgCityX = homeX
			playerDoc.SlgCityY = homeY
			slgTransferManager.slgWorldService.CallSlgMapActorSetCityShadow(playerDoc.PlayerID, false)
		}
		if mongo.Db.DbPlayer != nil {
			if err := mongo.Db.DbPlayer.Replace(playerDoc.PlayerID, &playerDoc); err != nil {
				return &rpcpb.GameTransferPlayerInAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN), Message: err.Error()}, nil
			}
		}
		slgTransferManager.rankService.PostServerRankActorUpsert(clientpb.RankType_RANK_TYPE_SLG_POWER, playerDoc.PlayerID, playerDoc.Nickname, playerDoc.AllianceTag, playerDoc.HomeSectorID, playerDoc.SlgData.Power)
		slgTransferManager.rankService.PostServerRankActorUpsert(clientpb.RankType_RANK_TYPE_SLG_KILL, playerDoc.PlayerID, playerDoc.Nickname, playerDoc.AllianceTag, playerDoc.HomeSectorID, playerDoc.SlgData.TotalKills)

		var transferToken string
		if gameTransferPlayerInAsk.GetIssueRedirectTok() {
			transferToken = slgTransferManager.CallSlgTransferActorIssueToken(playerDoc.Account, playerDoc.PlayerID, playerDoc.HomeSectorID)
		}
		return &rpcpb.GameTransferPlayerInAnswer{
			Ok:            true,
			TargetWsUrl:   slgTransferManager.appConfig.Node.PublicWSURL(),
			TransferToken: transferToken,
			CityObjId:     playerDoc.SlgCityObjID,
			NewX:          playerDoc.SlgCityX,
			NewY:          playerDoc.SlgCityY,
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
	playerEntity := playerActor.State.Player
	globalConfig := config.Global()
	nowMillis := clock.NowMillis()
	cooldownRemainSec := int64(0)
	if playerEntity.Doc.LastMigrateAtMs > 0 {
		elapsedSec := (nowMillis - playerEntity.Doc.LastMigrateAtMs) / 1000
		if elapsedSec < int64(globalConfig.SlgMigrateCooldownSec) {
			cooldownRemainSec = int64(globalConfig.SlgMigrateCooldownSec) - elapsedSec
		}
	}

	activeTroops := slgTransferManager.slgWorldService.CallSlgMapActorCountPlayerTroops(playerEntity.Doc.PlayerID)
	itemCount := playerEntity.ItemCount(globalConfig.SlgMigrateItemId)

	// 2. 加载账号各服角色分布与 etcd 在线常规游戏服节点，筛选可选目标区服列表
	var accountDoc *db.DbAccount
	if mongo.Db.DbAccount != nil {
		accountDoc, _ = mongo.Db.DbAccount.FindOne(playerEntity.Doc.Account)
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
	targetSectors := make([]*clientpb.SlgMigrateTargetSector, 0, len(sectors))
	for _, sectorDoc := range sectors {
		if sectorDoc.SectorID == playerEntity.Doc.HomeSectorID {
			continue
		}
		hasRole := accountDoc != nil && slgTransferManager.hasRoleInHomeSector(accountDoc.Players, sectorDoc.SectorID)
		_, isHealthyNormal := healthyNormalMap[sectorDoc.SectorID]
		targetSectors = append(targetSectors, &clientpb.SlgMigrateTargetSector{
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
		CurrentSectorId:   playerEntity.Doc.HomeSectorID,
		MigrateItemCount:  itemCount,
		CooldownRemainSec: cooldownRemainSec,
		NoAllianceOk:      playerEntity.Doc.AllianceID == 0,
		NoMarchOk:         activeTroops == 0,
		NotInKvkOk:        !slgTransferManager.appConfig.Node.IsKvkMode(),
		ItemEnoughOk:      itemCount >= 1,
		Targets:           targetSectors,
	})
}

/*
功能: loadNormalSectors 从全局 db_sector 动态加载常规区服元数据（无库记录时回退至 etcd 在线常规服列表）
*/
func (slgTransferManager *SlgTransferManager) loadNormalSectors(healthyNormalMap map[int32]etcd.NodeInfo) []*db.DbSector {
	// 1. 优先从全局 db_sector 表读取常规区服配置，空表时回退为当前 etcd 在线常规节点
	var sectors []*db.DbSector
	if mongo.Db.DbSector != nil {
		if sectorDocs, err := mongo.Db.DbSector.FindMany(mongo.All[db.DbSector](), mongo.NoSort[db.DbSector](), 200); err == nil && len(sectorDocs) > 0 {
			sectors = sectorDocs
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
func (slgTransferManager *SlgTransferManager) replyMigrateError(playerActor *playeractor.PlayerActor, errorCode clientpb.ErrorCode) {
	slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MIGRATE_SERVER_RESP, &clientpb.SlgMigrateServerResp{Code: errorCode})
}

/*
功能: rollbackMigrateOut 永久迁服失败时返还移民令、解除冻结并下发错误码
*/
func (slgTransferManager *SlgTransferManager) rollbackMigrateOut(playerActor *playeractor.PlayerActor, itemID int32, errorCode clientpb.ErrorCode) {
	playerActor.State.Player.AddItem(itemID, 1)
	playerActor.State.Transferring = false
	slgTransferManager.replyMigrateError(playerActor, errorCode)
}

/*
功能: replyKvkEnterError 向客户端下发进入 KvK 战场失败错误码
*/
func (slgTransferManager *SlgTransferManager) replyKvkEnterError(playerActor *playeractor.PlayerActor, errorCode clientpb.ErrorCode) {
	slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_KVK_ENTER_RESP, &clientpb.SlgKvkEnterResp{Code: errorCode})
}

/*
功能: HandleMigrateServer 执行永久迁服（任意常规服间严格跨库搬迁：冻结 -> 校验 -> 扣令 -> 摘城 -> 跨服快照落库建城 -> 更新账号索引 -> 删源档 -> 推送自动重连）
*/
func (slgTransferManager *SlgTransferManager) HandleMigrateServer(playerActor *playeractor.PlayerActor, slgMigrateServerReq *clientpb.SlgMigrateServerReq) {
	playerEntity := playerActor.State.Player
	targetSectorID := slgMigrateServerReq.GetTargetSectorId()
	globalConfig := config.Global()
	nowMillis := clock.NowMillis()

	if slgTransferManager.appConfig.Node.IsKvkMode() {
		slgTransferManager.replyMigrateError(playerActor, clientpb.ErrorCode_SLG_MIGRATE_FORBIDDEN_IN_KVK)
		return
	}
	if targetSectorID <= 0 || targetSectorID == playerEntity.Doc.HomeSectorID {
		slgTransferManager.replyMigrateError(playerActor, clientpb.ErrorCode_SLG_MIGRATE_SAME_SECTOR)
		return
	}
	if playerEntity.Doc.AllianceID > 0 {
		slgTransferManager.replyMigrateError(playerActor, clientpb.ErrorCode_SLG_MIGRATE_NEED_LEAVE_ALLIANCE)
		return
	}
	if playerEntity.Doc.LastMigrateAtMs > 0 && (nowMillis-playerEntity.Doc.LastMigrateAtMs)/1000 < int64(globalConfig.SlgMigrateCooldownSec) {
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
		if accountDoc, _ := mongo.Db.DbAccount.FindOne(playerEntity.Doc.Account); accountDoc != nil && slgTransferManager.hasRoleInHomeSector(accountDoc.Players, targetSectorID) {
			slgTransferManager.replyMigrateError(playerActor, clientpb.ErrorCode_SLG_MIGRATE_TARGET_HAS_ROLE)
			return
		}
	}
	if !playerEntity.ConsumeItem(globalConfig.SlgMigrateItemId, 1) {
		slgTransferManager.replyMigrateError(playerActor, clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH)
		return
	}

	// 1. 冻结 PlayerActor 内城/出征操作并二次校验无在外部队后摘除源服主城
	playerActor.State.Transferring = true
	oldCityObjID := playerEntity.Doc.SlgCityObjID
	if ok, errorCode := slgTransferManager.slgWorldService.CallSlgMapActorRemoveCity(playerEntity.Doc.PlayerID, oldCityObjID, true); !ok {
		slgTransferManager.rollbackMigrateOut(playerActor, globalConfig.SlgMigrateItemId, errorCode)
		return
	}

	// 2. 导出完整 DbPlayer JSON 快照并跨服 gRPC 迁入目标游戏服
	snapshotBytes, _ := json.Marshal(playerEntity.Doc)
	gameTransferPlayerInAnswer, err := rpc.CallGame(targetSectorID, rpcpb.GameRpcServiceClient.TransferPlayerIn, &rpcpb.GameTransferPlayerInAsk{
		ChangeType:       rpcpb.ChangeServerType_CHANGE_SERVER_MIGRATE,
		FromServerId:     playerEntity.Doc.HomeSectorID,
		PlayerId:         playerEntity.Doc.PlayerID,
		Account:          playerEntity.Doc.Account,
		HomeSectorId:     targetSectorID,
		PlayerJson:       snapshotBytes,
		IssueRedirectTok: true,
	})
	if err != nil || gameTransferPlayerInAnswer == nil || !gameTransferPlayerInAnswer.GetOk() {
		_, _, _, _ = slgTransferManager.slgWorldService.CallSlgMapActorEnsureCity(
			playerEntity.Doc.PlayerID, playerEntity.Doc.Nickname, playerEntity.Doc.AllianceID, playerEntity.Doc.AllianceTag,
			playerEntity.Doc.HomeSectorID, playerEntity.CastleLevel(), playerEntity.Doc.SlgData.Power, oldCityObjID,
		)
		errorCode := clientpb.ErrorCode_SLG_MIGRATE_TARGET_UNAVAILABLE
		if gameTransferPlayerInAnswer != nil && gameTransferPlayerInAnswer.GetErrorCode() > 0 {
			errorCode = clientpb.ErrorCode(gameTransferPlayerInAnswer.GetErrorCode())
		}
		slgTransferManager.rollbackMigrateOut(playerActor, globalConfig.SlgMigrateItemId, errorCode)
		return
	}

	// 3. 更新 global.db_account 角色归属服、删除源服旧档与源服跳表
	fromSector := playerEntity.Doc.HomeSectorID
	if mongo.Db.DbAccount != nil {
		dbAccountSchema := mongo.Schema[db.DbAccount]()
		accountRoleSchema := mongo.Schema[dbaccount.AccountRole]()
		_, _ = mongo.Db.DbAccount.UpdateOne(
			mongo.And(
				mongo.Eq(dbAccountSchema, &dbAccountSchema.Account, playerEntity.Doc.Account),
				mongo.EqElem(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.PlayerID, playerEntity.Doc.PlayerID),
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
		_, _ = mongo.Db.DbPlayer.DeleteOne(playerEntity.Doc.PlayerID)
	}
	slgTransferManager.rankService.PostServerRankActorDelete(playerEntity.Doc.PlayerID)
	rpc.PostCenter(rpcpb.CenterRpcServiceClient.NotifyPlayerMigrated, &rpcpb.CenterNotifyMigratedAsk{
		PlayerId:   playerEntity.Doc.PlayerID,
		FromSector: fromSector,
		ToSector:   targetSectorID,
	})

	// 4. 推送无感自动重连重定向包并优雅关闭旧服会话与旧 PlayerActor
	slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MIGRATE_SERVER_RESP, &clientpb.SlgMigrateServerResp{
		Code:           clientpb.ErrorCode_ERROR_CODE_OK,
		TargetServerId: targetSectorID,
		TargetWsUrl:    gameTransferPlayerInAnswer.GetTargetWsUrl(),
		TransferToken:  gameTransferPlayerInAnswer.GetTransferToken(),
		NewX:           gameTransferPlayerInAnswer.GetNewX(),
		NewY:           gameTransferPlayerInAnswer.GetNewY(),
	})
	slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_SERVER_REDIRECT_PUSH, &clientpb.SlgServerRedirectPush{
		Reason:         clientpb.RedirectReason_REDIRECT_MIGRATE,
		FromServerId:   fromSector,
		TargetServerId: targetSectorID,
		TargetWsUrl:    gameTransferPlayerInAnswer.GetTargetWsUrl(),
		TransferToken:  gameTransferPlayerInAnswer.GetTransferToken(),
		NewX:           gameTransferPlayerInAnswer.GetNewX(),
		NewY:           gameTransferPlayerInAnswer.GetNewY(),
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
	playerEntity := playerActor.State.Player
	globalConfig := config.Global()
	slgKvkInfoResp := &clientpb.SlgKvkInfoResp{
		Code:              clientpb.ErrorCode_ERROR_CODE_OK,
		KvkServerId:       globalConfig.SlgKvkServerId,
		InKvkServer:       slgTransferManager.appConfig.Node.IsKvkMode(),
		TeleportItemCount: playerEntity.ItemCount(globalConfig.SlgKvkTeleportItemId),
	}
	// 2. 跨服向 Center 拉取当前赛季阶段、倒计时、个人积分与各区服总分并回发客户端
	if centerKvkGetInfoAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.KvkGetInfo, &rpcpb.CenterKvkGetInfoAsk{PlayerId: playerEntity.Doc.PlayerID}); err == nil && centerKvkGetInfoAnswer != nil {
		var centerInfo clientpb.SlgKvkInfoResp
		if proto.Unmarshal(centerKvkGetInfoAnswer.GetSectorScoresRaw(), &centerInfo) == nil {
			slgKvkInfoResp.SeasonId = centerInfo.GetSeasonId()
			slgKvkInfoResp.SeasonName = centerInfo.GetSeasonName()
			slgKvkInfoResp.Phase = centerInfo.GetPhase()
			slgKvkInfoResp.PhaseEndTimeMs = centerInfo.GetPhaseEndTimeMs()
			slgKvkInfoResp.MyKvkScore = centerInfo.GetMyKvkScore()
			slgKvkInfoResp.SectorScores = centerInfo.GetSectorScores()
		}
	}
	slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_KVK_INFO_RESP, slgKvkInfoResp)
}

/*
功能: HandleKvkEnter 进入 KvK 跨服战场（game1/2 -> game1001：原服主城置 CROSS_WAR_SHADOW 免战虚影，内城快照同步至 game1001 照常养成）
*/
func (slgTransferManager *SlgTransferManager) HandleKvkEnter(playerActor *playeractor.PlayerActor) {
	playerEntity := playerActor.State.Player
	globalConfig := config.Global()
	kvkServerID := globalConfig.SlgKvkServerId
	if kvkServerID <= 0 {
		kvkServerID = 1001
	}

	if slgTransferManager.appConfig.Node.IsKvkMode() {
		slgTransferManager.replyKvkEnterError(playerActor, clientpb.ErrorCode_SLG_KVK_ALREADY_IN)
		return
	}
	// 1. 校验 Center 当前是否处于激战期（Phase == 3）且无在外部队并扣除传送令
	centerKvkGetInfoAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.KvkGetInfo, &rpcpb.CenterKvkGetInfoAsk{PlayerId: playerEntity.Doc.PlayerID})
	if err != nil || centerKvkGetInfoAnswer == nil || centerKvkGetInfoAnswer.GetPhase() != 3 {
		slgTransferManager.replyKvkEnterError(playerActor, clientpb.ErrorCode_SLG_KVK_NOT_FIGHTING)
		return
	}
	if slgTransferManager.slgWorldService.CallSlgMapActorCountPlayerTroops(playerEntity.Doc.PlayerID) > 0 {
		slgTransferManager.replyKvkEnterError(playerActor, clientpb.ErrorCode_SLG_MIGRATE_HAS_ACTIVE_MARCH)
		return
	}
	if !playerEntity.ConsumeItem(globalConfig.SlgKvkTeleportItemId, 1) {
		slgTransferManager.replyKvkEnterError(playerActor, clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH)
		return
	}

	// 2. 原服主城置为 CROSS_WAR_SHADOW 虚影并跨服投递完整快照至 1001 战场
	playerActor.State.Transferring = true
	slgTransferManager.slgWorldService.CallSlgMapActorSetCityShadow(playerEntity.Doc.PlayerID, true)

	snapshotBytes, _ := json.Marshal(playerEntity.Doc)
	gameTransferPlayerInAnswer, err := rpc.CallGame(kvkServerID, rpcpb.GameRpcServiceClient.TransferPlayerIn, &rpcpb.GameTransferPlayerInAsk{
		ChangeType:       rpcpb.ChangeServerType_CHANGE_SERVER_CROSS_FIGHT_ENTER,
		FromServerId:     playerEntity.Doc.HomeSectorID,
		PlayerId:         playerEntity.Doc.PlayerID,
		Account:          playerEntity.Doc.Account,
		HomeSectorId:     playerEntity.Doc.HomeSectorID,
		PlayerJson:       snapshotBytes,
		IssueRedirectTok: true,
	})
	if err != nil || gameTransferPlayerInAnswer == nil || !gameTransferPlayerInAnswer.GetOk() {
		slgTransferManager.slgWorldService.CallSlgMapActorSetCityShadow(playerEntity.Doc.PlayerID, false)
		playerEntity.AddItem(globalConfig.SlgKvkTeleportItemId, 1)
		playerActor.State.Transferring = false
		slgTransferManager.replyKvkEnterError(playerActor, clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE)
		return
	}

	// 冻结并保存本服主档标记 inCrossServer=1001，同时更新 global.db_account.currentServerId=1001
	playerEntity.Doc.InCrossServer = kvkServerID
	playerEntity.Doc.CurrentServerID = kvkServerID
	slgTransferManager.playerService.PersistActor(playerActor)
	if mongo.Db.DbAccount != nil {
		dbAccountSchema := mongo.Schema[db.DbAccount]()
		accountRoleSchema := mongo.Schema[dbaccount.AccountRole]()
		_, _ = mongo.Db.DbAccount.UpdateOne(
			mongo.And(
				mongo.Eq(dbAccountSchema, &dbAccountSchema.Account, playerEntity.Doc.Account),
				mongo.EqElem(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.PlayerID, playerEntity.Doc.PlayerID),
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
		TargetWsUrl:   gameTransferPlayerInAnswer.GetTargetWsUrl(),
		TransferToken: gameTransferPlayerInAnswer.GetTransferToken(),
		NewX:          gameTransferPlayerInAnswer.GetNewX(),
		NewY:          gameTransferPlayerInAnswer.GetNewY(),
	})
	slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_SERVER_REDIRECT_PUSH, &clientpb.SlgServerRedirectPush{
		Reason:         clientpb.RedirectReason_REDIRECT_KVK_ENTER,
		FromServerId:   playerEntity.Doc.HomeSectorID,
		TargetServerId: kvkServerID,
		TargetWsUrl:    gameTransferPlayerInAnswer.GetTargetWsUrl(),
		TransferToken:  gameTransferPlayerInAnswer.GetTransferToken(),
		NewX:           gameTransferPlayerInAnswer.GetNewX(),
		NewY:           gameTransferPlayerInAnswer.GetNewY(),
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
	playerEntity := playerActor.State.Player
	if playerEntity == nil {
		return false
	}
	playerActor.State.Transferring = true
	slgTransferManager.slgWorldService.CallSlgMapActorRecallAllPlayerTroops(playerEntity.Doc.PlayerID)
	_, _ = slgTransferManager.slgWorldService.CallSlgMapActorRemoveCity(playerEntity.Doc.PlayerID, playerEntity.Doc.CrossCityObjID, false)

	// 2. 序列化最新完整内城快照并跨服 gRPC 迁回原归属服（同时解除原服虚影）
	homeSector := playerEntity.Doc.HomeSectorID
	if homeSector <= 0 {
		homeSector = 1
	}
	snapshotBytes, _ := json.Marshal(playerEntity.Doc)
	gameTransferPlayerInAnswer, err := rpc.CallGame(homeSector, rpcpb.GameRpcServiceClient.TransferPlayerIn, &rpcpb.GameTransferPlayerInAsk{
		ChangeType:       rpcpb.ChangeServerType_CHANGE_SERVER_CROSS_FIGHT_EXIT,
		FromServerId:     slgTransferManager.appConfig.Node.EffectiveServerID(),
		PlayerId:         playerEntity.Doc.PlayerID,
		Account:          playerEntity.Doc.Account,
		HomeSectorId:     homeSector,
		PlayerJson:       snapshotBytes,
		IssueRedirectTok: onlineRedirect && playerActor.State.SessionID > 0,
	})
	if err != nil || gameTransferPlayerInAnswer == nil || !gameTransferPlayerInAnswer.GetOk() {
		playerActor.State.Transferring = false
		return false
	}

	// 3. 清理 s1001.db_player 临时主档并恢复 global.db_account 当前所在服为原服
	if mongo.Db.DbPlayer != nil {
		_, _ = mongo.Db.DbPlayer.DeleteOne(playerEntity.Doc.PlayerID)
	}
	if mongo.Db.DbAccount != nil {
		dbAccountSchema := mongo.Schema[db.DbAccount]()
		accountRoleSchema := mongo.Schema[dbaccount.AccountRole]()
		_, _ = mongo.Db.DbAccount.UpdateOne(
			mongo.And(
				mongo.Eq(dbAccountSchema, &dbAccountSchema.Account, playerEntity.Doc.Account),
				mongo.EqElem(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.PlayerID, playerEntity.Doc.PlayerID),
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
			TargetWsUrl:   gameTransferPlayerInAnswer.GetTargetWsUrl(),
			TransferToken: gameTransferPlayerInAnswer.GetTransferToken(),
			HomeX:         gameTransferPlayerInAnswer.GetNewX(),
			HomeY:         gameTransferPlayerInAnswer.GetNewY(),
		})
		slgTransferManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_SERVER_REDIRECT_PUSH, &clientpb.SlgServerRedirectPush{
			Reason:         clientpb.RedirectReason_REDIRECT_KVK_EXIT,
			FromServerId:   slgTransferManager.appConfig.Node.EffectiveServerID(),
			TargetServerId: homeSector,
			TargetWsUrl:    gameTransferPlayerInAnswer.GetTargetWsUrl(),
			TransferToken:  gameTransferPlayerInAnswer.GetTransferToken(),
			NewX:           gameTransferPlayerInAnswer.GetNewX(),
			NewY:           gameTransferPlayerInAnswer.GetNewY(),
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
func (slgTransferManager *SlgTransferManager) HandleForceKvkReturnBatch(gameForceKvkReturnAsk *rpcpb.GameForceKvkReturnAsk) (*rpcpb.GameForceKvkReturnAnswer, error) {
	// 1. 校验本节点为 KvK 战场服并分页拉取本批次待返乡玩家主档
	if !slgTransferManager.appConfig.Node.IsKvkMode() || mongo.Db.DbPlayer == nil {
		return &rpcpb.GameForceKvkReturnAnswer{Ok: true}, nil
	}
	batchSize := int64(gameForceKvkReturnAsk.GetBatchSize())
	if batchSize <= 0 || batchSize > 100 {
		batchSize = 50
	}
	playerDocs, err := mongo.Db.DbPlayer.FindMany(mongo.All[db.DbPlayer](), mongo.NoSort[db.DbPlayer](), batchSize+1)
	if err != nil {
		return &rpcpb.GameForceKvkReturnAnswer{Ok: false}, nil
	}
	// 2. 逐人优先通知在线 PlayerActor 执行返乡，离线玩家则直接回写快照、摘城并清理 s1001
	var returned int32
	for index, playerDoc := range playerDocs {
		if int64(index) >= batchSize {
			break
		}
		// 优先尝试显式通知在线 PlayerActor 执行 KvK 返乡
		playerForceReturnKvkAnswer, forceReturnErr := actor.CallProto[*rpcpb.PlayerForceReturnKvkAnswer](
			playeractor.PlayerActorID{PlayerID: playerDoc.PlayerID},
			&rpcpb.PlayerForceReturnKvkAsk{OnlineRedirect: true},
		)
		if forceReturnErr == nil && playerForceReturnKvkAnswer != nil && playerForceReturnKvkAnswer.GetOk() {
			returned++
			continue
		}
		// 离线战场玩家直接执行快照回写本服库 + 摘除临时城 + 清理 s1001
		slgTransferManager.slgWorldService.CallSlgMapActorRecallAllPlayerTroops(playerDoc.PlayerID)
		_, _ = slgTransferManager.slgWorldService.CallSlgMapActorRemoveCity(playerDoc.PlayerID, playerDoc.CrossCityObjID, false)
		snapshotBytes, _ := json.Marshal(playerDoc)
		gameTransferPlayerInAnswer, callErr := rpc.CallGame(playerDoc.HomeSectorID, rpcpb.GameRpcServiceClient.TransferPlayerIn, &rpcpb.GameTransferPlayerInAsk{
			ChangeType:       rpcpb.ChangeServerType_CHANGE_SERVER_CROSS_FIGHT_EXIT,
			FromServerId:     slgTransferManager.appConfig.Node.EffectiveServerID(),
			PlayerId:         playerDoc.PlayerID,
			Account:          playerDoc.Account,
			HomeSectorId:     playerDoc.HomeSectorID,
			PlayerJson:       snapshotBytes,
			IssueRedirectTok: false,
		})
		if callErr == nil && gameTransferPlayerInAnswer != nil && gameTransferPlayerInAnswer.GetOk() {
			_, _ = mongo.Db.DbPlayer.DeleteOne(playerDoc.PlayerID)
			if mongo.Db.DbAccount != nil {
				dbAccountSchema := mongo.Schema[db.DbAccount]()
				accountRoleSchema := mongo.Schema[dbaccount.AccountRole]()
				_, _ = mongo.Db.DbAccount.UpdateOne(
					mongo.And(
						mongo.Eq(dbAccountSchema, &dbAccountSchema.Account, playerDoc.Account),
						mongo.EqElem(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.PlayerID, playerDoc.PlayerID),
					),
					mongo.Set(
						mongo.AssignPos(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.CurrentServerID, playerDoc.HomeSectorID),
					),
				)
			}
			returned++
		} else {
			slog.Warn("offline kvk return failed", "playerId", playerDoc.PlayerID, "error", callErr)
		}
	}
	// 3. 统计是否仍有未处理余量并返回本批次执行结果
	remaining := int32(0)
	if int64(len(playerDocs)) > batchSize {
		remaining = int32(len(playerDocs)) - returned
	}
	return &rpcpb.GameForceKvkReturnAnswer{
		Ok:             true,
		ReturnedCount:  returned,
		RemainingCount: remaining,
	}, nil
}
