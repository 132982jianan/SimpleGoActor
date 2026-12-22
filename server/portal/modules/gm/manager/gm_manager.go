package manager

import (
	"fmt"
	"strings"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/portal/modules/gateway/httputil"
	"simplegoactor/server/portal/modules/gm/model"
)

/*
Portal GM 调试与运维领域管理器，负责逻辑时钟调整、KvK 阶段推进、玩家发奖与全集群负载采集
*/
type GmManager struct{}

/*
功能: HandleClockAdvance 调用中心服推进或重置全集群逻辑时钟，并同步更新本节点时钟偏移
*/
func (gmManager *GmManager) HandleClockAdvance(gmClockAdvanceRequest *model.GmClockAdvanceRequest) (*model.GmClockAdvanceResponse, error) {
	// 1. 换算毫秒级快进偏移量
	deltaMillis := gmClockAdvanceRequest.DeltaMs
	if deltaMillis == 0 && gmClockAdvanceRequest.DeltaSec != 0 {
		deltaMillis = gmClockAdvanceRequest.DeltaSec * 1000
	}

	// 2. 调用中心服持久化并向全集群广播新的逻辑时钟偏移
	centerSyncClockAdvanceAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.SyncClockAdvance, &rpcpb.CenterSyncClockAdvanceAsk{
		DeltaMs:   deltaMillis,
		ResetZero: gmClockAdvanceRequest.Reset,
	})
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}

	// 3. 同步刷新 Portal 本节点时钟偏移并返回结果
	clock.SetOffsetMillis(centerSyncClockAdvanceAnswer.GetOffsetMs())
	return &model.GmClockAdvanceResponse{
		Ok:           centerSyncClockAdvanceAnswer.GetOk(),
		OffsetMs:     centerSyncClockAdvanceAnswer.GetOffsetMs(),
		ServerTimeMs: centerSyncClockAdvanceAnswer.GetServerTimeMs(),
	}, nil
}

/*
功能: HandleKvkAdvance 调用中心服推进或切换当前 KvK 赛程阶段
*/
func (gmManager *GmManager) HandleKvkAdvance(gmKvkAdvanceRequest *model.GmKvkAdvanceRequest) (*model.GmKvkAdvanceResponse, error) {
	// 1. 解析可选的目标阶段编号（未指定则按 -1 顺序推进）
	targetPhase := int32(-1)
	if gmKvkAdvanceRequest != nil && gmKvkAdvanceRequest.TargetPhase != nil {
		targetPhase = *gmKvkAdvanceRequest.TargetPhase
	}

	// 2. 调用中心服执行 KvK 阶段流转并返回最新阶段状态
	centerKvkAdminAdvanceAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.KvkAdminAdvancePhase, &rpcpb.CenterKvkAdminAdvanceAsk{
		TargetPhase: targetPhase,
	})
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	return &model.GmKvkAdvanceResponse{
		Ok:             centerKvkAdminAdvanceAnswer.GetOk(),
		Phase:          centerKvkAdminAdvanceAnswer.GetPhase(),
		PhaseEndTimeMs: centerKvkAdminAdvanceAnswer.GetPhaseEndTimeMs(),
		Message:        centerKvkAdminAdvanceAnswer.GetMessage(),
	}, nil
}

/*
功能: HandlePlayerGrant 定位玩家所在游戏服并发放指定或默认快捷礼包资源、道具、兵力与体力
*/
func (gmManager *GmManager) HandlePlayerGrant(gmPlayerGrantRequest *model.GmPlayerGrantRequest) (*model.GmPlayerGrantResponse, error) {
	// 1. 依据账号全局档自动解析目标玩家 ID 与当前所在游戏服号
	accountName := strings.TrimSpace(gmPlayerGrantRequest.Account)
	targetServerID := gmPlayerGrantRequest.ServerID
	playerID := gmPlayerGrantRequest.PlayerID

	if targetServerID <= 0 && accountName != "" && mongo.Db.DbAccount != nil {
		if accountDoc, err := mongo.Db.DbAccount.FindOne(accountName); err == nil && accountDoc != nil {
			if accountDoc.OnlineServerID > 0 {
				targetServerID = accountDoc.OnlineServerID
			} else if len(accountDoc.Players) > 0 {
				targetServerID = accountDoc.Players[0].CurrentServerID
			}
			if playerID == 0 && accountDoc.OnlinePlayerID > 0 {
				playerID = accountDoc.OnlinePlayerID
			}
		}
	}
	if targetServerID <= 0 {
		targetServerID = 1
	}

	// 2. 若未指定自定义发奖清单，则填充默认快捷测试礼包
	items := gmPlayerGrantRequest.Items
	troops := gmPlayerGrantRequest.Troops
	addStamina := gmPlayerGrantRequest.AddStamina
	if len(items) == 0 && len(troops) == 0 && addStamina == 0 {
		items = gmManager.buildDefaultGrantItems()
		troops = gmManager.buildDefaultGrantTroops()
		addStamina = 100
	}

	// 3. 通过跨进程 gRPC 调用目标游戏服完成在线/离线发奖
	gameGmGrantPlayerAnswer, err := rpc.CallGame(targetServerID, rpcpb.GameRpcServiceClient.GmGrantPlayer, &rpcpb.GameGmGrantPlayerAsk{
		PlayerId:   playerID,
		Account:    accountName,
		Items:      items,
		Troops:     troops,
		AddStamina: addStamina,
	})
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("调用 game-%d GM 发奖失败: %v", targetServerID, err))
	}
	return &model.GmPlayerGrantResponse{
		Ok:       gameGmGrantPlayerAnswer.GetOk(),
		ServerID: targetServerID,
		Message:  gameGmGrantPlayerAnswer.GetMessage(),
	}, nil
}

/*
功能: HandleClusterStatus 汇总全集群 Game/Alliance/Center 节点健康状态、大地图负载与 KvK 赛季信息
*/
func (gmManager *GmManager) HandleClusterStatus() *model.GmClusterStatusResponse {
	// 1. 从 etcd 服务发现拉取在线 Game、Alliance 与 Center 节点列表
	gameNodes := rpc.ListHealthyNodes(etcd.NodeKindGame)
	allianceNodes := rpc.ListHealthyNodes(etcd.NodeKindAlliance)
	centerNodes := rpc.ListHealthyNodes(etcd.NodeKindCenter)

	// 2. 逐台采集游戏服实时在线人数、地图对象、在途行军、战局与集结指标
	gameStats := make([]model.GmGameNodeStat, 0, len(gameNodes))
	for _, gameNode := range gameNodes {
		nodeStat := model.GmGameNodeStat{
			NodeID:     gameNode.NodeID,
			ServerID:   gameNode.RoutingID(),
			ServerMode: gameNode.ServerMode,
			WsURL:      gameNode.PublicWSURL(),
			RPCAddr:    fmt.Sprintf("%s:%d", gameNode.PrivateIP, gameNode.PrivateRPCPort),
			Healthy:    true,
		}
		if gameGetNodeStatsAnswer, err := rpc.CallGame(gameNode.RoutingID(), rpcpb.GameRpcServiceClient.GetNodeStats, &rpcpb.GameGetNodeStatsAsk{}); err == nil && gameGetNodeStatsAnswer != nil {
			nodeStat.OnlinePlayers = gameGetNodeStatsAnswer.GetOnlinePlayers()
			nodeStat.MapObjCount = gameGetNodeStatsAnswer.GetMapObjCount()
			nodeStat.ActiveTroops = gameGetNodeStatsAnswer.GetActiveTroops()
			nodeStat.ActiveBattles = gameGetNodeStatsAnswer.GetActiveBattles()
			nodeStat.ActiveRallies = gameGetNodeStatsAnswer.GetActiveRallies()
			nodeStat.ServerTimeMs = gameGetNodeStatsAnswer.GetServerTimeMs()
		}
		gameStats = append(gameStats, nodeStat)
	}

	// 3. 从中心服采集当前 KvK 赛季运行摘要并组装总览响应
	var kvkInfo *model.GmKvkStatusInfo
	if centerKvkGetInfoAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.KvkGetInfo, &rpcpb.CenterKvkGetInfoAsk{}); err == nil && centerKvkGetInfoAnswer != nil {
		kvkInfo = &model.GmKvkStatusInfo{
			SeasonID:       centerKvkGetInfoAnswer.GetSeasonId(),
			SeasonName:     centerKvkGetInfoAnswer.GetSeasonName(),
			Phase:          centerKvkGetInfoAnswer.GetPhase(),
			PhaseEndTimeMs: centerKvkGetInfoAnswer.GetPhaseEndTimeMs(),
			KvkServerID:    centerKvkGetInfoAnswer.GetKvkServerId(),
		}
	}

	return &model.GmClusterStatusResponse{
		ServerTimeMs:    clock.NowMillis(),
		OffsetMs:        clock.OffsetMillis(),
		Games:           gameStats,
		Alliances:       allianceNodes,
		AllianceRouting: rpc.GetAllianceRoutingSnapshot(),
		Centers:         centerNodes,
		Kvk:             kvkInfo,
	}
}

/*
功能: HandleAllianceReplace 校验并写入 etcd 联盟热备覆写路由表（对齐 LF replace_server，空串恢复默认槽位）
*/
func (gmManager *GmManager) HandleAllianceReplace(gmAllianceReplaceRequest *model.GmAllianceReplaceRequest) (*model.GmAllianceReplaceResponse, error) {
	// 1. 提取覆写表达式并先做格式与槽位范围前置校验
	replaceSpec := ""
	if gmAllianceReplaceRequest != nil {
		replaceSpec = gmAllianceReplaceRequest.ReplaceSpec
	}
	currentSnapshot := rpc.GetAllianceRoutingSnapshot()
	if _, _, err := rpc.ParseAllianceReplaceSpec(replaceSpec, currentSnapshot.ShardCount); err != nil {
		return nil, httputil.BadRequest(err.Error())
	}

	// 2. 持久化至 etcd 并触发全集群 Watch 实时生效
	updatedSnapshot, err := rpc.UpdateAllianceReplaceSpec(replaceSpec)
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("更新联盟热备路由覆写表失败: %v", err))
	}
	return &model.GmAllianceReplaceResponse{
		Ok:      true,
		Routing: updatedSnapshot,
	}, nil
}

/*
功能: buildDefaultGrantItems 构造 GM 一键测试礼包的默认资源与加速/迁服道具清单
*/
func (gmManager *GmManager) buildDefaultGrantItems() map[int32]int64 {
	// 1. 组装默认发放的四类基础资源、加速道具、迁服令与招募令清单并返回
	return map[int32]int64{
		1001:  500000,
		1002:  500000,
		1003:  300000,
		1004:  200000,
		50001: 20,
		50002: 10,
		50003: 5,
		50011: 10,
		50101: 2,
		50201: 2,
		50202: 2,
		50301: 5,
		50401: 3,
		50402: 3,
		50501: 20,
		50502: 15,
	}
}

/*
功能: buildDefaultGrantTroops 构造 GM 一键测试礼包的默认四兵种兵力清单
*/
func (gmManager *GmManager) buildDefaultGrantTroops() map[int32]int32 {
	return map[int32]int32{
		11: 3000,
		21: 2000,
		31: 2000,
		41: 2000,
	}
}
