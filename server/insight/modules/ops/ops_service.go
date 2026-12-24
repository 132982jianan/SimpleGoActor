package ops

import (
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/ops/manager"
	"simplegoactor/server/insight/modules/ops/model"
)

/*
集群逻辑时钟、KvK 赛程与联盟热备路由对外唯一服务入口
*/
type OpsService struct {
	opsManager *manager.OpsManager `inject:""` //调度逻辑时钟、KvK 阶段流转与联盟服路由覆写
}

/*
功能: HandleGetClock 查询全集群逻辑时钟状态
*/
func (opsService *OpsService) HandleGetClock(_ *httputil.AdminContext) (*model.ClockStatusResponse, error) {
	return opsService.opsManager.HandleGetClock()
}

/*
功能: HandleAdvanceClock 推进或重置全集群逻辑时钟
*/
func (opsService *OpsService) HandleAdvanceClock(
	adminContext *httputil.AdminContext,
	advanceRequest *model.ClockAdvanceRequest,
) (*model.ClockStatusResponse, error) {
	return opsService.opsManager.HandleAdvanceClock(adminContext.Principal, advanceRequest, adminContext.RemoteIP)
}

/*
功能: HandleGetKvk 查询当前 KvK 赛季状态
*/
func (opsService *OpsService) HandleGetKvk(_ *httputil.AdminContext) (*model.KvkStatusResponse, error) {
	return opsService.opsManager.HandleGetKvk()
}

/*
功能: HandleAdvanceKvk 推进或切换 KvK 赛程阶段
*/
func (opsService *OpsService) HandleAdvanceKvk(
	adminContext *httputil.AdminContext,
	advanceRequest *model.KvkAdvanceRequest,
) (*model.KvkStatusResponse, error) {
	return opsService.opsManager.HandleAdvanceKvk(adminContext.Principal, advanceRequest, adminContext.RemoteIP)
}

/*
功能: HandleGetAllianceRouting 查询联盟服固定槽位路由表与在线联盟节点
*/
func (opsService *OpsService) HandleGetAllianceRouting(_ *httputil.AdminContext) (*model.AllianceRoutingResponse, error) {
	return opsService.opsManager.HandleGetAllianceRouting(), nil
}

/*
功能: HandleUpdateAllianceReplace 更新或清空联盟服热备路由覆写表
*/
func (opsService *OpsService) HandleUpdateAllianceReplace(
	adminContext *httputil.AdminContext,
	replaceRequest *model.AllianceReplaceRequest,
) (*model.AllianceRoutingResponse, error) {
	return opsService.opsManager.HandleUpdateAllianceReplace(adminContext.Principal, replaceRequest, adminContext.RemoteIP)
}
