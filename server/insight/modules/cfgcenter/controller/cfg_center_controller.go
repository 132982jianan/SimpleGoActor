package controller

import (
	"fmt"
	"io"
	"net/http"

	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/cfgcenter"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

const maxImportUploadBytes = 10 * 1024 * 1024 //单次配置中心批量导入上传文件大小上限（10 MB）

/*
配置中心 HTTP 控制器，仅负责声明式路由注册、鉴权包装与文件流上传/下载协议转换
*/
type CfgCenterController struct {
	authService      *auth.AuthService           `inject:""` //校验运维后台 JWT + 会话有效性及角色权限
	cfgCenterService *cfgcenter.CfgCenterService `inject:""` //调度命名空间、配置发布、历史回滚、监听查询与导入导出业务
}

/*
功能: RegisterRoutes 注册全部 /api/admin/config/* HTTP 路由
*/
func (cfgCenterController *CfgCenterController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Viewer+ -> Insight.CfgCenterService）查询全部命名空间列表及各命名空间下配置数统计。
	serveMux.HandleFunc("GET /api/admin/config/namespaces", httputil.HandleAuthGet(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandleListNamespaces))

	//功能：（SuperAdmin -> Insight.CfgCenterService）新建配置中心命名空间。
	serveMux.HandleFunc("POST /api/admin/config/namespaces", httputil.HandleSuperAdminJSON(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandleCreateNamespace))

	//功能：（SuperAdmin -> Insight.CfgCenterService）修改命名空间名称与用途说明。
	serveMux.HandleFunc("PUT /api/admin/config/namespaces/{id}", httputil.HandleSuperAdminJSON(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandleUpdateNamespace))

	//功能：（SuperAdmin -> Insight.CfgCenterService）删除空命名空间（禁止删除内置 public）。
	serveMux.HandleFunc("DELETE /api/admin/config/namespaces/{id}", httputil.HandleSuperAdminAction(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandleDeleteNamespace))

	//功能：（Viewer+ -> Insight.CfgCenterService）读时融合查询指定命名空间的配置列表。
	serveMux.HandleFunc("GET /api/admin/config/items", httputil.HandleAuthGet(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandleListItems))

	//功能：（Viewer+ -> Insight.CfgCenterService）查询单条配置的实时 YAML 正文、MD5、版本号与 Schema 信息。
	serveMux.HandleFunc("GET /api/admin/config/item", httputil.HandleAuthGet(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandleGetItem))

	//功能：（Operator+ -> Insight.CfgCenterService）仅执行 YAML 语法与已知 Schema 强校验预检，不落盘。
	serveMux.HandleFunc("POST /api/admin/config/validate", httputil.HandleWriteJSON(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandleValidate))

	//功能：（Operator+ / SuperAdmin -> Insight.CfgCenterService）强校验并 CAS 原子发布配置，留存历史与审计。
	serveMux.HandleFunc("POST /api/admin/config/publish", httputil.HandleWriteJSON(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandlePublish))

	//功能：（Operator+ -> Insight.CfgCenterService）基于 *_default.yml 默认模板一键启用生效配置。
	serveMux.HandleFunc("POST /api/admin/config/promote-default", httputil.HandleWriteJSON(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandlePromoteDefault))

	//功能：（SuperAdmin -> Insight.CfgCenterService）删除指定配置并在历史表留存删前快照以支持误删恢复。
	serveMux.HandleFunc("DELETE /api/admin/config/item", httputil.HandleSuperAdminOptionalJSON(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandleDeleteItem))

	//功能：（Viewer+ -> Insight.CfgCenterService）分页查询配置的历史发布快照列表。
	serveMux.HandleFunc("GET /api/admin/config/history", httputil.HandleAuthGet(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandleListHistory))

	//功能：（Viewer+ -> Insight.CfgCenterService）查询单条历史快照完整变更前后正文。
	serveMux.HandleFunc("GET /api/admin/config/history/{id}", httputil.HandleAuthGet(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandleGetHistoryDetail))

	//功能：（Operator+ / SuperAdmin -> Insight.CfgCenterService）将配置一键回滚至指定历史快照版本。
	serveMux.HandleFunc("POST /api/admin/config/rollback", httputil.HandleWriteJSON(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandleRollback))

	//功能：（Viewer+ -> Insight.CfgCenterService）并发经 gRPC 查询全集群在线节点配置监听与生效状态。
	serveMux.HandleFunc("GET /api/admin/config/listeners", httputil.HandleAuthGet(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandleGetListeners))

	//功能：（Viewer+ -> Insight.CfgCenterService）将指定命名空间配置打包导出为标准 ZIP 归档。
	serveMux.HandleFunc("GET /api/admin/config/export", cfgCenterController.handleExportZip)

	//功能：（Operator+ -> Insight.CfgCenterService）上传 ZIP 或单个 YAML 配置文件批量导入至目标命名空间。
	serveMux.HandleFunc("POST /api/admin/config/import", cfgCenterController.handleImportFile)

	//功能：（Operator+ -> Insight.CfgCenterService）将选中配置项批量克隆至目标命名空间。
	serveMux.HandleFunc("POST /api/admin/config/clone", httputil.HandleWriteJSON(cfgCenterController.authService, cfgCenterController.cfgCenterService.HandleClone))
}

/*
功能: handleExportZip 处理 ZIP 配置归档下载请求（Viewer+ 权限）
*/
func (cfgCenterController *CfgCenterController) handleExportZip(responseWriter http.ResponseWriter, httpRequest *http.Request) {
	principal, err := cfgCenterController.authService.Authenticate(httputil.ExtractBearerToken(httpRequest))
	if err != nil {
		httputil.WriteError(responseWriter, err)
		return
	}
	adminContext := &httputil.AdminContext{
		Principal: principal,
		RemoteIP:  httputil.ExtractRemoteIP(httpRequest),
		Request:   httpRequest,
	}
	zipBytes, fileName, exportErr := cfgCenterController.cfgCenterService.HandleExportZip(adminContext)
	if exportErr != nil {
		httputil.WriteError(responseWriter, exportErr)
		return
	}
	responseWriter.Header().Set("Content-Type", "application/zip")
	responseWriter.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", fileName))
	responseWriter.Header().Set("Access-Control-Expose-Headers", "Content-Disposition")
	responseWriter.WriteHeader(http.StatusOK)
	_, _ = responseWriter.Write(zipBytes)
}

/*
功能: handleImportFile 处理 multipart/form-data 批量导入 ZIP/YAML 文件请求（Operator+ 权限）
*/
func (cfgCenterController *CfgCenterController) handleImportFile(responseWriter http.ResponseWriter, httpRequest *http.Request) {
	// 1. 校验 JWT + 会话与 Operator+ 写操作权限
	principal, err := cfgCenterController.authService.Authenticate(httputil.ExtractBearerToken(httpRequest))
	if err != nil {
		httputil.WriteError(responseWriter, err)
		return
	}
	if !principal.CanWrite() {
		httputil.WriteError(responseWriter, httputil.Forbidden("当前只读角色禁止执行配置导入操作"))
		return
	}

	// 2. 解析 multipart 表单与上传文件字节流
	httpRequest.Body = http.MaxBytesReader(responseWriter, httpRequest.Body, maxImportUploadBytes)
	if parseErr := httpRequest.ParseMultipartForm(maxImportUploadBytes); parseErr != nil {
		httputil.WriteError(responseWriter, httputil.BadRequest(fmt.Sprintf("解析上传表单失败: %v", parseErr)))
		return
	}
	file, fileHeader, fileErr := httpRequest.FormFile("file")
	if fileErr != nil {
		httputil.WriteError(responseWriter, httputil.BadRequest("缺少上传文件字段 file"))
		return
	}
	defer file.Close()

	fileBytes, readErr := io.ReadAll(io.LimitReader(file, maxImportUploadBytes))
	if readErr != nil {
		httputil.WriteError(responseWriter, httputil.BadRequest(fmt.Sprintf("读取上传文件失败: %v", readErr)))
		return
	}

	namespace := httpRequest.FormValue("namespace")
	group := httpRequest.FormValue("group")
	policy := httpRequest.FormValue("policy")
	remoteIP := httputil.ExtractRemoteIP(httpRequest)

	// 3. 调用导入领域服务并返回逐条汇总报告
	result, importErr := cfgCenterController.cfgCenterService.HandleImport(
		principal,
		namespace,
		group,
		policy,
		fileHeader.Filename,
		fileBytes,
		remoteIP,
	)
	if importErr != nil {
		httputil.WriteError(responseWriter, importErr)
		return
	}
	httputil.WriteSuccess(responseWriter, result)
}
