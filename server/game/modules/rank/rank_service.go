package rank

import (
	"encoding/json"
	"time"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	rankactor "simplegoactor/server/game/modules/rank/actor"
	"simplegoactor/server/game/modules/rank/manager"
)

/*
本服内存跳表排行与 KvK 跨服排行查询代理对外唯一服务入口
*/
type RankService struct {
	appConfig    *config.AppConfig    `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	actorManager *actor.ActorManager  `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	rankManager  *manager.RankManager `inject:""` //在 ServerRankActor 内执行本服跳表排行更新、查询与定时刷盘

	stopCh chan struct{} //通知后台常驻协程优雅退出的关闭信号通道
}

/*
功能: Name 返回当前生命周期服务名称用于日志与停服追踪
*/
func (rankService *RankService) Name() string { return "RankService" }

/*
功能: Order 返回当前服务在 Lifecycle 中的启动优先级顺序
*/
func (rankService *RankService) Order() int { return di.OrderRank }

/*
功能: Init 初始化当前服务的运行期内部数据结构与前置状态
*/
func (rankService *RankService) Init() error {
	rankService.stopCh = make(chan struct{})
	return nil
}

/*
功能: actorID 构造当前服务在单服内对应的单例 ActorID 路由键
*/
func (rankService *RankService) actorID() rankactor.ServerRankActorID {
	return rankactor.ServerRankActorID{ServerID: rankService.appConfig.Node.EffectiveServerID()}
}

/*
功能: Start 启动 30 秒周期本服跳表异步刷盘循环
*/
func (rankService *RankService) Start() error {
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-rankService.stopCh:
				return
			case <-ticker.C:
				_ = rankService.actorManager.PostProto(rankService.actorID(), &rpcpb.ServerRankOpAsk{OpType: manager.LocalRankOpFlush})
			}
		}
	}()
	return nil
}

/*
功能: Stop 优雅停止当前服务并释放网络连接、定时任务与 Actor 资源
*/
func (rankService *RankService) Stop() error {
	if rankService.stopCh != nil {
		select {
		case <-rankService.stopCh:
		default:
			close(rankService.stopCh)
		}
	}
	return actor.FinalizeProtoWith[rankactor.ServerRankActorID](rankService.actorManager, &rpcpb.ServerRankShutdownAsk{})
}

/*
功能: HandleServerRankOp 在 ServerRankActor 邮箱内处理本服跳表榜更新、查询、删除与刷盘
*/
func (rankService *RankService) HandleServerRankOp(rankActor *rankactor.ServerRankActor, ask *rpcpb.ServerRankOpAsk) (*rpcpb.ServerRankOpAnswer, error) {
	return rankService.rankManager.HandleServerRankOp(rankActor, ask)
}

/*
功能: HandleServerRankShutdown 优雅停服时刷盘本服排行榜并关闭 ServerRankActor
*/
func (rankService *RankService) HandleServerRankShutdown(rankActor *rankactor.ServerRankActor, _ *rpcpb.ServerRankShutdownAsk) (*rpcpb.ServerRankShutdownAnswer, error) {
	return rankService.rankManager.HandleServerRankShutdown(rankActor)
}

/*
功能: PostUpdateScore 异步更新本服跳表分值（战力/击杀/联盟战力）
*/
func (rankService *RankService) PostUpdateScore(rankType clientpb.RankType, entityID int64, name string, tag string, sectorID int32, score int64) {
	payload, _ := json.Marshal(map[string]any{
		"rankType": int32(rankType),
		"entityId": entityID,
		"name":     name,
		"tag":      tag,
		"sectorId": sectorID,
		"score":    score,
	})
	_ = rankService.actorManager.PostProto(rankService.actorID(), &rpcpb.ServerRankOpAsk{
		OpType:  manager.LocalRankOpUpsert,
		Payload: payload,
	})
}

/*
功能: PostRemovePlayer 迁服时从本服跳表摘除玩家条目
*/
func (rankService *RankService) PostRemovePlayer(playerID int64) {
	payload, _ := json.Marshal(map[string]any{
		"rankType": int32(0),
		"entityId": playerID,
	})
	_ = rankService.actorManager.PostProto(rankService.actorID(), &rpcpb.ServerRankOpAsk{
		OpType:  manager.LocalRankOpDelete,
		Payload: payload,
	})
}

/*
功能: QueryRank 查询本服榜（走本进程跳表）或 KvK 跨服三榜（代理调用 Center）
*/
func (rankService *RankService) QueryRank(rankType clientpb.RankType, topN int32, playerID int64, allianceID int64, homeSectorID int32) *clientpb.RankListResp {
	entityID := playerID
	if rankType == clientpb.RankType_RANK_TYPE_SLG_ALLIANCE_POWER || rankType == clientpb.RankType_RANK_TYPE_KVK_ALLIANCE_SCORE {
		entityID = allianceID
	} else if rankType == clientpb.RankType_RANK_TYPE_KVK_SECTOR_SCORE {
		entityID = int64(homeSectorID)
	}

	if rankType == clientpb.RankType_RANK_TYPE_KVK_PLAYER_SCORE ||
		rankType == clientpb.RankType_RANK_TYPE_KVK_ALLIANCE_SCORE ||
		rankType == clientpb.RankType_RANK_TYPE_KVK_SECTOR_SCORE {
		ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.CrossRankQuery, &rpcpb.CenterCrossRankQueryAsk{
			RankType: int32(rankType),
			TopN:     topN,
			EntityId: entityID,
		})
		if err != nil || ans == nil || ans.GetErrorCode() != 0 {
			return &clientpb.RankListResp{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE, RankType: rankType}
		}
		var resp clientpb.RankListResp
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &resp)
		return &resp
	}

	payload, _ := json.Marshal(map[string]any{
		"rankType": int32(rankType),
		"topN":     topN,
		"entityId": entityID,
	})
	ans, err := actor.CallProtoWith[*rpcpb.ServerRankOpAnswer](rankService.actorManager, rankService.actorID(), &rpcpb.ServerRankOpAsk{
		OpType:  manager.LocalRankOpQuery,
		Payload: payload,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		return &clientpb.RankListResp{Code: clientpb.ErrorCode_RANK_TYPE_INVALID, RankType: rankType}
	}
	var resp clientpb.RankListResp
	_ = proto.Unmarshal(ans.GetPayload(), &resp)
	return &resp
}
