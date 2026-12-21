package model

import (
	"fmt"
	"sort"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	playersub "simplegoactor/server/common/db/subdoc/player"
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
	nowMs := clock.NowMillis()
	globalCfg := config.Global()
	if nickname == "" {
		nickname = fmt.Sprintf("领主_%d", playerID%10000)
	}

	buildings := make(map[int32]int32, 14)
	collectAt := make(map[int32]int64, 4)
	for bType := int32(1); bType <= 14; bType++ {
		buildings[bType] = 1
		if bType >= 2 && bType <= 5 {
			collectAt[bType] = nowMs
		}
	}

	// 初始赠送 2 名核心奇幻英雄：亚瑟（步兵圣盾）+ 伊格尼斯（法师AoE）
	heroes := map[int32]*playersub.SlgHero{
		1001: {HeroID: 1001, Level: 1, Exp: 0, Star: 1, ActiveSkillLv: 1, PassiveSkillLv: 1},
		1002: {HeroID: 1002, Level: 1, Exp: 0, Star: 1, ActiveSkillLv: 1, PassiveSkillLv: 1},
	}

	// 初始四资源 + 实用新手加速/迁城/护盾/移民令/跨服令/英雄经验书与信物
	items := map[int32]int64{
		ItemFood:  globalCfg.SlgInitFood,
		ItemWood:  globalCfg.SlgInitWood,
		ItemStone: globalCfg.SlgInitStone,
		ItemGold:  globalCfg.SlgInitGold,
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

	presets := []playersub.SlgFormationPreset{
		{
			SlotIndex: 1,
			Name:      "先锋主力",
			HeroIDs:   []int32{1001, 1002},
			Units:     map[int32]int32{11: 800, 31: 600, 41: 600},
		},
	}

	doc := &db.DbPlayer{
		PlayerID:        playerID,
		Account:         account,
		Nickname:        nickname,
		HomeSectorID:    homeSectorID,
		CurrentServerID: currentServerID,
		Items:           items,
		SlgData: playersub.SlgPlayerData{
			Buildings:          buildings,
			BuildingCollectAt:  collectAt,
			Queues:             []playersub.SlgQueue{},
			TechLevels:         map[int32]int32{},
			IdleTroops:         idleTroops,
			WoundedTroops:      map[int32]int32{},
			Heroes:             heroes,
			Presets:            presets,
			Bookmarks:          []playersub.SlgBookmark{},
			Stamina:            globalCfg.SlgStaminaMax,
			StaminaUpdatedAtMs: nowMs,
			WallHP:             10000,
			MaxWallHP:          10000,
			AllianceTechLevels: map[int32]int32{},
		},
		CreatedAt: nowMs,
		UpdatedAt: nowMs,
	}

	player := &PlayerModel{Doc: doc, AttrTable: NewSlgAttrTable()}
	player.RecalcAllAttrs()
	return player
}

/*
功能: WrapPlayerDoc 将持久化 DbPlayer 包装为内存 PlayerModel 并重建 SlgAttrTable
*/
func WrapPlayerDoc(doc *db.DbPlayer) *PlayerModel {
	if doc.Items == nil {
		doc.Items = make(map[int32]int64)
	}
	if doc.SlgData.Buildings == nil {
		doc.SlgData.Buildings = make(map[int32]int32)
	}
	if doc.SlgData.BuildingCollectAt == nil {
		doc.SlgData.BuildingCollectAt = make(map[int32]int64)
	}
	if doc.SlgData.TechLevels == nil {
		doc.SlgData.TechLevels = make(map[int32]int32)
	}
	if doc.SlgData.IdleTroops == nil {
		doc.SlgData.IdleTroops = make(map[int32]int32)
	}
	if doc.SlgData.WoundedTroops == nil {
		doc.SlgData.WoundedTroops = make(map[int32]int32)
	}
	if doc.SlgData.Heroes == nil {
		doc.SlgData.Heroes = make(map[int32]*playersub.SlgHero)
	}
	if doc.SlgData.AllianceTechLevels == nil {
		doc.SlgData.AllianceTechLevels = make(map[int32]int32)
	}
	player := &PlayerModel{Doc: doc, AttrTable: NewSlgAttrTable()}
	player.RecalcAllAttrs()
	return player
}

/*
功能: BuildingCfg 查找指定建筑类型与等级的 Luban 配置
*/
func BuildingCfg(bType int32, level int32) *xls.SlgBuildingConfig {
	return config.Tables().TbSlgBuildingConfig.Get(bType*100 + level)
}

/*
功能: CastleLevel 返回主城大厅当前等级
*/
func (playerModel *PlayerModel) CastleLevel() int32 {
	lv := playerModel.Doc.SlgData.Buildings[1]
	if lv <= 0 {
		return 1
	}
	return lv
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
	next := playerModel.Doc.Items[itemID] + delta
	if next < 0 {
		next = 0
	}
	if next == 0 {
		delete(playerModel.Doc.Items, itemID)
	} else {
		playerModel.Doc.Items[itemID] = next
	}
	return next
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
func (playerModel *PlayerModel) RefreshStamina(nowMs int64) {
	globalCfg := config.Global()
	maxStamina := globalCfg.SlgStaminaMax
	if maxStamina <= 0 {
		maxStamina = 200
	}
	recoverSec := int64(globalCfg.SlgStaminaRecoverSec)
	if recoverSec <= 0 {
		recoverSec = 180
	}
	if playerModel.Doc.SlgData.Stamina >= maxStamina {
		playerModel.Doc.SlgData.StaminaUpdatedAtMs = nowMs
		return
	}
	if playerModel.Doc.SlgData.StaminaUpdatedAtMs <= 0 {
		playerModel.Doc.SlgData.StaminaUpdatedAtMs = nowMs
		return
	}
	elapsedMs := nowMs - playerModel.Doc.SlgData.StaminaUpdatedAtMs
	if elapsedMs <= 0 {
		return
	}
	gained := int32(elapsedMs / (recoverSec * 1000))
	if gained > 0 {
		playerModel.Doc.SlgData.Stamina += gained
		if playerModel.Doc.SlgData.Stamina > maxStamina {
			playerModel.Doc.SlgData.Stamina = maxStamina
		}
		playerModel.Doc.SlgData.StaminaUpdatedAtMs += int64(gained) * recoverSec * 1000
	}
}

/*
功能: PendingResourceForBuilding 计算指定资源建筑离线累计产出（上限 12 小时）
*/
func (playerModel *PlayerModel) PendingResourceForBuilding(bType int32, nowMs int64) int64 {
	if bType < 2 || bType > 5 {
		return 0
	}
	lv := playerModel.Doc.SlgData.Buildings[bType]
	if lv <= 0 {
		return 0
	}
	cfg := BuildingCfg(bType, lv)
	if cfg == nil || cfg.AttrValue <= 0 {
		return 0
	}
	lastAt := playerModel.Doc.SlgData.BuildingCollectAt[bType]
	if lastAt <= 0 {
		playerModel.Doc.SlgData.BuildingCollectAt[bType] = nowMs
		return 0
	}
	elapsedMs := nowMs - lastAt
	if elapsedMs <= 0 {
		return 0
	}
	const maxOfflineMs = 12 * 3600 * 1000
	if elapsedMs > maxOfflineMs {
		elapsedMs = maxOfflineMs
	}
	hourlyProd := float64(cfg.AttrValue)
	return int64(hourlyProd * float64(elapsedMs) / float64(3600*1000))
}

/*
功能: HeroLeadCapacity 计算单名英雄的统帅带兵上限
*/
func HeroLeadCapacity(hero *playersub.SlgHero) int32 {
	cfg := config.Tables().TbSlgHeroConfig.Get(hero.HeroID)
	if cfg == nil {
		return 2000
	}
	return cfg.BaseLeadCap + (hero.Level-1)*cfg.LeadCapPerLv + (hero.Star-1)*cfg.LeadCapPerStar
}

/*
功能: WarehouseProtectCap 返回仓库资源保护上限
*/
func (playerModel *PlayerModel) WarehouseProtectCap() int64 {
	lv := playerModel.Doc.SlgData.Buildings[12]
	if lv <= 0 {
		lv = 1
	}
	cfg := BuildingCfg(12, lv)
	if cfg == nil || cfg.ProtectCap <= 0 {
		return 20000
	}
	return cfg.ProtectCap
}

/*
功能: RecalcAllAttrs 重算全部 6 大来源属性与 SLG 综合战力（零残留）
*/
func (playerModel *PlayerModel) RecalcAllAttrs() int64 {
	playerModel.AttrTable = NewSlgAttrTable()
	var totalPower int64

	// 1. 内城建筑来源
	for bType, lv := range playerModel.Doc.SlgData.Buildings {
		cfg := BuildingCfg(bType, lv)
		if cfg == nil {
			continue
		}
		totalPower += int64(cfg.Power)
		if cfg.AttrType > 0 && cfg.AttrValue != 0 {
			playerModel.AttrTable.SetSource(AttrSourceBuilding, fmt.Sprintf("b:%d", bType), map[int32]int64{
				int32(cfg.AttrType): cfg.AttrValue,
			})
		}
		if bType == 13 && cfg.WallHp > 0 {
			playerModel.Doc.SlgData.MaxWallHP = cfg.WallHp
			if playerModel.Doc.SlgData.WallHP <= 0 || playerModel.Doc.SlgData.WallHP > cfg.WallHp {
				playerModel.Doc.SlgData.WallHP = cfg.WallHp
			}
		}
	}

	// 2. 学院科技来源
	for techID, lv := range playerModel.Doc.SlgData.TechLevels {
		if lv <= 0 {
			continue
		}
		cfg := config.Tables().TbSlgTechConfig.Get(techID)
		if cfg == nil {
			continue
		}
		totalPower += cfg.PowerPerLv * int64(lv)
		if cfg.AttrType > 0 && cfg.AttrValuePerLv != 0 {
			playerModel.AttrTable.SetSource(AttrSourceTech, fmt.Sprintf("t:%d", techID), map[int32]int64{
				int32(cfg.AttrType): cfg.AttrValuePerLv * int64(lv),
			})
		}
	}

	// 3. 奇幻英雄来源
	for heroID, hero := range playerModel.Doc.SlgData.Heroes {
		cfg := config.Tables().TbSlgHeroConfig.Get(heroID)
		if cfg == nil {
			continue
		}
		heroPower := int64(800 + hero.Level*120 + hero.Star*500 + (hero.ActiveSkillLv+hero.PassiveSkillLv)*180)
		totalPower += heroPower
		playerModel.AttrTable.SetSource(AttrSourceHero, fmt.Sprintf("h:%d", heroID), map[int32]int64{
			1: int64(cfg.BaseAtk + (hero.Level-1)*6 + (hero.Star-1)*18),
			2: int64(cfg.BaseDef + (hero.Level-1)*5 + (hero.Star-1)*15),
			3: int64(cfg.BaseHp + (hero.Level-1)*8 + (hero.Star-1)*20),
		})
	}

	// 4. 联盟科技来源
	playerModel.RecalcAllianceTechAttrs()

	// 5. 兵力战力（主城空闲兵力）
	for unitID, count := range playerModel.Doc.SlgData.IdleTroops {
		if count <= 0 {
			continue
		}
		uCfg := config.Tables().TbSlgUnitConfig.Get(unitID)
		if uCfg != nil {
			totalPower += int64(uCfg.Power) * int64(count)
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
	for techID, lv := range playerModel.Doc.SlgData.AllianceTechLevels {
		if lv <= 0 {
			continue
		}
		cfg := config.Tables().TbSlgTechConfig.Get(techID)
		if cfg == nil || cfg.AttrType <= 0 {
			continue
		}
		playerModel.AttrTable.SetSource(AttrSourceAllianceTech, fmt.Sprintf("at:%d", techID), map[int32]int64{
			int32(cfg.AttrType): cfg.AttrValuePerLv * int64(lv),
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
	nowMs := clock.NowMillis()
	playerModel.RefreshStamina(nowMs)

	cityObjID, cityX, cityY := playerModel.ActiveCityCoords(isKvkServer)

	buildings := make([]*clientpb.SlgBuildingInfo, 0, 14)
	for bType := int32(1); bType <= 14; bType++ {
		lv := playerModel.Doc.SlgData.Buildings[bType]
		if lv <= 0 {
			lv = 1
		}
		buildings = append(buildings, &clientpb.SlgBuildingInfo{
			BuildingType:    bType,
			Level:           lv,
			PendingResource: playerModel.PendingResourceForBuilding(bType, nowMs),
		})
	}

	queues := make([]*clientpb.SlgQueueInfo, 0, len(playerModel.Doc.SlgData.Queues))
	for _, q := range playerModel.Doc.SlgData.Queues {
		queues = append(queues, &clientpb.SlgQueueInfo{
			QueueId:       q.QueueID,
			QueueType:     q.QueueType,
			TargetId:      q.TargetID,
			TargetLevel:   q.TargetLevel,
			StartTimeMs:   q.StartTimeMs,
			FinishTimeMs:  q.FinishTimeMs,
			HelpCount:     q.HelpCount,
			MaxHelpCount:  q.MaxHelpCount,
			HelpRequested: q.HelpRequested,
		})
	}

	heroIDs := make([]int32, 0, len(playerModel.Doc.SlgData.Heroes))
	for id := range playerModel.Doc.SlgData.Heroes {
		heroIDs = append(heroIDs, id)
	}
	sort.Slice(heroIDs, func(i, j int) bool { return heroIDs[i] < heroIDs[j] })
	heroes := make([]*clientpb.SlgHeroInfo, 0, len(heroIDs))
	for _, id := range heroIDs {
		h := playerModel.Doc.SlgData.Heroes[id]
		heroes = append(heroes, &clientpb.SlgHeroInfo{
			HeroId:          h.HeroID,
			Level:           h.Level,
			Exp:             h.Exp,
			Star:            h.Star,
			ActiveSkillLv:   h.ActiveSkillLv,
			PassiveSkillLv:  h.PassiveSkillLv,
			LeadCapacity:    HeroLeadCapacity(h),
			DeployedTroopId: h.DeployedTroopID,
		})
	}

	presets := make([]*clientpb.SlgFormationPreset, 0, len(playerModel.Doc.SlgData.Presets))
	for _, p := range playerModel.Doc.SlgData.Presets {
		unitsCopy := make(map[int32]int32, len(p.Units))
		for k, v := range p.Units {
			unitsCopy[k] = v
		}
		heroCopy := append([]int32(nil), p.HeroIDs...)
		presets = append(presets, &clientpb.SlgFormationPreset{
			SlotIndex:        p.SlotIndex,
			Name:             p.Name,
			HeroIds:          heroCopy,
			UnitId_2CountMap: unitsCopy,
		})
	}

	techCopy := make(map[int32]int32, len(playerModel.Doc.SlgData.TechLevels))
	for k, v := range playerModel.Doc.SlgData.TechLevels {
		techCopy[k] = v
	}
	idleCopy := make(map[int32]int32, len(playerModel.Doc.SlgData.IdleTroops))
	for k, v := range playerModel.Doc.SlgData.IdleTroops {
		if v > 0 {
			idleCopy[k] = v
		}
	}
	woundedCopy := make(map[int32]int32, len(playerModel.Doc.SlgData.WoundedTroops))
	for k, v := range playerModel.Doc.SlgData.WoundedTroops {
		if v > 0 {
			woundedCopy[k] = v
		}
	}

	return &clientpb.SlgCitySnapshot{
		HomeSectorId:    playerModel.Doc.HomeSectorID,
		CurrentServerId: playerModel.Doc.CurrentServerID,
		CityObjId:       cityObjID,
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
		ServerTimeMs:    nowMs,
	}
}
