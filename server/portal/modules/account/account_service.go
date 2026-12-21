package account

import (
	"simplegoactor/server/portal/modules/account/manager"
	"simplegoactor/server/portal/modules/account/model"
)

/*
Portal 账号与健康检查领域对外唯一服务入口
*/
type AccountService struct {
	accountManager *manager.AccountManager `inject:""` //执行健康状态聚合、账号建档与中心服时钟同步逻辑
}

/*
功能: HandleHealth 获取 Portal 节点健康状态与集群就绪信息
*/
func (accountService *AccountService) HandleHealth() *model.HealthResponse {
	return accountService.accountManager.HandleHealth()
}

/*
功能: HandleAccountLogin 处理独立账号登录校验与全局账号初始化
*/
func (accountService *AccountService) HandleAccountLogin(rawAccount string) (*model.AccountLoginResponse, error) {
	return accountService.accountManager.HandleAccountLogin(rawAccount)
}
