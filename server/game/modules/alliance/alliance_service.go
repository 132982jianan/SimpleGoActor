package alliance

import (
	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
Game 节点内独立联盟服薄代理服务（按玩家归属区服ID一致性路由至4联盟服集群）
*/
type AllianceService struct {
	appConfig       *config.AppConfig         `inject:""` //读取当前游戏服ID与模式（normal/kvk）
	playerService   *player.PlayerService     `inject:""` //向玩家回包、持久化主档并同步战力与城池元数据
	slgWorldService *slgworld.SlgWorldService `inject:""` //在大地图放置联盟领地旗帜与要塞
}

/*
功能: HandleList 查询本服联盟列表
*/
func (allianceService *AllianceService) HandleList(playerActor *playeractor.PlayerActor, req *clientpb.AllianceListReq) {
	player := playerActor.State.Player
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ListAlliances, &rpcpb.AllianceRpcListAsk{
		SectorId: player.Doc.HomeSectorID,
		Keyword:  req.GetKeyword(),
	})
	if err != nil || ans == nil {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LIST_RESP, &clientpb.AllianceListResp{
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
	allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LIST_RESP, &resp)
}

/*
功能: HandleInfo 查询我的联盟完整详情
*/
func (allianceService *AllianceService) HandleInfo(playerActor *playeractor.PlayerActor) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_INFO_RESP, &clientpb.AllianceInfoResp{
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
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_INFO_RESP, &clientpb.AllianceInfoResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if ans.GetErrorCode() != 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_INFO_RESP, &clientpb.AllianceInfoResp{
			Code: clientpb.ErrorCode(ans.GetErrorCode()),
		})
		return
	}
	var detail clientpb.AllianceDetail
	if len(ans.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &detail)
	}
	allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_INFO_RESP, &clientpb.AllianceInfoResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		Alliance: &detail,
	})
}

/*
功能: HandleCreate 创建本服新联盟并更新玩家联盟归属与属性
*/
func (allianceService *AllianceService) HandleCreate(playerActor *playeractor.PlayerActor, req *clientpb.AllianceCreateReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID > 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_CREATE_RESP, &clientpb.AllianceCreateResp{
			Code: clientpb.ErrorCode_ALLIANCE_ALREADY_IN,
		})
		return
	}
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.CreateAlliance, &rpcpb.AllianceRpcCreateAsk{
		SectorId:        player.Doc.HomeSectorID,
		CurrentServerId: allianceService.appConfig.Node.EffectiveServerID(),
		PlayerId:        player.Doc.PlayerID,
		Nickname:        player.Doc.Nickname,
		Power:           player.Doc.SlgData.Power,
		Name:            req.GetName(),
		Tag:             req.GetTag(),
		Notice:          req.GetNotice(),
	})
	if err != nil || ans == nil {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_CREATE_RESP, &clientpb.AllianceCreateResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if ans.GetErrorCode() != 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_CREATE_RESP, &clientpb.AllianceCreateResp{
			Code: clientpb.ErrorCode(ans.GetErrorCode()),
		})
		return
	}
	player.Doc.AllianceID = ans.GetAllianceId()
	player.Doc.AllianceTag = ans.GetAllianceTag()
	player.Doc.SlgData.AllianceTechLevels = make(map[int32]int32, len(ans.GetTechLevels()))
	for k, v := range ans.GetTechLevels() {
		player.Doc.SlgData.AllianceTechLevels[k] = v
	}
	player.RecalcAllAttrs()
	playerActor.State.Dirty = true
	allianceService.playerService.SyncPowerAndCityMeta(playerActor)
	allianceService.playerService.PersistActor(playerActor)

	var detail clientpb.AllianceDetail
	if len(ans.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &detail)
	}
	allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_CREATE_RESP, &clientpb.AllianceCreateResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		Alliance: &detail,
	})
	allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
		Brief: player.ToBriefProto(),
	})
}

/*
功能: HandleApply 申请加入目标联盟
*/
func (allianceService *AllianceService) HandleApply(playerActor *playeractor.PlayerActor, req *clientpb.AllianceApplyReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID > 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPLY_RESP, &clientpb.AllianceApplyResp{
			Code: clientpb.ErrorCode_ALLIANCE_ALREADY_IN,
		})
		return
	}
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ApplyAlliance, &rpcpb.AllianceRpcApplyAsk{
		SectorId:        player.Doc.HomeSectorID,
		CurrentServerId: allianceService.appConfig.Node.EffectiveServerID(),
		AllianceId:      req.GetAllianceId(),
		PlayerId:        player.Doc.PlayerID,
		Nickname:        player.Doc.Nickname,
		Power:           player.Doc.SlgData.Power,
		Message:         req.GetMessage(),
	})
	if err != nil || ans == nil {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPLY_RESP, &clientpb.AllianceApplyResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPLY_RESP, &clientpb.AllianceApplyResp{
		Code:         clientpb.ErrorCode(ans.GetErrorCode()),
		JoinedDirect: ans.GetJoinedDirect(),
	})
}

/*
功能: HandleApprove 审批入盟申请
*/
func (allianceService *AllianceService) HandleApprove(playerActor *playeractor.PlayerActor, req *clientpb.AllianceApproveReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPROVE_RESP, &clientpb.AllianceApproveResp{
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
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPROVE_RESP, &clientpb.AllianceApproveResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	var detail clientpb.AllianceDetail
	if len(ans.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &detail)
	}
	allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_APPROVE_RESP, &clientpb.AllianceApproveResp{
		Code:     clientpb.ErrorCode(ans.GetErrorCode()),
		Alliance: &detail,
	})
}

/*
功能: HandleLeaveOrKick 主动退出联盟或踢出指定成员
*/
func (allianceService *AllianceService) HandleLeaveOrKick(playerActor *playeractor.PlayerActor, req *clientpb.AllianceLeaveOrKickReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LEAVE_KICK_RESP, &clientpb.AllianceLeaveOrKickResp{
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
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LEAVE_KICK_RESP, &clientpb.AllianceLeaveOrKickResp{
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
		allianceService.playerService.SyncPowerAndCityMeta(playerActor)
		allianceService.playerService.PersistActor(playerActor)
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
			Brief: player.ToBriefProto(),
		})
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_ATTR_UPDATE_PUSH, &clientpb.SlgAttrUpdatePush{
			Attrs: player.AttrTable.ToAttrPanelProto(player.Doc.SlgData.Power, player.WarehouseProtectCap()),
		})
	}
	allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_LEAVE_KICK_RESP, &clientpb.AllianceLeaveOrKickResp{
		Code: clientpb.ErrorCode(ans.GetErrorCode()),
	})
}

/*
功能: HandleSetRank 设置联盟成员职级或官职
*/
func (allianceService *AllianceService) HandleSetRank(playerActor *playeractor.PlayerActor, req *clientpb.AllianceSetRankReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_SET_RANK_RESP, &clientpb.AllianceSetRankResp{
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
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_SET_RANK_RESP, &clientpb.AllianceSetRankResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	var detail clientpb.AllianceDetail
	if len(ans.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &detail)
	}
	allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_SET_RANK_RESP, &clientpb.AllianceSetRankResp{
		Code:     clientpb.ErrorCode(ans.GetErrorCode()),
		Alliance: &detail,
	})
}

/*
功能: HandleHelpList 查询盟友待帮助队列列表
*/
func (allianceService *AllianceService) HandleHelpList(playerActor *playeractor.PlayerActor) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_LIST_RESP, &clientpb.AllianceHelpListResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ListHelp, &rpcpb.AllianceRpcHelpListAsk{
		SectorId:   player.Doc.HomeSectorID,
		AllianceId: player.Doc.AllianceID,
		PlayerId:   player.Doc.PlayerID,
	})
	if err != nil || ans == nil {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_LIST_RESP, &clientpb.AllianceHelpListResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	var resp clientpb.AllianceHelpListResp
	if len(ans.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &resp)
	}
	if ans.GetErrorCode() != 0 {
		resp.Code = clientpb.ErrorCode(ans.GetErrorCode())
	}
	allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_LIST_RESP, &resp)
}

/*
功能: HandleHelpRequest 发起己方进行中队列的联盟求助
*/
func (allianceService *AllianceService) HandleHelpRequest(playerActor *playeractor.PlayerActor, req *clientpb.AllianceHelpRequestReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_REQUEST_RESP, &clientpb.AllianceHelpRequestResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	qIdx := -1
	for i := range player.Doc.SlgData.Queues {
		if player.Doc.SlgData.Queues[i].QueueID == req.GetQueueId() {
			qIdx = i
			break
		}
	}
	if qIdx < 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_REQUEST_RESP, &clientpb.AllianceHelpRequestResp{
			Code: clientpb.ErrorCode_SLG_QUEUE_NOT_FOUND,
		})
		return
	}
	q := &player.Doc.SlgData.Queues[qIdx]
	if q.HelpRequested {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_REQUEST_RESP, &clientpb.AllianceHelpRequestResp{
			Code: clientpb.ErrorCode_ALLIANCE_HELP_ALREADY_SENT,
		})
		return
	}
	maxHelp := q.MaxHelpCount
	if maxHelp <= 0 {
		maxHelp = 10
	}
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.RequestHelp, &rpcpb.AllianceRpcHelpRequestAsk{
		SectorId:        player.Doc.HomeSectorID,
		AllianceId:      player.Doc.AllianceID,
		PlayerId:        player.Doc.PlayerID,
		Nickname:        player.Doc.Nickname,
		CurrentServerId: allianceService.appConfig.Node.EffectiveServerID(),
		QueueId:         q.QueueID,
		QueueType:       q.QueueType,
		MaxHelpCount:    maxHelp,
	})
	if err != nil || ans == nil {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_REQUEST_RESP, &clientpb.AllianceHelpRequestResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if ans.GetErrorCode() == 0 {
		q.HelpRequested = true
		playerActor.State.Dirty = true
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: player.ToCitySnapshotProto(allianceService.appConfig.Node.IsKvkMode()),
		})
	}
	allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_REQUEST_RESP, &clientpb.AllianceHelpRequestResp{
		Code: clientpb.ErrorCode(ans.GetErrorCode()),
	})
}

/*
功能: HandleHelpClick 一键帮助全部盟友待助队列
*/
func (allianceService *AllianceService) HandleHelpClick(playerActor *playeractor.PlayerActor) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_CLICK_RESP, &clientpb.AllianceHelpClickResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ClickHelpAll, &rpcpb.AllianceRpcHelpClickAsk{
		SectorId:   player.Doc.HomeSectorID,
		AllianceId: player.Doc.AllianceID,
		HelperId:   player.Doc.PlayerID,
		HelperName: player.Doc.Nickname,
	})
	if err != nil || ans == nil {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_CLICK_RESP, &clientpb.AllianceHelpClickResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_CLICK_RESP, &clientpb.AllianceHelpClickResp{
		Code:        clientpb.ErrorCode(ans.GetErrorCode()),
		HelpedCount: ans.GetHelpedCount(),
	})
}

/*
功能: HandleTechDonate 消耗资源捐献联盟科技并在升级时即时重算属性
*/
func (allianceService *AllianceService) HandleTechDonate(playerActor *playeractor.PlayerActor, req *clientpb.AllianceTechDonateReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	resID := req.GetResType()
	if resID < 1001 || resID > 1004 {
		resID = 1001
	}
	const donateCost int64 = 5000
	if player.ItemCount(resID) < donateCost {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
			Code: clientpb.ErrorCode_SLG_RES_NOT_ENOUGH,
		})
		return
	}
	player.ConsumeItem(resID, donateCost)

	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.DonateTech, &rpcpb.AllianceRpcTechDonateAsk{
		SectorId:   player.Doc.HomeSectorID,
		AllianceId: player.Doc.AllianceID,
		PlayerId:   player.Doc.PlayerID,
		TechId:     req.GetTechId(),
		ExpGain:    250,
	})
	if err != nil || ans == nil {
		player.AddItem(resID, donateCost)
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if ans.GetErrorCode() != 0 {
		player.AddItem(resID, donateCost)
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
			Code: clientpb.ErrorCode(ans.GetErrorCode()),
		})
		return
	}

	if ans.GetLeveledUp() {
		player.Doc.SlgData.AllianceTechLevels = make(map[int32]int32, len(ans.GetTechLevels()))
		for k, v := range ans.GetTechLevels() {
			player.Doc.SlgData.AllianceTechLevels[k] = v
		}
		player.RecalcAllAttrs()
		allianceService.playerService.SyncPowerAndCityMeta(playerActor)
	}
	playerActor.State.Dirty = true
	allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
		Code:       clientpb.ErrorCode_ERROR_CODE_OK,
		TechLevels: ans.GetTechLevels(),
		TechExp:    ans.GetTechExp(),
	})
	allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
		City: player.ToCitySnapshotProto(allianceService.appConfig.Node.IsKvkMode()),
	})
}

/*
功能: HandleFlagBuild 预占配额后在大地图放置联盟领地旗帜或要塞（落点失败自动回滚配额）
*/
func (allianceService *AllianceService) HandleFlagBuild(playerActor *playeractor.PlayerActor, req *clientpb.AllianceFlagBuildReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	objType := req.GetObjType()
	if objType != clientpb.SlgMapObjType_SLG_MAP_OBJ_ALLIANCE_FLAG &&
		objType != clientpb.SlgMapObjType_SLG_MAP_OBJ_ALLIANCE_FORT {
		objType = clientpb.SlgMapObjType_SLG_MAP_OBJ_ALLIANCE_FLAG
	}
	resAns, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ReserveTerritory, &rpcpb.AllianceRpcReserveTerritoryAsk{
		SectorId:   player.Doc.HomeSectorID,
		AllianceId: player.Doc.AllianceID,
		PlayerId:   player.Doc.PlayerID,
		Delta:      1,
	})
	if err != nil || resAns == nil {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if resAns.GetErrorCode() != 0 {
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
			Code: clientpb.ErrorCode(resAns.GetErrorCode()),
		})
		return
	}

	objID, code := allianceService.slgWorldService.PlaceAllianceFlag(
		player.Doc.PlayerID, player.Doc.Nickname, player.Doc.AllianceID, player.Doc.AllianceTag,
		player.Doc.HomeSectorID, objType, req.GetX(), req.GetY(),
	)
	if code != clientpb.ErrorCode_ERROR_CODE_OK {
		rpc.PostAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ReserveTerritory, &rpcpb.AllianceRpcReserveTerritoryAsk{
			SectorId:   player.Doc.HomeSectorID,
			AllianceId: player.Doc.AllianceID,
			PlayerId:   player.Doc.PlayerID,
			Delta:      -1,
		})
		allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
			Code: code,
		})
		return
	}

	allianceService.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		ObjId: objID,
	})
}
