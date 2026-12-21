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
	actorManager *actor.ActorManager  `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	mailManager  *manager.MailManager `inject:""` //在 MailActor 内串行管理玩家跨服邮件与幂等领奖核销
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
	return actor.FinalizeProtoWith[mailactor.MailActorID](mailService.actorManager, &rpcpb.CenterMailShutdownAsk{})
}

/*
功能: HandleDeliverPlayerMail Actor 邮箱回调：发送新邮件
*/
func (mailService *MailService) HandleDeliverPlayerMail(mailActor *mailactor.MailActor, ask *rpcpb.MailActorSendAsk) (*rpcpb.MailActorSendAnswer, error) {
	return mailService.mailManager.HandleDeliverPlayerMail(mailActor, ask)
}

/*
功能: HandleQueryPlayerMailList Actor 邮箱回调：拉取邮箱列表
*/
func (mailService *MailService) HandleQueryPlayerMailList(mailActor *mailactor.MailActor, ask *rpcpb.MailActorListAsk) (*rpcpb.MailActorListAnswer, error) {
	return mailService.mailManager.HandleQueryPlayerMailList(mailActor, ask)
}

/*
功能: HandleMarkMailRead Actor 邮箱回调：标记已读
*/
func (mailService *MailService) HandleMarkMailRead(mailActor *mailactor.MailActor, ask *rpcpb.MailActorReadAsk) (*rpcpb.MailActorReadAnswer, error) {
	return mailService.mailManager.HandleMarkMailRead(mailActor, ask)
}

/*
功能: HandleClaimMailAttachments Actor 邮箱回调：幂等核销附件
*/
func (mailService *MailService) HandleClaimMailAttachments(mailActor *mailactor.MailActor, ask *rpcpb.MailActorClaimAsk) (*rpcpb.MailActorClaimAnswer, error) {
	return mailService.mailManager.HandleClaimMailAttachments(mailActor, ask)
}

/*
功能: HandleRemovePlayerMail Actor 邮箱回调：删除或清理邮件
*/
func (mailService *MailService) HandleRemovePlayerMail(mailActor *mailactor.MailActor, ask *rpcpb.MailActorDeleteAsk) (*rpcpb.MailActorDeleteAnswer, error) {
	return mailService.mailManager.HandleRemovePlayerMail(mailActor, ask)
}

/*
功能: HandleShutdownMail Actor 邮箱回调：优雅关闭邮件 Actor
*/
func (mailService *MailService) HandleShutdownMail(mailActor *mailactor.MailActor, _ *rpcpb.CenterMailShutdownAsk) (*rpcpb.CenterMailShutdownAnswer, error) {
	return mailService.mailManager.HandleShutdownMail(mailActor)
}

/*
功能: HandleSendMail 发送跨服战报/侦查/采集/系统奖励邮件
*/
func (mailService *MailService) HandleSendMail(req *rpcpb.CenterSendMailAsk) (*rpcpb.CenterSendMailAnswer, error) {
	attachments := make([]*rpcpb.MailActorAttachment, 0, len(req.GetAttachments()))
	for _, att := range req.GetAttachments() {
		attachments = append(attachments, &rpcpb.MailActorAttachment{
			ItemId: att.GetItemId(),
			Count:  att.GetCount(),
		})
	}
	ans, err := actor.CallProtoWith[*rpcpb.MailActorSendAnswer](
		mailService.actorManager,
		mailactor.MailActorID{PlayerID: req.GetReceiverId()},
		&rpcpb.MailActorSendAsk{
			ReceiverServer: req.GetReceiverServer(),
			Category:       req.GetCategory(),
			Title:          req.GetTitle(),
			Content:        req.GetContent(),
			ReportJson:     req.GetReportJson(),
			Attachments:    attachments,
		},
	)
	if err != nil || ans == nil || !ans.GetOk() {
		return &rpcpb.CenterSendMailAnswer{Ok: false}, nil
	}
	return &rpcpb.CenterSendMailAnswer{Ok: true, MailId: ans.GetMailId()}, nil
}

/*
功能: HandleListMail 查询玩家邮箱列表
*/
func (mailService *MailService) HandleListMail(req *rpcpb.CenterListMailAsk) (*rpcpb.CenterListMailAnswer, error) {
	ans, err := actor.CallProtoWith[*rpcpb.MailActorListAnswer](
		mailService.actorManager,
		mailactor.MailActorID{PlayerID: req.GetPlayerId()},
		&rpcpb.MailActorListAsk{Category: req.GetCategory()},
	)
	if err != nil || ans == nil {
		return &rpcpb.CenterListMailAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterListMailAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayloadRaw()}, nil
}

/*
功能: HandleReadMail 标记已读
*/
func (mailService *MailService) HandleReadMail(req *rpcpb.CenterReadMailAsk) (*rpcpb.CenterReadMailAnswer, error) {
	ans, err := actor.CallProtoWith[*rpcpb.MailActorReadAnswer](
		mailService.actorManager,
		mailactor.MailActorID{PlayerID: req.GetPlayerId()},
		&rpcpb.MailActorReadAsk{MailId: req.GetMailId()},
	)
	if err != nil || ans == nil {
		return &rpcpb.CenterReadMailAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterReadMailAnswer{ErrorCode: ans.GetErrorCode()}, nil
}

/*
功能: HandleClaimMail 幂等核销邮件附件
*/
func (mailService *MailService) HandleClaimMail(req *rpcpb.CenterClaimMailAsk) (*rpcpb.CenterClaimMailAnswer, error) {
	ans, err := actor.CallProtoWith[*rpcpb.MailActorClaimAnswer](
		mailService.actorManager,
		mailactor.MailActorID{PlayerID: req.GetPlayerId()},
		&rpcpb.MailActorClaimAsk{MailId: req.GetMailId()},
	)
	if err != nil || ans == nil {
		return &rpcpb.CenterClaimMailAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	attachments := make([]*rpcpb.CenterMailAttachment, 0, len(ans.GetClaimedItems()))
	for _, att := range ans.GetClaimedItems() {
		attachments = append(attachments, &rpcpb.CenterMailAttachment{
			ItemId: att.GetItemId(),
			Count:  att.GetCount(),
		})
	}
	return &rpcpb.CenterClaimMailAnswer{ErrorCode: ans.GetErrorCode(), ClaimedItems: attachments}, nil
}

/*
功能: HandleDeleteMail 删除邮件
*/
func (mailService *MailService) HandleDeleteMail(req *rpcpb.CenterDeleteMailAsk) (*rpcpb.CenterDeleteMailAnswer, error) {
	ans, err := actor.CallProtoWith[*rpcpb.MailActorDeleteAnswer](
		mailService.actorManager,
		mailactor.MailActorID{PlayerID: req.GetPlayerId()},
		&rpcpb.MailActorDeleteAsk{MailId: req.GetMailId()},
	)
	if err != nil || ans == nil {
		return &rpcpb.CenterDeleteMailAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterDeleteMailAnswer{ErrorCode: ans.GetErrorCode()}, nil
}
