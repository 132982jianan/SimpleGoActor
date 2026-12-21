package model

import "simplegoactor/server/common/rpc"

/*
Portal GM 联盟服热备路由覆写响应载荷
*/
type GmAllianceReplaceResponse struct {
	Ok      bool                        `json:"ok"`      //本次路由覆写操作是否执行成功
	Routing rpc.AllianceRoutingSnapshot `json:"routing"` //全集群即将通过 etcd Watch 生效的最新联盟槽位映射快照
}
