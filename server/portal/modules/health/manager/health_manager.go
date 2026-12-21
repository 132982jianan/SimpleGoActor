package manager

import (
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/portal/modules/health/model"
)

/*
Portal 健康探针领域管理器，负责聚合集群核心节点存活状态与逻辑时间
*/
type HealthManager struct {
	cluster *rpc.Cluster `inject:""` //检测集群 Game/Alliance/Center 核心节点健康在线状态
}

/*
功能: HandleHealth 构建 Portal 节点健康状态与逻辑时间响应
*/
func (healthManager *HealthManager) HandleHealth() *model.HealthResponse {
	// 1. 检查游戏服、独立联盟服与中心服三类核心节点是否均已健康在线
	clusterReady := healthManager.cluster.HasHealthyNodes(etcd.NodeKindGame, etcd.NodeKindAlliance, etcd.NodeKindCenter)

	// 2. 组装并返回节点健康状态与当前逻辑时间戳
	return &model.HealthResponse{
		Status:       "ok",
		ClusterReady: clusterReady,
		ServerTimeMs: clock.NowMillis(),
	}
}
