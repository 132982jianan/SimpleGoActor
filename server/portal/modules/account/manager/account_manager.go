package manager

import (
	"errors"
	"strings"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/db"
	accountsub "simplegoactor/server/common/db/subdoc/account"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/portal/modules/account/model"
)

/*
Portal 账号与健康探针领域管理器，负责集群健康判定、账号校验建档与逻辑时钟同步
*/
type AccountManager struct {
	cluster *rpc.Cluster `inject:""` //检测集群 Game/Alliance/Center 核心节点健康在线状态
}

/*
功能: HandleHealth 构建 Portal 节点健康状态与逻辑时间响应
*/
func (accountManager *AccountManager) HandleHealth() *model.HealthResponse {
	// 1. 检查游戏服、独立联盟服与中心服三类核心节点是否均已健康在线
	clusterReady := accountManager.cluster.HasHealthyNodes(etcd.NodeKindGame, etcd.NodeKindAlliance, etcd.NodeKindCenter)

	// 2. 组装并返回节点健康状态与当前逻辑时间戳
	return &model.HealthResponse{
		Status:       "ok",
		ClusterReady: clusterReady,
		ServerTimeMs: clock.NowMillis(),
	}
}

/*
功能: HandleAccountLogin 校验并初始化全局账号档案，并从中心服同步权威逻辑时钟
*/
func (accountManager *AccountManager) HandleAccountLogin(rawAccount string) (*model.AccountLoginResponse, error) {
	// 1. 清洗并校验账号名长度合法性（1~32 字符）
	accountName := strings.TrimSpace(rawAccount)
	if accountName == "" || len(accountName) > 32 {
		return nil, errors.New("请输入 1~32 字符的有效账号名")
	}

	// 2. 查询全局账号库，若为新账号则初始化并落库空角色列表文档
	nowMs := clock.NowMillis()
	if mongo.Db.DbAccount != nil {
		existingAccount, err := mongo.Db.DbAccount.FindOne(accountName)
		if err == nil && existingAccount == nil {
			_, _ = mongo.Db.DbAccount.Insert(&db.DbAccount{
				Account:   accountName,
				Players:   []accountsub.AccountRole{},
				CreatedAt: nowMs,
				UpdatedAt: nowMs,
			})
		}
	}

	// 3. 向中心服拉取最新逻辑时钟偏移并刷新本节点逻辑时间
	serverTimeMs := nowMs
	if clockAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.GetClockOffset, &rpcpb.CenterGetClockOffsetAsk{}); err == nil && clockAnswer != nil {
		clock.SetOffsetMillis(clockAnswer.GetOffsetMs())
		serverTimeMs = clockAnswer.GetServerTimeMs()
	}

	// 4. 组装账号登录响应与当前集群就绪状态
	return &model.AccountLoginResponse{
		Ok:           true,
		Account:      accountName,
		ServerTimeMs: serverTimeMs,
		ClusterReady: accountManager.cluster.HasHealthyNodes(etcd.NodeKindGame, etcd.NodeKindAlliance, etcd.NodeKindCenter),
	}, nil
}
