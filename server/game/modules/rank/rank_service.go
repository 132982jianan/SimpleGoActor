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
	appConfig   *config.AppConfig    `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	rankManager *manager.RankManager `inject:""` //在 ServerRankActor 内执行本服跳表排行更新、查询与定时刷盘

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
	// 1. 启动后台定时协程，每 30 秒向本服 ServerRankActor 投递一次异步刷盘指令
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			// 2. 监听停服信号安全退出，定时触发时投递刷盘消息
			select {
			case <-rankService.stopCh:
				return
			case <-ticker.C:
				_ = actor.PostProto(rankService.actorID(), &rpcpb.ServerRankFlushAsk{})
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
	return actor.FinalizeProto[rankactor.ServerRankActorID](&rpcpb.ServerRankShutdownAsk{})
}

/*
功能: HandleUpsertServerRankScore Actor 邮箱回调：更新或插入本服榜单分值
*/
func (rankService *RankService) HandleUpsertServerRankScore(serverRankActor *rankactor.ServerRankActor, serverRankUpsertAsk *rpcpb.ServerRankUpsertAsk) (*rpcpb.ServerRankUpsertAnswer, error) {
	return rankService.rankManager.HandleUpsertServerRankScore(serverRankActor, serverRankUpsertAsk)
}

/*
功能: HandleDeleteServerRankEntity Actor 邮箱回调：从本服榜单摘除实体
*/
func (rankService *RankService) HandleDeleteServerRankEntity(serverRankActor *rankactor.ServerRankActor, serverRankDeleteAsk *rpcpb.ServerRankDeleteAsk) (*rpcpb.ServerRankDeleteAnswer, error) {
	return rankService.rankManager.HandleDeleteServerRankEntity(serverRankActor, serverRankDeleteAsk)
}

/*
功能: HandleQueryServerRankBoard Actor 邮箱回调：查询本服榜单 Top-N 与自身名次
*/
func (rankService *RankService) HandleQueryServerRankBoard(serverRankActor *rankactor.ServerRankActor, serverRankQueryAsk *rpcpb.ServerRankQueryAsk) (*rpcpb.ServerRankQueryAnswer, error) {
	return rankService.rankManager.HandleQueryServerRankBoard(serverRankActor, serverRankQueryAsk)
}

/*
功能: HandleFlushServerRankBoards Actor 邮箱回调：定时持久化本服脏排行榜快照
*/
func (rankService *RankService) HandleFlushServerRankBoards(serverRankActor *rankactor.ServerRankActor, serverRankFlushAsk *rpcpb.ServerRankFlushAsk) (*rpcpb.ServerRankFlushAnswer, error) {
	return rankService.rankManager.HandleFlushServerRankBoards(serverRankActor, serverRankFlushAsk)
}

/*
功能: HandleShutdownServerRank 优雅停服时刷盘本服排行榜并关闭 ServerRankActor
*/
func (rankService *RankService) HandleShutdownServerRank(serverRankActor *rankactor.ServerRankActor, _ *rpcpb.ServerRankShutdownAsk) (*rpcpb.ServerRankShutdownAnswer, error) {
	return rankService.rankManager.HandleShutdownServerRank(serverRankActor)
}

/*
功能: PostServerRankActorUpsert 异步向 ServerRankActor 投递更新本服跳表分值（战力/击杀/联盟战力）
*/
func (rankService *RankService) PostServerRankActorUpsert(rankType clientpb.RankType, entityID int64, name string, tag string, sectorID int32, score int64) {
	_ = actor.PostProto(rankService.actorID(), &rpcpb.ServerRankUpsertAsk{
		RankType: int32(rankType),
		EntityId: entityID,
		Name:     name,
		Tag:      tag,
		SectorId: sectorID,
		Score:    score,
	})
}

/*
功能: PostServerRankActorDelete 迁服时异步向 ServerRankActor 投递摘除玩家条目
*/
func (rankService *RankService) PostServerRankActorDelete(playerID int64) {
	_ = actor.PostProto(rankService.actorID(), &rpcpb.ServerRankDeleteAsk{
		RankType: 0,
		EntityId: playerID,
	})
}

/*
功能: QueryRank 查询本服榜（走本进程跳表）或 KvK 跨服三榜（代理调用 Center）
*/
func (rankService *RankService) QueryRank(rankType clientpb.RankType, topN int32, playerID int64, allianceID int64, homeSectorID int32) *clientpb.RankListResp {
	// 1. 根据榜单维度确定查询“自身名次”所对应的实体 ID（个人/联盟/区服）
	entityID := playerID
	if rankType == clientpb.RankType_RANK_TYPE_SLG_ALLIANCE_POWER || rankType == clientpb.RankType_RANK_TYPE_KVK_ALLIANCE_SCORE {
		entityID = allianceID
	} else if rankType == clientpb.RankType_RANK_TYPE_KVK_SECTOR_SCORE {
		entityID = int64(homeSectorID)
	}

	// 2. KvK 跨服三榜代理调用 Center 获取全区排行快照
	if rankType == clientpb.RankType_RANK_TYPE_KVK_PLAYER_SCORE ||
		rankType == clientpb.RankType_RANK_TYPE_KVK_ALLIANCE_SCORE ||
		rankType == clientpb.RankType_RANK_TYPE_KVK_SECTOR_SCORE {
		centerCrossRankQueryAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.CrossRankQuery, &rpcpb.CenterCrossRankQueryAsk{
			RankType: int32(rankType),
			TopN:     topN,
			EntityId: entityID,
		})
		if err != nil || centerCrossRankQueryAnswer == nil || centerCrossRankQueryAnswer.GetErrorCode() != 0 {
			return &clientpb.RankListResp{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE, RankType: rankType}
		}
		var rankListResp clientpb.RankListResp
		_ = proto.Unmarshal(centerCrossRankQueryAnswer.GetPayloadRaw(), &rankListResp)
		return &rankListResp
	}

	// 3. 本服常规榜单直接同步调用进程内 ServerRankActor 内存跳表查询
	return rankService.CallServerRankActorQuery(rankType, topN, entityID)
}

/*
功能: CallServerRankActorQuery 同步调用本服 ServerRankActor 查询内存跳表 Top-N 与自身名次
*/
func (rankService *RankService) CallServerRankActorQuery(rankType clientpb.RankType, topN int32, entityID int64) *clientpb.RankListResp {
	serverRankQueryAnswer, err := actor.CallProto[*rpcpb.ServerRankQueryAnswer](
		rankService.actorID(),
		&rpcpb.ServerRankQueryAsk{
			RankType: int32(rankType),
			TopN:     topN,
			EntityId: entityID,
		},
	)
	if err != nil || serverRankQueryAnswer == nil || !serverRankQueryAnswer.GetOk() {
		return &clientpb.RankListResp{Code: clientpb.ErrorCode_RANK_TYPE_INVALID, RankType: rankType}
	}
	var rankListResp clientpb.RankListResp
	_ = proto.Unmarshal(serverRankQueryAnswer.GetPayloadRaw(), &rankListResp)
	return &rankListResp
}
