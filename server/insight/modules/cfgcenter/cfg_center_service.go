package cfgcenter

import (
	"strconv"
	"strings"

	"simplegoactor/server/common/di"
	"simplegoactor/server/insight/modules/cfgcenter/manager"
	"simplegoactor/server/insight/modules/cfgcenter/model"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

/*
Insight 配置中心领域对外唯一服务入口（实现 Lifecycle 接口，在启动期自动引导内置 public 命名空间）
*/
type CfgCenterService struct {
	cfgNamespaceManager *manager.CfgNamespaceManager `inject:""` //管理命名空间引导、CRUD 与配置数统计
	cfgItemManager      *manager.CfgItemManager      `inject:""` //执行读时融合查询、Schema 强校验、CAS 发布、模板启用与删除
	cfgHistoryManager   *manager.CfgHistoryManager   `inject:""` //执行配置变更历史分页检索、详情查看与一键回滚
	cfgListenerManager  *manager.CfgListenerManager  `inject:""` //并发 gRPC 扇出采集全集群在线节点配置监听与一致率
	cfgTransferManager  *manager.CfgTransferManager  `inject:""` //执行 ZIP 批量导出、ZIP/YAML 导入与跨命名空间克隆
}

/*
功能: Name 返回生命周期服务名称
*/
func (cfgCenterService *CfgCenterService) Name() string {
	return "InsightCfgCenterService"
}

/*
功能: Order 返回服务启动优先级（在 MongoDB 就绪后、HTTP 网关前引导内置 public 命名空间）
*/
func (cfgCenterService *CfgCenterService) Order() int {
	return di.OrderDefault
}

/*
功能: Init 幂等引导默认内置命名空间 public
*/
func (cfgCenterService *CfgCenterService) Init() error {
	return cfgCenterService.cfgNamespaceManager.BootstrapDefaultNamespace()
}

/*
功能: Start 配置中心领域服务无后台常驻协程
*/
func (cfgCenterService *CfgCenterService) Start() error {
	return nil
}

/*
功能: Stop 配置中心领域服务优雅退出
*/
func (cfgCenterService *CfgCenterService) Stop() error {
	return nil
}

/*
功能: HandleListNamespaces 查询全部命名空间与实时配置统计
*/
func (cfgCenterService *CfgCenterService) HandleListNamespaces(_ *httputil.AdminContext) ([]model.CfgNamespaceItem, error) {
	return cfgCenterService.cfgNamespaceManager.HandleListNamespaces()
}

/*
功能: HandleCreateNamespace 创建新命名空间
*/
func (cfgCenterService *CfgCenterService) HandleCreateNamespace(
	adminContext *httputil.AdminContext,
	request *model.SaveNamespaceRequest,
) (*model.CfgNamespaceItem, error) {
	return cfgCenterService.cfgNamespaceManager.HandleCreateNamespace(adminContext.Principal, request, adminContext.RemoteIP)
}

/*
功能: HandleUpdateNamespace 更新命名空间名称与说明
*/
func (cfgCenterService *CfgCenterService) HandleUpdateNamespace(
	adminContext *httputil.AdminContext,
	request *model.SaveNamespaceRequest,
) (*model.CfgNamespaceItem, error) {
	return cfgCenterService.cfgNamespaceManager.HandleUpdateNamespace(
		adminContext.Principal,
		adminContext.PathParam("id"),
		request,
		adminContext.RemoteIP,
	)
}

/*
功能: HandleDeleteNamespace 删除空命名空间
*/
func (cfgCenterService *CfgCenterService) HandleDeleteNamespace(adminContext *httputil.AdminContext) (any, error) {
	return nil, cfgCenterService.cfgNamespaceManager.HandleDeleteNamespace(
		adminContext.Principal,
		adminContext.PathParam("id"),
		adminContext.RemoteIP,
	)
}

/*
功能: HandleListItems 读时融合查询命名空间下全部配置项列表
*/
func (cfgCenterService *CfgCenterService) HandleListItems(adminContext *httputil.AdminContext) ([]model.CfgItemSummary, error) {
	includeDefault := true
	rawInclude := strings.TrimSpace(adminContext.Query("includeDefault"))
	if rawInclude != "" {
		if parsed, err := strconv.ParseBool(rawInclude); err == nil {
			includeDefault = parsed
		}
	}
	return cfgCenterService.cfgItemManager.HandleListItems(
		adminContext.Query("namespace"),
		adminContext.Query("group"),
		adminContext.Query("keyword"),
		adminContext.Query("tag"),
		includeDefault,
	)
}

/*
功能: HandleGetItem 查询单条配置详情与实时 YAML 正文
*/
func (cfgCenterService *CfgCenterService) HandleGetItem(adminContext *httputil.AdminContext) (*model.CfgItemDetail, error) {
	return cfgCenterService.cfgItemManager.HandleGetItem(
		adminContext.Query("namespace"),
		adminContext.Query("group"),
		adminContext.Query("dataId"),
	)
}

/*
功能: HandleValidate 预校验 YAML 语法与已知 Schema（不落盘）
*/
func (cfgCenterService *CfgCenterService) HandleValidate(
	_ *httputil.AdminContext,
	request *model.ValidateCfgRequest,
) (*model.ValidateCfgResponse, error) {
	return cfgCenterService.cfgItemManager.HandleValidate(request)
}

/*
功能: HandlePublish 发布或更新配置（含强校验、CAS 乐观锁与历史留存）
*/
func (cfgCenterService *CfgCenterService) HandlePublish(
	adminContext *httputil.AdminContext,
	request *model.PublishCfgRequest,
) (*model.CfgItemDetail, error) {
	return cfgCenterService.cfgItemManager.HandlePublish(adminContext.Principal, request, adminContext.RemoteIP)
}

/*
功能: HandlePromoteDefault 基于 *_default.yml 默认模板一键创建/启用正式生效配置
*/
func (cfgCenterService *CfgCenterService) HandlePromoteDefault(
	adminContext *httputil.AdminContext,
	request *model.PromoteDefaultRequest,
) (*model.CfgItemDetail, error) {
	return cfgCenterService.cfgItemManager.HandlePromoteDefault(adminContext.Principal, request, adminContext.RemoteIP)
}

/*
功能: HandleDeleteItem 删除指定配置（支持 JSON Body 或 Query 参数传参）
*/
func (cfgCenterService *CfgCenterService) HandleDeleteItem(
	adminContext *httputil.AdminContext,
	request *model.DeleteCfgRequest,
) (any, error) {
	if request == nil {
		request = &model.DeleteCfgRequest{}
	}
	if strings.TrimSpace(request.Namespace) == "" {
		request.Namespace = adminContext.Query("namespace")
	}
	if strings.TrimSpace(request.Group) == "" {
		request.Group = adminContext.Query("group")
	}
	if strings.TrimSpace(request.DataID) == "" {
		request.DataID = adminContext.Query("dataId")
	}
	if strings.TrimSpace(request.Remark) == "" {
		request.Remark = adminContext.Query("remark")
	}
	return nil, cfgCenterService.cfgItemManager.HandleDeleteItem(adminContext.Principal, request, adminContext.RemoteIP)
}

/*
功能: HandleListHistory 分页查询指定配置的全部历史发布快照
*/
func (cfgCenterService *CfgCenterService) HandleListHistory(adminContext *httputil.AdminContext) (*model.CfgHistoryPageResponse, error) {
	return cfgCenterService.cfgHistoryManager.HandleListHistory(
		adminContext.Query("namespace"),
		adminContext.Query("group"),
		adminContext.Query("dataId"),
		adminContext.QueryInt("page", 1),
		adminContext.QueryInt("pageSize", 20),
	)
}

/*
功能: HandleGetHistoryDetail 查询单条历史快照完整前后正文
*/
func (cfgCenterService *CfgCenterService) HandleGetHistoryDetail(adminContext *httputil.AdminContext) (*model.CfgHistoryItem, error) {
	historyID, err := strconv.ParseInt(strings.TrimSpace(adminContext.PathParam("id")), 10, 64)
	if err != nil {
		return nil, httputil.BadRequest("无效的 historyId")
	}
	return cfgCenterService.cfgHistoryManager.HandleGetHistoryDetail(historyID)
}

/*
功能: HandleRollback 将配置一键回滚至指定历史快照版本
*/
func (cfgCenterService *CfgCenterService) HandleRollback(
	adminContext *httputil.AdminContext,
	request *model.RollbackCfgRequest,
) (*model.CfgItemDetail, error) {
	return cfgCenterService.cfgHistoryManager.HandleRollback(adminContext.Principal, request, adminContext.RemoteIP)
}

/*
功能: HandleGetListeners 并发查询全集群在线节点对目标配置的监听与生效状态
*/
func (cfgCenterService *CfgCenterService) HandleGetListeners(adminContext *httputil.AdminContext) (*model.CfgListenerResponse, error) {
	return cfgCenterService.cfgListenerManager.HandleGetListeners(
		adminContext.Query("namespace"),
		adminContext.Query("group"),
		adminContext.Query("dataId"),
	)
}

/*
功能: HandleExportZip 打包导出指定命名空间正式配置为标准 ZIP 字节流
*/
func (cfgCenterService *CfgCenterService) HandleExportZip(adminContext *httputil.AdminContext) ([]byte, string, error) {
	return cfgCenterService.cfgTransferManager.HandleExportZip(
		adminContext.Query("namespace"),
		adminContext.Query("group"),
		adminContext.Query("dataIds"),
	)
}

/*
功能: HandleImport 批量导入 ZIP 或单个 YAML 配置文件至目标命名空间
*/
func (cfgCenterService *CfgCenterService) HandleImport(
	principal *httputil.AdminPrincipal,
	namespace string,
	group string,
	policy string,
	fileName string,
	fileBytes []byte,
	remoteIP string,
) (*model.ImportCfgResult, error) {
	return cfgCenterService.cfgTransferManager.HandleImport(principal, namespace, group, policy, fileName, fileBytes, remoteIP)
}

/*
功能: HandleClone 将选中配置跨命名空间批量克隆至目标命名空间
*/
func (cfgCenterService *CfgCenterService) HandleClone(
	adminContext *httputil.AdminContext,
	request *model.CloneCfgRequest,
) (*model.ImportCfgResult, error) {
	return cfgCenterService.cfgTransferManager.HandleClone(adminContext.Principal, request, adminContext.RemoteIP)
}
