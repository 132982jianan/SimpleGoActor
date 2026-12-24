package etcdadmin

import (
	"simplegoactor/server/insight/modules/etcdadmin/manager"
	"simplegoactor/server/insight/modules/etcdadmin/model"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

/*
etcd 可视化管理领域对外唯一服务入口
*/
type EtcdAdminService struct {
	etcdAdminManager *manager.EtcdAdminManager `inject:""` //执行 etcd 状态查询、树形浏览与带审计的键值读写
}

/*
功能: HandleGetStatus 查询目标 etcd 端点状态摘要
*/
func (etcdAdminService *EtcdAdminService) HandleGetStatus(adminContext *httputil.AdminContext) (*model.EtcdStatusResponse, error) {
	return etcdAdminService.etcdAdminManager.HandleGetStatus(adminContext.Query("endpoint"))
}

/*
功能: HandleGetTree 查询指定前缀下的 etcd 目录树或平铺键列表
*/
func (etcdAdminService *EtcdAdminService) HandleGetTree(adminContext *httputil.AdminContext) (*model.EtcdTreeResponse, error) {
	return etcdAdminService.etcdAdminManager.HandleGetTree(
		adminContext.Query("endpoint"),
		adminContext.Query("prefix"),
		adminContext.Query("mode"),
		adminContext.Query("keyword"),
	)
}

/*
功能: HandleGetKey 查询单个 Key 的完整值、版本号与 TTL 租约信息
*/
func (etcdAdminService *EtcdAdminService) HandleGetKey(adminContext *httputil.AdminContext) (*model.EtcdKeyDetail, error) {
	return etcdAdminService.etcdAdminManager.HandleGetKey(adminContext.Query("endpoint"), adminContext.Query("key"))
}

/*
功能: HandlePutKey 新建或更新 etcd Key 并落库审计日志
*/
func (etcdAdminService *EtcdAdminService) HandlePutKey(
	adminContext *httputil.AdminContext,
	putRequest *model.EtcdPutRequest,
) (*model.EtcdKeyDetail, error) {
	return etcdAdminService.etcdAdminManager.HandlePutKey(adminContext.Principal, putRequest, adminContext.RemoteIP)
}

/*
功能: HandleDeleteKey 删除单个 etcd Key 或前缀子树并落库审计日志
*/
func (etcdAdminService *EtcdAdminService) HandleDeleteKey(
	adminContext *httputil.AdminContext,
	deleteRequest *model.EtcdDeleteRequest,
) (map[string]int64, error) {
	deletedCount, err := etcdAdminService.etcdAdminManager.HandleDeleteKey(adminContext.Principal, deleteRequest, adminContext.RemoteIP)
	if err != nil {
		return nil, err
	}
	return map[string]int64{"deleted": deletedCount}, nil
}
