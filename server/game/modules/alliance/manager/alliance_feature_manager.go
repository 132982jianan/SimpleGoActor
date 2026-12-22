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
	playerEntity := playerActor.State.Player
	if playerEntity.Doc.AllianceID <= 0 {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_LIST_RESP, &clientpb.AllianceHelpListResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	// 2. 跨服调用联盟服查询待帮助队列列表
	allianceRpcHelpListAnswer, err := rpc.CallAlliance(playerEntity.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ListHelp, &rpcpb.AllianceRpcHelpListAsk{
		SectorId:   playerEntity.Doc.HomeSectorID,
		AllianceId: playerEntity.Doc.AllianceID,
		PlayerId:   playerEntity.Doc.PlayerID,
	})
	if err != nil || allianceRpcHelpListAnswer == nil {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_LIST_RESP, &clientpb.AllianceHelpListResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 3. 反序列化响应载荷并回发客户端
	var allianceHelpListResp clientpb.AllianceHelpListResp
	if len(allianceRpcHelpListAnswer.GetPayloadRaw()) > 0 {
		_ = proto.Unmarshal(allianceRpcHelpListAnswer.GetPayloadRaw(), &allianceHelpListResp)
	}
	if allianceRpcHelpListAnswer.GetErrorCode() != 0 {
		allianceHelpListResp.Code = clientpb.ErrorCode(allianceRpcHelpListAnswer.GetErrorCode())
	}
	allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_LIST_RESP, &allianceHelpListResp)
}

/*
功能: HandleHelpRequest 发起己方进行中队列的联盟求助
*/
func (allianceFeatureManager *AllianceFeatureManager) HandleHelpRequest(playerActor *playeractor.PlayerActor, allianceHelpRequestReq *clientpb.AllianceHelpRequestReq) {
	// 1. 校验玩家联盟归属并定位目标队列及其求助状态
	playerEntity := playerActor.State.Player
	if playerEntity.Doc.AllianceID <= 0 {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_REQUEST_RESP, &clientpb.AllianceHelpRequestResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	queueIndex := -1
	for index := range playerEntity.Doc.SlgData.Queues {
		if playerEntity.Doc.SlgData.Queues[index].QueueID == allianceHelpRequestReq.GetQueueId() {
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
	queueDoc := &playerEntity.Doc.SlgData.Queues[queueIndex]
	if queueDoc.HelpRequested {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_REQUEST_RESP, &clientpb.AllianceHelpRequestResp{
			Code: clientpb.ErrorCode_ALLIANCE_HELP_ALREADY_SENT,
		})
		return
	}
	// 2. 跨服向联盟服登记待助队列并附带当前所在服路由信息
	maxHelpCount := queueDoc.MaxHelpCount
	if maxHelpCount <= 0 {
		maxHelpCount = 10
	}
	allianceRpcHelpRequestAnswer, err := rpc.CallAlliance(playerEntity.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.RequestHelp, &rpcpb.AllianceRpcHelpRequestAsk{
		SectorId:        playerEntity.Doc.HomeSectorID,
		AllianceId:      playerEntity.Doc.AllianceID,
		PlayerId:        playerEntity.Doc.PlayerID,
		Nickname:        playerEntity.Doc.Nickname,
		CurrentServerId: allianceFeatureManager.appConfig.Node.EffectiveServerID(),
		QueueId:         queueDoc.QueueID,
		QueueType:       queueDoc.QueueType,
		MaxHelpCount:    maxHelpCount,
	})
	if err != nil || allianceRpcHelpRequestAnswer == nil {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_REQUEST_RESP, &clientpb.AllianceHelpRequestResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 3. 登记成功后更新本地队列标记、推送内城快照并回发响应
	if allianceRpcHelpRequestAnswer.GetErrorCode() == 0 {
		queueDoc.HelpRequested = true
		playerActor.State.Dirty = true
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: playerEntity.ToCitySnapshotProto(allianceFeatureManager.appConfig.Node.IsKvkMode()),
		})
	}
	allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_REQUEST_RESP, &clientpb.AllianceHelpRequestResp{
		Code: clientpb.ErrorCode(allianceRpcHelpRequestAnswer.GetErrorCode()),
	})
}

/*
功能: HandleHelpClick 一键帮助全部盟友待助队列
*/
func (allianceFeatureManager *AllianceFeatureManager) HandleHelpClick(playerActor *playeractor.PlayerActor) {
	// 1. 校验玩家已加入联盟
	playerEntity := playerActor.State.Player
	if playerEntity.Doc.AllianceID <= 0 {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_CLICK_RESP, &clientpb.AllianceHelpClickResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	// 2. 跨服调用联盟服批量执行互助点击
	allianceRpcHelpClickAnswer, err := rpc.CallAlliance(playerEntity.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ClickHelpAll, &rpcpb.AllianceRpcHelpClickAsk{
		SectorId:   playerEntity.Doc.HomeSectorID,
		AllianceId: playerEntity.Doc.AllianceID,
		HelperId:   playerEntity.Doc.PlayerID,
		HelperName: playerEntity.Doc.Nickname,
	})
	if err != nil || allianceRpcHelpClickAnswer == nil {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_CLICK_RESP, &clientpb.AllianceHelpClickResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	// 3. 回发互助结果与本次帮助数量
	allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_HELP_CLICK_RESP, &clientpb.AllianceHelpClickResp{
		Code:        clientpb.ErrorCode(allianceRpcHelpClickAnswer.GetErrorCode()),
		HelpedCount: allianceRpcHelpClickAnswer.GetHelpedCount(),
	})
}

/*
功能: HandleTechDonate 消耗资源捐献联盟科技并在升级时即时重算属性
*/
func (allianceFeatureManager *AllianceFeatureManager) HandleTechDonate(playerActor *playeractor.PlayerActor, allianceTechDonateReq *clientpb.AllianceTechDonateReq) {
	// 1. 校验玩家联盟归属、规范捐献资源类型并预扣资源
	playerEntity := playerActor.State.Player
	if playerEntity.Doc.AllianceID <= 0 {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	resourceItemID := allianceTechDonateReq.GetResType()
	if resourceItemID < 1001 || resourceItemID > 1004 {
		resourceItemID = 1001
	}
	const donateCost int64 = 5000
	if playerEntity.ItemCount(resourceItemID) < donateCost {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
			Code: clientpb.ErrorCode_SLG_RES_NOT_ENOUGH,
		})
		return
	}
	playerEntity.ConsumeItem(resourceItemID, donateCost)

	// 2. 跨服调用联盟服累加科技经验，异常或业务拒绝时自动回滚预扣资源
	allianceRpcTechDonateAnswer, err := rpc.CallAlliance(playerEntity.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.DonateTech, &rpcpb.AllianceRpcTechDonateAsk{
		SectorId:   playerEntity.Doc.HomeSectorID,
		AllianceId: playerEntity.Doc.AllianceID,
		PlayerId:   playerEntity.Doc.PlayerID,
		TechId:     allianceTechDonateReq.GetTechId(),
		ExpGain:    250,
	})
	if err != nil || allianceRpcTechDonateAnswer == nil {
		playerEntity.AddItem(resourceItemID, donateCost)
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if allianceRpcTechDonateAnswer.GetErrorCode() != 0 {
		playerEntity.AddItem(resourceItemID, donateCost)
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
			Code: clientpb.ErrorCode(allianceRpcTechDonateAnswer.GetErrorCode()),
		})
		return
	}

	// 3. 若触发科技升级则刷新本地联盟科技缓存并重算战力属性，最后回发响应与内城快照
	if allianceRpcTechDonateAnswer.GetLeveledUp() {
		playerEntity.Doc.SlgData.AllianceTechLevels = make(map[int32]int32, len(allianceRpcTechDonateAnswer.GetTechLevels()))
		for techID, techLevel := range allianceRpcTechDonateAnswer.GetTechLevels() {
			playerEntity.Doc.SlgData.AllianceTechLevels[techID] = techLevel
		}
		playerEntity.RecalcAllAttrs()
		allianceFeatureManager.playerService.SyncPowerAndCityMeta(playerActor)
	}
	playerActor.State.Dirty = true
	allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_TECH_DONATE_RESP, &clientpb.AllianceTechDonateResp{
		Code:       clientpb.ErrorCode_ERROR_CODE_OK,
		TechLevels: allianceRpcTechDonateAnswer.GetTechLevels(),
		TechExp:    allianceRpcTechDonateAnswer.GetTechExp(),
	})
	allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
		City: playerEntity.ToCitySnapshotProto(allianceFeatureManager.appConfig.Node.IsKvkMode()),
	})
}

/*
功能: HandleFlagBuild 预占配额后在大地图放置联盟领地旗帜或要塞（落点失败自动回滚配额）
*/
func (allianceFeatureManager *AllianceFeatureManager) HandleFlagBuild(playerActor *playeractor.PlayerActor, allianceFlagBuildReq *clientpb.AllianceFlagBuildReq) {
	// 1. 校验玩家联盟归属并规范领地建筑类型
	playerEntity := playerActor.State.Player
	if playerEntity.Doc.AllianceID <= 0 {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	mapObjectType := allianceFlagBuildReq.GetObjType()
	if mapObjectType != clientpb.SlgMapObjType_SLG_MAP_OBJ_ALLIANCE_FLAG &&
		mapObjectType != clientpb.SlgMapObjType_SLG_MAP_OBJ_ALLIANCE_FORT {
		mapObjectType = clientpb.SlgMapObjType_SLG_MAP_OBJ_ALLIANCE_FLAG
	}
	// 2. 向联盟服预占领地建筑配额
	allianceRpcReserveTerritoryAnswer, err := rpc.CallAlliance(playerEntity.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ReserveTerritory, &rpcpb.AllianceRpcReserveTerritoryAsk{
		SectorId:   playerEntity.Doc.HomeSectorID,
		AllianceId: playerEntity.Doc.AllianceID,
		PlayerId:   playerEntity.Doc.PlayerID,
		Delta:      1,
	})
	if err != nil || allianceRpcReserveTerritoryAnswer == nil {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
			Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE,
		})
		return
	}
	if allianceRpcReserveTerritoryAnswer.GetErrorCode() != 0 {
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
			Code: clientpb.ErrorCode(allianceRpcReserveTerritoryAnswer.GetErrorCode()),
		})
		return
	}

	// 3. 在本服大地图落位领地建筑，落点失败则异步回滚已预占配额并回发结果
	mapObjectID, errorCode := allianceFeatureManager.slgWorldService.CallSlgMapActorPlaceFlag(
		playerEntity.Doc.PlayerID, playerEntity.Doc.Nickname, playerEntity.Doc.AllianceID, playerEntity.Doc.AllianceTag,
		playerEntity.Doc.HomeSectorID, mapObjectType, allianceFlagBuildReq.GetX(), allianceFlagBuildReq.GetY(),
	)
	if errorCode != clientpb.ErrorCode_ERROR_CODE_OK {
		rpc.PostAlliance(playerEntity.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.ReserveTerritory, &rpcpb.AllianceRpcReserveTerritoryAsk{
			SectorId:   playerEntity.Doc.HomeSectorID,
			AllianceId: playerEntity.Doc.AllianceID,
			PlayerId:   playerEntity.Doc.PlayerID,
			Delta:      -1,
		})
		allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
			Code: errorCode,
		})
		return
	}

	allianceFeatureManager.playerService.SendToActor(playerActor, clientpb.MsgId_ALLIANCE_FLAG_BUILD_RESP, &clientpb.AllianceFlagBuildResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		ObjId: mapObjectID,
	})
}
