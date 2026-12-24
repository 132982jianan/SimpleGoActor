package whitelist

import (
	"strconv"
	"strings"

	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/whitelist/manager"
	"simplegoactor/server/insight/modules/whitelist/model"
)

/*
Insight 白名单管理领域对外唯一服务入口
*/
type WhitelistService struct {
	whitelistManager *manager.WhitelistManager `inject:""` //执行白名单增删改查与账号角色反查
}

/*
功能: HandleListWhitelist 分页查询白名单列表
*/
func (whitelistService *WhitelistService) HandleListWhitelist(adminContext *httputil.AdminContext) (*model.WhitelistPageResponse, error) {
	queryValues := adminContext.Request.URL.Query()
	onlyEffective := strings.EqualFold(strings.TrimSpace(queryValues.Get("onlyEffective")), "true")
	query := model.WhitelistQuery{
		TargetType:    queryValues.Get("targetType"),
		Keyword:       queryValues.Get("keyword"),
		OnlyEffective: onlyEffective,
		Page:          httputil.QueryInt(adminContext.Request, "page", 1),
		PageSize:      httputil.QueryInt(adminContext.Request, "pageSize", 20),
	}
	return whitelistService.whitelistManager.HandleListWhitelist(query)
}

/*
功能: HandleResolveAccount 按账号名或角色 ID 反查真实账号及其旗下角色列表
*/
func (whitelistService *WhitelistService) HandleResolveAccount(adminContext *httputil.AdminContext) (*model.WhitelistResolveResponse, error) {
	queryValues := adminContext.Request.URL.Query()
	return whitelistService.whitelistManager.HandleResolveAccount(queryValues.Get("mode"), queryValues.Get("value"))
}

/*
功能: HandleCreateWhitelist 新增账号或 IP 白名单记录
*/
func (whitelistService *WhitelistService) HandleCreateWhitelist(adminContext *httputil.AdminContext, requestBody *model.SaveWhitelistRequest) (*model.WhitelistItem, error) {
	return whitelistService.whitelistManager.HandleCreateWhitelist(adminContext.Principal, requestBody, adminContext.RemoteIP)
}

/*
功能: HandleUpdateWhitelist 更新白名单备注、启用开关与过期时间
*/
func (whitelistService *WhitelistService) HandleUpdateWhitelist(adminContext *httputil.AdminContext, requestBody *model.SaveWhitelistRequest) (*model.WhitelistItem, error) {
	whitelistID, err := parseWhitelistPathID(adminContext)
	if err != nil {
		return nil, err
	}
	return whitelistService.whitelistManager.HandleUpdateWhitelist(adminContext.Principal, whitelistID, requestBody, adminContext.RemoteIP)
}

/*
功能: HandleDeleteWhitelist 删除指定白名单记录
*/
func (whitelistService *WhitelistService) HandleDeleteWhitelist(adminContext *httputil.AdminContext) (any, error) {
	whitelistID, err := parseWhitelistPathID(adminContext)
	if err != nil {
		return nil, err
	}
	if err := whitelistService.whitelistManager.HandleDeleteWhitelist(adminContext.Principal, whitelistID, adminContext.RemoteIP); err != nil {
		return nil, err
	}
	return nil, nil
}

/*
功能: parseWhitelistPathID 解析 URL 路径中的白名单记录 ID
*/
func parseWhitelistPathID(adminContext *httputil.AdminContext) (int64, error) {
	whitelistID, err := strconv.ParseInt(adminContext.Request.PathValue("id"), 10, 64)
	if err != nil || whitelistID <= 0 {
		return 0, httputil.BadRequest("非法的白名单 ID")
	}
	return whitelistID, nil
}
