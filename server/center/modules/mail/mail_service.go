package mail

import (
	"encoding/json"

	mailactor "simplegoactor/server/center/modules/mail/actor"
	"simplegoactor/server/center/modules/mail/manager"
	"simplegoactor/server/common/actor"
	mailsub "simplegoactor/server/common/db/subdoc/mail"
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
功能: HandleMailOp Actor 邮箱回调：处理单玩家邮件读写请求
*/
func (mailService *MailService) HandleMailOp(mailActor *mailactor.MailActor, ask *rpcpb.CenterMailOpAsk) (*rpcpb.CenterMailOpAnswer, error) {
	return mailService.mailManager.HandleMailOp(mailActor, ask)
}

/*
功能: HandleMailShutdown Actor 邮箱回调：优雅关闭邮件 Actor
*/
func (mailService *MailService) HandleMailShutdown(mailActor *mailactor.MailActor, _ *rpcpb.CenterMailShutdownAsk) (*rpcpb.CenterMailShutdownAnswer, error) {
	return mailService.mailManager.HandleMailShutdown(mailActor)
}

/*
功能: HandleSendMail 发送跨服战报/侦查/采集/系统奖励邮件
*/
func (mailService *MailService) HandleSendMail(req *rpcpb.CenterSendMailAsk) (*rpcpb.CenterSendMailAnswer, error) {
	atts := make([]mailsub.MailAttachment, 0, len(req.GetAttachments()))
	for _, a := range req.GetAttachments() {
		atts = append(atts, mailsub.MailAttachment{ItemID: a.GetItemId(), Count: a.GetCount()})
	}
	payload, _ := json.Marshal(map[string]any{
		"receiverServer": req.GetReceiverServer(),
		"category":       req.GetCategory(),
		"title":          req.GetTitle(),
		"content":        req.GetContent(),
		"reportJson":     req.GetReportJson(),
		"attachments":    atts,
	})
	ans, err := actor.CallProtoWith[*rpcpb.CenterMailOpAnswer](mailService.actorManager, mailactor.MailActorID{PlayerID: req.GetReceiverId()}, &rpcpb.CenterMailOpAsk{
		OpType:  manager.MailOpSend,
		Payload: payload,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		return &rpcpb.CenterSendMailAnswer{Ok: false}, nil
	}
	var out struct {
		MailID int64 `json:"mailId"`
	}
	_ = json.Unmarshal(ans.GetPayload(), &out)
	return &rpcpb.CenterSendMailAnswer{Ok: true, MailId: out.MailID}, nil
}

/*
功能: HandleListMail 查询玩家邮箱列表
*/
func (mailService *MailService) HandleListMail(req *rpcpb.CenterListMailAsk) (*rpcpb.CenterListMailAnswer, error) {
	payload, _ := json.Marshal(map[string]any{"category": req.GetCategory()})
	ans, err := actor.CallProtoWith[*rpcpb.CenterMailOpAnswer](mailService.actorManager, mailactor.MailActorID{PlayerID: req.GetPlayerId()}, &rpcpb.CenterMailOpAsk{
		OpType:  manager.MailOpList,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.CenterListMailAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterListMailAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayload()}, nil
}

/*
功能: HandleReadMail 标记已读
*/
func (mailService *MailService) HandleReadMail(req *rpcpb.CenterReadMailAsk) (*rpcpb.CenterReadMailAnswer, error) {
	payload, _ := json.Marshal(map[string]any{"mailId": req.GetMailId()})
	ans, err := actor.CallProtoWith[*rpcpb.CenterMailOpAnswer](mailService.actorManager, mailactor.MailActorID{PlayerID: req.GetPlayerId()}, &rpcpb.CenterMailOpAsk{
		OpType:  manager.MailOpRead,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.CenterReadMailAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterReadMailAnswer{ErrorCode: ans.GetErrorCode()}, nil
}

/*
功能: HandleClaimMail 幂等核销邮件附件
*/
func (mailService *MailService) HandleClaimMail(req *rpcpb.CenterClaimMailAsk) (*rpcpb.CenterClaimMailAnswer, error) {
	payload, _ := json.Marshal(map[string]any{"mailId": req.GetMailId()})
	ans, err := actor.CallProtoWith[*rpcpb.CenterMailOpAnswer](mailService.actorManager, mailactor.MailActorID{PlayerID: req.GetPlayerId()}, &rpcpb.CenterMailOpAsk{
		OpType:  manager.MailOpClaim,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.CenterClaimMailAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	var out struct {
		Claimed []mailsub.MailAttachment `json:"claimed"`
	}
	_ = json.Unmarshal(ans.GetPayload(), &out)
	atts := make([]*rpcpb.CenterMailAttachment, 0, len(out.Claimed))
	for _, a := range out.Claimed {
		atts = append(atts, &rpcpb.CenterMailAttachment{ItemId: a.ItemID, Count: a.Count})
	}
	return &rpcpb.CenterClaimMailAnswer{ErrorCode: ans.GetErrorCode(), ClaimedItems: atts}, nil
}

/*
功能: HandleDeleteMail 删除邮件
*/
func (mailService *MailService) HandleDeleteMail(req *rpcpb.CenterDeleteMailAsk) (*rpcpb.CenterDeleteMailAnswer, error) {
	payload, _ := json.Marshal(map[string]any{"mailId": req.GetMailId()})
	ans, err := actor.CallProtoWith[*rpcpb.CenterMailOpAnswer](mailService.actorManager, mailactor.MailActorID{PlayerID: req.GetPlayerId()}, &rpcpb.CenterMailOpAsk{
		OpType:  manager.MailOpDelete,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.CenterDeleteMailAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterDeleteMailAnswer{ErrorCode: ans.GetErrorCode()}, nil
}
