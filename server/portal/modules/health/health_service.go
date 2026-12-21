package health

import (
	"simplegoactor/server/portal/modules/health/manager"
	"simplegoactor/server/portal/modules/health/model"
)

/*
Portal 健康检查领域对外唯一服务入口
*/
type HealthService struct {
	healthManager *manager.HealthManager `inject:""` //执行集群核心节点健康检测与探针响应构建逻辑
}

/*
功能: HandleHealth 获取 Portal 节点健康状态与集群就绪信息
*/
func (healthService *HealthService) HandleHealth() *model.HealthResponse {
	return healthService.healthManager.HandleHealth()
}
