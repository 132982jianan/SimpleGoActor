package mail

import (
	"strconv"

	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/mail/manager"
	"simplegoactor/server/insight/modules/mail/model"
)

/*
Insight 邮件调度领域对外唯一服务入口，并托管定时任务扫描生命周期
*/
type MailTaskService struct {
	mailTaskManager *manager.MailTaskManager `inject:""` //执行邮件任务 CRUD、定时调度与经 Center 投递
}

/*
功能: Name 返回服务名称
*/
func (mailTaskService *MailTaskService) Name() string {
	return "InsightMailTaskService"
}

/*
功能: Init 邮件调度服务无额外同步初始化任务
*/
func (mailTaskService *MailTaskService) Init() error {
	return nil
}

/*
功能: Start 启动后台定时邮件扫描协程
*/
func (mailTaskService *MailTaskService) Start() error {
	mailTaskService.mailTaskManager.StartScheduler()
	return nil
}

/*
功能: Stop 优雅停止后台定时邮件扫描协程
*/
func (mailTaskService *MailTaskService) Stop() error {
	mailTaskService.mailTaskManager.StopScheduler()
	return nil
}

/*
功能: HandleListItemOptions 返回 Luban 道具清单供前端邮件附件选择
*/
func (mailTaskService *MailTaskService) HandleListItemOptions(_ *httputil.AdminContext) ([]model.MailItemOption, error) {
	return mailTaskService.mailTaskManager.HandleListItemOptions(), nil
}

/*
功能: HandleListTasks 分页查询系统邮件调度任务列表
*/
func (mailTaskService *MailTaskService) HandleListTasks(adminContext *httputil.AdminContext) (*model.MailTaskPageResponse, error) {
	queryValues := adminContext.Request.URL.Query()
	query := model.MailTaskQuery{
		Status:   queryValues.Get("status"),
		Keyword:  queryValues.Get("keyword"),
		Page:     httputil.QueryInt(adminContext.Request, "page", 1),
		PageSize: httputil.QueryInt(adminContext.Request, "pageSize", 20),
	}
	return mailTaskService.mailTaskManager.HandleListTasks(query)
}

/*
功能: HandleCreateTask 创建系统邮件调度任务（支持立即发送或定时发送）
*/
func (mailTaskService *MailTaskService) HandleCreateTask(adminContext *httputil.AdminContext, requestBody *model.SaveMailTaskRequest) (*model.MailTaskItem, error) {
	return mailTaskService.mailTaskManager.HandleCreateTask(adminContext.Principal, requestBody, adminContext.RemoteIP)
}

/*
功能: HandleUpdateTask 编辑待发送状态的系统邮件任务
*/
func (mailTaskService *MailTaskService) HandleUpdateTask(adminContext *httputil.AdminContext, requestBody *model.SaveMailTaskRequest) (*model.MailTaskItem, error) {
	taskID, err := parseMailTaskPathID(adminContext)
	if err != nil {
		return nil, err
	}
	return mailTaskService.mailTaskManager.HandleUpdateTask(adminContext.Principal, taskID, requestBody, adminContext.RemoteIP)
}

/*
功能: HandleDispatchTaskNow 手动立即投递指定待发送邮件任务
*/
func (mailTaskService *MailTaskService) HandleDispatchTaskNow(adminContext *httputil.AdminContext) (*model.MailTaskItem, error) {
	taskID, err := parseMailTaskPathID(adminContext)
	if err != nil {
		return nil, err
	}
	return mailTaskService.mailTaskManager.HandleDispatchTaskNow(adminContext.Principal, taskID, adminContext.RemoteIP)
}

/*
功能: HandleDeleteTask 软删除待发送状态的邮件任务
*/
func (mailTaskService *MailTaskService) HandleDeleteTask(adminContext *httputil.AdminContext) (any, error) {
	taskID, err := parseMailTaskPathID(adminContext)
	if err != nil {
		return nil, err
	}
	if err := mailTaskService.mailTaskManager.HandleDeleteTask(adminContext.Principal, taskID, adminContext.RemoteIP); err != nil {
		return nil, err
	}
	return nil, nil
}

/*
功能: parseMailTaskPathID 从 URL 路径解析合法邮件任务 ID
*/
func parseMailTaskPathID(adminContext *httputil.AdminContext) (int64, error) {
	taskID, err := strconv.ParseInt(adminContext.Request.PathValue("id"), 10, 64)
	if err != nil || taskID <= 0 {
		return 0, httputil.BadRequest("非法的邮件任务 ID")
	}
	return taskID, nil
}
