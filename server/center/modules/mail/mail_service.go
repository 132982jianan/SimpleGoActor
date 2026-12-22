package mail

import (
	mailactor "simplegoactor/server/center/modules/mail/actor"
	"simplegoactor/server/center/modules/mail/manager"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
Center 全局跨服邮件与战报领域对外唯一服务入口
*/
type MailService struct {
	mailManager *manager.MailManager `inject:""` //在 MailActor 内串行管理玩家跨服邮件与幂等领奖核销
}

/*
功能: Name 返回服务名称
*/
func (mailService *MailService) Name() string { return "CenterMailService" }

/*
功能: Init 初始化服务
*/
func (mailService *MailService) Init() error { return nil }

/*
功能: Start 启动服务
*/
func (mailService *MailService) Start() error { return nil }

/*
功能: Stop 优雅关闭全局邮件 Actor
*/
func (mailService *MailService) Stop() error {
	return actor.FinalizeProto[mailactor.MailActorID](&rpcpb.CenterMailShutdownAsk{})
}

/*
功能: HandleDeliverPlayerMail Actor 邮箱回调：发送新邮件
*/
func (mailService *MailService) HandleDeliverPlayerMail(mailActor *mailactor.MailActor, mailActorSendAsk *rpcpb.MailActorSendAsk) (*rpcpb.MailActorSendAnswer, error) {
	return mailService.mailManager.HandleDeliverPlayerMail(mailActor, mailActorSendAsk)
}

/*
功能: HandleQueryPlayerMailList Actor 邮箱回调：拉取邮箱列表
*/
func (mailService *MailService) HandleQueryPlayerMailList(mailActor *mailactor.MailActor, mailActorListAsk *rpcpb.MailActorListAsk) (*rpcpb.MailActorListAnswer, error) {
	return mailService.mailManager.HandleQueryPlayerMailList(mailActor, mailActorListAsk)
}

/*
功能: HandleMarkMailRead Actor 邮箱回调：标记已读
*/
func (mailService *MailService) HandleMarkMailRead(mailActor *mailactor.MailActor, mailActorReadAsk *rpcpb.MailActorReadAsk) (*rpcpb.MailActorReadAnswer, error) {
	return mailService.mailManager.HandleMarkMailRead(mailActor, mailActorReadAsk)
}

/*
功能: HandleClaimMailAttachments Actor 邮箱回调：幂等核销附件
*/
func (mailService *MailService) HandleClaimMailAttachments(mailActor *mailactor.MailActor, mailActorClaimAsk *rpcpb.MailActorClaimAsk) (*rpcpb.MailActorClaimAnswer, error) {
	return mailService.mailManager.HandleClaimMailAttachments(mailActor, mailActorClaimAsk)
}

/*
功能: HandleRemovePlayerMail Actor 邮箱回调：删除或清理邮件
*/
func (mailService *MailService) HandleRemovePlayerMail(mailActor *mailactor.MailActor, mailActorDeleteAsk *rpcpb.MailActorDeleteAsk) (*rpcpb.MailActorDeleteAnswer, error) {
	return mailService.mailManager.HandleRemovePlayerMail(mailActor, mailActorDeleteAsk)
}

/*
功能: HandleShutdownMail Actor 邮箱回调：优雅关闭邮件 Actor
*/
func (mailService *MailService) HandleShutdownMail(mailActor *mailactor.MailActor, _ *rpcpb.CenterMailShutdownAsk) (*rpcpb.CenterMailShutdownAnswer, error) {
	return mailService.mailManager.HandleShutdownMail(mailActor)
}

/*
功能: CallMailActorSend 同步调用 MailActor 发送跨服战报/侦查/采集/系统奖励邮件
*/
func (mailService *MailService) CallMailActorSend(centerSendMailAsk *rpcpb.CenterSendMailAsk) (*rpcpb.CenterSendMailAnswer, error) {
	// 1. 转换邮件附件列表为内部 Actor 协议结构
	attachments := make([]*rpcpb.MailActorAttachment, 0, len(centerSendMailAsk.GetAttachments()))
	for _, attachment := range centerSendMailAsk.GetAttachments() {
		attachments = append(attachments, &rpcpb.MailActorAttachment{
			ItemId: attachment.GetItemId(),
			Count:  attachment.GetCount(),
		})
	}

	// 2. 投递至收件人 MailActor 落盘发件并返回新邮件ID
	mailActorSendAnswer, err := actor.CallProto[*rpcpb.MailActorSendAnswer](
		mailactor.MailActorID{PlayerID: centerSendMailAsk.GetReceiverId()},
		&rpcpb.MailActorSendAsk{
			ReceiverServer: centerSendMailAsk.GetReceiverServer(),
			Category:       centerSendMailAsk.GetCategory(),
			Title:          centerSendMailAsk.GetTitle(),
			Content:        centerSendMailAsk.GetContent(),
			ReportJson:     centerSendMailAsk.GetReportJson(),
			Attachments:    attachments,
		},
	)
	if err != nil || mailActorSendAnswer == nil || !mailActorSendAnswer.GetOk() {
		return &rpcpb.CenterSendMailAnswer{Ok: false}, nil
	}
	return &rpcpb.CenterSendMailAnswer{Ok: true, MailId: mailActorSendAnswer.GetMailId()}, nil
}

/*
功能: CallMailActorList 同步调用 MailActor 查询玩家邮箱列表
*/
func (mailService *MailService) CallMailActorList(centerListMailAsk *rpcpb.CenterListMailAsk) (*rpcpb.CenterListMailAnswer, error) {
	mailActorListAnswer, err := actor.CallProto[*rpcpb.MailActorListAnswer](
		mailactor.MailActorID{PlayerID: centerListMailAsk.GetPlayerId()},
		&rpcpb.MailActorListAsk{Category: centerListMailAsk.GetCategory()},
	)
	if err != nil || mailActorListAnswer == nil {
		return &rpcpb.CenterListMailAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterListMailAnswer{ErrorCode: mailActorListAnswer.GetErrorCode(), PayloadRaw: mailActorListAnswer.GetPayloadRaw()}, nil
}

/*
功能: CallMailActorRead 同步调用 MailActor 标记邮件已读
*/
func (mailService *MailService) CallMailActorRead(centerReadMailAsk *rpcpb.CenterReadMailAsk) (*rpcpb.CenterReadMailAnswer, error) {
	mailActorReadAnswer, err := actor.CallProto[*rpcpb.MailActorReadAnswer](
		mailactor.MailActorID{PlayerID: centerReadMailAsk.GetPlayerId()},
		&rpcpb.MailActorReadAsk{MailId: centerReadMailAsk.GetMailId()},
	)
	if err != nil || mailActorReadAnswer == nil {
		return &rpcpb.CenterReadMailAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterReadMailAnswer{ErrorCode: mailActorReadAnswer.GetErrorCode()}, nil
}

/*
功能: CallMailActorClaim 同步调用 MailActor 幂等核销邮件附件
*/
func (mailService *MailService) CallMailActorClaim(centerClaimMailAsk *rpcpb.CenterClaimMailAsk) (*rpcpb.CenterClaimMailAnswer, error) {
	// 1. 投递至玩家 MailActor 执行单封或一键附件幂等核销
	mailActorClaimAnswer, err := actor.CallProto[*rpcpb.MailActorClaimAnswer](
		mailactor.MailActorID{PlayerID: centerClaimMailAsk.GetPlayerId()},
		&rpcpb.MailActorClaimAsk{MailId: centerClaimMailAsk.GetMailId()},
	)
	if err != nil || mailActorClaimAnswer == nil {
		return &rpcpb.CenterClaimMailAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}

	// 2. 转换核销成功的附件道具清单并返回
	attachments := make([]*rpcpb.CenterMailAttachment, 0, len(mailActorClaimAnswer.GetClaimedItems()))
	for _, claimedAttachment := range mailActorClaimAnswer.GetClaimedItems() {
		attachments = append(attachments, &rpcpb.CenterMailAttachment{
			ItemId: claimedAttachment.GetItemId(),
			Count:  claimedAttachment.GetCount(),
		})
	}
	return &rpcpb.CenterClaimMailAnswer{ErrorCode: mailActorClaimAnswer.GetErrorCode(), ClaimedItems: attachments}, nil
}

/*
功能: CallMailActorDelete 同步调用 MailActor 删除邮件
*/
func (mailService *MailService) CallMailActorDelete(centerDeleteMailAsk *rpcpb.CenterDeleteMailAsk) (*rpcpb.CenterDeleteMailAnswer, error) {
	mailActorDeleteAnswer, err := actor.CallProto[*rpcpb.MailActorDeleteAnswer](
		mailactor.MailActorID{PlayerID: centerDeleteMailAsk.GetPlayerId()},
		&rpcpb.MailActorDeleteAsk{MailId: centerDeleteMailAsk.GetMailId()},
	)
	if err != nil || mailActorDeleteAnswer == nil {
		return &rpcpb.CenterDeleteMailAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterDeleteMailAnswer{ErrorCode: mailActorDeleteAnswer.GetErrorCode()}, nil
}
