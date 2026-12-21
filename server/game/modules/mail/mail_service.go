package mail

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
Game 节点战报与系统邮件代理服务（调用 Center 跨服全局邮箱并在 PlayerActor 邮箱内安全入包）
*/
type MailService struct {
	appConfig     *config.AppConfig     `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	playerService *player.PlayerService `inject:""` //调度 PlayerActor 回发客户端消息、更新数据与持久化主档
}

/*
功能: HandleList 拉取玩家跨服邮件列表或联盟列表并回发客户端
*/
func (mailService *MailService) HandleList(playerActor *playeractor.PlayerActor, req *clientpb.MailListReq) {
	ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.ListMail, &rpcpb.CenterListMailAsk{
		PlayerId: playerActor.ID.PlayerID,
		Category: req.GetCategory(),
	})
	if err != nil || ans == nil {
		mailService.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_LIST_RESP, &clientpb.MailListResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	var resp clientpb.MailListResp
	if len(ans.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &resp)
	}
	if ans.GetErrorCode() != 0 {
		resp.Code = clientpb.ErrorCode(ans.GetErrorCode())
	}
	mailService.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_LIST_RESP, &resp)
}

/*
功能: HandleRead 标记单封或全部邮件为已读状态并回发客户端
*/
func (mailService *MailService) HandleRead(playerActor *playeractor.PlayerActor, req *clientpb.MailReadReq) {
	ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.ReadMail, &rpcpb.CenterReadMailAsk{
		PlayerId: playerActor.ID.PlayerID,
		MailId:   req.GetMailId(),
	})
	if err != nil || ans == nil {
		mailService.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_READ_RESP, &clientpb.MailReadResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	mailService.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_READ_RESP, &clientpb.MailReadResp{
		Code: clientpb.ErrorCode(ans.GetErrorCode()),
	})
}

/*
功能: HandleClaim 处理邮件附件领取请求，经 Center 核销后在玩家邮箱安全入包
*/
func (mailService *MailService) HandleClaim(playerActor *playeractor.PlayerActor, req *clientpb.MailClaimReq) {
	ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.ClaimMail, &rpcpb.CenterClaimMailAsk{
		PlayerId: playerActor.ID.PlayerID,
		MailId:   req.GetMailId(),
	})
	if err != nil || ans == nil {
		mailService.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_CLAIM_RESP, &clientpb.MailClaimResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if ans.GetErrorCode() != 0 {
		mailService.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_CLAIM_RESP, &clientpb.MailClaimResp{
			Code: clientpb.ErrorCode(ans.GetErrorCode()),
		})
		return
	}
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
	if len(changed) > 0 {
		playerActor.State.Dirty = true
		mailService.playerService.PersistActor(playerActor)
		mailService.playerService.SendToActor(playerActor, clientpb.MsgId_BAG_UPDATE_PUSH, &clientpb.BagUpdatePush{
			ChangedItems: changed,
		})
		mailService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: player.ToCitySnapshotProto(mailService.appConfig.Node.IsKvkMode()),
		})
	}
	mailService.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_CLAIM_RESP, &clientpb.MailClaimResp{
		Code:         clientpb.ErrorCode_ERROR_CODE_OK,
		ClaimedItems: claimed,
	})
}

/*
功能: HandleDelete 处理单封或批量已读邮件删除请求
*/
func (mailService *MailService) HandleDelete(playerActor *playeractor.PlayerActor, req *clientpb.MailDeleteReq) {
	ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.DeleteMail, &rpcpb.CenterDeleteMailAsk{
		PlayerId: playerActor.ID.PlayerID,
		MailId:   req.GetMailId(),
	})
	if err != nil || ans == nil {
		mailService.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_DELETE_RESP, &clientpb.MailDeleteResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	mailService.playerService.SendToActor(playerActor, clientpb.MsgId_MAIL_DELETE_RESP, &clientpb.MailDeleteResp{
		Code: clientpb.ErrorCode(ans.GetErrorCode()),
	})
}
