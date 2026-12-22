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
func (allianceMemberManager *AllianceMemberManager) HandleList(playerActor *playeractor.PlayerActor, allianceListReq *clientpb.AllianceListReq) {
	// 1. 跨服调用归属区服对应的联盟服检索联盟列表
	playerEntity := playerActor.State.Player
	allianceRpcListAnswer, err := rpc.CallAlliance(playerEntity.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ListAlliances, &rpcpb.AllianceRpcListAsk{
		SectorId: playerEntity.Doc.HomeSectorID,
		Keyword:  allianceListReq.GetKeyword(),
	})
	if err != nil || allianceRpcListAnswer == nil {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LIST_RESP, &clientpb.AllianceListResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 2. 反序列化列表响应并回发客户端
	var allianceListResp clientpb.AllianceListResp
	if len(allianceRpcListAnswer.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(allianceRpcListAnswer.GetPayloadRaw(), &allianceListResp)
	}
	if allianceRpcListAnswer.GetErrorCode() != 0 {
		allianceListResp.Code = clientpb.ErrorCode(allianceRpcListAnswer.GetErrorCode())
	}
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LIST_RESP, &allianceListResp)
}

/*
功能: HandleInfo 查询我的联盟完整详情
*/
func (allianceMemberManager *AllianceMemberManager) HandleInfo(playerActor *playeractor.PlayerActor) {
	// 1. 未加入联盟时直接返回空详情响应
	playerEntity := playerActor.State.Player
	if playerEntity.Doc.AllianceID <= 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_INFO_RESP, &clientpb.AllianceInfoResp{
			Code: clientpb.ErrorCode_ERROR_CODE_OK,
		})
		return
	}
	// 2. 跨服调用联盟服拉取所属联盟完整详情
	allianceRpcDetailAnswer, err := rpc.CallAlliance(playerEntity.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.GetAllianceDetail, &rpcpb.AllianceRpcDetailAsk{
		SectorId:   playerEntity.Doc.HomeSectorID,
		AllianceId: playerEntity.Doc.AllianceID,
		PlayerId:   playerEntity.Doc.PlayerID,
	})
	if err != nil || allianceRpcDetailAnswer == nil {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_INFO_RESP, &clientpb.AllianceInfoResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if allianceRpcDetailAnswer.GetErrorCode() != 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_INFO_RESP, &clientpb.AllianceInfoResp{
			Code: clientpb.ErrorCode(allianceRpcDetailAnswer.GetErrorCode()),
		})
		return
	}
	// 3. 反序列化联盟详情并回发客户端
	var allianceDetail clientpb.AllianceDetail
	if len(allianceRpcDetailAnswer.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(allianceRpcDetailAnswer.GetPayloadRaw(), &allianceDetail)
	}
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_INFO_RESP, &clientpb.AllianceInfoResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		Alliance: &allianceDetail,
	})
}

/*
功能: HandleCreate 创建本服新联盟并更新玩家联盟归属与属性
*/
func (allianceMemberManager *AllianceMemberManager) HandleCreate(playerActor *playeractor.PlayerActor, allianceCreateReq *clientpb.AllianceCreateReq) {
	// 1. 校验玩家当前尚未加入任何联盟
	playerEntity := playerActor.State.Player
	if playerEntity.Doc.AllianceID > 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_CREATE_RESP, &clientpb.AllianceCreateResp{
			Code: clientpb.ErrorCode_ALLIANCE_ALREADY_IN,
		})
		return
	}
	// 2. 跨服调用联盟服创建新联盟并校验返回结果
	allianceRpcCreateAnswer, err := rpc.CallAlliance(playerEntity.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.CreateAlliance, &rpcpb.AllianceRpcCreateAsk{
		SectorId:        playerEntity.Doc.HomeSectorID,
		CurrentServerId: allianceMemberManager.appConfig.Node.EffectiveServerID(),
		PlayerId:        playerEntity.Doc.PlayerID,
		Nickname:        playerEntity.Doc.Nickname,
		Power:           playerEntity.Doc.SlgData.Power,
		Name:            allianceCreateReq.GetName(),
		Tag:             allianceCreateReq.GetTag(),
		Notice:          allianceCreateReq.GetNotice(),
	})
	if err != nil || allianceRpcCreateAnswer == nil {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_CREATE_RESP, &clientpb.AllianceCreateResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if allianceRpcCreateAnswer.GetErrorCode() != 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_CREATE_RESP, &clientpb.AllianceCreateResp{
			Code: clientpb.ErrorCode(allianceRpcCreateAnswer.GetErrorCode()),
		})
		return
	}
	// 3. 回写玩家联盟归属与科技等级、重算属性并同步主城元数据与落库
	playerEntity.Doc.AllianceID = allianceRpcCreateAnswer.GetAllianceId()
	playerEntity.Doc.AllianceTag = allianceRpcCreateAnswer.GetAllianceTag()
	playerEntity.Doc.SlgData.AllianceTechLevels = make(map[int32]int32, len(allianceRpcCreateAnswer.GetTechLevels()))
	for techID, techLevel := range allianceRpcCreateAnswer.GetTechLevels() {
		playerEntity.Doc.SlgData.AllianceTechLevels[techID] = techLevel
	}
	playerEntity.RecalcAllAttrs()
	playerActor.State.Dirty = true
	allianceMemberManager.playerService.SyncPowerAndCityMeta(playerActor)
	allianceMemberManager.playerService.PersistActor(playerActor)

	// 4. 反序列化联盟详情并下发创建响应与玩家摘要推送
	var allianceDetail clientpb.AllianceDetail
	if len(allianceRpcCreateAnswer.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(allianceRpcCreateAnswer.GetPayloadRaw(), &allianceDetail)
	}
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_CREATE_RESP, &clientpb.AllianceCreateResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		Alliance: &allianceDetail,
	})
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
		Brief: playerEntity.ToBriefProto(),
	})
}

/*
功能: HandleApply 申请加入目标联盟
*/
func (allianceMemberManager *AllianceMemberManager) HandleApply(playerActor *playeractor.PlayerActor, allianceApplyReq *clientpb.AllianceApplyReq) {
	// 1. 校验玩家当前尚未加入联盟
	playerEntity := playerActor.State.Player
	if playerEntity.Doc.AllianceID > 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPLY_RESP, &clientpb.AllianceApplyResp{
			Code: clientpb.ErrorCode_ALLIANCE_ALREADY_IN,
		})
		return
	}
	// 2. 跨服向联盟服提交入盟申请
	allianceRpcApplyAnswer, err := rpc.CallAlliance(playerEntity.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ApplyAlliance, &rpcpb.AllianceRpcApplyAsk{
		SectorId:        playerEntity.Doc.HomeSectorID,
		CurrentServerId: allianceMemberManager.appConfig.Node.EffectiveServerID(),
		AllianceId:      allianceApplyReq.GetAllianceId(),
		PlayerId:        playerEntity.Doc.PlayerID,
		Nickname:        playerEntity.Doc.Nickname,
		Power:           playerEntity.Doc.SlgData.Power,
		Message:         allianceApplyReq.GetMessage(),
	})
	if err != nil || allianceRpcApplyAnswer == nil {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPLY_RESP, &clientpb.AllianceApplyResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 3. 回发申请结果与是否直接入盟标记
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPLY_RESP, &clientpb.AllianceApplyResp{
		Code:         clientpb.ErrorCode(allianceRpcApplyAnswer.GetErrorCode()),
		JoinedDirect: allianceRpcApplyAnswer.GetJoinedDirect(),
	})
}

/*
功能: HandleApprove 审批入盟申请
*/
func (allianceMemberManager *AllianceMemberManager) HandleApprove(playerActor *playeractor.PlayerActor, allianceApproveReq *clientpb.AllianceApproveReq) {
	// 1. 校验审批操作者已加入联盟
	playerEntity := playerActor.State.Player
	if playerEntity.Doc.AllianceID <= 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPROVE_RESP, &clientpb.AllianceApproveResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	// 2. 跨服调用联盟服执行入盟申请审批
	allianceRpcApproveAnswer, err := rpc.CallAlliance(playerEntity.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ApproveApply, &rpcpb.AllianceRpcApproveAsk{
		SectorId:          playerEntity.Doc.HomeSectorID,
		AllianceId:        playerEntity.Doc.AllianceID,
		OperatorPlayerId:  playerEntity.Doc.PlayerID,
		ApplicantPlayerId: allianceApproveReq.GetApplicantPlayerId(),
		Approve:           allianceApproveReq.GetApprove(),
	})
	if err != nil || allianceRpcApproveAnswer == nil {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPROVE_RESP, &clientpb.AllianceApproveResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 3. 反序列化更新后的联盟详情并回发客户端
	var allianceDetail clientpb.AllianceDetail
	if len(allianceRpcApproveAnswer.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(allianceRpcApproveAnswer.GetPayloadRaw(), &allianceDetail)
	}
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPROVE_RESP, &clientpb.AllianceApproveResp{
		Code:     clientpb.ErrorCode(allianceRpcApproveAnswer.GetErrorCode()),
		Alliance: &allianceDetail,
	})
}

/*
功能: HandleLeaveOrKick 主动退出联盟或踢出指定成员
*/
func (allianceMemberManager *AllianceMemberManager) HandleLeaveOrKick(playerActor *playeractor.PlayerActor, allianceLeaveOrKickReq *clientpb.AllianceLeaveOrKickReq) {
	// 1. 校验玩家联盟归属并区分主动退盟与踢人操作
	playerEntity := playerActor.State.Player
	if playerEntity.Doc.AllianceID <= 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LEAVE_KICK_RESP, &clientpb.AllianceLeaveOrKickResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	targetID := allianceLeaveOrKickReq.GetTargetPlayerId()
	isSelf := targetID == 0 || targetID == playerEntity.Doc.PlayerID
	// 2. 跨服调用联盟服执行退盟或踢人仲裁
	allianceRpcLeaveKickAnswer, err := rpc.CallAlliance(playerEntity.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.LeaveOrKick, &rpcpb.AllianceRpcLeaveKickAsk{
		SectorId:         playerEntity.Doc.HomeSectorID,
		AllianceId:       playerEntity.Doc.AllianceID,
		OperatorPlayerId: playerEntity.Doc.PlayerID,
		TargetPlayerId:   targetID,
	})
	if err != nil || allianceRpcLeaveKickAnswer == nil {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LEAVE_KICK_RESP, &clientpb.AllianceLeaveOrKickResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 3. 若为主动退盟成功则清空本地联盟与科技缓存、重算属性落库并推送最新摘要与属性面板
	if allianceRpcLeaveKickAnswer.GetErrorCode() == 0 && isSelf {
		playerEntity.Doc.AllianceID = 0
		playerEntity.Doc.AllianceTag = ""
		playerEntity.Doc.SlgData.AllianceTechLevels = make(map[int32]int32)
		playerEntity.RecalcAllAttrs()
		playerActor.State.Dirty = true
		allianceMemberManager.playerService.SyncPowerAndCityMeta(playerActor)
		allianceMemberManager.playerService.PersistActor(playerActor)
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
			Brief: playerEntity.ToBriefProto(),
		})
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_ATTR_UPDATE_PUSH, &clientpb.SlgAttrUpdatePush{
			Attrs: playerEntity.AttrTable.ToAttrPanelProto(playerEntity.Doc.SlgData.Power, playerEntity.WarehouseProtectCap()),
		})
	}
	// 4. 回发退盟/踢人操作结果
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LEAVE_KICK_RESP, &clientpb.AllianceLeaveOrKickResp{
		Code: clientpb.ErrorCode(allianceRpcLeaveKickAnswer.GetErrorCode()),
	})
}

/*
功能: HandleSetRank 设置联盟成员职级或官职
*/
func (allianceMemberManager *AllianceMemberManager) HandleSetRank(playerActor *playeractor.PlayerActor, allianceSetRankReq *clientpb.AllianceSetRankReq) {
	// 1. 校验操作者已加入联盟
	playerEntity := playerActor.State.Player
	if playerEntity.Doc.AllianceID <= 0 {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_SET_RANK_RESP, &clientpb.AllianceSetRankResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	// 2. 跨服调用联盟服调整目标成员职级或官职
	allianceRpcSetRankAnswer, err := rpc.CallAlliance(playerEntity.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.SetMemberRank, &rpcpb.AllianceRpcSetRankAsk{
		SectorId:         playerEntity.Doc.HomeSectorID,
		AllianceId:       playerEntity.Doc.AllianceID,
		OperatorPlayerId: playerEntity.Doc.PlayerID,
		TargetPlayerId:   allianceSetRankReq.GetTargetPlayerId(),
		Rank:             allianceSetRankReq.GetRank(),
		OfficialType:     allianceSetRankReq.GetOfficialType(),
	})
	if err != nil || allianceRpcSetRankAnswer == nil {
		allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_SET_RANK_RESP, &clientpb.AllianceSetRankResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 3. 反序列化最新联盟详情并回发客户端
	var allianceDetail clientpb.AllianceDetail
	if len(allianceRpcSetRankAnswer.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(allianceRpcSetRankAnswer.GetPayloadRaw(), &allianceDetail)
	}
	allianceMemberManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_SET_RANK_RESP, &clientpb.AllianceSetRankResp{
		Code:     clientpb.ErrorCode(allianceRpcSetRankAnswer.GetErrorCode()),
		Alliance: &allianceDetail,
	})
}
