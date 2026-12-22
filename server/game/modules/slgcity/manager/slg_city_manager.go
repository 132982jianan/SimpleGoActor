package manager

import (
	"fmt"
	"math"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	dbplayer "simplegoactor/server/common/db/player"
	"simplegoactor/server/common/define"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/xls"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
	playermgr "simplegoactor/server/game/modules/player/manager"
	"simplegoactor/server/game/modules/player/model"
)

/*
负责在 PlayerActor 邮箱内串行执行 SLG 内城六大养成闭环（全计时接入 GameClock）
*/
type SlgCityManager struct {
	appConfig           *config.AppConfig     `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	playerService       *player.PlayerService `inject:""` //向玩家回包、刷新属性并持久化主档
	slgCityProtoManager *SlgCityProtoManager  `inject:""` //将内城队列与统帅实体转换为客户端 Protobuf 视图
}

/*
功能: isKvk 判断当前游戏服进程是否运行在 KvK 跨服战场模式
*/
func (slgCityManager *SlgCityManager) isKvk() bool {
	return slgCityManager.appConfig != nil && slgCityManager.appConfig.Node.IsKvkMode()
}

/*
功能: HandleCityInfo 拉取内城完整快照
*/
func (slgCityManager *SlgCityManager) HandleCityInfo(playerActor *playeractor.PlayerActor) {
	playerEntity := playerActor.State.Player
	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_INFO_RESP, &clientpb.SlgCityInfoResp{
		Code: clientpb.ErrorCode_ERROR_CODE_OK,
		City: playerEntity.ToCitySnapshotProto(slgCityManager.isKvk()),
	})
}

/*
功能: HandleResourceCollect 一键收取内城资源建筑离线产出（上限 12 小时）
*/
func (slgCityManager *SlgCityManager) HandleResourceCollect(playerActor *playeractor.PlayerActor, slgResourceCollectReq *clientpb.SlgResourceCollectReq) {
	// 1. 确定本次收取的资源建筑范围（单项建筑或四类资源建筑全收）
	playerEntity := playerActor.State.Player
	nowMillis := clock.NowMillis()
	targetBuildingType := slgResourceCollectReq.GetBuildingType()

	var food, wood, stone, gold int64
	buildingTypes := []int32{
		int32(xls.ESlgBuildingType_farm),
		int32(xls.ESlgBuildingType_lumber_mill),
		int32(xls.ESlgBuildingType_quarry),
		int32(xls.ESlgBuildingType_gold_mine),
	}
	if targetBuildingType >= int32(xls.ESlgBuildingType_farm) && targetBuildingType <= int32(xls.ESlgBuildingType_gold_mine) {
		buildingTypes = []int32{targetBuildingType}
	}
	// 2. 逐建筑结算待收取离线产出、重置上次收取时间戳并入包
	for _, buildingType := range buildingTypes {
		pendingAmount := playerEntity.PendingResourceForBuilding(buildingType, nowMillis)
		if pendingAmount <= 0 {
			continue
		}
		playerEntity.Doc.SlgData.BuildingCollectAt[buildingType] = nowMillis
		switch xls.ESlgBuildingType(buildingType) {
		case xls.ESlgBuildingType_farm:
			food += pendingAmount
			playerEntity.AddItem(model.ItemFood, pendingAmount)
		case xls.ESlgBuildingType_lumber_mill:
			wood += pendingAmount
			playerEntity.AddItem(model.ItemWood, pendingAmount)
		case xls.ESlgBuildingType_quarry:
			stone += pendingAmount
			playerEntity.AddItem(model.ItemStone, pendingAmount)
		case xls.ESlgBuildingType_gold_mine:
			gold += pendingAmount
			playerEntity.AddItem(model.ItemGold, pendingAmount)
		}
	}
	// 3. 有产出时标记脏数据并回发收取汇总与最新内城快照
	if food+wood+stone+gold > 0 {
		playerActor.State.Dirty = true
	}
	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RESOURCE_COLLECT_RESP, &clientpb.SlgResourceCollectResp{
		Code:        clientpb.ErrorCode_ERROR_CODE_OK,
		GainedFood:  food,
		GainedWood:  wood,
		GainedStone: stone,
		GainedGold:  gold,
		City:        playerEntity.ToCitySnapshotProto(slgCityManager.isKvk()),
	})
}

/*
功能: HandleBuildUpgrade 发起内城建筑升级（支持 1~14 类建筑与主城等级前置校验）
*/
func (slgCityManager *SlgCityManager) HandleBuildUpgrade(playerActor *playeractor.PlayerActor, slgBuildUpgradeReq *clientpb.SlgBuildUpgradeReq) {
	// 1. 校验建筑下一级配置与主城等级前置条件
	playerEntity := playerActor.State.Player
	buildingType := slgBuildUpgradeReq.GetBuildingType()
	currentLevel := playerEntity.Doc.SlgData.Buildings[buildingType]
	if currentLevel <= 0 {
		currentLevel = 1
	}
	nextLevel := currentLevel + 1
	nextBuildingConfig := model.BuildingCfg(buildingType, nextLevel)
	if nextBuildingConfig == nil {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_BUILD_UPGRADE_RESP, &clientpb.SlgBuildUpgradeResp{
			Code: clientpb.ErrorCode_SLG_BUILDING_MAX_LEVEL,
		})
		return
	}
	if nextBuildingConfig.ReqCastleLevel > 0 && playerEntity.CastleLevel() < nextBuildingConfig.ReqCastleLevel {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_BUILD_UPGRADE_RESP, &clientpb.SlgBuildUpgradeResp{
			Code: clientpb.ErrorCode_SLG_BUILDING_PREREQ_NOT_MET,
		})
		return
	}

	// 2. 检查建造队列上限与同类建筑互斥，并扣除升级所需四类资源
	activeBuildQueues := 0
	for _, queue := range playerEntity.Doc.SlgData.Queues {
		if queue.QueueType == 1 {
			activeBuildQueues++
			if queue.TargetID == buildingType {
				slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_BUILD_UPGRADE_RESP, &clientpb.SlgBuildUpgradeResp{
					Code: clientpb.ErrorCode_SLG_QUEUE_BUSY,
				})
				return
			}
		}
	}
	if activeBuildQueues >= 2 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_BUILD_UPGRADE_RESP, &clientpb.SlgBuildUpgradeResp{
			Code: clientpb.ErrorCode_SLG_QUEUE_BUSY,
		})
		return
	}

	if !playerEntity.ConsumeResources(nextBuildingConfig.CostFood, nextBuildingConfig.CostWood, nextBuildingConfig.CostStone, nextBuildingConfig.CostGold) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_BUILD_UPGRADE_RESP, &clientpb.SlgBuildUpgradeResp{
			Code: clientpb.ErrorCode_SLG_RES_NOT_ENOUGH,
		})
		return
	}

	// 3. 创建建造队列写入档案、标记脏数据并回发客户端
	nowMillis := clock.NowMillis()
	durationSeconds := int64(nextBuildingConfig.UpgradeSec)
	if durationSeconds <= 0 {
		durationSeconds = 10
	}
	buildQueue := dbplayer.SlgQueue{
		QueueID:      playermgr.FormatQueueID(1, buildingType, nowMillis),
		QueueType:    define.SlgQueueTypeBuild,
		TargetID:     buildingType,
		TargetLevel:  nextLevel,
		StartTimeMs:  nowMillis,
		FinishTimeMs: nowMillis + durationSeconds*1000,
		MaxHelpCount: 10,
	}
	playerEntity.Doc.SlgData.Queues = append(playerEntity.Doc.SlgData.Queues, buildQueue)
	playerActor.State.Dirty = true

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_BUILD_UPGRADE_RESP, &clientpb.SlgBuildUpgradeResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Queue: slgCityManager.slgCityProtoManager.ToQueueProto(buildQueue),
		City:  playerEntity.ToCitySnapshotProto(slgCityManager.isKvk()),
	})
}

/*
功能: HandleQueueSpeedup 使用通用加速卡缩短任意内城队列剩余时间（减至 <= nowMs 立即结算完工）
*/
func (slgCityManager *SlgCityManager) HandleQueueSpeedup(playerActor *playeractor.PlayerActor, slgQueueSpeedupReq *clientpb.SlgQueueSpeedupReq) {
	// 1. 校验加速卡道具配置（排除行军加速卡）并定位目标进行中队列
	playerEntity := playerActor.State.Player
	itemID := slgQueueSpeedupReq.GetItemId()
	count := int64(slgQueueSpeedupReq.GetCount())
	if count <= 0 {
		count = 1
	}
	itemConfig := config.Tables().TbItemConfig.Get(itemID)
	if itemConfig == nil || itemConfig.ItemType != 7 || itemConfig.EffectParam2 == 1 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_QUEUE_SPEEDUP_RESP, &clientpb.SlgQueueSpeedupResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_USABLE,
		})
		return
	}

	queueIndex := -1
	for i := range playerEntity.Doc.SlgData.Queues {
		if playerEntity.Doc.SlgData.Queues[i].QueueID == slgQueueSpeedupReq.GetQueueId() {
			queueIndex = i
			break
		}
	}
	if queueIndex < 0 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_QUEUE_SPEEDUP_RESP, &clientpb.SlgQueueSpeedupResp{
			Code: clientpb.ErrorCode_SLG_QUEUE_NOT_FOUND,
		})
		return
	}
	// 2. 扣除加速卡并扣减队列完工时间，若已到期则立即触发队列结算
	if !playerEntity.ConsumeItem(itemID, count) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_QUEUE_SPEEDUP_RESP, &clientpb.SlgQueueSpeedupResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}

	nowMillis := clock.NowMillis()
	reduceMillis := itemConfig.EffectParam1 * 1000 * count
	playerEntity.Doc.SlgData.Queues[queueIndex].FinishTimeMs -= reduceMillis
	finished := playerEntity.Doc.SlgData.Queues[queueIndex].FinishTimeMs <= nowMillis
	playerActor.State.Dirty = true
	if finished {
		slgCityManager.playerService.SettleFinishedQueues(playerActor, nowMillis, true)
	}

	// 3. 回发加速结果与最新内城快照
	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_QUEUE_SPEEDUP_RESP, &clientpb.SlgQueueSpeedupResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		Finished: finished,
		City:     playerEntity.ToCitySnapshotProto(slgCityManager.isKvk()),
	})
}

/*
功能: HandleTechResearch 开始研究学院科技（经济线/军事线）
*/
func (slgCityManager *SlgCityManager) HandleTechResearch(playerActor *playeractor.PlayerActor, slgTechResearchReq *clientpb.SlgTechResearchReq) {
	// 1. 校验科技配置、等级上限、学院与前置科技条件及研究队列空闲状态
	playerEntity := playerActor.State.Player
	techID := slgTechResearchReq.GetTechId()
	techConfig := config.Tables().TbSlgTechConfig.Get(techID)
	if techConfig == nil || techConfig.Category == 3 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TECH_RESEARCH_RESP, &clientpb.SlgTechResearchResp{
			Code: clientpb.ErrorCode_ERROR_CODE_CONFIG_NOT_FOUND,
		})
		return
	}
	currentLevel := playerEntity.Doc.SlgData.TechLevels[techID]
	if currentLevel >= techConfig.MaxLevel {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TECH_RESEARCH_RESP, &clientpb.SlgTechResearchResp{
			Code: clientpb.ErrorCode_SLG_TECH_MAX_LEVEL,
		})
		return
	}
	academyLevel := playerEntity.Doc.SlgData.Buildings[10]
	if academyLevel < techConfig.ReqAcademyLevel {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TECH_RESEARCH_RESP, &clientpb.SlgTechResearchResp{
			Code: clientpb.ErrorCode_SLG_TECH_PREREQ_NOT_MET,
		})
		return
	}
	if techConfig.PreTechId > 0 && playerEntity.Doc.SlgData.TechLevels[techConfig.PreTechId] <= 0 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TECH_RESEARCH_RESP, &clientpb.SlgTechResearchResp{
			Code: clientpb.ErrorCode_SLG_TECH_PREREQ_NOT_MET,
		})
		return
	}
	for _, queue := range playerEntity.Doc.SlgData.Queues {
		if queue.QueueType == 2 {
			slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TECH_RESEARCH_RESP, &clientpb.SlgTechResearchResp{
				Code: clientpb.ErrorCode_SLG_QUEUE_BUSY,
			})
			return
		}
	}

	// 2. 按目标等级倍率扣除研究资源
	nextLevel := currentLevel + 1
	levelMultiplier := int64(nextLevel)
	if !playerEntity.ConsumeResources(techConfig.BaseFood*levelMultiplier, techConfig.BaseWood*levelMultiplier, techConfig.BaseStone*levelMultiplier, techConfig.BaseGold*levelMultiplier) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TECH_RESEARCH_RESP, &clientpb.SlgTechResearchResp{
			Code: clientpb.ErrorCode_SLG_RES_NOT_ENOUGH,
		})
		return
	}

	// 3. 创建科技研究队列写入档案并回发客户端
	nowMillis := clock.NowMillis()
	durationSeconds := int64(techConfig.BaseResearchSec) * levelMultiplier
	if durationSeconds <= 0 {
		durationSeconds = 15
	}
	researchQueue := dbplayer.SlgQueue{
		QueueID:      playermgr.FormatQueueID(2, techID, nowMillis),
		QueueType:    define.SlgQueueTypeTech,
		TargetID:     techID,
		TargetLevel:  nextLevel,
		StartTimeMs:  nowMillis,
		FinishTimeMs: nowMillis + durationSeconds*1000,
		MaxHelpCount: 10,
	}
	playerEntity.Doc.SlgData.Queues = append(playerEntity.Doc.SlgData.Queues, researchQueue)
	playerActor.State.Dirty = true

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TECH_RESEARCH_RESP, &clientpb.SlgTechResearchResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Queue: slgCityManager.slgCityProtoManager.ToQueueProto(researchQueue),
		City:  playerEntity.ToCitySnapshotProto(slgCityManager.isKvk()),
	})
}

/*
功能: HandleTrainTroop 四大兵营训练 T1~T4 士兵（步/骑/弓/法各兵营独立队列）
*/
func (slgCityManager *SlgCityManager) HandleTrainTroop(playerActor *playeractor.PlayerActor, slgTrainTroopReq *clientpb.SlgTrainTroopReq) {
	// 1. 校验造兵数量范围、兵种配置、解锁科技前置及同兵营队列互斥
	playerEntity := playerActor.State.Player
	unitID := slgTrainTroopReq.GetUnitId()
	count := slgTrainTroopReq.GetCount()
	if count <= 0 || count > 50000 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TRAIN_TROOP_RESP, &clientpb.SlgTrainTroopResp{
			Code: clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM,
		})
		return
	}
	unitConfig := config.Tables().TbSlgUnitConfig.Get(unitID)
	if unitConfig == nil {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TRAIN_TROOP_RESP, &clientpb.SlgTrainTroopResp{
			Code: clientpb.ErrorCode_ERROR_CODE_CONFIG_NOT_FOUND,
		})
		return
	}
	if unitConfig.ReqTechId > 0 && playerEntity.Doc.SlgData.TechLevels[unitConfig.ReqTechId] <= 0 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TRAIN_TROOP_RESP, &clientpb.SlgTrainTroopResp{
			Code: clientpb.ErrorCode_SLG_UNIT_LOCKED,
		})
		return
	}
	for _, queue := range playerEntity.Doc.SlgData.Queues {
		if queue.QueueType == 3 && queue.TargetID/10 == unitID/10 {
			slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TRAIN_TROOP_RESP, &clientpb.SlgTrainTroopResp{
				Code: clientpb.ErrorCode_SLG_QUEUE_BUSY,
			})
			return
		}
	}

	// 2. 扣除训练所需资源并计算训练耗时
	trainCount64 := int64(count)
	if !playerEntity.ConsumeResources(int64(unitConfig.CostFood)*trainCount64, int64(unitConfig.CostWood)*trainCount64, int64(unitConfig.CostStone)*trainCount64, int64(unitConfig.CostGold)*trainCount64) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TRAIN_TROOP_RESP, &clientpb.SlgTrainTroopResp{
			Code: clientpb.ErrorCode_SLG_RES_NOT_ENOUGH,
		})
		return
	}

	// 3. 创建造兵队列写入档案并回发客户端
	nowMillis := clock.NowMillis()
	durationSeconds := int64(math.Ceil(float64(count)/10.0)) * int64(unitConfig.TrainSecPerTen)
	if durationSeconds < 5 {
		durationSeconds = 5
	}
	trainQueue := dbplayer.SlgQueue{
		QueueID:      playermgr.FormatQueueID(3, unitID, nowMillis),
		QueueType:    define.SlgQueueTypeTrain,
		TargetID:     unitID,
		TargetLevel:  count,
		StartTimeMs:  nowMillis,
		FinishTimeMs: nowMillis + durationSeconds*1000,
		MaxHelpCount: 10,
	}
	playerEntity.Doc.SlgData.Queues = append(playerEntity.Doc.SlgData.Queues, trainQueue)
	playerActor.State.Dirty = true

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TRAIN_TROOP_RESP, &clientpb.SlgTrainTroopResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Queue: slgCityManager.slgCityProtoManager.ToQueueProto(trainQueue),
		City:  playerEntity.ToCitySnapshotProto(slgCityManager.isKvk()),
	})
}

/*
功能: HandleHealWounded 医院治疗重伤兵（支持指定兵种或一键全治，消耗造价 30% 资源）
*/
func (slgCityManager *SlgCityManager) HandleHealWounded(playerActor *playeractor.PlayerActor, slgHealWoundedReq *clientpb.SlgHealWoundedReq) {
	// 1. 校验医院治疗队列空闲并汇总本次待治疗重伤兵清单
	playerEntity := playerActor.State.Player
	for _, queue := range playerEntity.Doc.SlgData.Queues {
		if queue.QueueType == 4 {
			slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HEAL_WOUNDED_RESP, &clientpb.SlgHealWoundedResp{
				Code: clientpb.ErrorCode_SLG_QUEUE_BUSY,
			})
			return
		}
	}

	healUnits := make(map[int32]int32)
	if len(slgHealWoundedReq.GetUnitId_2CountMap()) == 0 {
		for unitID, count := range playerEntity.Doc.SlgData.WoundedTroops {
			if count > 0 {
				healUnits[unitID] = count
			}
		}
	} else {
		for unitID, count := range slgHealWoundedReq.GetUnitId_2CountMap() {
			availableCount := playerEntity.Doc.SlgData.WoundedTroops[unitID]
			if count > 0 && availableCount > 0 {
				if count > availableCount {
					count = availableCount
				}
				healUnits[unitID] = count
			}
		}
	}
	if len(healUnits) == 0 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HEAL_WOUNDED_RESP, &clientpb.SlgHealWoundedResp{
			Code: clientpb.ErrorCode_SLG_NO_WOUNDED_TROOPS,
		})
		return
	}

	// 2. 按造价 30% 计算并扣除治疗资源，同时从医院伤兵池划出待治兵力
	var food, wood, stone, gold int64
	var totalHeal int32
	for unitID, count := range healUnits {
		totalHeal += count
		if unitConfig := config.Tables().TbSlgUnitConfig.Get(unitID); unitConfig != nil {
			healCount64 := int64(count)
			food += int64(unitConfig.CostFood) * healCount64 * 30 / 100
			wood += int64(unitConfig.CostWood) * healCount64 * 30 / 100
			stone += int64(unitConfig.CostStone) * healCount64 * 30 / 100
			gold += int64(unitConfig.CostGold) * healCount64 * 30 / 100
		}
	}
	if !playerEntity.ConsumeResources(food, wood, stone, gold) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HEAL_WOUNDED_RESP, &clientpb.SlgHealWoundedResp{
			Code: clientpb.ErrorCode_SLG_RES_NOT_ENOUGH,
		})
		return
	}
	for unitID, count := range healUnits {
		playerEntity.Doc.SlgData.WoundedTroops[unitID] -= count
		if playerEntity.Doc.SlgData.WoundedTroops[unitID] <= 0 {
			delete(playerEntity.Doc.SlgData.WoundedTroops, unitID)
		}
	}

	// 3. 生成治疗队列写入档案并回发客户端
	nowMillis := clock.NowMillis()
	durationSeconds := int64(math.Max(5, float64(totalHeal)/20.0))
	healQueue := dbplayer.SlgQueue{
		QueueID:      playermgr.FormatQueueID(4, 0, nowMillis),
		QueueType:    define.SlgQueueTypeHeal,
		TargetID:     0,
		TargetLevel:  totalHeal,
		HealTroops:   healUnits,
		StartTimeMs:  nowMillis,
		FinishTimeMs: nowMillis + durationSeconds*1000,
		MaxHelpCount: 10,
	}
	playerEntity.Doc.SlgData.Queues = append(playerEntity.Doc.SlgData.Queues, healQueue)
	playerActor.State.Dirty = true

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HEAL_WOUNDED_RESP, &clientpb.SlgHealWoundedResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Queue: slgCityManager.slgCityProtoManager.ToQueueProto(healQueue),
		City:  playerEntity.ToCitySnapshotProto(slgCityManager.isKvk()),
	})
}

/*
功能: HandleHeroRecruit 消耗传说英雄信物招募新奇幻英雄（8 名英雄任选解锁）
*/
func (slgCityManager *SlgCityManager) HandleHeroRecruit(playerActor *playeractor.PlayerActor, slgHeroRecruitReq *clientpb.SlgHeroRecruitReq) {
	// 1. 校验英雄配置、未重复拥有状态并扣除传说英雄信物
	playerEntity := playerActor.State.Player
	heroID := slgHeroRecruitReq.GetHeroId()
	if config.Tables().TbSlgHeroConfig.Get(heroID) == nil {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_RECRUIT_RESP, &clientpb.SlgHeroRecruitResp{
			Code: clientpb.ErrorCode_ERROR_CODE_CONFIG_NOT_FOUND,
		})
		return
	}
	if _, owned := playerEntity.Doc.SlgData.Heroes[heroID]; owned {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_RECRUIT_RESP, &clientpb.SlgHeroRecruitResp{
			Code: clientpb.ErrorCode_SLG_HERO_ALREADY_OWNED,
		})
		return
	}
	if !playerEntity.ConsumeItem(50502, 1) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_RECRUIT_RESP, &clientpb.SlgHeroRecruitResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}

	// 2. 创建初始 1 级 1 星英雄写入档案、同步战力并回发英雄与属性面板
	hero := &dbplayer.SlgHero{HeroID: heroID, Level: 1, Star: 1, ActiveSkillLv: 1, PassiveSkillLv: 1}
	playerEntity.Doc.SlgData.Heroes[heroID] = hero
	playerActor.State.Dirty = true
	slgCityManager.playerService.SyncPowerAndCityMeta(playerActor)

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_RECRUIT_RESP, &clientpb.SlgHeroRecruitResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Hero:  slgCityManager.slgCityProtoManager.ToHeroProto(hero),
		Attrs: playerEntity.AttrTable.ToAttrPanelProto(playerEntity.Doc.SlgData.Power, playerEntity.WarehouseProtectCap()),
	})
}

/*
功能: HandleHeroUpgrade 使用史诗英雄经验书升级英雄
*/
func (slgCityManager *SlgCityManager) HandleHeroUpgrade(playerActor *playeractor.PlayerActor, slgHeroUpgradeReq *clientpb.SlgHeroUpgradeReq) {
	// 1. 校验目标英雄已拥有并扣除指定数量的英雄经验书
	playerEntity := playerActor.State.Player
	hero := playerEntity.Doc.SlgData.Heroes[slgHeroUpgradeReq.GetHeroId()]
	if hero == nil {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_UPGRADE_RESP, &clientpb.SlgHeroUpgradeResp{
			Code: clientpb.ErrorCode_SLG_HERO_NOT_OWNED,
		})
		return
	}
	bookCount := slgHeroUpgradeReq.GetBookCount()
	if bookCount <= 0 {
		bookCount = 1
	}
	if !playerEntity.ConsumeItem(50501, int64(bookCount)) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_UPGRADE_RESP, &clientpb.SlgHeroUpgradeResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}
	// 2. 累加经验并按阶梯升级至上限 60 级，同步战力后回发响应
	hero.Exp += bookCount * 500
	for hero.Level < 60 {
		requiredExp := hero.Level * 300
		if hero.Exp < requiredExp {
			break
		}
		hero.Exp -= requiredExp
		hero.Level++
	}
	playerActor.State.Dirty = true
	slgCityManager.playerService.SyncPowerAndCityMeta(playerActor)

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_UPGRADE_RESP, &clientpb.SlgHeroUpgradeResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Hero:  slgCityManager.slgCityProtoManager.ToHeroProto(hero),
		Attrs: playerEntity.AttrTable.ToAttrPanelProto(playerEntity.Doc.SlgData.Power, playerEntity.WarehouseProtectCap()),
	})
}

/*
功能: HandleHeroStarUp 英雄消耗信物升星（未拥有时自动招募，已拥有则升星至最高 5 星）
*/
func (slgCityManager *SlgCityManager) HandleHeroStarUp(playerActor *playeractor.PlayerActor, slgHeroStarUpReq *clientpb.SlgHeroStarUpReq) {
	// 1. 校验英雄配置存在性
	playerEntity := playerActor.State.Player
	heroID := slgHeroStarUpReq.GetHeroId()
	if config.Tables().TbSlgHeroConfig.Get(heroID) == nil {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_STAR_UP_RESP, &clientpb.SlgHeroStarUpResp{
			Code: clientpb.ErrorCode_ERROR_CODE_CONFIG_NOT_FOUND,
		})
		return
	}
	// 2. 未拥有时扣 1 信物直接解锁招募，已拥有时校验 5 星上限并按当前星级消耗信物升星
	hero := playerEntity.Doc.SlgData.Heroes[heroID]
	if hero == nil {
		if !playerEntity.ConsumeItem(50502, 1) {
			slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_STAR_UP_RESP, &clientpb.SlgHeroStarUpResp{
				Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
			})
			return
		}
		hero = &dbplayer.SlgHero{HeroID: heroID, Level: 1, Star: 1, ActiveSkillLv: 1, PassiveSkillLv: 1}
		playerEntity.Doc.SlgData.Heroes[heroID] = hero
	} else {
		if hero.Star >= 5 {
			slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_STAR_UP_RESP, &clientpb.SlgHeroStarUpResp{
				Code: clientpb.ErrorCode_SLG_HERO_MAX_STAR,
			})
			return
		}
		cost := int64(hero.Star)
		if !playerEntity.ConsumeItem(50502, cost) {
			slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_STAR_UP_RESP, &clientpb.SlgHeroStarUpResp{
				Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
			})
			return
		}
		hero.Star++
	}
	// 3. 标记脏数据、重算同步战力并回发英雄与最新属性面板
	playerActor.State.Dirty = true
	slgCityManager.playerService.SyncPowerAndCityMeta(playerActor)

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_STAR_UP_RESP, &clientpb.SlgHeroStarUpResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Hero:  slgCityManager.slgCityProtoManager.ToHeroProto(hero),
		Attrs: playerEntity.AttrTable.ToAttrPanelProto(playerEntity.Doc.SlgData.Power, playerEntity.WarehouseProtectCap()),
	})
}

/*
功能: HandleHeroSkillUp 升级英雄主动/被动技能等级（上限 5 级）
*/
func (slgCityManager *SlgCityManager) HandleHeroSkillUp(playerActor *playeractor.PlayerActor, slgHeroSkillUpReq *clientpb.SlgHeroSkillUpReq) {
	// 1. 校验目标英雄已拥有及对应技能槽位（主动/被动）未达 5 级上限
	playerEntity := playerActor.State.Player
	hero := playerEntity.Doc.SlgData.Heroes[slgHeroSkillUpReq.GetHeroId()]
	if hero == nil {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_SKILL_UP_RESP, &clientpb.SlgHeroSkillUpResp{
			Code: clientpb.ErrorCode_SLG_HERO_NOT_OWNED,
		})
		return
	}
	skillSlot := slgHeroSkillUpReq.GetSkillSlot()
	var currentLevel int32
	if skillSlot == 2 {
		currentLevel = hero.PassiveSkillLv
	} else {
		skillSlot = 1
		currentLevel = hero.ActiveSkillLv
	}
	if currentLevel >= 5 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_SKILL_UP_RESP, &clientpb.SlgHeroSkillUpResp{
			Code: clientpb.ErrorCode_SLG_HERO_MAX_SKILL,
		})
		return
	}
	// 2. 扣除信物并提升对应技能等级，同步战力后回发响应
	if !playerEntity.ConsumeItem(50502, 1) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_SKILL_UP_RESP, &clientpb.SlgHeroSkillUpResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}
	if skillSlot == 2 {
		hero.PassiveSkillLv++
	} else {
		hero.ActiveSkillLv++
	}
	playerActor.State.Dirty = true
	slgCityManager.playerService.SyncPowerAndCityMeta(playerActor)

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_SKILL_UP_RESP, &clientpb.SlgHeroSkillUpResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Hero:  slgCityManager.slgCityProtoManager.ToHeroProto(hero),
		Attrs: playerEntity.AttrTable.ToAttrPanelProto(playerEntity.Doc.SlgData.Power, playerEntity.WarehouseProtectCap()),
	})
}

/*
功能: HandleFormationSave 保存英雄带兵预设编队（槽位 1~5）
*/
func (slgCityManager *SlgCityManager) HandleFormationSave(playerActor *playeractor.PlayerActor, slgFormationSaveReq *clientpb.SlgFormationSaveReq) {
	// 1. 校验预设槽位范围（1~5）并规范编队名称与有效兵种配比
	playerEntity := playerActor.State.Player
	inputPreset := slgFormationSaveReq.GetPreset()
	if inputPreset == nil || inputPreset.GetSlotIndex() < 1 || inputPreset.GetSlotIndex() > 5 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_FORMATION_SAVE_RESP, &clientpb.SlgFormationSaveResp{
			Code: clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM,
		})
		return
	}
	name := inputPreset.GetName()
	if name == "" {
		name = fmt.Sprintf("编队 %d", inputPreset.GetSlotIndex())
	}
	units := make(map[int32]int32, len(inputPreset.GetUnitId_2CountMap()))
	for unitID, unitCount := range inputPreset.GetUnitId_2CountMap() {
		if unitCount > 0 {
			units[unitID] = unitCount
		}
	}
	savedPreset := dbplayer.SlgFormationPreset{
		SlotIndex: inputPreset.GetSlotIndex(),
		Name:      name,
		HeroIDs:   append([]int32(nil), inputPreset.GetHeroIds()...),
		Units:     units,
	}

	// 2. 按槽位覆盖或追加预设编队并标记脏数据
	replaced := false
	for i := range playerEntity.Doc.SlgData.Presets {
		if playerEntity.Doc.SlgData.Presets[i].SlotIndex == savedPreset.SlotIndex {
			playerEntity.Doc.SlgData.Presets[i] = savedPreset
			replaced = true
			break
		}
	}
	if !replaced {
		playerEntity.Doc.SlgData.Presets = append(playerEntity.Doc.SlgData.Presets, savedPreset)
	}
	playerActor.State.Dirty = true

	// 3. 组装全量预设编队视图并回发客户端
	presetsProto := make([]*clientpb.SlgFormationPreset, 0, len(playerEntity.Doc.SlgData.Presets))
	for _, preset := range playerEntity.Doc.SlgData.Presets {
		presetsProto = append(presetsProto, &clientpb.SlgFormationPreset{
			SlotIndex:        preset.SlotIndex,
			Name:             preset.Name,
			HeroIds:          append([]int32(nil), preset.HeroIDs...),
			UnitId_2CountMap: preset.Units,
		})
	}
	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_FORMATION_SAVE_RESP, &clientpb.SlgFormationSaveResp{
		Code:    clientpb.ErrorCode_ERROR_CODE_OK,
		Presets: presetsProto,
	})
}
