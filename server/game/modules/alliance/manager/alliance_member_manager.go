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
Game 节点联盟成员与审批领域管理器，负责联盟列表、详情、建盟、申请审批、退盟踢人与职级调整
*/
type AllianceMemberManager struct {
	appConfig     *config.AppConfig     `inject:""` //读取当前游戏服 ID 与运行模式
	playerService *player.PlayerService `inject:""` //向玩家回包、持久化主档并同步战力与城池元数据
}

/*
功能: HandleList 查询本服联盟列表
*/
func (allianceMemberManager *AllianceMemberManager) HandleList(playerActor *playeractor.PlayerActor, req *clientpb.AllianceListReq) {
	player := playerActor.State.Player
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ListAlliances, &rpcpb.AllianceRpcListAsk{
		SectorId: player.Doc.HomeSectorID,
		Keyword:  req.GetKeyword(),
	})
	if err != nil || ans == nil {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LIST_RESP, &clientpb.AllianceListResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	var resp clientpb.AllianceListResp
	if len(ans.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &resp)
	}
	if ans.GetErrorCode() != 0 {
		resp.Code = clientpb.ErrorCode(ans.GetErrorCode())
	}
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LIST_RESP, &resp)
}

/*
功能: HandleInfo 查询我的联盟完整详情
*/
func (allianceMemberManager *AllianceMemberManager) HandleInfo(playerActor *playeractor.PlayerActor) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_INFO_RESP, &clientpb.AllianceInfoResp{
			Code: clientpb.ErrorCode_ERROR_CODE_OK,
		})
		return
	}
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.GetAllianceDetail, &rpcpb.AllianceRpcDetailAsk{
		SectorId:   player.Doc.HomeSectorID,
		AllianceId: player.Doc.AllianceID,
		PlayerId:   player.Doc.PlayerID,
	})
	if err != nil || ans == nil {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_INFO_RESP, &clientpb.AllianceInfoResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if ans.GetErrorCode() != 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_INFO_RESP, &clientpb.AllianceInfoResp{
			Code: clientpb.ErrorCode(ans.GetErrorCode()),
		})
		return
	}
	var detail clientpb.AllianceDetail
	if len(ans.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &detail)
	}
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_INFO_RESP, &clientpb.AllianceInfoResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		Alliance: &detail,
	})
}

/*
功能: HandleCreate 创建本服新联盟并更新玩家联盟归属与属性
*/
func (allianceMemberManager *AllianceMemberManager) HandleCreate(playerActor *playeractor.PlayerActor, req *clientpb.AllianceCreateReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID > 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_CREATE_RESP, &clientpb.AllianceCreateResp{
			Code: clientpb.ErrorCode_ALLIANCE_ALREADY_IN,
		})
		return
	}
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.CreateAlliance, &rpcpb.AllianceRpcCreateAsk{
		SectorId:        player.Doc.HomeSectorID,
		CurrentServerId: allianceMemberManager.appConfig.Node.EffectiveServerID(),
		PlayerId:        player.Doc.PlayerID,
		Nickname:        player.Doc.Nickname,
		Power:           player.Doc.SlgData.Power,
		Name:            req.GetName(),
		Tag:             req.GetTag(),
		Notice:          req.GetNotice(),
	})
	if err != nil || ans == nil {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_CREATE_RESP, &clientpb.AllianceCreateResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if ans.GetErrorCode() != 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_CREATE_RESP, &clientpb.AllianceCreateResp{
			Code: clientpb.ErrorCode(ans.GetErrorCode()),
		})
		return
	}
	player.Doc.AllianceID = ans.GetAllianceId()
	player.Doc.AllianceTag = ans.GetAllianceTag()
	player.Doc.SlgData.AllianceTechLevels = make(map[int32]int32, len(ans.GetTechLevels()))
	for techID, techLevel := range ans.GetTechLevels() {
		player.Doc.SlgData.AllianceTechLevels[techID] = techLevel
	}
	player.RecalcAllAttrs()
	playerActor.State.Dirty = true
	allianceMemberManager.playerService.SyncPowerAndCityMeta(playerActor)
	allianceMemberManager.playerService.PersistActor(playerActor)

	var detail clientpb.AllianceDetail
	if len(ans.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &detail)
	}
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_CREATE_RESP, &clientpb.AllianceCreateResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		Alliance: &detail,
	})
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
		Brief: player.ToBriefProto(),
	})
}

/*
功能: HandleApply 申请加入目标联盟
*/
func (allianceMemberManager *AllianceMemberManager) HandleApply(playerActor *playeractor.PlayerActor, req *clientpb.AllianceApplyReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID > 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPLY_RESP, &clientpb.AllianceApplyResp{
			Code: clientpb.ErrorCode_ALLIANCE_ALREADY_IN,
		})
		return
	}
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ApplyAlliance, &rpcpb.AllianceRpcApplyAsk{
		SectorId:        player.Doc.HomeSectorID,
		CurrentServerId: allianceMemberManager.appConfig.Node.EffectiveServerID(),
		AllianceId:      req.GetAllianceId(),
		PlayerId:        player.Doc.PlayerID,
		Nickname:        player.Doc.Nickname,
		Power:           player.Doc.SlgData.Power,
		Message:         req.GetMessage(),
	})
	if err != nil || ans == nil {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPLY_RESP, &clientpb.AllianceApplyResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPLY_RESP, &clientpb.AllianceApplyResp{
		Code:         clientpb.ErrorCode(ans.GetErrorCode()),
		JoinedDirect: ans.GetJoinedDirect(),
	})
}

/*
功能: HandleApprove 审批入盟申请
*/
func (allianceMemberManager *AllianceMemberManager) HandleApprove(playerActor *playeractor.PlayerActor, req *clientpb.AllianceApproveReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPROVE_RESP, &clientpb.AllianceApproveResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ApproveApply, &rpcpb.AllianceRpcApproveAsk{
		SectorId:          player.Doc.HomeSectorID,
		AllianceId:        player.Doc.AllianceID,
		OperatorPlayerId:  player.Doc.PlayerID,
		ApplicantPlayerId: req.GetApplicantPlayerId(),
		Approve:           req.GetApprove(),
	})
	if err != nil || ans == nil {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPROVE_RESP, &clientpb.AllianceApproveResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	var detail clientpb.AllianceDetail
	if len(ans.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &detail)
	}
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPROVE_RESP, &clientpb.AllianceApproveResp{
		Code:     clientpb.ErrorCode(ans.GetErrorCode()),
		Alliance: &detail,
	})
}

/*
功能: HandleLeaveOrKick 主动退出联盟或踢出指定成员
*/
func (allianceMemberManager *AllianceMemberManager) HandleLeaveOrKick(playerActor *playeractor.PlayerActor, req *clientpb.AllianceLeaveOrKickReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LEAVE_KICK_RESP, &clientpb.AllianceLeaveOrKickResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	targetID := req.GetTargetPlayerId()
	isSelf := targetID == 0 || targetID == player.Doc.PlayerID
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.LeaveOrKick, &rpcpb.AllianceRpcLeaveKickAsk{
		SectorId:         player.Doc.HomeSectorID,
		AllianceId:       player.Doc.AllianceID,
		OperatorPlayerId: player.Doc.PlayerID,
		TargetPlayerId:   targetID,
	})
	if err != nil || ans == nil {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LEAVE_KICK_RESP, &clientpb.AllianceLeaveOrKickResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if ans.GetErrorCode() == 0 && isSelf {
		player.Doc.AllianceID = 0
		player.Doc.AllianceTag = ""
		player.Doc.SlgData.AllianceTechLevels = make(map[int32]int32)
		player.RecalcAllAttrs()
		playerActor.State.Dirty = true
		allianceMemberManager.playerService.SyncPowerAndCityMeta(playerActor)
		allianceMemberManager.playerService.PersistActor(playerActor)
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
			Brief: player.ToBriefProto(),
		})
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_ATTR_UPDATE_PUSH, &clientpb.SlgAttrUpdatePush{
			Attrs: player.AttrTable.ToAttrPanelProto(player.Doc.SlgData.Power, player.WarehouseProtectCap()),
		})
	}
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LEAVE_KICK_RESP, &clientpb.AllianceLeaveOrKickResp{
		Code: clientpb.ErrorCode(ans.GetErrorCode()),
	})
}

/*
功能: HandleSetRank 设置联盟成员职级或官职
*/
func (allianceMemberManager *AllianceMemberManager) HandleSetRank(playerActor *playeractor.PlayerActor, req *clientpb.AllianceSetRankReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_SET_RANK_RESP, &clientpb.AllianceSetRankResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.SetMemberRank, &rpcpb.AllianceRpcSetRankAsk{
		SectorId:         player.Doc.HomeSectorID,
		AllianceId:       player.Doc.AllianceID,
		OperatorPlayerId: player.Doc.PlayerID,
		TargetPlayerId:   req.GetTargetPlayerId(),
		Rank:             req.GetRank(),
		OfficialType:     req.GetOfficialType(),
	})
	if err != nil || ans == nil {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_SET_RANK_RESP, &clientpb.AllianceSetRankResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	var detail clientpb.AllianceDetail
	if len(ans.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &detail)
	}
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_SET_RANK_RESP, &clientpb.AllianceSetRankResp{
		Code:     clientpb.ErrorCode(ans.GetErrorCode()),
		Alliance: &detail,
	})
}
