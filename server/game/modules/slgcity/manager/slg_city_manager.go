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
	player := playerActor.State.Player
	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_INFO_RESP, &clientpb.SlgCityInfoResp{
		Code: clientpb.ErrorCode_ERROR_CODE_OK,
		City: player.ToCitySnapshotProto(slgCityManager.isKvk()),
	})
}

/*
功能: HandleResourceCollect 一键收取内城资源建筑离线产出（上限 12 小时）
*/
func (slgCityManager *SlgCityManager) HandleResourceCollect(playerActor *playeractor.PlayerActor, req *clientpb.SlgResourceCollectReq) {
	// 1. 确定本次收取的资源建筑范围（单项建筑或四类资源建筑全收）
	player := playerActor.State.Player
	nowMs := clock.NowMillis()
	target := req.GetBuildingType()

	var food, wood, stone, gold int64
	types := []int32{
		int32(xls.ESlgBuildingType_farm),
		int32(xls.ESlgBuildingType_lumber_mill),
		int32(xls.ESlgBuildingType_quarry),
		int32(xls.ESlgBuildingType_gold_mine),
	}
	if target >= int32(xls.ESlgBuildingType_farm) && target <= int32(xls.ESlgBuildingType_gold_mine) {
		types = []int32{target}
	}
	// 2. 逐建筑结算待收取离线产出、重置上次收取时间戳并入包
	for _, bType := range types {
		amt := player.PendingResourceForBuilding(bType, nowMs)
		if amt <= 0 {
			continue
		}
		player.Doc.SlgData.BuildingCollectAt[bType] = nowMs
		switch xls.ESlgBuildingType(bType) {
		case xls.ESlgBuildingType_farm:
			food += amt
			player.AddItem(model.ItemFood, amt)
		case xls.ESlgBuildingType_lumber_mill:
			wood += amt
			player.AddItem(model.ItemWood, amt)
		case xls.ESlgBuildingType_quarry:
			stone += amt
			player.AddItem(model.ItemStone, amt)
		case xls.ESlgBuildingType_gold_mine:
			gold += amt
			player.AddItem(model.ItemGold, amt)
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
		City:        player.ToCitySnapshotProto(slgCityManager.isKvk()),
	})
}

/*
功能: HandleBuildUpgrade 发起内城建筑升级（支持 1~14 类建筑与主城等级前置校验）
*/
func (slgCityManager *SlgCityManager) HandleBuildUpgrade(playerActor *playeractor.PlayerActor, req *clientpb.SlgBuildUpgradeReq) {
	// 1. 校验建筑下一级配置与主城等级前置条件
	player := playerActor.State.Player
	bType := req.GetBuildingType()
	curLv := player.Doc.SlgData.Buildings[bType]
	if curLv <= 0 {
		curLv = 1
	}
	nextLv := curLv + 1
	nextCfg := model.BuildingCfg(bType, nextLv)
	if nextCfg == nil {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_BUILD_UPGRADE_RESP, &clientpb.SlgBuildUpgradeResp{
			Code: clientpb.ErrorCode_SLG_BUILDING_MAX_LEVEL,
		})
		return
	}
	if nextCfg.ReqCastleLevel > 0 && player.CastleLevel() < nextCfg.ReqCastleLevel {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_BUILD_UPGRADE_RESP, &clientpb.SlgBuildUpgradeResp{
			Code: clientpb.ErrorCode_SLG_BUILDING_PREREQ_NOT_MET,
		})
		return
	}

	// 2. 检查建造队列上限与同类建筑互斥，并扣除升级所需四类资源
	activeBuildQueues := 0
	for _, q := range player.Doc.SlgData.Queues {
		if q.QueueType == 1 {
			activeBuildQueues++
			if q.TargetID == bType {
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

	if !player.ConsumeResources(nextCfg.CostFood, nextCfg.CostWood, nextCfg.CostStone, nextCfg.CostGold) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_BUILD_UPGRADE_RESP, &clientpb.SlgBuildUpgradeResp{
			Code: clientpb.ErrorCode_SLG_RES_NOT_ENOUGH,
		})
		return
	}

	// 3. 创建建造队列写入档案、标记脏数据并回发客户端
	nowMs := clock.NowMillis()
	durSec := int64(nextCfg.UpgradeSec)
	if durSec <= 0 {
		durSec = 10
	}
	q := dbplayer.SlgQueue{
		QueueID:      playermgr.FormatQueueID(1, bType, nowMs),
		QueueType:    define.SlgQueueTypeBuild,
		TargetID:     bType,
		TargetLevel:  nextLv,
		StartTimeMs:  nowMs,
		FinishTimeMs: nowMs + durSec*1000,
		MaxHelpCount: 10,
	}
	player.Doc.SlgData.Queues = append(player.Doc.SlgData.Queues, q)
	playerActor.State.Dirty = true

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_BUILD_UPGRADE_RESP, &clientpb.SlgBuildUpgradeResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Queue: slgCityManager.slgCityProtoManager.ToQueueProto(q),
		City:  player.ToCitySnapshotProto(slgCityManager.isKvk()),
	})
}

/*
功能: HandleQueueSpeedup 使用通用加速卡缩短任意内城队列剩余时间（减至 <= nowMs 立即结算完工）
*/
func (slgCityManager *SlgCityManager) HandleQueueSpeedup(playerActor *playeractor.PlayerActor, req *clientpb.SlgQueueSpeedupReq) {
	// 1. 校验加速卡道具配置（排除行军加速卡）并定位目标进行中队列
	player := playerActor.State.Player
	itemID := req.GetItemId()
	count := int64(req.GetCount())
	if count <= 0 {
		count = 1
	}
	itemCfg := config.Tables().TbItemConfig.Get(itemID)
	if itemCfg == nil || itemCfg.ItemType != 7 || itemCfg.EffectParam2 == 1 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_QUEUE_SPEEDUP_RESP, &clientpb.SlgQueueSpeedupResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_USABLE,
		})
		return
	}

	idx := -1
	for i := range player.Doc.SlgData.Queues {
		if player.Doc.SlgData.Queues[i].QueueID == req.GetQueueId() {
			idx = i
			break
		}
	}
	if idx < 0 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_QUEUE_SPEEDUP_RESP, &clientpb.SlgQueueSpeedupResp{
			Code: clientpb.ErrorCode_SLG_QUEUE_NOT_FOUND,
		})
		return
	}
	// 2. 扣除加速卡并扣减队列完工时间，若已到期则立即触发队列结算
	if !player.ConsumeItem(itemID, count) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_QUEUE_SPEEDUP_RESP, &clientpb.SlgQueueSpeedupResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}

	nowMs := clock.NowMillis()
	reduceMs := itemCfg.EffectParam1 * 1000 * count
	player.Doc.SlgData.Queues[idx].FinishTimeMs -= reduceMs
	finished := player.Doc.SlgData.Queues[idx].FinishTimeMs <= nowMs
	playerActor.State.Dirty = true
	if finished {
		slgCityManager.playerService.SettleFinishedQueues(playerActor, nowMs, true)
	}

	// 3. 回发加速结果与最新内城快照
	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_QUEUE_SPEEDUP_RESP, &clientpb.SlgQueueSpeedupResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		Finished: finished,
		City:     player.ToCitySnapshotProto(slgCityManager.isKvk()),
	})
}

/*
功能: HandleTechResearch 开始研究学院科技（经济线/军事线）
*/
func (slgCityManager *SlgCityManager) HandleTechResearch(playerActor *playeractor.PlayerActor, req *clientpb.SlgTechResearchReq) {
	// 1. 校验科技配置、等级上限、学院与前置科技条件及研究队列空闲状态
	player := playerActor.State.Player
	techID := req.GetTechId()
	cfg := config.Tables().TbSlgTechConfig.Get(techID)
	if cfg == nil || cfg.Category == 3 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TECH_RESEARCH_RESP, &clientpb.SlgTechResearchResp{
			Code: clientpb.ErrorCode_ERROR_CODE_CONFIG_NOT_FOUND,
		})
		return
	}
	curLv := player.Doc.SlgData.TechLevels[techID]
	if curLv >= cfg.MaxLevel {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TECH_RESEARCH_RESP, &clientpb.SlgTechResearchResp{
			Code: clientpb.ErrorCode_SLG_TECH_MAX_LEVEL,
		})
		return
	}
	academyLv := player.Doc.SlgData.Buildings[10]
	if academyLv < cfg.ReqAcademyLevel {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TECH_RESEARCH_RESP, &clientpb.SlgTechResearchResp{
			Code: clientpb.ErrorCode_SLG_TECH_PREREQ_NOT_MET,
		})
		return
	}
	if cfg.PreTechId > 0 && player.Doc.SlgData.TechLevels[cfg.PreTechId] <= 0 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TECH_RESEARCH_RESP, &clientpb.SlgTechResearchResp{
			Code: clientpb.ErrorCode_SLG_TECH_PREREQ_NOT_MET,
		})
		return
	}
	for _, q := range player.Doc.SlgData.Queues {
		if q.QueueType == 2 {
			slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TECH_RESEARCH_RESP, &clientpb.SlgTechResearchResp{
				Code: clientpb.ErrorCode_SLG_QUEUE_BUSY,
			})
			return
		}
	}

	// 2. 按目标等级倍率扣除研究资源
	nextLv := curLv + 1
	mult := int64(nextLv)
	if !player.ConsumeResources(cfg.BaseFood*mult, cfg.BaseWood*mult, cfg.BaseStone*mult, cfg.BaseGold*mult) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TECH_RESEARCH_RESP, &clientpb.SlgTechResearchResp{
			Code: clientpb.ErrorCode_SLG_RES_NOT_ENOUGH,
		})
		return
	}

	// 3. 创建科技研究队列写入档案并回发客户端
	nowMs := clock.NowMillis()
	durSec := int64(cfg.BaseResearchSec) * mult
	if durSec <= 0 {
		durSec = 15
	}
	q := dbplayer.SlgQueue{
		QueueID:      playermgr.FormatQueueID(2, techID, nowMs),
		QueueType:    define.SlgQueueTypeTech,
		TargetID:     techID,
		TargetLevel:  nextLv,
		StartTimeMs:  nowMs,
		FinishTimeMs: nowMs + durSec*1000,
		MaxHelpCount: 10,
	}
	player.Doc.SlgData.Queues = append(player.Doc.SlgData.Queues, q)
	playerActor.State.Dirty = true

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TECH_RESEARCH_RESP, &clientpb.SlgTechResearchResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Queue: slgCityManager.slgCityProtoManager.ToQueueProto(q),
		City:  player.ToCitySnapshotProto(slgCityManager.isKvk()),
	})
}

/*
功能: HandleTrainTroop 四大兵营训练 T1~T4 士兵（步/骑/弓/法各兵营独立队列）
*/
func (slgCityManager *SlgCityManager) HandleTrainTroop(playerActor *playeractor.PlayerActor, req *clientpb.SlgTrainTroopReq) {
	// 1. 校验造兵数量范围、兵种配置、解锁科技前置及同兵营队列互斥
	player := playerActor.State.Player
	unitID := req.GetUnitId()
	count := req.GetCount()
	if count <= 0 || count > 50000 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TRAIN_TROOP_RESP, &clientpb.SlgTrainTroopResp{
			Code: clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM,
		})
		return
	}
	uCfg := config.Tables().TbSlgUnitConfig.Get(unitID)
	if uCfg == nil {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TRAIN_TROOP_RESP, &clientpb.SlgTrainTroopResp{
			Code: clientpb.ErrorCode_ERROR_CODE_CONFIG_NOT_FOUND,
		})
		return
	}
	if uCfg.ReqTechId > 0 && player.Doc.SlgData.TechLevels[uCfg.ReqTechId] <= 0 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TRAIN_TROOP_RESP, &clientpb.SlgTrainTroopResp{
			Code: clientpb.ErrorCode_SLG_UNIT_LOCKED,
		})
		return
	}
	for _, q := range player.Doc.SlgData.Queues {
		if q.QueueType == 3 && q.TargetID/10 == unitID/10 {
			slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TRAIN_TROOP_RESP, &clientpb.SlgTrainTroopResp{
				Code: clientpb.ErrorCode_SLG_QUEUE_BUSY,
			})
			return
		}
	}

	// 2. 扣除训练所需资源并计算训练耗时
	c64 := int64(count)
	if !player.ConsumeResources(int64(uCfg.CostFood)*c64, int64(uCfg.CostWood)*c64, int64(uCfg.CostStone)*c64, int64(uCfg.CostGold)*c64) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TRAIN_TROOP_RESP, &clientpb.SlgTrainTroopResp{
			Code: clientpb.ErrorCode_SLG_RES_NOT_ENOUGH,
		})
		return
	}

	// 3. 创建造兵队列写入档案并回发客户端
	nowMs := clock.NowMillis()
	durSec := int64(math.Ceil(float64(count)/10.0)) * int64(uCfg.TrainSecPerTen)
	if durSec < 5 {
		durSec = 5
	}
	q := dbplayer.SlgQueue{
		QueueID:      playermgr.FormatQueueID(3, unitID, nowMs),
		QueueType:    define.SlgQueueTypeTrain,
		TargetID:     unitID,
		TargetLevel:  count,
		StartTimeMs:  nowMs,
		FinishTimeMs: nowMs + durSec*1000,
		MaxHelpCount: 10,
	}
	player.Doc.SlgData.Queues = append(player.Doc.SlgData.Queues, q)
	playerActor.State.Dirty = true

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_TRAIN_TROOP_RESP, &clientpb.SlgTrainTroopResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Queue: slgCityManager.slgCityProtoManager.ToQueueProto(q),
		City:  player.ToCitySnapshotProto(slgCityManager.isKvk()),
	})
}

/*
功能: HandleHealWounded 医院治疗重伤兵（支持指定兵种或一键全治，消耗造价 30% 资源）
*/
func (slgCityManager *SlgCityManager) HandleHealWounded(playerActor *playeractor.PlayerActor, req *clientpb.SlgHealWoundedReq) {
	// 1. 校验医院治疗队列空闲并汇总本次待治疗重伤兵清单
	player := playerActor.State.Player
	for _, q := range player.Doc.SlgData.Queues {
		if q.QueueType == 4 {
			slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HEAL_WOUNDED_RESP, &clientpb.SlgHealWoundedResp{
				Code: clientpb.ErrorCode_SLG_QUEUE_BUSY,
			})
			return
		}
	}

	toHeal := make(map[int32]int32)
	if len(req.GetUnitId_2CountMap()) == 0 {
		for uID, cnt := range player.Doc.SlgData.WoundedTroops {
			if cnt > 0 {
				toHeal[uID] = cnt
			}
		}
	} else {
		for uID, cnt := range req.GetUnitId_2CountMap() {
			avail := player.Doc.SlgData.WoundedTroops[uID]
			if cnt > 0 && avail > 0 {
				if cnt > avail {
					cnt = avail
				}
				toHeal[uID] = cnt
			}
		}
	}
	if len(toHeal) == 0 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HEAL_WOUNDED_RESP, &clientpb.SlgHealWoundedResp{
			Code: clientpb.ErrorCode_SLG_NO_WOUNDED_TROOPS,
		})
		return
	}

	// 2. 按造价 30% 计算并扣除治疗资源，同时从医院伤兵池划出待治兵力
	var food, wood, stone, gold int64
	var totalHeal int32
	for uID, cnt := range toHeal {
		totalHeal += cnt
		if uCfg := config.Tables().TbSlgUnitConfig.Get(uID); uCfg != nil {
			c64 := int64(cnt)
			food += int64(uCfg.CostFood) * c64 * 30 / 100
			wood += int64(uCfg.CostWood) * c64 * 30 / 100
			stone += int64(uCfg.CostStone) * c64 * 30 / 100
			gold += int64(uCfg.CostGold) * c64 * 30 / 100
		}
	}
	if !player.ConsumeResources(food, wood, stone, gold) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HEAL_WOUNDED_RESP, &clientpb.SlgHealWoundedResp{
			Code: clientpb.ErrorCode_SLG_RES_NOT_ENOUGH,
		})
		return
	}
	for uID, cnt := range toHeal {
		player.Doc.SlgData.WoundedTroops[uID] -= cnt
		if player.Doc.SlgData.WoundedTroops[uID] <= 0 {
			delete(player.Doc.SlgData.WoundedTroops, uID)
		}
	}

	// 3. 生成治疗队列写入档案并回发客户端
	nowMs := clock.NowMillis()
	durSec := int64(math.Max(5, float64(totalHeal)/20.0))
	q := dbplayer.SlgQueue{
		QueueID:      playermgr.FormatQueueID(4, 0, nowMs),
		QueueType:    define.SlgQueueTypeHeal,
		TargetID:     0,
		TargetLevel:  totalHeal,
		HealTroops:   toHeal,
		StartTimeMs:  nowMs,
		FinishTimeMs: nowMs + durSec*1000,
		MaxHelpCount: 10,
	}
	player.Doc.SlgData.Queues = append(player.Doc.SlgData.Queues, q)
	playerActor.State.Dirty = true

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HEAL_WOUNDED_RESP, &clientpb.SlgHealWoundedResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Queue: slgCityManager.slgCityProtoManager.ToQueueProto(q),
		City:  player.ToCitySnapshotProto(slgCityManager.isKvk()),
	})
}

/*
功能: HandleHeroRecruit 消耗传说英雄信物招募新奇幻英雄（8 名英雄任选解锁）
*/
func (slgCityManager *SlgCityManager) HandleHeroRecruit(playerActor *playeractor.PlayerActor, req *clientpb.SlgHeroRecruitReq) {
	// 1. 校验英雄配置、未重复拥有状态并扣除传说英雄信物
	player := playerActor.State.Player
	heroID := req.GetHeroId()
	if config.Tables().TbSlgHeroConfig.Get(heroID) == nil {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_RECRUIT_RESP, &clientpb.SlgHeroRecruitResp{
			Code: clientpb.ErrorCode_ERROR_CODE_CONFIG_NOT_FOUND,
		})
		return
	}
	if _, owned := player.Doc.SlgData.Heroes[heroID]; owned {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_RECRUIT_RESP, &clientpb.SlgHeroRecruitResp{
			Code: clientpb.ErrorCode_SLG_HERO_ALREADY_OWNED,
		})
		return
	}
	if !player.ConsumeItem(50502, 1) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_RECRUIT_RESP, &clientpb.SlgHeroRecruitResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}

	// 2. 创建初始 1 级 1 星英雄写入档案、同步战力并回发英雄与属性面板
	hero := &dbplayer.SlgHero{HeroID: heroID, Level: 1, Star: 1, ActiveSkillLv: 1, PassiveSkillLv: 1}
	player.Doc.SlgData.Heroes[heroID] = hero
	playerActor.State.Dirty = true
	slgCityManager.playerService.SyncPowerAndCityMeta(playerActor)

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_RECRUIT_RESP, &clientpb.SlgHeroRecruitResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Hero:  slgCityManager.slgCityProtoManager.ToHeroProto(hero),
		Attrs: player.AttrTable.ToAttrPanelProto(player.Doc.SlgData.Power, player.WarehouseProtectCap()),
	})
}

/*
功能: HandleHeroUpgrade 使用史诗英雄经验书升级英雄
*/
func (slgCityManager *SlgCityManager) HandleHeroUpgrade(playerActor *playeractor.PlayerActor, req *clientpb.SlgHeroUpgradeReq) {
	// 1. 校验目标英雄已拥有并扣除指定数量的英雄经验书
	player := playerActor.State.Player
	hero := player.Doc.SlgData.Heroes[req.GetHeroId()]
	if hero == nil {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_UPGRADE_RESP, &clientpb.SlgHeroUpgradeResp{
			Code: clientpb.ErrorCode_SLG_HERO_NOT_OWNED,
		})
		return
	}
	bookCount := req.GetBookCount()
	if bookCount <= 0 {
		bookCount = 1
	}
	if !player.ConsumeItem(50501, int64(bookCount)) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_UPGRADE_RESP, &clientpb.SlgHeroUpgradeResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}
	// 2. 累加经验并按阶梯升级至上限 60 级，同步战力后回发响应
	hero.Exp += bookCount * 500
	for hero.Level < 60 {
		need := hero.Level * 300
		if hero.Exp < need {
			break
		}
		hero.Exp -= need
		hero.Level++
	}
	playerActor.State.Dirty = true
	slgCityManager.playerService.SyncPowerAndCityMeta(playerActor)

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_UPGRADE_RESP, &clientpb.SlgHeroUpgradeResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Hero:  slgCityManager.slgCityProtoManager.ToHeroProto(hero),
		Attrs: player.AttrTable.ToAttrPanelProto(player.Doc.SlgData.Power, player.WarehouseProtectCap()),
	})
}

/*
功能: HandleHeroStarUp 英雄消耗信物升星（未拥有时自动招募，已拥有则升星至最高 5 星）
*/
func (slgCityManager *SlgCityManager) HandleHeroStarUp(playerActor *playeractor.PlayerActor, req *clientpb.SlgHeroStarUpReq) {
	// 1. 校验英雄配置存在性
	player := playerActor.State.Player
	heroID := req.GetHeroId()
	if config.Tables().TbSlgHeroConfig.Get(heroID) == nil {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_STAR_UP_RESP, &clientpb.SlgHeroStarUpResp{
			Code: clientpb.ErrorCode_ERROR_CODE_CONFIG_NOT_FOUND,
		})
		return
	}
	// 2. 未拥有时扣 1 信物直接解锁招募，已拥有时校验 5 星上限并按当前星级消耗信物升星
	hero := player.Doc.SlgData.Heroes[heroID]
	if hero == nil {
		if !player.ConsumeItem(50502, 1) {
			slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_STAR_UP_RESP, &clientpb.SlgHeroStarUpResp{
				Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
			})
			return
		}
		hero = &dbplayer.SlgHero{HeroID: heroID, Level: 1, Star: 1, ActiveSkillLv: 1, PassiveSkillLv: 1}
		player.Doc.SlgData.Heroes[heroID] = hero
	} else {
		if hero.Star >= 5 {
			slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_STAR_UP_RESP, &clientpb.SlgHeroStarUpResp{
				Code: clientpb.ErrorCode_SLG_HERO_MAX_STAR,
			})
			return
		}
		cost := int64(hero.Star)
		if !player.ConsumeItem(50502, cost) {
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
		Attrs: player.AttrTable.ToAttrPanelProto(player.Doc.SlgData.Power, player.WarehouseProtectCap()),
	})
}

/*
功能: HandleHeroSkillUp 升级英雄主动/被动技能等级（上限 5 级）
*/
func (slgCityManager *SlgCityManager) HandleHeroSkillUp(playerActor *playeractor.PlayerActor, req *clientpb.SlgHeroSkillUpReq) {
	// 1. 校验目标英雄已拥有及对应技能槽位（主动/被动）未达 5 级上限
	player := playerActor.State.Player
	hero := player.Doc.SlgData.Heroes[req.GetHeroId()]
	if hero == nil {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_SKILL_UP_RESP, &clientpb.SlgHeroSkillUpResp{
			Code: clientpb.ErrorCode_SLG_HERO_NOT_OWNED,
		})
		return
	}
	slot := req.GetSkillSlot()
	var curLv int32
	if slot == 2 {
		curLv = hero.PassiveSkillLv
	} else {
		slot = 1
		curLv = hero.ActiveSkillLv
	}
	if curLv >= 5 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_SKILL_UP_RESP, &clientpb.SlgHeroSkillUpResp{
			Code: clientpb.ErrorCode_SLG_HERO_MAX_SKILL,
		})
		return
	}
	// 2. 扣除信物并提升对应技能等级，同步战力后回发响应
	if !player.ConsumeItem(50502, 1) {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_SKILL_UP_RESP, &clientpb.SlgHeroSkillUpResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}
	if slot == 2 {
		hero.PassiveSkillLv++
	} else {
		hero.ActiveSkillLv++
	}
	playerActor.State.Dirty = true
	slgCityManager.playerService.SyncPowerAndCityMeta(playerActor)

	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_HERO_SKILL_UP_RESP, &clientpb.SlgHeroSkillUpResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Hero:  slgCityManager.slgCityProtoManager.ToHeroProto(hero),
		Attrs: player.AttrTable.ToAttrPanelProto(player.Doc.SlgData.Power, player.WarehouseProtectCap()),
	})
}

/*
功能: HandleFormationSave 保存英雄带兵预设编队（槽位 1~5）
*/
func (slgCityManager *SlgCityManager) HandleFormationSave(playerActor *playeractor.PlayerActor, req *clientpb.SlgFormationSaveReq) {
	// 1. 校验预设槽位范围（1~5）并规范编队名称与有效兵种配比
	player := playerActor.State.Player
	in := req.GetPreset()
	if in == nil || in.GetSlotIndex() < 1 || in.GetSlotIndex() > 5 {
		slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_FORMATION_SAVE_RESP, &clientpb.SlgFormationSaveResp{
			Code: clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM,
		})
		return
	}
	name := in.GetName()
	if name == "" {
		name = fmt.Sprintf("编队 %d", in.GetSlotIndex())
	}
	units := make(map[int32]int32, len(in.GetUnitId_2CountMap()))
	for k, v := range in.GetUnitId_2CountMap() {
		if v > 0 {
			units[k] = v
		}
	}
	saved := dbplayer.SlgFormationPreset{
		SlotIndex: in.GetSlotIndex(),
		Name:      name,
		HeroIDs:   append([]int32(nil), in.GetHeroIds()...),
		Units:     units,
	}

	// 2. 按槽位覆盖或追加预设编队并标记脏数据
	replaced := false
	for i := range player.Doc.SlgData.Presets {
		if player.Doc.SlgData.Presets[i].SlotIndex == saved.SlotIndex {
			player.Doc.SlgData.Presets[i] = saved
			replaced = true
			break
		}
	}
	if !replaced {
		player.Doc.SlgData.Presets = append(player.Doc.SlgData.Presets, saved)
	}
	playerActor.State.Dirty = true

	// 3. 组装全量预设编队视图并回发客户端
	presetsProto := make([]*clientpb.SlgFormationPreset, 0, len(player.Doc.SlgData.Presets))
	for _, p := range player.Doc.SlgData.Presets {
		presetsProto = append(presetsProto, &clientpb.SlgFormationPreset{
			SlotIndex:        p.SlotIndex,
			Name:             p.Name,
			HeroIds:          append([]int32(nil), p.HeroIDs...),
			UnitId_2CountMap: p.Units,
		})
	}
	slgCityManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_FORMATION_SAVE_RESP, &clientpb.SlgFormationSaveResp{
		Code:    clientpb.ErrorCode_ERROR_CODE_OK,
		Presets: presetsProto,
	})
}
