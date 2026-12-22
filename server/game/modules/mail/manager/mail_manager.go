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
func (mailManager *MailManager) HandleList(playerActor *playeractor.PlayerActor, req *clientpb.MailListReq) {
	// 1. 跨服向 Center 查询指定分类的玩家邮件列表
	ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.ListMail, &rpcpb.CenterListMailAsk{
		PlayerId: playerActor.ID.PlayerID,
		Category: req.GetCategory(),
	})
	if err != nil || ans == nil {
		mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_LIST_RESP, &clientpb.MailListResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 2. 反序列化邮件列表响应并回发客户端
	var resp clientpb.MailListResp
	if len(ans.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &resp)
	}
	if ans.GetErrorCode() != 0 {
		resp.Code = clientpb.ErrorCode(ans.GetErrorCode())
	}
	mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_LIST_RESP, &resp)
}

/*
功能: HandleRead 标记单封或全部邮件为已读状态并回发客户端
*/
func (mailManager *MailManager) HandleRead(playerActor *playeractor.PlayerActor, req *clientpb.MailReadReq) {
	// 1. 跨服调用 Center 标记指定邮件或全部邮件已读
	ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.ReadMail, &rpcpb.CenterReadMailAsk{
		PlayerId: playerActor.ID.PlayerID,
		MailId:   req.GetMailId(),
	})
	if err != nil || ans == nil {
		mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_READ_RESP, &clientpb.MailReadResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 2. 回发已读操作结果
	mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_READ_RESP, &clientpb.MailReadResp{
		Code: clientpb.ErrorCode(ans.GetErrorCode()),
	})
}

/*
功能: HandleClaim 处理邮件附件领取请求，经 Center 核销后在玩家邮箱安全入包
*/
func (mailManager *MailManager) HandleClaim(playerActor *playeractor.PlayerActor, req *clientpb.MailClaimReq) {
	// 1. 跨服向 Center 核销邮件附件领取状态并获取待发放物品列表
	ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.ClaimMail, &rpcpb.CenterClaimMailAsk{
		PlayerId: playerActor.ID.PlayerID,
		MailId:   req.GetMailId(),
	})
	if err != nil || ans == nil {
		mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_CLAIM_RESP, &clientpb.MailClaimResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if ans.GetErrorCode() != 0 {
		mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_CLAIM_RESP, &clientpb.MailClaimResp{
			Code: clientpb.ErrorCode(ans.GetErrorCode()),
		})
		return
	}
	// 2. 在 PlayerActor 邮箱内将核销附件原子入包并汇总变更清单
	player := playerActor.State.Player
	claimed := make([]*clientpb.ItemStack, 0, len(ans.GetClaimedItems()))
	changed := make([]*clientpb.ItemStack, 0, len(ans.GetClaimedItems()))
	for _, att := range ans.GetClaimedItems() {
		if att.GetItemId() <= 0 || att.GetCount() <= 0 {
			continue
		}
		nextTotal := player.AddItem(att.GetItemId(), att.GetCount())
		claimed = append(claimed, &clientpb.ItemStack{ItemId: att.GetItemId(), Count: att.GetCount()})
		changed = append(changed, &clientpb.ItemStack{ItemId: att.GetItemId(), Count: nextTotal})
	}
	// 3. 有附件入包时立即刷盘并推送背包与内城快照，最后回发领取响应
	if len(changed) > 0 {
		playerActor.State.Dirty = true
		mailManager.playerService.PersistActor(playerActor)
		mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_BAG_UPDATE_PUSH, &clientpb.BagUpdatePush{
			ChangedItems: changed,
		})
		mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: player.ToCitySnapshotProto(mailManager.appConfig.Node.IsKvkMode()),
		})
	}
	mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_CLAIM_RESP, &clientpb.MailClaimResp{
		Code:         clientpb.ErrorCode_ERROR_CODE_OK,
		ClaimedItems: claimed,
	})
}

/*
功能: HandleDelete 处理单封或批量已读邮件删除请求
*/
func (mailManager *MailManager) HandleDelete(playerActor *playeractor.PlayerActor, req *clientpb.MailDeleteReq) {
	// 1. 跨服调用 Center 删除指定邮件或批量清理已读无附件邮件
	ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.DeleteMail, &rpcpb.CenterDeleteMailAsk{
		PlayerId: playerActor.ID.PlayerID,
		MailId:   req.GetMailId(),
	})
	if err != nil || ans == nil {
		mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_DELETE_RESP, &clientpb.MailDeleteResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 2. 回发删除结果
	mailManager.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_DELETE_RESP, &clientpb.MailDeleteResp{
		Code: clientpb.ErrorCode(ans.GetErrorCode()),
	})
}
