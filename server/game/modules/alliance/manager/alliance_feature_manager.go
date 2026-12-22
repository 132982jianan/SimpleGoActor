package manager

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
Game 节点联盟互助、科技捐献与领地建筑领域管理器
*/
type AllianceFeatureManager struct {
	appConfig       *config.AppConfig         `inject:""` //读取当前游戏服 ID 与运行模式（normal/kvk）
	playerService   *player.PlayerService     `inject:""` //向玩家回包、更新内城快照并同步属性战力
	slgWorldService *slgworld.SlgWorldService `inject:""` //在大地图放置联盟领地旗帜或要塞
}

/*
功能: HandleHelpList 查询盟友待帮助队列列表
*/
func (allianceFeatureManager *AllianceFeatureManager) HandleHelpList(playerActor *playeractor.PlayerActor) {
	// 1. 校验玩家已加入联盟
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_LIST_RESP, &clientpb.AllianceHelpListResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	// 2. 跨服调用联盟服查询待帮助队列列表
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ListHelp, &rpcpb.AllianceRpcHelpListAsk{
		SectorId:   player.Doc.HomeSectorID,
		AllianceId: player.Doc.AllianceID,
		PlayerId:   player.Doc.PlayerID,
	})
	if err != nil || ans == nil {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_LIST_RESP, &clientpb.AllianceHelpListResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 3. 反序列化响应载荷并回发客户端
	var resp clientpb.AllianceHelpListResp
	if len(ans.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &resp)
	}
	if ans.GetErrorCode() != 0 {
		resp.Code = clientpb.ErrorCode(ans.GetErrorCode())
	}
	allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_LIST_RESP, &resp)
}

/*
功能: HandleHelpRequest 发起己方进行中队列的联盟求助
*/
func (allianceFeatureManager *AllianceFeatureManager) HandleHelpRequest(playerActor *playeractor.PlayerActor, req *clientpb.AllianceHelpRequestReq) {
	// 1. 校验玩家联盟归属并定位目标队列及其求助状态
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_REQUEST_RESP, &clientpb.AllianceHelpRequestResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	queueIndex := -1
	for index := range player.Doc.SlgData.Queues {
		if player.Doc.SlgData.Queues[index].QueueID == req.GetQueueId() {
			queueIndex = index
			break
		}
	}
	if queueIndex < 0 {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_REQUEST_RESP, &clientpb.AllianceHelpRequestResp{
			Code: clientpb.ErrorCode_SLG_QUEUE_NOT_FOUND,
		})
		return
	}
	queueDoc := &player.Doc.SlgData.Queues[queueIndex]
	if queueDoc.HelpRequested {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_REQUEST_RESP, &clientpb.AllianceHelpRequestResp{
			Code: clientpb.ErrorCode_ALLIANCE_HELP_ALREADY_SENT,
		})
		return
	}
	// 2. 跨服向联盟服登记待助队列并附带当前所在服路由信息
	maxHelp := queueDoc.MaxHelpCount
	if maxHelp <= 0 {
		maxHelp = 10
	}
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.RequestHelp, &rpcpb.AllianceRpcHelpRequestAsk{
		SectorId:        player.Doc.HomeSectorID,
		AllianceId:      player.Doc.AllianceID,
		PlayerId:        player.Doc.PlayerID,
		Nickname:        player.Doc.Nickname,
		CurrentServerId: allianceFeatureManager.appConfig.Node.EffectiveServerID(),
		QueueId:         queueDoc.QueueID,
		QueueType:       queueDoc.QueueType,
		MaxHelpCount:    maxHelp,
	})
	if err != nil || ans == nil {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_REQUEST_RESP, &clientpb.AllianceHelpRequestResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 3. 登记成功后更新本地队列标记、推送内城快照并回发响应
	if ans.GetErrorCode() == 0 {
		queueDoc.HelpRequested = true
		playerActor.State.Dirty = true
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: player.ToCitySnapshotProto(allianceFeatureManager.appConfig.Node.IsKvkMode()),
		})
	}
	allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_REQUEST_RESP, &clientpb.AllianceHelpRequestResp{
		Code: clientpb.ErrorCode(ans.GetErrorCode()),
	})
}

/*
功能: HandleHelpClick 一键帮助全部盟友待助队列
*/
func (allianceFeatureManager *AllianceFeatureManager) HandleHelpClick(playerActor *playeractor.PlayerActor) {
	// 1. 校验玩家已加入联盟
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_CLICK_RESP, &clientpb.AllianceHelpClickResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	// 2. 跨服调用联盟服批量执行互助点击
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ClickHelpAll, &rpcpb.AllianceRpcHelpClickAsk{
		SectorId:   player.Doc.HomeSectorID,
		AllianceId: player.Doc.AllianceID,
		HelperId:   player.Doc.PlayerID,
		HelperName: player.Doc.Nickname,
	})
	if err != nil || ans == nil {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_CLICK_RESP, &clientpb.AllianceHelpClickResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 3. 回发互助结果与本次帮助数量
	allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_CLICK_RESP, &clientpb.AllianceHelpClickResp{
		Code:        clientpb.ErrorCode(ans.GetErrorCode()),
		HelpedCount: ans.GetHelpedCount(),
	})
}

/*
功能: HandleTechDonate 消耗资源捐献联盟科技并在升级时即时重算属性
*/
func (allianceFeatureManager *AllianceFeatureManager) HandleTechDonate(playerActor *playeractor.PlayerActor, req *clientpb.AllianceTechDonateReq) {
	// 1. 校验玩家联盟归属、规范捐献资源类型并预扣资源
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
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
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
			Code: clientpb.ErrorCode_SLG_RES_NOT_ENOUGH,
		})
		return
	}
	player.ConsumeItem(resID, donateCost)

	// 2. 跨服调用联盟服累加科技经验，异常或业务拒绝时自动回滚预扣资源
	ans, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.DonateTech, &rpcpb.AllianceRpcTechDonateAsk{
		SectorId:   player.Doc.HomeSectorID,
		AllianceId: player.Doc.AllianceID,
		PlayerId:   player.Doc.PlayerID,
		TechId:     req.GetTechId(),
		ExpGain:    250,
	})
	if err != nil || ans == nil {
		player.AddItem(resID, donateCost)
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if ans.GetErrorCode() != 0 {
		player.AddItem(resID, donateCost)
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
			Code: clientpb.ErrorCode(ans.GetErrorCode()),
		})
		return
	}

	// 3. 若触发科技升级则刷新本地联盟科技缓存并重算战力属性，最后回发响应与内城快照
	if ans.GetLeveledUp() {
		player.Doc.SlgData.AllianceTechLevels = make(map[int32]int32, len(ans.GetTechLevels()))
		for techID, techLevel := range ans.GetTechLevels() {
			player.Doc.SlgData.AllianceTechLevels[techID] = techLevel
		}
		player.RecalcAllAttrs()
		allianceFeatureManager.playerService.SyncPowerAndCityMeta(playerActor)
	}
	playerActor.State.Dirty = true
	allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
		Code:       clientpb.ErrorCode_ERROR_CODE_OK,
		TechLevels: ans.GetTechLevels(),
		TechExp:    ans.GetTechExp(),
	})
	allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
		City: player.ToCitySnapshotProto(allianceFeatureManager.appConfig.Node.IsKvkMode()),
	})
}

/*
功能: HandleFlagBuild 预占配额后在大地图放置联盟领地旗帜或要塞（落点失败自动回滚配额）
*/
func (allianceFeatureManager *AllianceFeatureManager) HandleFlagBuild(playerActor *playeractor.PlayerActor, req *clientpb.AllianceFlagBuildReq) {
	// 1. 校验玩家联盟归属并规范领地建筑类型
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	objType := req.GetObjType()
	if objType != clientpb.SlgMapObjType_SLG_MAP_OBJ_ALLIANCE_FLAG &&
		objType != clientpb.SlgMapObjType_SLG_MAP_OBJ_ALLIANCE_FORT {
		objType = clientpb.SlgMapObjType_SLG_MAP_OBJ_ALLIANCE_FLAG
	}
	// 2. 向联盟服预占领地建筑配额
	resAns, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ReserveTerritory, &rpcpb.AllianceRpcReserveTerritoryAsk{
		SectorId:   player.Doc.HomeSectorID,
		AllianceId: player.Doc.AllianceID,
		PlayerId:   player.Doc.PlayerID,
		Delta:      1,
	})
	if err != nil || resAns == nil {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if resAns.GetErrorCode() != 0 {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
			Code: clientpb.ErrorCode(resAns.GetErrorCode()),
		})
		return
	}

	// 3. 在本服大地图落位领地建筑，落点失败则异步回滚已预占配额并回发结果
	objID, code := allianceFeatureManager.slgWorldService.PlaceAllianceFlag(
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
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
			Code: code,
		})
		return
	}

	allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		ObjId: objID,
	})
}
