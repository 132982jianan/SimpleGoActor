package manager

import (
	"fmt"
	"strings"

	"simplegoactor/server/common/access"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/db/account"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/portal/modules/account/model"
	"simplegoactor/server/portal/modules/gateway/httputil"
)

/*
Portal 账号领域管理器，负责独立账号校验建档与中心服逻辑时钟同步
*/
type AccountManager struct {
	cluster *rpc.Cluster `inject:""` //检测集群 Game/Alliance/Center 核心节点健康在线状态
}

/*
功能: HandleAccountLogin 校验并初始化全局账号档案，并从中心服同步权威逻辑时钟
*/
func (accountManager *AccountManager) HandleAccountLogin(accountLoginRequest *model.AccountLoginRequest) (*model.AccountLoginResponse, error) {
	// 1. 清洗并校验账号名长度合法性（1~32 字符）
	accountName := strings.TrimSpace(accountLoginRequest.Account)
	if accountName == "" || len(accountName) > 32 {
		return nil, httputil.BadRequest("请输入 1~32 字符的有效账号名")
	}

	// 2. 校验全局账号封禁状态（命中封号记录时直接拒绝登录并返回原因）
	nowMillis := clock.NowMillis()
	if blockDoc, err := access.CheckLoginBlocked(accountName, 0, "", nowMillis); err == nil && blockDoc != nil {
		reasonText := strings.TrimSpace(blockDoc.Reason)
		if reasonText == "" {
			reasonText = "违反游戏规范"
		}
		return nil, httputil.Forbidden(fmt.Sprintf("账号已被封禁，原因：%s", reasonText))
	}

	// 3. 查询全局账号库，若为新账号则初始化并落库空角色列表文档
	if mongo.Db.DbAccount != nil {
		existingAccount, err := mongo.Db.DbAccount.FindOne(accountName)
		if err == nil && existingAccount == nil {
			_, _ = mongo.Db.DbAccount.Insert(&db.DbAccount{
				Account:   accountName,
				Players:   []account.AccountRole{},
				CreatedAt: nowMillis,
				UpdatedAt: nowMillis,
			})
		}
	}

	// 3. 向中心服拉取最新逻辑时钟偏移并刷新本节点逻辑时间
	serverTimeMs := nowMillis
	if centerGetClockOffsetAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.GetClockOffset, &rpcpb.CenterGetClockOffsetAsk{}); err == nil && centerGetClockOffsetAnswer != nil {
		clock.SetOffsetMillis(centerGetClockOffsetAnswer.GetOffsetMs())
		serverTimeMs = centerGetClockOffsetAnswer.GetServerTimeMs()
	}

	// 4. 组装账号登录响应与当前集群就绪状态
	return &model.AccountLoginResponse{
		Ok:           true,
		Account:      accountName,
		ServerTimeMs: serverTimeMs,
		ClusterReady: accountManager.cluster.HasHealthyNodes(etcd.NodeKindGame, etcd.NodeKindAlliance, etcd.NodeKindCenter),
	}, nil
}
