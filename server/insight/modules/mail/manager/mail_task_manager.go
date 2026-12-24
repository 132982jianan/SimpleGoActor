package manager

import (
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	dbmail "simplegoactor/server/common/db/mail"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/mail/model"
)

const (
	MailScopeRoles   = "roles"   //指定角色
	MailScopeSectors = "sectors" //指定区服
	MailScopeAll     = "all"     //全服玩家

	MailTaskStatusPending = "pending" //待发送
	MailTaskStatusSending = "sending" //发送中
	MailTaskStatusSent    = "sent"    //已发送
	MailTaskStatusFailed  = "failed"  //发送失败
	MailTaskStatusDeleted = "deleted" //已删除
)

/*
目标收件玩家解析条目
*/
type mailRecipient struct {
	playerID       int64 //目标玩家 ID
	onlineServerID int32 //当前在线游戏服 ID（离线为 0）
}

/*
GM 系统邮件调度与投递核心管理器（参考 E:\work\server\code GmMailTaskManager + GmMailTaskScheduleManager）
*/
type MailTaskManager struct {
	idService   *id.IDService     `inject:""` //分配全局唯一邮件调度任务自增 ID
	authService *auth.AuthService `inject:""` //记录邮件任务创建、编辑、删除与投递结果审计日志

	stopCh chan struct{} //通知后台定时调度协程优雅退出的关闭信号通道
}

/*
功能: StartScheduler 启动后台定时邮件调度协程，每 15 秒扫描并投递到达计划时间的待发任务
*/
func (mailTaskManager *MailTaskManager) StartScheduler() {
	mailTaskManager.stopCh = make(chan struct{})
	go mailTaskManager.runScheduleLoop(mailTaskManager.stopCh)
}

/*
功能: StopScheduler 优雅停止后台邮件调度协程
*/
func (mailTaskManager *MailTaskManager) StopScheduler() {
	if mailTaskManager.stopCh == nil {
		return
	}
	select {
	case <-mailTaskManager.stopCh:
	default:
		close(mailTaskManager.stopCh)
	}
}

/*
功能: runScheduleLoop 周期扫描到期邮件任务并串行投递
*/
func (mailTaskManager *MailTaskManager) runScheduleLoop(stopCh <-chan struct{}) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			mailTaskManager.DispatchDueTasks()
		}
	}
}

/*
功能: HandleListItemOptions 返回 Luban 道具表供前端邮件附件配置选择
*/
func (mailTaskManager *MailTaskManager) HandleListItemOptions() []model.MailItemOption {
	tables := config.Tables()
	if tables == nil || tables.TbItemConfig == nil {
		return []model.MailItemOption{}
	}
	rawItems := tables.TbItemConfig.GetDataList()
	options := make([]model.MailItemOption, 0, len(rawItems))
	for _, itemCfg := range rawItems {
		options = append(options, model.MailItemOption{
			ItemID:  itemCfg.ItemId,
			Name:    itemCfg.Name,
			Quality: int32(itemCfg.Quality),
		})
	}
	sort.Slice(options, func(leftIndex, rightIndex int) bool {
		return options[leftIndex].ItemID < options[rightIndex].ItemID
	})
	return options
}

/*
功能: HandleListTasks 按状态与关键字分页查询邮件调度任务列表
*/
func (mailTaskManager *MailTaskManager) HandleListTasks(query model.MailTaskQuery) (*model.MailTaskPageResponse, error) {
	if mongo.Db.DbGmMailTask == nil {
		return nil, httputil.ServiceUnavailable("mail task db unavailable")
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

	schema := mongo.Schema[db.DbGmMailTask]()
	filter := mongo.All[db.DbGmMailTask]()
	statusFilter := strings.ToLower(strings.TrimSpace(query.Status))
	if statusFilter != "" && statusFilter != "all" {
		filter = mongo.Eq(schema, &schema.Status, statusFilter)
	}
	docs, err := mongo.Db.DbGmMailTask.FindMany(filter, mongo.SortBy(mongo.Desc(schema, &schema.CreatedAt)), 1000)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}

	keyword := strings.ToLower(strings.TrimSpace(query.Keyword))
	matched := make([]model.MailTaskItem, 0, len(docs))
	for _, doc := range docs {
		if statusFilter == "" && doc.Status == MailTaskStatusDeleted {
			continue
		}
		if keyword != "" &&
			!strings.Contains(strings.ToLower(doc.Title), keyword) &&
			!strings.Contains(strings.ToLower(doc.Content), keyword) &&
			!strings.Contains(strings.ToLower(doc.SendReason), keyword) &&
			!strings.Contains(strings.ToLower(doc.Operator), keyword) {
			continue
		}
		matched = append(matched, toMailTaskItem(doc))
	}

	total := int64(len(matched))
	startIndex := (page - 1) * pageSize
	if startIndex >= len(matched) {
		return &model.MailTaskPageResponse{Total: total, Page: page, PageSize: pageSize, Items: []model.MailTaskItem{}}, nil
	}
	endIndex := startIndex + pageSize
	if endIndex > len(matched) {
		endIndex = len(matched)
	}
	return &model.MailTaskPageResponse{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Items:    matched[startIndex:endIndex],
	}, nil
}

/*
功能: HandleCreateTask 校验并创建系统邮件调度任务，若指定 sendNow 则立即执行投递
*/
func (mailTaskManager *MailTaskManager) HandleCreateTask(
	principal *httputil.AdminPrincipal,
	requestBody *model.SaveMailTaskRequest,
	remoteIP string,
) (*model.MailTaskItem, error) {
	if mongo.Db.DbGmMailTask == nil {
		return nil, httputil.ServiceUnavailable("mail task db unavailable")
	}
	nowMs := clock.NowMillis()
	normalized, err := normalizeAndValidateMailTask(requestBody, nowMs)
	if err != nil {
		return nil, err
	}

	taskID, err := mailTaskManager.idService.NextMailTaskID()
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	normalized.TaskID = taskID
	normalized.Status = MailTaskStatusPending
	normalized.Operator = principal.Username
	normalized.CreatedAt = nowMs
	normalized.UpdatedAt = nowMs

	if _, err := mongo.Db.DbGmMailTask.Insert(normalized); err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	mailTaskManager.authService.RecordAuditLog(
		principal.Username, "mail", "mail.create",
		strconv.FormatInt(taskID, 10),
		fmt.Sprintf("scope=%s title=%s sendNow=%v attachments=%d", normalized.Scope, normalized.Title, requestBody.SendNow, len(normalized.Attachments)),
		true, "ok", remoteIP,
	)

	if requestBody.SendNow {
		mailTaskManager.DispatchTask(taskID, principal.Username, remoteIP)
		if latestDoc, loadErr := mongo.Db.DbGmMailTask.FindOne(taskID); loadErr == nil && latestDoc != nil {
			item := toMailTaskItem(latestDoc)
			return &item, nil
		}
	}
	item := toMailTaskItem(normalized)
	return &item, nil
}

/*
功能: HandleUpdateTask 修改待发送状态（pending）的邮件调度任务，支持改为立即投递
*/
func (mailTaskManager *MailTaskManager) HandleUpdateTask(
	principal *httputil.AdminPrincipal,
	taskID int64,
	requestBody *model.SaveMailTaskRequest,
	remoteIP string,
) (*model.MailTaskItem, error) {
	if mongo.Db.DbGmMailTask == nil {
		return nil, httputil.ServiceUnavailable("mail task db unavailable")
	}
	existingDoc, err := mongo.Db.DbGmMailTask.FindOne(taskID)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	if existingDoc == nil {
		return nil, httputil.NotFound("邮件任务不存在")
	}
	if existingDoc.Status != MailTaskStatusPending {
		return nil, httputil.BadRequest("仅待发送（pending）状态的邮件任务允许编辑")
	}

	nowMs := clock.NowMillis()
	if !requestBody.SendNow && requestBody.PlannedAt <= 0 {
		requestBody.PlannedAt = existingDoc.PlannedAt
	}
	normalized, err := normalizeAndValidateMailTask(requestBody, nowMs)
	if err != nil {
		return nil, err
	}
	normalized.TaskID = existingDoc.TaskID
	normalized.Status = MailTaskStatusPending
	normalized.Operator = principal.Username
	normalized.CreatedAt = existingDoc.CreatedAt
	normalized.UpdatedAt = nowMs

	if err := mongo.Db.DbGmMailTask.Replace(taskID, normalized); err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	mailTaskManager.authService.RecordAuditLog(
		principal.Username, "mail", "mail.update",
		strconv.FormatInt(taskID, 10),
		fmt.Sprintf("scope=%s title=%s sendNow=%v", normalized.Scope, normalized.Title, requestBody.SendNow),
		true, "ok", remoteIP,
	)
	if requestBody.SendNow {
		mailTaskManager.DispatchTask(taskID, principal.Username, remoteIP)
		if latestDoc, loadErr := mongo.Db.DbGmMailTask.FindOne(taskID); loadErr == nil && latestDoc != nil {
			item := toMailTaskItem(latestDoc)
			return &item, nil
		}
	}
	item := toMailTaskItem(normalized)
	return &item, nil
}

/*
功能: HandleDispatchTaskNow 手动立即触发指定 pending 状态邮件任务的投递
*/
func (mailTaskManager *MailTaskManager) HandleDispatchTaskNow(
	principal *httputil.AdminPrincipal,
	taskID int64,
	remoteIP string,
) (*model.MailTaskItem, error) {
	if mongo.Db.DbGmMailTask == nil {
		return nil, httputil.ServiceUnavailable("mail task db unavailable")
	}
	existingDoc, err := mongo.Db.DbGmMailTask.FindOne(taskID)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	if existingDoc == nil {
		return nil, httputil.NotFound("邮件任务不存在")
	}
	if existingDoc.Status != MailTaskStatusPending {
		return nil, httputil.BadRequest("仅待发送（pending）状态的邮件任务允许手动触发投递")
	}
	mailTaskManager.DispatchTask(taskID, principal.Username, remoteIP)
	latestDoc, err := mongo.Db.DbGmMailTask.FindOne(taskID)
	if err != nil || latestDoc == nil {
		return nil, httputil.ServiceUnavailable("读取任务最新状态失败")
	}
	item := toMailTaskItem(latestDoc)
	return &item, nil
}

/*
功能: HandleDeleteTask 软删除待发送状态（pending）的邮件调度任务并记录审计日志
*/
func (mailTaskManager *MailTaskManager) HandleDeleteTask(
	principal *httputil.AdminPrincipal,
	taskID int64,
	remoteIP string,
) error {
	if mongo.Db.DbGmMailTask == nil {
		return httputil.ServiceUnavailable("mail task db unavailable")
	}
	existingDoc, err := mongo.Db.DbGmMailTask.FindOne(taskID)
	if err != nil {
		return httputil.ServiceUnavailable(err.Error())
	}
	if existingDoc == nil {
		return httputil.NotFound("邮件任务不存在")
	}
	if existingDoc.Status != MailTaskStatusPending {
		return httputil.BadRequest("仅待发送（pending）状态的邮件任务允许删除")
	}
	existingDoc.Status = MailTaskStatusDeleted
	existingDoc.Operator = principal.Username
	existingDoc.UpdatedAt = clock.NowMillis()
	if err := mongo.Db.DbGmMailTask.Replace(taskID, existingDoc); err != nil {
		return httputil.ServiceUnavailable(err.Error())
	}
	mailTaskManager.authService.RecordAuditLog(
		principal.Username, "mail", "mail.delete",
		strconv.FormatInt(taskID, 10), existingDoc.Title, true, "ok", remoteIP,
	)
	return nil
}

/*
功能: DispatchDueTasks 扫描所有处于 pending 且已到达计划发送时间的任务并逐一投递
*/
func (mailTaskManager *MailTaskManager) DispatchDueTasks() {
	if mongo.Db.DbGmMailTask == nil {
		return
	}
	nowMs := clock.NowMillis()
	schema := mongo.Schema[db.DbGmMailTask]()
	pendingTasks, err := mongo.Db.DbGmMailTask.FindMany(
		mongo.And(
			mongo.Eq(schema, &schema.Status, MailTaskStatusPending),
			mongo.Lte(schema, &schema.PlannedAt, nowMs),
		),
		mongo.SortBy(mongo.Asc(schema, &schema.PlannedAt)),
		50,
	)
	if err != nil {
		slog.Warn("scan due mail tasks failed", "error", err)
		return
	}
	for _, taskDoc := range pendingTasks {
		mailTaskManager.DispatchTask(taskDoc.TaskID, taskDoc.Operator, "scheduler")
	}
}

/*
功能: DispatchTask 通过 MongoDB 原子状态机（pending -> sending）抢占单个任务并经 CenterRpcService.SendMail 完成投递
*/
func (mailTaskManager *MailTaskManager) DispatchTask(taskID int64, operator string, remoteIP string) {
	if mongo.Db.DbGmMailTask == nil {
		return
	}
	nowMs := clock.NowMillis()
	schema := mongo.Schema[db.DbGmMailTask]()

	// 1. 原子状态推进（pending -> sending），防止定时扫描与手动触发并发重复投递
	claimed, err := mongo.Db.DbGmMailTask.UpdateOne(
		mongo.And(
			mongo.Eq(schema, &schema.TaskID, taskID),
			mongo.Eq(schema, &schema.Status, MailTaskStatusPending),
		),
		mongo.Set(
			mongo.Assign(schema, &schema.Status, MailTaskStatusSending),
			mongo.Assign(schema, &schema.UpdatedAt, nowMs),
		),
	)
	if err != nil || claimed == 0 {
		return
	}

	taskDoc, err := mongo.Db.DbGmMailTask.FindOne(taskID)
	if err != nil || taskDoc == nil {
		return
	}

	// 2. 从全局账号表解析符合范围与等级/在线过滤条件的目标收件玩家列表
	recipients, resolveErr := mailTaskManager.resolveRecipients(taskDoc)
	if resolveErr != nil {
		mailTaskManager.finishTaskWithError(taskDoc, 0, 0, 0, resolveErr.Error(), operator, remoteIP)
		return
	}

	// 3. 构造 RPC 附件并逐收件人经 CenterRpcService.SendMail 串行投递
	rpcAttachments := make([]*rpcpb.CenterMailAttachment, 0, len(taskDoc.Attachments))
	for _, attachment := range taskDoc.Attachments {
		rpcAttachments = append(rpcAttachments, &rpcpb.CenterMailAttachment{
			ItemId: attachment.ItemID,
			Count:  attachment.Count,
		})
	}

	var successCount, failCount int32
	var lastError string
	for _, recipient := range recipients {
		sendResp, sendErr := rpc.CallCenter(rpcpb.CenterRpcServiceClient.SendMail, &rpcpb.CenterSendMailAsk{
			ReceiverId:     recipient.playerID,
			ReceiverServer: recipient.onlineServerID,
			Category:       int32(clientpb.MailCategory_MAIL_CATEGORY_SYSTEM),
			Title:          taskDoc.Title,
			Content:        taskDoc.Content,
			Attachments:    rpcAttachments,
		})
		if sendErr != nil || sendResp == nil || !sendResp.GetOk() {
			failCount++
			if sendErr != nil {
				lastError = sendErr.Error()
			} else {
				lastError = "center rejected mail delivery"
			}
			continue
		}
		successCount++
	}

	// 4. 更新任务最终状态与投递计数并落库审计日志
	targetCount := int32(len(recipients))
	if targetCount > 0 && successCount == 0 && failCount > 0 {
		mailTaskManager.finishTaskWithError(taskDoc, targetCount, successCount, failCount, lastError, operator, remoteIP)
		return
	}
	finishMs := clock.NowMillis()
	taskDoc.Status = MailTaskStatusSent
	taskDoc.TargetCount = targetCount
	taskDoc.SuccessCount = successCount
	taskDoc.FailCount = failCount
	taskDoc.ErrorMessage = lastError
	taskDoc.SentAt = finishMs
	taskDoc.UpdatedAt = finishMs
	_ = mongo.Db.DbGmMailTask.Replace(taskDoc.TaskID, taskDoc)

	mailTaskManager.authService.RecordAuditLog(
		operator, "mail", "mail.dispatch",
		strconv.FormatInt(taskDoc.TaskID, 10),
		fmt.Sprintf("targets=%d success=%d fail=%d", targetCount, successCount, failCount),
		true, "ok", remoteIP,
	)
}

/*
功能: finishTaskWithError 将执行失败的邮件任务标记为 failed 并记录失败原因与审计日志
*/
func (mailTaskManager *MailTaskManager) finishTaskWithError(
	taskDoc *db.DbGmMailTask,
	targetCount int32,
	successCount int32,
	failCount int32,
	errorMsg string,
	operator string,
	remoteIP string,
) {
	finishMs := clock.NowMillis()
	taskDoc.Status = MailTaskStatusFailed
	taskDoc.TargetCount = targetCount
	taskDoc.SuccessCount = successCount
	taskDoc.FailCount = failCount
	taskDoc.ErrorMessage = errorMsg
	taskDoc.UpdatedAt = finishMs
	_ = mongo.Db.DbGmMailTask.Replace(taskDoc.TaskID, taskDoc)

	mailTaskManager.authService.RecordAuditLog(
		operator, "mail", "mail.dispatch",
		strconv.FormatInt(taskDoc.TaskID, 10),
		fmt.Sprintf("targets=%d success=%d fail=%d", targetCount, successCount, failCount),
		false, errorMsg, remoteIP,
	)
}

/*
功能: resolveRecipients 根据发送范围、区服、角色、在线与主城等级条件从全局账号集合筛选目标收件玩家
*/
func (mailTaskManager *MailTaskManager) resolveRecipients(taskDoc *db.DbGmMailTask) ([]mailRecipient, error) {
	if mongo.Db.DbAccount == nil {
		return nil, fmt.Errorf("global account db unavailable")
	}
	accounts, err := mongo.Db.DbAccount.FindMany(mongo.All[db.DbAccount](), mongo.NoSort[db.DbAccount](), 0)
	if err != nil {
		return nil, err
	}

	roleFilter := make(map[int64]struct{}, len(taskDoc.PlayerIDs))
	for _, playerID := range taskDoc.PlayerIDs {
		roleFilter[playerID] = struct{}{}
	}
	sectorFilter := make(map[int32]struct{}, len(taskDoc.SectorIDs))
	for _, sectorID := range taskDoc.SectorIDs {
		sectorFilter[sectorID] = struct{}{}
	}

	seenPlayers := make(map[int64]struct{})
	recipients := make([]mailRecipient, 0)
	for _, accountDoc := range accounts {
		for _, role := range accountDoc.Players {
			if _, exists := seenPlayers[role.PlayerID]; exists {
				continue
			}
			switch taskDoc.Scope {
			case MailScopeRoles:
				if _, ok := roleFilter[role.PlayerID]; !ok {
					continue
				}
			case MailScopeSectors:
				if _, ok := sectorFilter[role.HomeSectorID]; !ok {
					continue
				}
			}

			onlineServerID := int32(0)
			if accountDoc.OnlinePlayerID == role.PlayerID && accountDoc.OnlineServerID > 0 {
				onlineServerID = accountDoc.OnlineServerID
			}
			if taskDoc.OnlyOnline && onlineServerID <= 0 {
				continue
			}
			if taskDoc.MinCastleLevel > 0 && role.CastleLevel < taskDoc.MinCastleLevel {
				continue
			}
			if taskDoc.MaxCastleLevel > 0 && role.CastleLevel > taskDoc.MaxCastleLevel {
				continue
			}

			seenPlayers[role.PlayerID] = struct{}{}
			recipients = append(recipients, mailRecipient{
				playerID:       role.PlayerID,
				onlineServerID: onlineServerID,
			})
		}
	}
	return recipients, nil
}

/*
功能: normalizeAndValidateMailTask 校验并归一化邮件任务请求字段
*/
func normalizeAndValidateMailTask(requestBody *model.SaveMailTaskRequest, nowMs int64) (*db.DbGmMailTask, error) {
	title := strings.TrimSpace(requestBody.Title)
	content := strings.TrimSpace(requestBody.Content)
	if title == "" {
		return nil, httputil.BadRequest("邮件标题不能为空")
	}
	if content == "" {
		return nil, httputil.BadRequest("邮件正文不能为空")
	}

	scope := strings.ToLower(strings.TrimSpace(requestBody.Scope))
	if scope == "" {
		if len(requestBody.PlayerIDs) > 0 {
			scope = MailScopeRoles
		} else if len(requestBody.SectorIDs) > 0 {
			scope = MailScopeSectors
		} else {
			scope = MailScopeAll
		}
	}
	if scope != MailScopeRoles && scope != MailScopeSectors && scope != MailScopeAll {
		return nil, httputil.BadRequest("发送范围仅支持 roles / sectors / all")
	}

	playerIDs := dedupeInt64Slice(requestBody.PlayerIDs)
	sectorIDs := dedupePositiveInt32Slice(requestBody.SectorIDs)
	if scope == MailScopeRoles && len(playerIDs) == 0 {
		return nil, httputil.BadRequest("指定角色发送时必须填写至少一个合法玩家 ID")
	}
	if scope == MailScopeSectors && len(sectorIDs) == 0 {
		return nil, httputil.BadRequest("指定区服发送时必须选择至少一个区服")
	}

	if requestBody.MinCastleLevel < 0 || requestBody.MaxCastleLevel < 0 {
		return nil, httputil.BadRequest("主城等级过滤不能为负数")
	}
	if requestBody.MinCastleLevel > 0 && requestBody.MaxCastleLevel > 0 && requestBody.MinCastleLevel > requestBody.MaxCastleLevel {
		return nil, httputil.BadRequest("主城等级下限不能大于上限")
	}

	attachments := make([]dbmail.MailAttachment, 0, len(requestBody.Attachments))
	mergedAttachments := make(map[int32]int64)
	for _, item := range requestBody.Attachments {
		if item.ItemID <= 0 || item.Count <= 0 {
			return nil, httputil.BadRequest("邮件附件道具 ID 与数量必须为正整数")
		}
		mergedAttachments[item.ItemID] += item.Count
	}
	for itemID, count := range mergedAttachments {
		attachments = append(attachments, dbmail.MailAttachment{ItemID: itemID, Count: count})
	}
	sort.Slice(attachments, func(leftIndex, rightIndex int) bool {
		return attachments[leftIndex].ItemID < attachments[rightIndex].ItemID
	})

	validityDays := requestBody.ValidityDays
	if validityDays <= 0 {
		validityDays = 30
	}
	if validityDays > 365 {
		validityDays = 365
	}

	plannedAt := requestBody.PlannedAt
	if requestBody.SendNow || plannedAt <= 0 {
		plannedAt = nowMs
	}

	return &db.DbGmMailTask{
		Title:          title,
		Content:        content,
		SendReason:     strings.TrimSpace(requestBody.SendReason),
		Scope:          scope,
		SectorIDs:      sectorIDs,
		PlayerIDs:      playerIDs,
		OnlyOnline:     requestBody.OnlyOnline,
		MinCastleLevel: requestBody.MinCastleLevel,
		MaxCastleLevel: requestBody.MaxCastleLevel,
		Attachments:    attachments,
		ValidityDays:   validityDays,
		PlannedAt:      plannedAt,
	}, nil
}

/*
功能: toMailTaskItem 将邮件任务持久化文档转换为前端视图模型
*/
func toMailTaskItem(doc *db.DbGmMailTask) model.MailTaskItem {
	sectorIDs := doc.SectorIDs
	if sectorIDs == nil {
		sectorIDs = []int32{}
	}
	playerIDs := doc.PlayerIDs
	if playerIDs == nil {
		playerIDs = []int64{}
	}
	attachments := make([]model.MailAttachmentItem, 0, len(doc.Attachments))
	for _, attachment := range doc.Attachments {
		attachments = append(attachments, model.MailAttachmentItem{
			ItemID: attachment.ItemID,
			Count:  attachment.Count,
		})
	}
	return model.MailTaskItem{
		TaskID:         doc.TaskID,
		Title:          doc.Title,
		Content:        doc.Content,
		SendReason:     doc.SendReason,
		Scope:          doc.Scope,
		SectorIDs:      sectorIDs,
		PlayerIDs:      playerIDs,
		OnlyOnline:     doc.OnlyOnline,
		MinCastleLevel: doc.MinCastleLevel,
		MaxCastleLevel: doc.MaxCastleLevel,
		Attachments:    attachments,
		ValidityDays:   doc.ValidityDays,
		PlannedAt:      doc.PlannedAt,
		Status:         doc.Status,
		TargetCount:    doc.TargetCount,
		SuccessCount:   doc.SuccessCount,
		FailCount:      doc.FailCount,
		ErrorMessage:   doc.ErrorMessage,
		Operator:       doc.Operator,
		SentAt:         doc.SentAt,
		CreatedAt:      doc.CreatedAt,
		UpdatedAt:      doc.UpdatedAt,
	}
}

/*
功能: dedupeInt64Slice 对正整数 int64 切片去重并升序排列
*/
func dedupeInt64Slice(values []int64) []int64 {
	if len(values) == 0 {
		return []int64{}
	}
	seen := make(map[int64]struct{}, len(values))
	result := make([]int64, 0, len(values))
	for _, value := range values {
		if value <= 0 {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Slice(result, func(leftIndex, rightIndex int) bool { return result[leftIndex] < result[rightIndex] })
	return result
}

/*
功能: dedupePositiveInt32Slice 对正整数 int32 切片去重并升序排列
*/
func dedupePositiveInt32Slice(values []int32) []int32 {
	if len(values) == 0 {
		return []int32{}
	}
	seen := make(map[int32]struct{}, len(values))
	result := make([]int32, 0, len(values))
	for _, value := range values {
		if value <= 0 {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Slice(result, func(leftIndex, rightIndex int) bool { return result[leftIndex] < result[rightIndex] })
	return result
}
