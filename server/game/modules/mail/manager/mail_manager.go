package manager

import (
	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
Game 节点邮件领域管理器，负责跨服调用 Center 邮箱并在 PlayerActor 邮箱内完成附件原子入包
*/
type MailManager struct {
	appConfig     *config.AppConfig     `inject:""` //读取当前节点运行模式（normal/kvk）
	playerService *player.PlayerService `inject:""` //向玩家回发邮件响应、触发背包更新推送与立即刷盘
}

/*
功能: HandleList 拉取玩家跨服邮件列表并回发客户端
*/
func (mailManager *MailManager) HandleList(playerActor *playeractor.PlayerActor, mailListReq *clientpb.MailListReq) {
	// 1. 跨服向 Center 查询指定分类的玩家邮件列表
	centerListMailAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.ListMail, &rpcpb.CenterListMailAsk{
		PlayerId: playerActor.ID.PlayerID,
		Category: mailListReq.GetCategory(),
	})
	if err != nil || centerListMailAnswer == nil {
		mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_LIST_RESP, &clientpb.MailListResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 2. 反序列化邮件列表响应并回发客户端
	var mailListResp clientpb.MailListResp
	if len(centerListMailAnswer.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(centerListMailAnswer.GetPayloadRaw(), &mailListResp)
	}
	if centerListMailAnswer.GetErrorCode() != 0 {
		mailListResp.Code = clientpb.ErrorCode(centerListMailAnswer.GetErrorCode())
	}
	mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_LIST_RESP, &mailListResp)
}

/*
功能: HandleRead 标记单封或全部邮件为已读状态并回发客户端
*/
func (mailManager *MailManager) HandleRead(playerActor *playeractor.PlayerActor, mailReadReq *clientpb.MailReadReq) {
	// 1. 跨服调用 Center 标记指定邮件或全部邮件已读
	centerReadMailAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.ReadMail, &rpcpb.CenterReadMailAsk{
		PlayerId: playerActor.ID.PlayerID,
		MailId:   mailReadReq.GetMailId(),
	})
	if err != nil || centerReadMailAnswer == nil {
		mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_READ_RESP, &clientpb.MailReadResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 2. 回发已读操作结果
	mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_READ_RESP, &clientpb.MailReadResp{
		Code: clientpb.ErrorCode(centerReadMailAnswer.GetErrorCode()),
	})
}

/*
功能: HandleClaim 处理邮件附件领取请求，经 Center 核销后在玩家邮箱安全入包
*/
func (mailManager *MailManager) HandleClaim(playerActor *playeractor.PlayerActor, mailClaimReq *clientpb.MailClaimReq) {
	// 1. 跨服向 Center 核销邮件附件领取状态并获取待发放物品列表
	centerClaimMailAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.ClaimMail, &rpcpb.CenterClaimMailAsk{
		PlayerId: playerActor.ID.PlayerID,
		MailId:   mailClaimReq.GetMailId(),
	})
	if err != nil || centerClaimMailAnswer == nil {
		mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_CLAIM_RESP, &clientpb.MailClaimResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if centerClaimMailAnswer.GetErrorCode() != 0 {
		mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_CLAIM_RESP, &clientpb.MailClaimResp{
			Code: clientpb.ErrorCode(centerClaimMailAnswer.GetErrorCode()),
		})
		return
	}
	// 2. 在 PlayerActor 邮箱内将核销附件原子入包并汇总变更清单
	playerModel := playerActor.State.Player
	claimedItems := make([]*clientpb.ItemStack, 0, len(centerClaimMailAnswer.GetClaimedItems()))
	changedItems := make([]*clientpb.ItemStack, 0, len(centerClaimMailAnswer.GetClaimedItems()))
	for _, claimedAttachment := range centerClaimMailAnswer.GetClaimedItems() {
		if claimedAttachment.GetItemId() <= 0 || claimedAttachment.GetCount() <= 0 {
			continue
		}
		nextTotal := playerModel.AddItem(claimedAttachment.GetItemId(), claimedAttachment.GetCount())
		claimedItems = append(claimedItems, &clientpb.ItemStack{ItemId: claimedAttachment.GetItemId(), Count: claimedAttachment.GetCount()})
		changedItems = append(changedItems, &clientpb.ItemStack{ItemId: claimedAttachment.GetItemId(), Count: nextTotal})
	}
	// 3. 有附件入包时立即刷盘并推送背包与内城快照，最后回发领取响应
	if len(changedItems) > 0 {
		playerActor.State.Dirty = true
		mailManager.playerService.PersistActor(playerActor)
		mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_BAG_UPDATE_PUSH, &clientpb.BagUpdatePush{
			ChangedItems: changedItems,
		})
		mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: playerModel.ToCitySnapshotProto(mailManager.appConfig.Node.IsKvkMode()),
		})
	}
	mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_CLAIM_RESP, &clientpb.MailClaimResp{
		Code:         clientpb.ErrorCode_ERROR_CODE_OK,
		ClaimedItems: claimedItems,
	})
}

/*
功能: HandleDelete 处理单封或批量已读邮件删除请求
*/
func (mailManager *MailManager) HandleDelete(playerActor *playeractor.PlayerActor, mailDeleteReq *clientpb.MailDeleteReq) {
	// 1. 跨服调用 Center 删除指定邮件或批量清理已读无附件邮件
	centerDeleteMailAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.DeleteMail, &rpcpb.CenterDeleteMailAsk{
		PlayerId: playerActor.ID.PlayerID,
		MailId:   mailDeleteReq.GetMailId(),
	})
	if err != nil || centerDeleteMailAnswer == nil {
		mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_DELETE_RESP, &clientpb.MailDeleteResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 2. 回发删除结果
	mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_DELETE_RESP, &clientpb.MailDeleteResp{
		Code: clientpb.ErrorCode(centerDeleteMailAnswer.GetErrorCode()),
	})
}
