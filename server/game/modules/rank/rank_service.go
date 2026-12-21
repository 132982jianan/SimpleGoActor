package rank

import (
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
				_ = rankService.actorManager.PostProto(rankService.actorID(), &rpcpb.ServerRankFlushAsk{})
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
功能: HandleUpsertServerRankScore Actor 邮箱回调：更新或插入本服榜单分值
*/
func (rankService *RankService) HandleUpsertServerRankScore(rankActor *rankactor.ServerRankActor, ask *rpcpb.ServerRankUpsertAsk) (*rpcpb.ServerRankUpsertAnswer, error) {
	return rankService.rankManager.HandleUpsertServerRankScore(rankActor, ask)
}

/*
功能: HandleDeleteServerRankEntity Actor 邮箱回调：从本服榜单摘除实体
*/
func (rankService *RankService) HandleDeleteServerRankEntity(rankActor *rankactor.ServerRankActor, ask *rpcpb.ServerRankDeleteAsk) (*rpcpb.ServerRankDeleteAnswer, error) {
	return rankService.rankManager.HandleDeleteServerRankEntity(rankActor, ask)
}

/*
功能: HandleQueryServerRankBoard Actor 邮箱回调：查询本服榜单 Top-N 与自身名次
*/
func (rankService *RankService) HandleQueryServerRankBoard(rankActor *rankactor.ServerRankActor, ask *rpcpb.ServerRankQueryAsk) (*rpcpb.ServerRankQueryAnswer, error) {
	return rankService.rankManager.HandleQueryServerRankBoard(rankActor, ask)
}

/*
功能: HandleFlushServerRankBoards Actor 邮箱回调：定时持久化本服脏排行榜快照
*/
func (rankService *RankService) HandleFlushServerRankBoards(rankActor *rankactor.ServerRankActor, ask *rpcpb.ServerRankFlushAsk) (*rpcpb.ServerRankFlushAnswer, error) {
	return rankService.rankManager.HandleFlushServerRankBoards(rankActor, ask)
}

/*
功能: HandleShutdownServerRank 优雅停服时刷盘本服排行榜并关闭 ServerRankActor
*/
func (rankService *RankService) HandleShutdownServerRank(rankActor *rankactor.ServerRankActor, _ *rpcpb.ServerRankShutdownAsk) (*rpcpb.ServerRankShutdownAnswer, error) {
	return rankService.rankManager.HandleShutdownServerRank(rankActor)
}

/*
功能: PostUpdateScore 异步更新本服跳表分值（战力/击杀/联盟战力）
*/
func (rankService *RankService) PostUpdateScore(rankType clientpb.RankType, entityID int64, name string, tag string, sectorID int32, score int64) {
	_ = rankService.actorManager.PostProto(rankService.actorID(), &rpcpb.ServerRankUpsertAsk{
		RankType: int32(rankType),
		EntityId: entityID,
		Name:     name,
		Tag:      tag,
		SectorId: sectorID,
		Score:    score,
	})
}

/*
功能: PostRemovePlayer 迁服时从本服跳表摘除玩家条目
*/
func (rankService *RankService) PostRemovePlayer(playerID int64) {
	_ = rankService.actorManager.PostProto(rankService.actorID(), &rpcpb.ServerRankDeleteAsk{
		RankType: 0,
		EntityId: playerID,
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

	ans, err := actor.CallProtoWith[*rpcpb.ServerRankQueryAnswer](
		rankService.actorManager,
		rankService.actorID(),
		&rpcpb.ServerRankQueryAsk{
			RankType: int32(rankType),
			TopN:     topN,
			EntityId: entityID,
		},
	)
	if err != nil || ans == nil || !ans.GetOk() {
		return &clientpb.RankListResp{Code: clientpb.ErrorCode_RANK_TYPE_INVALID, RankType: rankType}
	}
	var resp clientpb.RankListResp
	_ = proto.Unmarshal(ans.GetPayloadRaw(), &resp)
	return &resp
}
