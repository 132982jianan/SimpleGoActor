package model

import (
	"fmt"
	"sort"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	dbplayer "simplegoactor/server/common/db/player"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/xls"
)

const (
	ItemFood  int32 = 1001 //基础资源道具 ID：粮食
	ItemWood  int32 = 1002 //基础资源道具 ID：木材
	ItemStone int32 = 1003 //基础资源道具 ID：石料
	ItemGold  int32 = 1004 //基础资源道具 ID：金币
)

/*
玩家内存业务领域模型（封装 DbPlayer + SlgAttrTable，严格由 PlayerActor 串行独占访问）
*/
type PlayerModel struct {
	Doc       *db.DbPlayer  //玩家持久化主档 BSON 文档指针
	AttrTable *SlgAttrTable //玩家全局分层汇总属性表（基值+科技+联盟+英雄）
}

/*
功能: NewDefaultPlayerModel 为首次进入该服的新领主构建完整 SLG 初始档案
*/
func NewDefaultPlayerModel(playerID int64, account string, nickname string, homeSectorID int32, currentServerID int32) *PlayerModel {
	nowMillis := clock.NowMillis()
	globalConfig := config.Global()
	if nickname == "" {
		nickname = fmt.Sprintf("领主_%d", playerID%10000)
	}

	buildings := make(map[int32]int32, 14)
	collectAt := make(map[int32]int64, 4)
	for buildingType := int32(1); buildingType <= 14; buildingType++ {
		buildings[buildingType] = 1
		if buildingType >= 2 && buildingType <= 5 {
			collectAt[buildingType] = nowMillis
		}
	}

	// 初始赠送 2 名核心奇幻英雄：亚瑟（步兵圣盾）+ 伊格尼斯（法师AoE）
	heroes := map[int32]*dbplayer.SlgHero{
		1001: {HeroID: 1001, Level: 1, Exp: 0, Star: 1, ActiveSkillLv: 1, PassiveSkillLv: 1},
		1002: {HeroID: 1002, Level: 1, Exp: 0, Star: 1, ActiveSkillLv: 1, PassiveSkillLv: 1},
	}

	// 初始四资源 + 实用新手加速/迁城/护盾/移民令/跨服令/英雄经验书与信物
	items := map[int32]int64{
		ItemFood:  globalConfig.SlgInitFood,
		ItemWood:  globalConfig.SlgInitWood,
		ItemStone: globalConfig.SlgInitStone,
		ItemGold:  globalConfig.SlgInitGold,
		50001:     10, // 5m 通用加速
		50002:     5,  // 15m 通用加速
		50003:     2,  // 60m 通用加速
		50011:     5,  // 行军加速卷轴
		50101:     2,  // 8h 护盾
		50201:     2,  // 随机迁城令
		50202:     2,  // 定点迁城令
		50203:     1,  // 新手迁城令
		50301:     5,  // 体力药水
		50401:     2,  // 移民令（方便直接验收 1服<->2服 永久迁服）
		50402:     2,  // 跨服传送令（方便直接验收 KvK）
		50501:     10, // 史诗英雄经验书
		50502:     10, // 传说英雄信物
		50601:     2,  // 粮食箱
		50602:     2,  // 木材箱
	}

	// 初始四兵种 T1 部队，创角即可立刻出征打野/采集/PvP
	idleTroops := map[int32]int32{
		11: 1500, // 民兵长矛手
		21: 1000, // 轻装斥候骑
		31: 1000, // 猎手短弓手
		41: 1000, // 学徒秘法师
	}

	presets := []dbplayer.SlgFormationPreset{
		{
			SlotIndex: 1,
			Name:      "先锋主力",
			HeroIDs:   []int32{1001, 1002},
			Units:     map[int32]int32{11: 800, 31: 600, 41: 600},
		},
	}

	playerDoc := &db.DbPlayer{
		PlayerID:        playerID,
		Account:         account,
		Nickname:        nickname,
		HomeSectorID:    homeSectorID,
		CurrentServerID: currentServerID,
		Items:           items,
		SlgData: dbplayer.SlgPlayerData{
			Buildings:          buildings,
			BuildingCollectAt:  collectAt,
			Queues:             []dbplayer.SlgQueue{},
			TechLevels:         map[int32]int32{},
			IdleTroops:         idleTroops,
			WoundedTroops:      map[int32]int32{},
			Heroes:             heroes,
			Presets:            presets,
			Bookmarks:          []dbplayer.SlgBookmark{},
			Stamina:            globalConfig.SlgStaminaMax,
			StaminaUpdatedAtMs: nowMillis,
			WallHP:             10000,
			MaxWallHP:          10000,
			AllianceTechLevels: map[int32]int32{},
		},
		CreatedAt: nowMillis,
		UpdatedAt: nowMillis,
	}

	playerModel := &PlayerModel{Doc: playerDoc, AttrTable: NewSlgAttrTable()}
	playerModel.RecalcAllAttrs()
	return playerModel
}

/*
功能: WrapPlayerDoc 将持久化 DbPlayer 包装为内存 PlayerModel 并重建 SlgAttrTable
*/
func WrapPlayerDoc(playerDoc *db.DbPlayer) *PlayerModel {
	if playerDoc.Items == nil {
		playerDoc.Items = make(map[int32]int64)
	}
	if playerDoc.SlgData.Buildings == nil {
		playerDoc.SlgData.Buildings = make(map[int32]int32)
	}
	if playerDoc.SlgData.BuildingCollectAt == nil {
		playerDoc.SlgData.BuildingCollectAt = make(map[int32]int64)
	}
	if playerDoc.SlgData.TechLevels == nil {
		playerDoc.SlgData.TechLevels = make(map[int32]int32)
	}
	if playerDoc.SlgData.IdleTroops == nil {
		playerDoc.SlgData.IdleTroops = make(map[int32]int32)
	}
	if playerDoc.SlgData.WoundedTroops == nil {
		playerDoc.SlgData.WoundedTroops = make(map[int32]int32)
	}
	if playerDoc.SlgData.Heroes == nil {
		playerDoc.SlgData.Heroes = make(map[int32]*dbplayer.SlgHero)
	}
	if playerDoc.SlgData.AllianceTechLevels == nil {
		playerDoc.SlgData.AllianceTechLevels = make(map[int32]int32)
	}
	playerModel := &PlayerModel{Doc: playerDoc, AttrTable: NewSlgAttrTable()}
	playerModel.RecalcAllAttrs()
	return playerModel
}

/*
功能: BuildingCfg 查找指定建筑类型与等级的 Luban 配置
*/
func BuildingCfg(buildingType int32, level int32) *xls.SlgBuildingConfig {
	return config.Tables().TbSlgBuildingConfig.Get(buildingType*100 + level)
}

/*
功能: CastleLevel 返回主城大厅当前等级
*/
func (playerModel *PlayerModel) CastleLevel() int32 {
	level := playerModel.Doc.SlgData.Buildings[1]
	if level <= 0 {
		return 1
	}
	return level
}

/*
功能: ActiveCityCoords ActiveCityObjID 返回玩家在当前所在服的有效主城实体 ID 与坐标
*/
func (playerModel *PlayerModel) ActiveCityCoords(isKvkServer bool) (int64, int32, int32) {
	if isKvkServer {
		return playerModel.Doc.CrossCityObjID, playerModel.Doc.CrossCityX, playerModel.Doc.CrossCityY
	}
	return playerModel.Doc.SlgCityObjID, playerModel.Doc.SlgCityX, playerModel.Doc.SlgCityY
}

/*
功能: ItemCount 查询指定道具或资源数量
*/
func (playerModel *PlayerModel) ItemCount(itemID int32) int64 {
	return playerModel.Doc.Items[itemID]
}

/*
功能: AddItem 增加指定道具或资源数量
*/
func (playerModel *PlayerModel) AddItem(itemID int32, delta int64) int64 {
	if delta == 0 {
		return playerModel.Doc.Items[itemID]
	}
	nextCount := playerModel.Doc.Items[itemID] + delta
	if nextCount < 0 {
		nextCount = 0
	}
	if nextCount == 0 {
		delete(playerModel.Doc.Items, itemID)
	} else {
		playerModel.Doc.Items[itemID] = nextCount
	}
	return nextCount
}

/*
功能: ConsumeItem 原子扣减道具或资源，不足返回 false
*/
func (playerModel *PlayerModel) ConsumeItem(itemID int32, count int64) bool {
	if count <= 0 {
		return true
	}
	if playerModel.Doc.Items[itemID] < count {
		return false
	}
	playerModel.AddItem(itemID, -count)
	return true
}

/*
功能: HasResources 校验四资源是否充足
*/
func (playerModel *PlayerModel) HasResources(food, wood, stone, gold int64) bool {
	return playerModel.ItemCount(ItemFood) >= food &&
		playerModel.ItemCount(ItemWood) >= wood &&
		playerModel.ItemCount(ItemStone) >= stone &&
		playerModel.ItemCount(ItemGold) >= gold
}

/*
功能: ConsumeResources 原子扣除四资源
*/
func (playerModel *PlayerModel) ConsumeResources(food, wood, stone, gold int64) bool {
	if !playerModel.HasResources(food, wood, stone, gold) {
		return false
	}
	playerModel.AddItem(ItemFood, -food)
	playerModel.AddItem(ItemWood, -wood)
	playerModel.AddItem(ItemStone, -stone)
	playerModel.AddItem(ItemGold, -gold)
	return true
}

/*
功能: RefreshStamina 按 GameClock 恢复行军体力
*/
func (playerModel *PlayerModel) RefreshStamina(nowMillis int64) {
	globalConfig := config.Global()
	maxStamina := globalConfig.SlgStaminaMax
	if maxStamina <= 0 {
		maxStamina = 200
	}
	recoverSeconds := int64(globalConfig.SlgStaminaRecoverSec)
	if recoverSeconds <= 0 {
		recoverSeconds = 180
	}
	if playerModel.Doc.SlgData.Stamina >= maxStamina {
		playerModel.Doc.SlgData.StaminaUpdatedAtMs = nowMillis
		return
	}
	if playerModel.Doc.SlgData.StaminaUpdatedAtMs <= 0 {
		playerModel.Doc.SlgData.StaminaUpdatedAtMs = nowMillis
		return
	}
	elapsedMillis := nowMillis - playerModel.Doc.SlgData.StaminaUpdatedAtMs
	if elapsedMillis <= 0 {
		return
	}
	gainedStamina := int32(elapsedMillis / (recoverSeconds * 1000))
	if gainedStamina > 0 {
		playerModel.Doc.SlgData.Stamina += gainedStamina
		if playerModel.Doc.SlgData.Stamina > maxStamina {
			playerModel.Doc.SlgData.Stamina = maxStamina
		}
		playerModel.Doc.SlgData.StaminaUpdatedAtMs += int64(gainedStamina) * recoverSeconds * 1000
	}
}

/*
功能: PendingResourceForBuilding 计算指定资源建筑离线累计产出（上限 12 小时）
*/
func (playerModel *PlayerModel) PendingResourceForBuilding(buildingType int32, nowMillis int64) int64 {
	if buildingType < 2 || buildingType > 5 {
		return 0
	}
	level := playerModel.Doc.SlgData.Buildings[buildingType]
	if level <= 0 {
		return 0
	}
	buildingConfig := BuildingCfg(buildingType, level)
	if buildingConfig == nil || buildingConfig.AttrValue <= 0 {
		return 0
	}
	lastCollectAtMillis := playerModel.Doc.SlgData.BuildingCollectAt[buildingType]
	if lastCollectAtMillis <= 0 {
		playerModel.Doc.SlgData.BuildingCollectAt[buildingType] = nowMillis
		return 0
	}
	elapsedMillis := nowMillis - lastCollectAtMillis
	if elapsedMillis <= 0 {
		return 0
	}
	const maxOfflineMillis = 12 * 3600 * 1000
	if elapsedMillis > maxOfflineMillis {
		elapsedMillis = maxOfflineMillis
	}
	hourlyProduction := float64(buildingConfig.AttrValue)
	return int64(hourlyProduction * float64(elapsedMillis) / float64(3600*1000))
}

/*
功能: HeroLeadCapacity 计算单名英雄的统帅带兵上限
*/
func HeroLeadCapacity(hero *dbplayer.SlgHero) int32 {
	heroConfig := config.Tables().TbSlgHeroConfig.Get(hero.HeroID)
	if heroConfig == nil {
		return 2000
	}
	return heroConfig.BaseLeadCap + (hero.Level-1)*heroConfig.LeadCapPerLv + (hero.Star-1)*heroConfig.LeadCapPerStar
}

/*
功能: WarehouseProtectCap 返回仓库资源保护上限
*/
func (playerModel *PlayerModel) WarehouseProtectCap() int64 {
	level := playerModel.Doc.SlgData.Buildings[12]
	if level <= 0 {
		level = 1
	}
	buildingConfig := BuildingCfg(12, level)
	if buildingConfig == nil || buildingConfig.ProtectCap <= 0 {
		return 20000
	}
	return buildingConfig.ProtectCap
}

/*
功能: RecalcAllAttrs 重算全部 6 大来源属性与 SLG 综合战力（零残留）
*/
func (playerModel *PlayerModel) RecalcAllAttrs() int64 {
	playerModel.AttrTable = NewSlgAttrTable()
	var totalPower int64

	// 1. 内城建筑来源
	for buildingType, level := range playerModel.Doc.SlgData.Buildings {
		buildingConfig := BuildingCfg(buildingType, level)
		if buildingConfig == nil {
			continue
		}
		totalPower += int64(buildingConfig.Power)
		if buildingConfig.AttrType > 0 && buildingConfig.AttrValue != 0 {
			playerModel.AttrTable.SetSource(AttrSourceBuilding, fmt.Sprintf("b:%d", buildingType), map[int32]int64{
				int32(buildingConfig.AttrType): buildingConfig.AttrValue,
			})
		}
		if buildingType == 13 && buildingConfig.WallHp > 0 {
			playerModel.Doc.SlgData.MaxWallHP = buildingConfig.WallHp
			if playerModel.Doc.SlgData.WallHP <= 0 || playerModel.Doc.SlgData.WallHP > buildingConfig.WallHp {
				playerModel.Doc.SlgData.WallHP = buildingConfig.WallHp
			}
		}
	}

	// 2. 学院科技来源
	for techID, level := range playerModel.Doc.SlgData.TechLevels {
		if level <= 0 {
			continue
		}
		techConfig := config.Tables().TbSlgTechConfig.Get(techID)
		if techConfig == nil {
			continue
		}
		totalPower += techConfig.PowerPerLv * int64(level)
		if techConfig.AttrType > 0 && techConfig.AttrValuePerLv != 0 {
			playerModel.AttrTable.SetSource(AttrSourceTech, fmt.Sprintf("t:%d", techID), map[int32]int64{
				int32(techConfig.AttrType): techConfig.AttrValuePerLv * int64(level),
			})
		}
	}

	// 3. 奇幻英雄来源
	for heroID, hero := range playerModel.Doc.SlgData.Heroes {
		heroConfig := config.Tables().TbSlgHeroConfig.Get(heroID)
		if heroConfig == nil {
			continue
		}
		heroPower := int64(800 + hero.Level*120 + hero.Star*500 + (hero.ActiveSkillLv+hero.PassiveSkillLv)*180)
		totalPower += heroPower
		playerModel.AttrTable.SetSource(AttrSourceHero, fmt.Sprintf("h:%d", heroID), map[int32]int64{
			1: int64(heroConfig.BaseAtk + (hero.Level-1)*6 + (hero.Star-1)*18),
			2: int64(heroConfig.BaseDef + (hero.Level-1)*5 + (hero.Star-1)*15),
			3: int64(heroConfig.BaseHp + (hero.Level-1)*8 + (hero.Star-1)*20),
		})
	}

	// 4. 联盟科技来源
	playerModel.RecalcAllianceTechAttrs()

	// 5. 兵力战力（主城空闲兵力）
	for unitID, count := range playerModel.Doc.SlgData.IdleTroops {
		if count <= 0 {
			continue
		}
		unitConfig := config.Tables().TbSlgUnitConfig.Get(unitID)
		if unitConfig != nil {
			totalPower += int64(unitConfig.Power) * int64(count)
		}
	}

	playerModel.Doc.SlgData.Power = totalPower
	return totalPower
}

/*
功能: RecalcAllianceTechAttrs 精准增量替换联盟科技来源属性（退盟/升级时零残留）
*/
func (playerModel *PlayerModel) RecalcAllianceTechAttrs() {
	playerModel.AttrTable.ClearSourceType(AttrSourceAllianceTech)
	if playerModel.Doc.AllianceID <= 0 {
		return
	}
	for techID, level := range playerModel.Doc.SlgData.AllianceTechLevels {
		if level <= 0 {
			continue
		}
		techConfig := config.Tables().TbSlgTechConfig.Get(techID)
		if techConfig == nil || techConfig.AttrType <= 0 {
			continue
		}
		playerModel.AttrTable.SetSource(AttrSourceAllianceTech, fmt.Sprintf("at:%d", techID), map[int32]int64{
			int32(techConfig.AttrType): techConfig.AttrValuePerLv * int64(level),
		})
	}
}

/*
功能: ToBriefProto 构建客户端 PlayerBrief
*/
func (playerModel *PlayerModel) ToBriefProto() *clientpb.PlayerBrief {
	return &clientpb.PlayerBrief{
		PlayerId:        playerModel.Doc.PlayerID,
		Account:         playerModel.Doc.Account,
		Nickname:        playerModel.Doc.Nickname,
		HomeSectorId:    playerModel.Doc.HomeSectorID,
		CurrentServerId: playerModel.Doc.CurrentServerID,
		AllianceId:      playerModel.Doc.AllianceID,
		AllianceTag:     playerModel.Doc.AllianceTag,
		CastleLevel:     playerModel.CastleLevel(),
		Power:           playerModel.Doc.SlgData.Power,
	}
}

/*
功能: ToCitySnapshotProto 构建完整内城快照 Protobuf
*/
func (playerModel *PlayerModel) ToCitySnapshotProto(isKvkServer bool) *clientpb.SlgCitySnapshot {
	nowMillis := clock.NowMillis()
	playerModel.RefreshStamina(nowMillis)

	cityObjectID, cityX, cityY := playerModel.ActiveCityCoords(isKvkServer)

	buildings := make([]*clientpb.SlgBuildingInfo, 0, 14)
	for buildingType := int32(1); buildingType <= 14; buildingType++ {
		level := playerModel.Doc.SlgData.Buildings[buildingType]
		if level <= 0 {
			level = 1
		}
		buildings = append(buildings, &clientpb.SlgBuildingInfo{
			BuildingType:    buildingType,
			Level:           level,
			PendingResource: playerModel.PendingResourceForBuilding(buildingType, nowMillis),
		})
	}

	queues := make([]*clientpb.SlgQueueInfo, 0, len(playerModel.Doc.SlgData.Queues))
	for _, queue := range playerModel.Doc.SlgData.Queues {
		queues = append(queues, &clientpb.SlgQueueInfo{
			QueueId:       queue.QueueID,
			QueueType:     queue.QueueType,
			TargetId:      queue.TargetID,
			TargetLevel:   queue.TargetLevel,
			StartTimeMs:   queue.StartTimeMs,
			FinishTimeMs:  queue.FinishTimeMs,
			HelpCount:     queue.HelpCount,
			MaxHelpCount:  queue.MaxHelpCount,
			HelpRequested: queue.HelpRequested,
		})
	}

	heroIDs := make([]int32, 0, len(playerModel.Doc.SlgData.Heroes))
	for heroID := range playerModel.Doc.SlgData.Heroes {
		heroIDs = append(heroIDs, heroID)
	}
	sort.Slice(heroIDs, func(i, j int) bool { return heroIDs[i] < heroIDs[j] })
	heroes := make([]*clientpb.SlgHeroInfo, 0, len(heroIDs))
	for _, heroID := range heroIDs {
		hero := playerModel.Doc.SlgData.Heroes[heroID]
		heroes = append(heroes, &clientpb.SlgHeroInfo{
			HeroId:          hero.HeroID,
			Level:           hero.Level,
			Exp:             hero.Exp,
			Star:            hero.Star,
			ActiveSkillLv:   hero.ActiveSkillLv,
			PassiveSkillLv:  hero.PassiveSkillLv,
			LeadCapacity:    HeroLeadCapacity(hero),
			DeployedTroopId: hero.DeployedTroopID,
		})
	}

	presets := make([]*clientpb.SlgFormationPreset, 0, len(playerModel.Doc.SlgData.Presets))
	for _, preset := range playerModel.Doc.SlgData.Presets {
		unitsCopy := make(map[int32]int32, len(preset.Units))
		for unitID, count := range preset.Units {
			unitsCopy[unitID] = count
		}
		heroCopy := append([]int32(nil), preset.HeroIDs...)
		presets = append(presets, &clientpb.SlgFormationPreset{
			SlotIndex:        preset.SlotIndex,
			Name:             preset.Name,
			HeroIds:          heroCopy,
			UnitId_2CountMap: unitsCopy,
		})
	}

	techCopy := make(map[int32]int32, len(playerModel.Doc.SlgData.TechLevels))
	for techID, level := range playerModel.Doc.SlgData.TechLevels {
		techCopy[techID] = level
	}
	idleCopy := make(map[int32]int32, len(playerModel.Doc.SlgData.IdleTroops))
	for unitID, count := range playerModel.Doc.SlgData.IdleTroops {
		if count > 0 {
			idleCopy[unitID] = count
		}
	}
	woundedCopy := make(map[int32]int32, len(playerModel.Doc.SlgData.WoundedTroops))
	for unitID, count := range playerModel.Doc.SlgData.WoundedTroops {
		if count > 0 {
			woundedCopy[unitID] = count
		}
	}

	return &clientpb.SlgCitySnapshot{
		HomeSectorId:    playerModel.Doc.HomeSectorID,
		CurrentServerId: playerModel.Doc.CurrentServerID,
		CityObjId:       cityObjectID,
		CityX:           cityX,
		CityY:           cityY,
		Food:            playerModel.ItemCount(ItemFood),
		Wood:            playerModel.ItemCount(ItemWood),
		Stone:           playerModel.ItemCount(ItemStone),
		Gold:            playerModel.ItemCount(ItemGold),
		Stamina:         playerModel.Doc.SlgData.Stamina,
		MaxStamina:      config.Global().SlgStaminaMax,
		ShieldEndMs:     playerModel.Doc.SlgData.ShieldEndMs,
		WallHp:          playerModel.Doc.SlgData.WallHP,
		MaxWallHp:       playerModel.Doc.SlgData.MaxWallHP,
		BurnEndMs:       playerModel.Doc.SlgData.BurnEndMs,
		Buildings:       buildings,
		Queues:          queues,
		TechLevels:      techCopy,
		IdleTroops:      idleCopy,
		WoundedTroops:   woundedCopy,
		Heroes:          heroes,
		Presets:         presets,
		Attrs:           playerModel.AttrTable.ToAttrPanelProto(playerModel.Doc.SlgData.Power, playerModel.WarehouseProtectCap()),
		ServerTimeMs:    nowMillis,
	}
}
