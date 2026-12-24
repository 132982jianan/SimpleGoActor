package bulletin

import (
	"strconv"

	"simplegoactor/server/insight/modules/bulletin/manager"
	"simplegoactor/server/insight/modules/bulletin/model"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

/*
Insight 公告管理领域对外唯一服务入口，并托管滚屏公告定时播报生命周期
*/
type BulletinService struct {
	bulletinManager *manager.BulletinManager `inject:""` //执行公告增删改查、下线与周期滚屏播报
}

/*
功能: Name 返回服务名称
*/
func (bulletinService *BulletinService) Name() string {
	return "InsightBulletinService"
}

/*
功能: Init 公告服务无额外同步初始化任务
*/
func (bulletinService *BulletinService) Init() error {
	return nil
}

/*
功能: Start 启动后台滚屏公告周期播报协程
*/
func (bulletinService *BulletinService) Start() error {
	bulletinService.bulletinManager.StartScheduler()
	return nil
}

/*
功能: Stop 停止后台滚屏公告周期播报协程
*/
func (bulletinService *BulletinService) Stop() error {
	bulletinService.bulletinManager.StopScheduler()
	return nil
}

/*
功能: HandleListBulletins 分页查询登录与滚屏公告列表
*/
func (bulletinService *BulletinService) HandleListBulletins(adminContext *httputil.AdminContext) (*model.BulletinPageResponse, error) {
	query := model.BulletinQuery{
		Type:     int32(httputil.QueryInt(adminContext.Request, "type", 0)),
		Status:   adminContext.Request.URL.Query().Get("status"),
		Keyword:  adminContext.Request.URL.Query().Get("keyword"),
		Page:     httputil.QueryInt(adminContext.Request, "page", 1),
		PageSize: httputil.QueryInt(adminContext.Request, "pageSize", 20),
	}
	return bulletinService.bulletinManager.HandleListBulletins(query)
}

/*
功能: HandleCreateBulletin 发布新公告
*/
func (bulletinService *BulletinService) HandleCreateBulletin(adminContext *httputil.AdminContext, requestBody *model.SaveBulletinRequest) (*model.BulletinItem, error) {
	return bulletinService.bulletinManager.HandleCreateBulletin(adminContext.Principal, requestBody, adminContext.RemoteIP)
}

/*
功能: HandleUpdateBulletin 编辑已有公告
*/
func (bulletinService *BulletinService) HandleUpdateBulletin(adminContext *httputil.AdminContext, requestBody *model.SaveBulletinRequest) (*model.BulletinItem, error) {
	bulletinID, err := parseBulletinPathID(adminContext)
	if err != nil {
		return nil, err
	}
	return bulletinService.bulletinManager.HandleUpdateBulletin(adminContext.Principal, bulletinID, requestBody, adminContext.RemoteIP)
}

/*
功能: HandleOfflineBulletin 将指定公告提前下线
*/
func (bulletinService *BulletinService) HandleOfflineBulletin(adminContext *httputil.AdminContext) (*model.BulletinItem, error) {
	bulletinID, err := parseBulletinPathID(adminContext)
	if err != nil {
		return nil, err
	}
	return bulletinService.bulletinManager.HandleOfflineBulletin(adminContext.Principal, bulletinID, adminContext.RemoteIP)
}

/*
功能: HandleBroadcastBulletin 立即向在线游戏服推送一次滚屏公告
*/
func (bulletinService *BulletinService) HandleBroadcastBulletin(adminContext *httputil.AdminContext) (*model.BulletinBroadcastResponse, error) {
	bulletinID, err := parseBulletinPathID(adminContext)
	if err != nil {
		return nil, err
	}
	return bulletinService.bulletinManager.HandleBroadcastBulletin(adminContext.Principal, bulletinID, adminContext.RemoteIP)
}

/*
功能: HandleDeleteBulletin 删除指定公告
*/
func (bulletinService *BulletinService) HandleDeleteBulletin(adminContext *httputil.AdminContext) (any, error) {
	bulletinID, err := parseBulletinPathID(adminContext)
	if err != nil {
		return nil, err
	}
	if err := bulletinService.bulletinManager.HandleDeleteBulletin(adminContext.Principal, bulletinID, adminContext.RemoteIP); err != nil {
		return nil, err
	}
	return nil, nil
}

/*
功能: parseBulletinPathID 从 URL 路径参数解析合法的公告 ID
*/
func parseBulletinPathID(adminContext *httputil.AdminContext) (int64, error) {
	rawID := adminContext.Request.PathValue("id")
	bulletinID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || bulletinID <= 0 {
		return 0, httputil.BadRequest("非法的公告 ID")
	}
	return bulletinID, nil
}
