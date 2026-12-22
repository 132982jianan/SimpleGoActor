package account

import (
	"simplegoactor/server/portal/modules/account/manager"
	"simplegoactor/server/portal/modules/account/model"
)

/*
Portal 账号领域对外唯一服务入口
*/
type AccountService struct {
	accountManager *manager.AccountManager `inject:""` //执行账号建档校验与中心服逻辑时钟同步逻辑
}

/*
功能: HandleAccountLogin 处理独立账号登录校验与全局账号初始化
*/
func (accountService *AccountService) HandleAccountLogin(accountLoginRequest *model.AccountLoginRequest) (*model.AccountLoginResponse, error) {
	return accountService.accountManager.HandleAccountLogin(accountLoginRequest)
}
