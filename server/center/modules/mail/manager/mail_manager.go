package manager

import (
	"sort"

	"google.golang.org/protobuf/proto"

	mailactor "simplegoactor/server/center/modules/mail/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/db/mail"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
)

/*
在 MailActor 邮箱内串行处理战报/侦查/采集/系统奖励邮件
*/
type MailManager struct {
	idService        *id.IDService     `inject:""` //分配全局唯一邮件雪花 ID
	mailProtoManager *MailProtoManager `inject:""` //将邮件持久化文档转换为客户端 MailItem Protobuf
}

/*
功能: ensureLoaded 若 Actor 内存状态尚未加载则从 MongoDB 懒加载持久化数据
*/
func (mailManager *MailManager) ensureLoaded(mailActor *mailactor.MailActor) {
	// 1. 校验是否已加载并初始化内存邮件映射表
	state := mailActor.State
	if state.Loaded {
		return
	}
	state.Loaded = true
	state.MailMap = make(map[int64]*db.DbMail)
	if mongo.Db.DbMail == nil {
		return
	}

	// 2. 按收件人ID倒序查询历史邮件并过滤掉已过期条目
	dbMail := mongo.Schema[db.DbMail]()
	docs, err := mongo.Db.DbMail.FindMany(
		mongo.Eq(dbMail, &dbMail.ReceiverID, mailActor.ID.PlayerID),
		mongo.SortBy(mongo.Desc(dbMail, &dbMail.CreatedAt)),
		200,
	)
	if err != nil {
		return
	}
	nowMs := clock.NowMillis()
	for _, doc := range docs {
		if doc.ExpireAt > 0 && doc.ExpireAt < nowMs {
			continue
		}
		state.MailMap[doc.MailID] = doc
	}
}

/*
功能: HandleDeliverPlayerMail 发送新邮件并淘汰超容旧件，若收件人在线则主动推送未读红点
*/
func (mailManager *MailManager) HandleDeliverPlayerMail(
	mailActor *mailactor.MailActor,
	ask *rpcpb.MailActorSendAsk,
) (*rpcpb.MailActorSendAnswer, error) {
	// 1. 懒加载邮箱并生成全局唯一邮件 ID 与持久化文档
	mailManager.ensureLoaded(mailActor)
	state := mailActor.State
	nowMs := clock.NowMillis()
	mailID, err := mailManager.idService.NextMailID()
	if err != nil {
		return &rpcpb.MailActorSendAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	expireDays := int64(config.Global().MailDefaultExpireDays)
	if expireDays <= 0 {
		expireDays = 30
	}
	attachments := make([]mail.MailAttachment, 0, len(ask.GetAttachments()))
	for _, att := range ask.GetAttachments() {
		attachments = append(attachments, mail.MailAttachment{
			ItemID: att.GetItemId(),
			Count:  att.GetCount(),
		})
	}
	doc := &db.DbMail{
		MailID:      mailID,
		ReceiverID:  mailActor.ID.PlayerID,
		Category:    ask.GetCategory(),
		Title:       ask.GetTitle(),
		Content:     ask.GetContent(),
		ReportJSON:  ask.GetReportJson(),
		Attachments: attachments,
		Read:        false,
		Claimed:     len(attachments) == 0,
		CreatedAt:   nowMs,
		ExpireAt:    nowMs + expireDays*24*3600*1000,
	}
	state.MailMap[mailID] = doc
	if mongo.Db.DbMail != nil {
		_ = mongo.Db.DbMail.Replace(mailID, doc)
	}

	// 2. 控制邮箱容量上限（淘汰最旧邮件）
	maxInbox := int(config.Global().MailMaxInboxCount)
	if maxInbox <= 0 {
		maxInbox = 100
	}
	if len(state.MailMap) > maxInbox {
		allMails := make([]*db.DbMail, 0, len(state.MailMap))
		for _, mailDoc := range state.MailMap {
			allMails = append(allMails, mailDoc)
		}
		sort.Slice(allMails, func(i, j int) bool { return allMails[i].CreatedAt < allMails[j].CreatedAt })
		for _, oldMail := range allMails {
			if len(state.MailMap) <= maxInbox {
				break
			}
			if oldMail.MailID == mailID {
				continue
			}
			delete(state.MailMap, oldMail.MailID)
			if mongo.Db.DbMail != nil {
				_, _ = mongo.Db.DbMail.DeleteOne(oldMail.MailID)
			}
		}
	}

	// 3. 若知晓收件人当前在线游戏服，主动推送 MailNewPush 与最新未读数
	var unreadCount int32
	for _, mailDoc := range state.MailMap {
		if !mailDoc.Read {
			unreadCount++
		}
	}
	if ask.GetReceiverServer() > 0 {
		pushBytes, _ := proto.Marshal(&clientpb.MailNewPush{
			Mail:        mailManager.mailProtoManager.ToClientMailItem(doc),
			UnreadCount: unreadCount,
		})
		rpc.PostGame(ask.GetReceiverServer(), rpcpb.GameRpcServiceClient.PushClientMsg, &rpcpb.GamePushClientMsgAsk{
			PlayerId: mailActor.ID.PlayerID,
			MsgId:    int32(clientpb.MsgId_MAIL_NEW_PUSH),
			Body:     pushBytes,
		})
	}
	return &rpcpb.MailActorSendAnswer{Ok: true, MailId: mailID}, nil
}

/*
功能: HandleQueryPlayerMailList 按分类拉取玩家跨服邮箱列表并统计未读数
*/
func (mailManager *MailManager) HandleQueryPlayerMailList(
	mailActor *mailactor.MailActor,
	ask *rpcpb.MailActorListAsk,
) (*rpcpb.MailActorListAnswer, error) {
	// 1. 懒加载邮箱并按分类过滤与统计未读数
	mailManager.ensureLoaded(mailActor)
	state := mailActor.State
	mailList := make([]*db.DbMail, 0, len(state.MailMap))
	var unreadCount int32
	for _, mailDoc := range state.MailMap {
		if !mailDoc.Read {
			unreadCount++
		}
		if ask.GetCategory() > 0 && mailDoc.Category != ask.GetCategory() {
			continue
		}
		mailList = append(mailList, mailDoc)
	}

	// 2. 按创建时间倒序组装客户端邮件列表响应
	sort.Slice(mailList, func(i, j int) bool { return mailList[i].CreatedAt > mailList[j].CreatedAt })
	items := make([]*clientpb.MailItem, 0, len(mailList))
	for _, mailDoc := range mailList {
		items = append(items, mailManager.mailProtoManager.ToClientMailItem(mailDoc))
	}
	respBytes, _ := proto.Marshal(&clientpb.MailListResp{
		Code:        clientpb.ErrorCode_ERROR_CODE_OK,
		Mails:       items,
		UnreadCount: unreadCount,
	})
	return &rpcpb.MailActorListAnswer{Ok: true, PayloadRaw: respBytes}, nil
}

/*
功能: HandleMarkMailRead 标记单封或全部未读邮件为已读状态
*/
func (mailManager *MailManager) HandleMarkMailRead(
	mailActor *mailactor.MailActor,
	ask *rpcpb.MailActorReadAsk,
) (*rpcpb.MailActorReadAnswer, error) {
	// 1. 懒加载邮箱，未指定邮件ID时一键将全部未读邮件标为已读并落盘
	mailManager.ensureLoaded(mailActor)
	state := mailActor.State
	if ask.GetMailId() <= 0 {
		for _, mailDoc := range state.MailMap {
			if !mailDoc.Read {
				mailDoc.Read = true
				if mongo.Db.DbMail != nil {
					_ = mongo.Db.DbMail.Replace(mailDoc.MailID, mailDoc)
				}
			}
		}
		return &rpcpb.MailActorReadAnswer{Ok: true}, nil
	}

	// 2. 定位单封指定邮件，标记已读并持久化更新
	mailDoc, ok := state.MailMap[ask.GetMailId()]
	if !ok {
		return &rpcpb.MailActorReadAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAIL_NOT_FOUND)}, nil
	}
	mailDoc.Read = true
	if mongo.Db.DbMail != nil {
		_ = mongo.Db.DbMail.Replace(mailDoc.MailID, mailDoc)
	}
	return &rpcpb.MailActorReadAnswer{Ok: true}, nil
}

/*
功能: HandleClaimMailAttachments 幂等核销单封或全部邮件附件并返回待发放道具清单
*/
func (mailManager *MailManager) HandleClaimMailAttachments(
	mailActor *mailactor.MailActor,
	ask *rpcpb.MailActorClaimAsk,
) (*rpcpb.MailActorClaimAnswer, error) {
	// 1. 懒加载邮箱并核销单封或一键全部未领附件
	mailManager.ensureLoaded(mailActor)
	state := mailActor.State
	itemSum := make(map[int32]int64)
	if ask.GetMailId() <= 0 {
		for _, mailDoc := range state.MailMap {
			if mailDoc.Claimed || len(mailDoc.Attachments) == 0 {
				continue
			}
			mailDoc.Claimed = true
			mailDoc.Read = true
			for _, att := range mailDoc.Attachments {
				itemSum[att.ItemID] += att.Count
			}
			if mongo.Db.DbMail != nil {
				_ = mongo.Db.DbMail.Replace(mailDoc.MailID, mailDoc)
			}
		}
	} else {
		mailDoc, ok := state.MailMap[ask.GetMailId()]
		if !ok {
			return &rpcpb.MailActorClaimAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAIL_NOT_FOUND)}, nil
		}
		if len(mailDoc.Attachments) == 0 {
			return &rpcpb.MailActorClaimAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAIL_NO_ATTACHMENT)}, nil
		}
		if mailDoc.Claimed {
			return &rpcpb.MailActorClaimAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAIL_ALREADY_CLAIMED)}, nil
		}
		mailDoc.Claimed = true
		mailDoc.Read = true
		for _, att := range mailDoc.Attachments {
			itemSum[att.ItemID] += att.Count
		}
		if mongo.Db.DbMail != nil {
			_ = mongo.Db.DbMail.Replace(mailDoc.MailID, mailDoc)
		}
	}

	// 2. 汇总核销成功的附件道具清单并返回
	claimedItems := make([]*rpcpb.MailActorAttachment, 0, len(itemSum))
	for itemID, count := range itemSum {
		if count > 0 {
			claimedItems = append(claimedItems, &rpcpb.MailActorAttachment{ItemId: itemID, Count: count})
		}
	}
	return &rpcpb.MailActorClaimAnswer{Ok: true, ClaimedItems: claimedItems}, nil
}

/*
功能: HandleRemovePlayerMail 删除单封邮件或一键清理已读无附件邮件
*/
func (mailManager *MailManager) HandleRemovePlayerMail(
	mailActor *mailactor.MailActor,
	ask *rpcpb.MailActorDeleteAsk,
) (*rpcpb.MailActorDeleteAnswer, error) {
	// 1. 懒加载邮箱，未指定邮件ID时一键清理已读且无未领附件的邮件
	mailManager.ensureLoaded(mailActor)
	state := mailActor.State
	if ask.GetMailId() <= 0 {
		for mailID, mailDoc := range state.MailMap {
			if mailDoc.Read && (mailDoc.Claimed || len(mailDoc.Attachments) == 0) {
				delete(state.MailMap, mailID)
				if mongo.Db.DbMail != nil {
					_, _ = mongo.Db.DbMail.DeleteOne(mailID)
				}
			}
		}
		return &rpcpb.MailActorDeleteAnswer{Ok: true}, nil
	}

	// 2. 校验并删除单封指定邮件的缓存与持久化记录
	if _, ok := state.MailMap[ask.GetMailId()]; !ok {
		return &rpcpb.MailActorDeleteAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAIL_NOT_FOUND)}, nil
	}
	delete(state.MailMap, ask.GetMailId())
	if mongo.Db.DbMail != nil {
		_, _ = mongo.Db.DbMail.DeleteOne(ask.GetMailId())
	}
	return &rpcpb.MailActorDeleteAnswer{Ok: true}, nil
}

/*
功能: HandleShutdownMail 停服关闭 MailActor
*/
func (mailManager *MailManager) HandleShutdownMail(mailActor *mailactor.MailActor) (*rpcpb.CenterMailShutdownAnswer, error) {
	mailActor.Close()
	return &rpcpb.CenterMailShutdownAnswer{Ok: true}, nil
}
