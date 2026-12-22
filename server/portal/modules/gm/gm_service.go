package gm

import (
	"simplegoactor/server/portal/modules/gm/manager"
	"simplegoactor/server/portal/modules/gm/model"
)

/*
Portal GM 调试与集群运维领域对外唯一服务入口
*/
type GmService struct {
	gmManager *manager.GmManager `inject:""` //执行逻辑时钟调整、KvK 阶段推进、GM 发奖与集群负载采集逻辑
}

/*
功能: HandleClockAdvance 推进或重置全集群逻辑时钟
*/
func (gmService *GmService) HandleClockAdvance(gmClockAdvanceRequest *model.GmClockAdvanceRequest) (*model.GmClockAdvanceResponse, error) {
	return gmService.gmManager.HandleClockAdvance(gmClockAdvanceRequest)
}

/*
功能: HandleKvkAdvance 推进或切换 KvK 赛程阶段
*/
func (gmService *GmService) HandleKvkAdvance(gmKvkAdvanceRequest *model.GmKvkAdvanceRequest) (*model.GmKvkAdvanceResponse, error) {
	return gmService.gmManager.HandleKvkAdvance(gmKvkAdvanceRequest)
}

/*
功能: HandlePlayerGrant 给指定账号或玩家发放资源、道具、兵力与体力
*/
func (gmService *GmService) HandlePlayerGrant(gmPlayerGrantRequest *model.GmPlayerGrantRequest) (*model.GmPlayerGrantResponse, error) {
	return gmService.gmManager.HandlePlayerGrant(gmPlayerGrantRequest)
}

/*
功能: HandleClusterStatus 查询全集群节点健康状态、大地图负载与 KvK 赛季摘要
*/
func (gmService *GmService) HandleClusterStatus() *model.GmClusterStatusResponse {
	return gmService.gmManager.HandleClusterStatus()
}

/*
功能: HandleAllianceReplace 更新 etcd 联盟服热备路由覆写表（对齐 LF replace_server）
*/
func (gmService *GmService) HandleAllianceReplace(gmAllianceReplaceRequest *model.GmAllianceReplaceRequest) (*model.GmAllianceReplaceResponse, error) {
	return gmService.gmManager.HandleAllianceReplace(gmAllianceReplaceRequest)
}
