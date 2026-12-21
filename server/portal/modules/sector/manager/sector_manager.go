package manager

import (
	"sort"
	"strconv"
	"strings"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	accountsub "simplegoactor/server/common/db/subdoc/account"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/portal/modules/sector/model"
)

/*
Portal 区服路由领域管理器，负责默认区服元数据初始化、账号角色映射与直连网关路由拼装
*/
type SectorManager struct {
	cluster *rpc.Cluster `inject:""` //检测集群 Game/Alliance/Center 核心节点健康在线状态
}

/*
功能: EnsureDefaultSectors 初始化并确保 1服~5服 默认区服元数据落库且按区服 ID 升序返回
*/
func (sectorManager *SectorManager) EnsureDefaultSectors() []*db.DbSector {
	// 1. 构造 1~5 常规服默认区服定义清单
	nowMs := clock.NowMillis()
	defaults := []*db.DbSector{
		{SectorID: 1, Name: "1服 · 荣耀王国", CrossBlockID: 1, Status: 1, AllowMigrateIn: true, OpenAtMillis: nowMs},
		{SectorID: 2, Name: "2服 · 苍穹帝国", CrossBlockID: 1, Status: 1, AllowMigrateIn: true, OpenAtMillis: nowMs},
		{SectorID: 3, Name: "3服 · 烈焰圣域", CrossBlockID: 1, Status: 1, AllowMigrateIn: true, OpenAtMillis: nowMs},
		{SectorID: 4, Name: "4服 · 冰霜北境", CrossBlockID: 1, Status: 1, AllowMigrateIn: true, OpenAtMillis: nowMs},
		{SectorID: 5, Name: "5服 · 星辰远征", CrossBlockID: 1, Status: 1, AllowMigrateIn: true, OpenAtMillis: nowMs},
	}
	if mongo.Db.DbSector == nil {
		return defaults
	}

	// 2. 读取已存在的区服记录并补写缺失的默认区服
	existingSectors, err := mongo.Db.DbSector.FindMany(mongo.All[db.DbSector](), mongo.NoSort[db.DbSector](), 100)
	existsMap := make(map[int32]*db.DbSector, len(existingSectors))
	if err == nil {
		for _, existingSector := range existingSectors {
			existsMap[existingSector.SectorID] = existingSector
		}
	}
	for _, defaultSector := range defaults {
		if _, ok := existsMap[defaultSector.SectorID]; !ok {
			_, _ = mongo.Db.DbSector.Insert(defaultSector)
			existsMap[defaultSector.SectorID] = defaultSector
		}
	}

	// 3. 按区服 ID 升序整理返回结果
	result := make([]*db.DbSector, 0, len(existsMap))
	for _, sectorDoc := range existsMap {
		result = append(result, sectorDoc)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].SectorID < result[j].SectorID })
	return result
}

/*
功能: HandleGetSectors 聚合常规区服列表、账号在各服角色摘要及直连 WS 地址（若在 KvK 1001 则自动引导至 game1001）
*/
func (sectorManager *SectorManager) HandleGetSectors(rawAccount string) *model.SectorsResponse {
	// 1. 拉取区服元数据、etcd 健康游戏服节点表与全局账号角色摘要
	accountName := strings.TrimSpace(rawAccount)
	sectors := sectorManager.EnsureDefaultSectors()
	healthyGameNodes := rpc.ListHealthyNodes(etcd.NodeKindGame)
	serverID2NodeMap := make(map[int32]etcd.NodeInfo, len(healthyGameNodes))
	for _, nodeInfo := range healthyGameNodes {
		serverID2NodeMap[nodeInfo.RoutingID()] = nodeInfo
	}

	var dbAccount *db.DbAccount
	if accountName != "" && mongo.Db.DbAccount != nil {
		dbAccount, _ = mongo.Db.DbAccount.FindOne(accountName)
	}

	kvkServerID := config.Global().SlgKvkServerId
	if kvkServerID <= 0 {
		kvkServerID = 1001
	}

	// 2. 逐区服拼装角色状态、KvK 跨服标记与客户端直连 WS 网关地址
	items := make([]model.SectorItemResponse, 0, len(sectors))
	for _, sectorDoc := range sectors {
		item := model.SectorItemResponse{
			SectorID:        sectorDoc.SectorID,
			Name:            sectorDoc.Name,
			Status:          sectorDoc.Status,
			AllowMigrateIn:  sectorDoc.AllowMigrateIn,
			RegisteredCount: sectorDoc.RegisteredCount,
			CurrentServerID: sectorDoc.SectorID,
		}

		if dbAccount != nil {
			if role := sectorManager.findRoleByHomeSector(dbAccount.Players, sectorDoc.SectorID); role != nil {
				item.HasRole = true
				item.PlayerID = strconv.FormatInt(role.PlayerID, 10)
				item.Nickname = role.Nickname
				item.CastleLevel = role.CastleLevel
				item.Power = role.Power
				if role.CurrentServerID > 0 {
					item.CurrentServerID = role.CurrentServerID
				}
				if item.CurrentServerID == kvkServerID {
					item.InKvk = true
				}
			}
		}

		targetServerID := item.CurrentServerID
		if targetNode, ok := serverID2NodeMap[targetServerID]; ok {
			item.Healthy = true
			item.ConnectWsURL = targetNode.PublicWSURL()
		} else if homeNode, ok := serverID2NodeMap[sectorDoc.SectorID]; ok {
			item.Healthy = !item.InKvk
			item.ConnectWsURL = homeNode.PublicWSURL()
		}
		items = append(items, item)
	}

	// 3. 从中心服同步全局逻辑时钟偏移并组装最终选服列表响应
	serverTimeMs := clock.NowMillis()
	if clockAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.GetClockOffset, &rpcpb.CenterGetClockOffsetAsk{}); err == nil && clockAnswer != nil {
		clock.SetOffsetMillis(clockAnswer.GetOffsetMs())
		serverTimeMs = clockAnswer.GetServerTimeMs()
	}

	return &model.SectorsResponse{
		Account:      accountName,
		ServerTimeMs: serverTimeMs,
		ClusterReady: sectorManager.cluster.HasHealthyNodes(etcd.NodeKindGame, etcd.NodeKindAlliance, etcd.NodeKindCenter),
		Sectors:      items,
	}
}

/*
功能: findRoleByHomeSector 按归属区服从账号角色摘要列表中查找角色
*/
func (sectorManager *SectorManager) findRoleByHomeSector(roles []accountsub.AccountRole, homeSectorID int32) *accountsub.AccountRole {
	for index := range roles {
		if roles[index].HomeSectorID == homeSectorID {
			return &roles[index]
		}
	}
	return nil
}
