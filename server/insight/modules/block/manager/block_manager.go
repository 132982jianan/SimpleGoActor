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
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/block/model"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

// maxBlockDurationMillis 超过 100 年的封禁统一视作永久封禁，防止时间戳加法溢出（对齐 E:\work\server\code GmBlockManager）
const maxBlockDurationMillis int64 = 100 * 365 * 24 * 3600 * 1000

/*
封禁与禁言核心业务管理器，负责目标校验、旧生效记录覆盖、在线账号实时踢下线与解封记录维护
*/
type BlockManager struct {
	idService   *id.IDService     `inject:""` //分配全局唯一封禁记录自增 ID
	authService *auth.AuthService `inject:""` //记录封禁与解封关键操作审计日志
}

/*
功能: HandleCreateBlock 校验目标并执行封禁/禁言，自动覆盖同目标同类型旧生效记录并实时踢出在线封号玩家
*/
func (blockManager *BlockManager) HandleCreateBlock(
	principal *httputil.AdminPrincipal,
	requestBody *model.CreateBlockRequest,
	remoteIP string,
) (*model.BlockItem, error) {
	// 1. 校验数据库句柄与基础参数合法性
	if mongo.Db.DbGmBlock == nil {
		return nil, httputil.ServiceUnavailable("block db unavailable")
	}
	targetType := strings.ToLower(strings.TrimSpace(requestBody.TargetType))
	targetValue := strings.TrimSpace(requestBody.TargetValue)
	blockType := strings.ToLower(strings.TrimSpace(requestBody.BlockType))
	reason := strings.TrimSpace(requestBody.Reason)
	if targetType != access.TargetTypeAccount && targetType != access.TargetTypeRole && targetType != access.TargetTypeIP {
		return nil, httputil.BadRequest("封禁目标类型仅支持 account / role / ip")
	}
	if targetValue == "" {
		return nil, httputil.BadRequest("封禁目标值不能为空")
	}
	if blockType != access.BlockTypeLogin && blockType != access.BlockTypeChat {
		return nil, httputil.BadRequest("封禁类型仅支持 login（封号）/ chat（禁言）")
	}
	if targetType == access.TargetTypeIP && blockType != access.BlockTypeLogin {
		return nil, httputil.BadRequest("IP 维度仅支持封号禁登（login）")
	}

	// 2. 按目标维度校验真实账号/角色或 IP 格式并回填关联档案信息
	var resolvedAccount string
	var resolvedPlayerID int64
	var resolvedNickname string
	var resolvedServerID int32
	var onlineServerID int32

	switch targetType {
	case access.TargetTypeAccount:
		if mongo.Db.DbAccount == nil {
			return nil, httputil.ServiceUnavailable("account db unavailable")
		}
		accountDoc, err := mongo.Db.DbAccount.FindOne(targetValue)
		if err != nil {
			return nil, httputil.ServiceUnavailable(err.Error())
		}
		if accountDoc == nil {
			return nil, httputil.BadRequest("目标账号不存在: " + targetValue)
		}
		resolvedAccount = accountDoc.Account
		onlineServerID = accountDoc.OnlineServerID
		if len(accountDoc.Players) > 0 {
			resolvedNickname = accountDoc.Players[0].Nickname
		}
	case access.TargetTypeRole:
		parsedPlayerID, err := strconv.ParseInt(targetValue, 10, 64)
		if err != nil || parsedPlayerID <= 0 {
			return nil, httputil.BadRequest("角色 ID 必须为正整数")
		}
		resolvedPlayerID = parsedPlayerID
		targetValue = strconv.FormatInt(parsedPlayerID, 10)
		if mongo.Db.DbAccount != nil {
			accountSchema := mongo.Schema[db.DbAccount]()
			roleSchema := mongo.Schema[account.AccountRole]()
			accountDoc, findErr := mongo.Db.DbAccount.FindFirst(
				mongo.EqElem(accountSchema, &accountSchema.Players, roleSchema, &roleSchema.PlayerID, parsedPlayerID),
			)
			if findErr != nil {
				return nil, httputil.ServiceUnavailable(findErr.Error())
			}
			if accountDoc == nil {
				return nil, httputil.BadRequest("未找到该角色对应的账号档案")
			}
			resolvedAccount = accountDoc.Account
			onlineServerID = accountDoc.OnlineServerID
			for _, role := range accountDoc.Players {
				if role.PlayerID == parsedPlayerID {
					resolvedNickname = role.Nickname
					resolvedServerID = role.HomeSectorID
					break
				}
			}
		}
	case access.TargetTypeIP:
		if net.ParseIP(targetValue) == nil {
			return nil, httputil.BadRequest("IP 地址格式不合法")
		}
	}

	// 3. 计算封禁有效期（超过 100 年按永久处理，防止毫秒时间戳溢出）
	nowMs := clock.NowMillis()
	durationMillis := requestBody.DurationMinute * 60 * 1000
	permanent := requestBody.DurationMinute <= 0 || durationMillis > maxBlockDurationMillis
	var endTime int64
	if !permanent {
		endTime = nowMs + durationMillis
	}

	// 4. 将同目标同类型的旧生效记录标记为已覆盖，再插入新封禁记录
	blockID, err := blockManager.idService.NextBlockID()
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	blockManager.markRecordsSuperseded(targetType, targetValue, blockType, blockID, principal.Username, nowMs)

	blockDoc := &db.DbGmBlock{
		BlockID:     blockID,
		TargetType:  targetType,
		TargetValue: targetValue,
		Account:     resolvedAccount,
		PlayerID:    resolvedPlayerID,
		Nickname:    resolvedNickname,
		ServerID:    resolvedServerID,
		BlockType:   blockType,
		StartTime:   nowMs,
		EndTime:     endTime,
		Permanent:   permanent,
		Reason:      reason,
		Operator:    principal.Username,
		Removed:     false,
		CreatedAt:   nowMs,
	}
	if _, err := mongo.Db.DbGmBlock.Insert(blockDoc); err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}

	// 5. 若为封号且关联账号当前在线，立即经 gRPC 踢下线并记录审计日志
	kickedMsg := "ok"
	if blockType == access.BlockTypeLogin && resolvedAccount != "" && onlineServerID > 0 && rpc.HasDefaultCluster() {
		kickReason := "账号已被封禁"
		if reason != "" {
			kickReason = fmt.Sprintf("账号已被封禁：%s", reason)
		}
		if _, kickErr := rpc.CallGame(onlineServerID, rpcpb.GameRpcServiceClient.KickAccount, &rpcpb.GameKickAccountAsk{
			Account: resolvedAccount,
			Reason:  kickReason,
		}); kickErr == nil {
			kickedMsg = fmt.Sprintf("kicked online server %d", onlineServerID)
		}
	}
	blockManager.authService.RecordAuditLog(
		principal.Username, "block", "block.create",
		fmt.Sprintf("%s:%s", targetType, targetValue),
		fmt.Sprintf("blockType=%s permanent=%v durationMin=%d reason=%s", blockType, permanent, requestBody.DurationMinute, reason),
		true, kickedMsg, remoteIP,
	)

	item := toBlockItem(blockDoc, nowMs)
	return &item, nil
}

/*
功能: HandleRemoveBlock 解除指定封禁记录并记录解封人、解封原因与审计日志
*/
func (blockManager *BlockManager) HandleRemoveBlock(
	principal *httputil.AdminPrincipal,
	blockID int64,
	requestBody *model.RemoveBlockRequest,
	remoteIP string,
) (*model.BlockItem, error) {
	if mongo.Db.DbGmBlock == nil {
		return nil, httputil.ServiceUnavailable("block db unavailable")
	}
	existingDoc, err := mongo.Db.DbGmBlock.FindOne(blockID)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	if existingDoc == nil {
		return nil, httputil.NotFound("封禁记录不存在")
	}
	if existingDoc.Removed {
		return nil, httputil.BadRequest("该封禁记录已解除")
	}
	nowMs := clock.NowMillis()
	removeReason := strings.TrimSpace(requestBody.Reason)
	if removeReason == "" {
		removeReason = "GM 手动解封"
	}
	existingDoc.Removed = true
	existingDoc.RemovedBy = principal.Username
	existingDoc.RemovedAt = nowMs
	existingDoc.RemoveReason = removeReason
	if err := mongo.Db.DbGmBlock.Replace(blockID, existingDoc); err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	blockManager.authService.RecordAuditLog(
		principal.Username, "block", "block.remove",
		fmt.Sprintf("%s:%s", existingDoc.TargetType, existingDoc.TargetValue),
		fmt.Sprintf("blockId=%d reason=%s", blockID, removeReason),
		true, "ok", remoteIP,
	)
	item := toBlockItem(existingDoc, nowMs)
	return &item, nil
}

/*
功能: HandleQueryBlocks 分页查询生效中封禁列表或全量封禁历史日志
*/
func (blockManager *BlockManager) HandleQueryBlocks(query model.BlockQuery) (*model.BlockPageResponse, error) {
	// 1. 校验数据库句柄与归一化分页参数
	if mongo.Db.DbGmBlock == nil {
		return nil, httputil.ServiceUnavailable("block db unavailable")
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

	// 2. 构建基础过滤条件并按创建时间倒序查询记录
	schema := mongo.Schema[db.DbGmBlock]()
	filters := make([]mongo.Filter[db.DbGmBlock], 0, 3)
	targetType := strings.ToLower(strings.TrimSpace(query.TargetType))
	if targetType != "" && targetType != "all" {
		filters = append(filters, mongo.Eq(schema, &schema.TargetType, targetType))
	}
	blockType := strings.ToLower(strings.TrimSpace(query.BlockType))
	if blockType != "" && blockType != "all" {
		filters = append(filters, mongo.Eq(schema, &schema.BlockType, blockType))
	}
	if query.OnlyActive {
		filters = append(filters, mongo.Eq(schema, &schema.Removed, false))
	}

	docs, err := mongo.Db.DbGmBlock.FindMany(
		mongo.And(filters...),
		mongo.SortBy(mongo.Desc(schema, &schema.CreatedAt)),
		2000,
	)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}

	// 3. 按当前逻辑时间与关键字筛选并分页返回
	nowMs := clock.NowMillis()
	keyword := strings.ToLower(strings.TrimSpace(query.Keyword))
	matched := make([]model.BlockItem, 0, len(docs))
	for _, doc := range docs {
		active := access.IsBlockActive(doc, nowMs)
		if query.OnlyActive && !active {
			continue
		}
		if keyword != "" && !matchBlockKeyword(doc, keyword) {
			continue
		}
		matched = append(matched, toBlockItem(doc, nowMs))
	}

	total := int64(len(matched))
	startIndex := (page - 1) * pageSize
	if startIndex >= len(matched) {
		return &model.BlockPageResponse{Total: total, Page: page, PageSize: pageSize, Items: []model.BlockItem{}}, nil
	}
	endIndex := startIndex + pageSize
	if endIndex > len(matched) {
		endIndex = len(matched)
	}
	return &model.BlockPageResponse{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Items:    matched[startIndex:endIndex],
	}, nil
}

/*
功能: markRecordsSuperseded 将同目标同类型的旧生效封禁记录标记为已被新记录覆盖，避免列表出现重复生效行
*/
func (blockManager *BlockManager) markRecordsSuperseded(
	targetType string,
	targetValue string,
	blockType string,
	newBlockID int64,
	operator string,
	nowMs int64,
) {
	schema := mongo.Schema[db.DbGmBlock]()
	_, _ = mongo.Db.DbGmBlock.UpdateMany(
		mongo.And(
			mongo.Eq(schema, &schema.TargetType, targetType),
			mongo.Eq(schema, &schema.TargetValue, targetValue),
			mongo.Eq(schema, &schema.BlockType, blockType),
			mongo.Eq(schema, &schema.Removed, false),
		),
		mongo.Set(
			mongo.Assign(schema, &schema.Removed, true),
			mongo.Assign(schema, &schema.RemovedBy, operator),
			mongo.Assign(schema, &schema.RemovedAt, nowMs),
			mongo.Assign(schema, &schema.RemoveReason, fmt.Sprintf("被新封禁记录 #%d 覆盖", newBlockID)),
		),
	)
}

/*
功能: matchBlockKeyword 判断封禁记录是否命中关键字筛选
*/
func matchBlockKeyword(doc *db.DbGmBlock, lowerKeyword string) bool {
	return strings.Contains(strings.ToLower(doc.TargetValue), lowerKeyword) ||
		strings.Contains(strings.ToLower(doc.Account), lowerKeyword) ||
		strings.Contains(strings.ToLower(doc.Nickname), lowerKeyword) ||
		strings.Contains(strings.ToLower(doc.Reason), lowerKeyword) ||
		strings.Contains(strings.ToLower(doc.Operator), lowerKeyword)
}

/*
功能: toBlockItem 将持久化封禁文档转换为管理后台展示对象
*/
func toBlockItem(doc *db.DbGmBlock, nowMs int64) model.BlockItem {
	return model.BlockItem{
		BlockID:      doc.BlockID,
		TargetType:   doc.TargetType,
		TargetValue:  doc.TargetValue,
		Account:      doc.Account,
		PlayerID:     doc.PlayerID,
		Nickname:     doc.Nickname,
		ServerID:     doc.ServerID,
		BlockType:    doc.BlockType,
		StartTime:    doc.StartTime,
		EndTime:      doc.EndTime,
		Permanent:    doc.Permanent,
		Active:       access.IsBlockActive(doc, nowMs),
		Reason:       doc.Reason,
		Operator:     doc.Operator,
		Removed:      doc.Removed,
		RemovedBy:    doc.RemovedBy,
		RemovedAt:    doc.RemovedAt,
		RemoveReason: doc.RemoveReason,
		CreatedAt:    doc.CreatedAt,
	}
}
