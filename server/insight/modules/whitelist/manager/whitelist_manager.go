package manager

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"simplegoactor/server/common/access"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/db/account"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/whitelist/model"
)

/*
维护期放行白名单管理器，支持账号/角色 ID 反查、账号/IP 白名单 CRUD 与审计记录（参考 E:\work\server\code AdminWhitelistManager）
*/
type WhitelistManager struct {
	idService   *id.IDService     `inject:""` //分配全局唯一白名单自增 ID
	authService *auth.AuthService `inject:""` //记录白名单新增、编辑与删除审计日志
}

/*
功能: HandleResolveAccount 按账号名（mode=account）或角色 ID（mode=role）反查全局真实账号及其角色列表
*/
func (whitelistManager *WhitelistManager) HandleResolveAccount(mode string, rawValue string) (*model.WhitelistResolveResponse, error) {
	if mongo.Db.DbAccount == nil {
		return nil, httputil.ServiceUnavailable("account db unavailable")
	}
	trimmed := strings.TrimSpace(rawValue)
	if trimmed == "" {
		return nil, httputil.BadRequest("查询内容不能为空")
	}

	var accountDoc *db.DbAccount
	var err error
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "account":
		accountDoc, err = mongo.Db.DbAccount.FindOne(trimmed)
	case "role", "role_id", "player_id":
		playerID, parseErr := strconv.ParseInt(trimmed, 10, 64)
		if parseErr != nil || playerID <= 0 {
			return nil, httputil.BadRequest("角色 ID 必须为正整数")
		}
		accountSchema := mongo.Schema[db.DbAccount]()
		roleSchema := mongo.Schema[account.AccountRole]()
		accountDoc, err = mongo.Db.DbAccount.FindFirst(
			mongo.EqElem(accountSchema, &accountSchema.Players, roleSchema, &roleSchema.PlayerID, playerID),
		)
	default:
		return nil, httputil.BadRequest("查询模式仅支持 account / role")
	}
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	if accountDoc == nil {
		return nil, httputil.NotFound("未找到对应的真实账号，请检查账号名或角色 ID")
	}
	return &model.WhitelistResolveResponse{
		Account: accountDoc.Account,
		Roles:   toRoleBriefs(accountDoc.Players),
	}, nil
}

/*
功能: HandleListWhitelist 分页查询白名单列表并回填账号名下角色摘要
*/
func (whitelistManager *WhitelistManager) HandleListWhitelist(query model.WhitelistQuery) (*model.WhitelistPageResponse, error) {
	if mongo.Db.DbGmWhitelist == nil {
		return nil, httputil.ServiceUnavailable("whitelist db unavailable")
	}
	page := query.Page
	if page <= 0 {
		page = 1
	}
	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	schema := mongo.Schema[db.DbGmWhitelist]()
	filter := mongo.All[db.DbGmWhitelist]()
	targetType := strings.ToLower(strings.TrimSpace(query.TargetType))
	if targetType == access.TargetTypeAccount || targetType == access.TargetTypeIP {
		filter = mongo.Eq(schema, &schema.TargetType, targetType)
	}
	docs, err := mongo.Db.DbGmWhitelist.FindMany(filter, mongo.SortBy(mongo.Desc(schema, &schema.UpdatedAt)), 1000)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}

	nowMs := clock.NowMillis()
	keyword := strings.ToLower(strings.TrimSpace(query.Keyword))
	matched := make([]model.WhitelistItem, 0, len(docs))
	for _, doc := range docs {
		effective := access.IsWhitelistEffective(doc, nowMs)
		if query.OnlyEffective && !effective {
			continue
		}
		if keyword != "" &&
			!strings.Contains(strings.ToLower(doc.TargetValue), keyword) &&
			!strings.Contains(strings.ToLower(doc.Remark), keyword) &&
			!strings.Contains(strings.ToLower(doc.Operator), keyword) {
			continue
		}
		matched = append(matched, whitelistManager.toWhitelistItem(doc, nowMs))
	}

	total := int64(len(matched))
	startIndex := (page - 1) * pageSize
	if startIndex >= len(matched) {
		return &model.WhitelistPageResponse{Total: total, Page: page, PageSize: pageSize, Items: []model.WhitelistItem{}}, nil
	}
	endIndex := startIndex + pageSize
	if endIndex > len(matched) {
		endIndex = len(matched)
	}
	return &model.WhitelistPageResponse{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Items:    matched[startIndex:endIndex],
	}, nil
}

/*
功能: HandleCreateWhitelist 新增账号或 IP 白名单记录（账号维度强制校验库中存在真实账号）
*/
func (whitelistManager *WhitelistManager) HandleCreateWhitelist(
	principal *httputil.AdminPrincipal,
	requestBody *model.SaveWhitelistRequest,
	remoteIP string,
) (*model.WhitelistItem, error) {
	if mongo.Db.DbGmWhitelist == nil {
		return nil, httputil.ServiceUnavailable("whitelist db unavailable")
	}
	targetType := strings.ToLower(strings.TrimSpace(requestBody.TargetType))
	targetValue := strings.TrimSpace(requestBody.TargetValue)
	if targetType != access.TargetTypeAccount && targetType != access.TargetTypeIP {
		return nil, httputil.BadRequest("白名单维度仅支持 account / ip")
	}
	if targetValue == "" {
		return nil, httputil.BadRequest("白名单目标值不能为空")
	}

	if targetType == access.TargetTypeAccount {
		if mongo.Db.DbAccount != nil {
			accountDoc, err := mongo.Db.DbAccount.FindOne(targetValue)
			if err != nil {
				return nil, httputil.ServiceUnavailable(err.Error())
			}
			if accountDoc == nil {
				return nil, httputil.BadRequest("账号不存在，请先确认账号或通过角色 ID 反查")
			}
		}
	} else if net.ParseIP(targetValue) == nil {
		return nil, httputil.BadRequest("IP 地址格式不合法")
	}

	nowMs := clock.NowMillis()
	if requestBody.ExpireAt > 0 && requestBody.ExpireAt <= nowMs {
		return nil, httputil.BadRequest("过期时间必须晚于当前服务器时间")
	}
	enabled := true
	if requestBody.Enabled != nil {
		enabled = *requestBody.Enabled
	}

	whitelistID, err := whitelistManager.idService.NextWhitelistID()
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	doc := &db.DbGmWhitelist{
		WhitelistID: whitelistID,
		TargetType:  targetType,
		TargetValue: targetValue,
		Remark:      strings.TrimSpace(requestBody.Remark),
		Enabled:     enabled,
		ExpireAt:    requestBody.ExpireAt,
		Operator:    principal.Username,
		CreatedAt:   nowMs,
		UpdatedAt:   nowMs,
	}
	inserted, err := mongo.Db.DbGmWhitelist.Insert(doc)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	if !inserted {
		return nil, httputil.BadRequest("该目标已在白名单中，请直接编辑原记录")
	}
	whitelistManager.authService.RecordAuditLog(
		principal.Username, "whitelist", "whitelist.create",
		fmt.Sprintf("%s:%s", targetType, targetValue),
		fmt.Sprintf("enabled=%v expireAt=%d remark=%s", enabled, doc.ExpireAt, doc.Remark),
		true, "ok", remoteIP,
	)
	item := whitelistManager.toWhitelistItem(doc, nowMs)
	return &item, nil
}

/*
功能: HandleUpdateWhitelist 更新指定白名单的备注、启用状态与有效期并记录审计日志
*/
func (whitelistManager *WhitelistManager) HandleUpdateWhitelist(
	principal *httputil.AdminPrincipal,
	whitelistID int64,
	requestBody *model.SaveWhitelistRequest,
	remoteIP string,
) (*model.WhitelistItem, error) {
	if mongo.Db.DbGmWhitelist == nil {
		return nil, httputil.ServiceUnavailable("whitelist db unavailable")
	}
	existingDoc, err := mongo.Db.DbGmWhitelist.FindOne(whitelistID)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	if existingDoc == nil {
		return nil, httputil.NotFound("白名单记录不存在")
	}
	nowMs := clock.NowMillis()
	if requestBody.ExpireAt > 0 && requestBody.ExpireAt <= nowMs {
		return nil, httputil.BadRequest("过期时间必须晚于当前服务器时间")
	}
	existingDoc.Remark = strings.TrimSpace(requestBody.Remark)
	if requestBody.Enabled != nil {
		existingDoc.Enabled = *requestBody.Enabled
	}
	existingDoc.ExpireAt = requestBody.ExpireAt
	existingDoc.Operator = principal.Username
	existingDoc.UpdatedAt = nowMs

	if err := mongo.Db.DbGmWhitelist.Replace(whitelistID, existingDoc); err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	whitelistManager.authService.RecordAuditLog(
		principal.Username, "whitelist", "whitelist.update",
		fmt.Sprintf("%s:%s", existingDoc.TargetType, existingDoc.TargetValue),
		fmt.Sprintf("enabled=%v expireAt=%d remark=%s", existingDoc.Enabled, existingDoc.ExpireAt, existingDoc.Remark),
		true, "ok", remoteIP,
	)
	item := whitelistManager.toWhitelistItem(existingDoc, nowMs)
	return &item, nil
}

/*
功能: HandleDeleteWhitelist 删除指定白名单记录并记录审计日志
*/
func (whitelistManager *WhitelistManager) HandleDeleteWhitelist(
	principal *httputil.AdminPrincipal,
	whitelistID int64,
	remoteIP string,
) error {
	if mongo.Db.DbGmWhitelist == nil {
		return httputil.ServiceUnavailable("whitelist db unavailable")
	}
	existingDoc, err := mongo.Db.DbGmWhitelist.FindOne(whitelistID)
	if err != nil {
		return httputil.ServiceUnavailable(err.Error())
	}
	if existingDoc == nil {
		return httputil.NotFound("白名单记录不存在")
	}
	if _, err := mongo.Db.DbGmWhitelist.DeleteOne(whitelistID); err != nil {
		return httputil.ServiceUnavailable(err.Error())
	}
	whitelistManager.authService.RecordAuditLog(
		principal.Username, "whitelist", "whitelist.delete",
		fmt.Sprintf("%s:%s", existingDoc.TargetType, existingDoc.TargetValue),
		"deleted", true, "ok", remoteIP,
	)
	return nil
}

/*
功能: toWhitelistItem 将持久化白名单文档转换为后台展示视图并补全账号名下角色摘要
*/
func (whitelistManager *WhitelistManager) toWhitelistItem(doc *db.DbGmWhitelist, nowMs int64) model.WhitelistItem {
	roles := []model.WhitelistRoleBrief{}
	if doc.TargetType == access.TargetTypeAccount && mongo.Db.DbAccount != nil {
		if accountDoc, err := mongo.Db.DbAccount.FindOne(doc.TargetValue); err == nil && accountDoc != nil {
			roles = toRoleBriefs(accountDoc.Players)
		}
	}
	return model.WhitelistItem{
		WhitelistID: doc.WhitelistID,
		TargetType:  doc.TargetType,
		TargetValue: doc.TargetValue,
		Remark:      doc.Remark,
		Enabled:     doc.Enabled,
		Effective:   access.IsWhitelistEffective(doc, nowMs),
		ExpireAt:    doc.ExpireAt,
		Operator:    doc.Operator,
		Roles:       roles,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
	}
}

/*
功能: toRoleBriefs 将全局账号角色列表转换为白名单角色摘要数组
*/
func toRoleBriefs(roles []account.AccountRole) []model.WhitelistRoleBrief {
	briefs := make([]model.WhitelistRoleBrief, 0, len(roles))
	for _, role := range roles {
		briefs = append(briefs, model.WhitelistRoleBrief{
			PlayerID:        role.PlayerID,
			Nickname:        role.Nickname,
			HomeSectorID:    role.HomeSectorID,
			CurrentServerID: role.CurrentServerID,
			CastleLevel:     role.CastleLevel,
		})
	}
	return briefs
}
