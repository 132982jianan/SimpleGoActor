import { simplegoactor } from '../proto/clientProto';

export const SlgMarchType = simplegoactor.client.SlgMarchType;
export const SlgTroopState = simplegoactor.client.SlgTroopState;
export const SlgMapObjType = simplegoactor.client.SlgMapObjType;

export interface SlgTilePosView {
  x: number;
  y: number;
}

export interface SlgMapObjView {
  objId: string;
  objType: number;
  configId: number;
  x: number;
  y: number;
  footprint: number;
  level: number;
  name: string;
  ownerPlayerId: string;
  ownerName: string;
  guildId: string;
  guildName: string;
  homeSectorId: number;
  shieldEndMs: number;
  shieldEndTimeMs: number;
  burning: boolean;
  crossShadow: boolean;
  hpRatioPermille: number;
  battleId: string;
}

export interface SlgMapObjDetailView {
  brief: SlgMapObjView;
  remainResource: number;
  totalResource: number;
  garrisonTroopCount: number;
  buildProgressPermille: number;
  occupyAllianceName: string;
  power: number;
  resourceItemId: number;
  baseGatherRatePm: number;
  gatheringTroopId: string;
  gatheringPlayerId: string;
  gatheringPlayerName: string;
  gatheringTroopCount: number;
  gatheredAmount: number;
  gatherLoadCap: number;
  gatherSpeedPm: number;
  gatherRemainSec: number;
  wallHp: number;
  maxWallHp: number;
  burnEndMs: number;
}

export interface SlgTroopView {
  troopId: string;
  ownerPlayerId: string;
  ownerName: string;
  guildId: string;
  homeSectorId: number;
  marchType: number;
  state: number;
  primaryUnitClass: number;
  leadHeroId: number;
  heroIds: number[];
  curX: number;
  curY: number;
  targetX: number;
  targetY: number;
  currentTroops: number;
  maxTroops: number;
  attackRangeX100: number;
  battleId: string;
  rallyId: string;
  departTimeMs: number;
  arriveTimeMs: number;
  waypoints: SlgTilePosView[];
  carriedResourceItemId: number;
  carriedAmount: number;
  loadCap: number;
  gatherRatePm: number;
  gatherRatePerMin: number;
  targetObjId: string;
}

export interface SlgMarchLineView {
  troopId: string;
  ownerPlayerId: string;
  guildId: string;
  marchType: number;
  lineStyle: number;
  departTimeMs: number;
  arriveTimeMs: number;
  waypoints: SlgTilePosView[];
}

export interface SlgActiveBuffView {
  buffId: number;
  stacks: number;
  remainRounds: number;
  isDebuff: boolean;
}

export interface SlgBattleUnitView {
  unitEntityId: string;
  side: number;
  ownerPlayerId: string;
  name: string;
  leadHeroId: number;
  unitClass: number;
  x100: number;
  y100: number;
  currentTroops: number;
  maxTroops: number;
  shieldPool: number;
  rage: number;
  lockTargetId: string;
  buffs: SlgActiveBuffView[];
}

export interface SlgBattleEventView {
  eventType: number;
  sourceId: string;
  targetId: string;
  skillId: number;
  value: number;
  crit: boolean;
  aoeRadiusX100: number;
  label: string;
}

export interface SlgBattleRenderFrame {
  battleId: string;
  round: number;
  x100: number;
  y100: number;
  finished: boolean;
  winnerSide: number;
  units: SlgBattleUnitView[];
  events: SlgBattleEventView[];
  receivedAtMs: number;
}

export interface SlgMacroTerritoryView {
  guildId: string;
  guildName: string;
  centerX: number;
  centerY: number;
  radius: number;
  homeSectorId: number;
}

export interface SlgMacroHotspotView {
  hotspotType: number;
  x: number;
  y: number;
  label: string;
  ownerGuildId: string;
}

export interface SlgMacroMapView {
  serverId: number;
  territories: SlgMacroTerritoryView[];
  hotspots: SlgMacroHotspotView[];
  serverTimeMs: number;
}

export interface SlgBuildingView {
  buildingType: number;
  level: number;
  pendingResource: number;
}

export interface SlgQueueView {
  queueId: string;
  queueType: number;
  targetId: number;
  targetLevel: number;
  startTimeMs: number;
  finishTimeMs: number;
  helpCount: number;
  maxHelpCount: number;
  helpRequested: boolean;
}

export interface SlgHeroView {
  heroId: number;
  level: number;
  exp: number;
  star: number;
  activeSkillLv: number;
  passiveSkillLv: number;
  leadCapacity: number;
  deployedTroopId: string;
}

export interface SlgFormationPresetView {
  slotIndex: number;
  name: string;
  heroIds: number[];
  unitId2CountMap: Record<number, number>;
}

export interface SlgAttrPanelView {
  power: number;
  totalAttrs: Record<number, number>;
  sourceBreakdowns: Array<{
    sourceType: number;
    attrs: Record<number, number>;
  }>;
  warehouseProtectCap: number;
}

export interface SlgCitySnapshotView {
  homeSectorId: number;
  currentServerId: number;
  cityObjId: string;
  cityX: number;
  cityY: number;
  food: number;
  wood: number;
  stone: number;
  gold: number;
  stamina: number;
  maxStamina: number;
  shieldEndMs: number;
  wallHp: number;
  maxWallHp: number;
  burnEndMs: number;
  buildings: SlgBuildingView[];
  queues: SlgQueueView[];
  techLevels: Record<number, number>;
  idleTroops: Record<number, number>;
  woundedTroops: Record<number, number>;
  heroes: SlgHeroView[];
  presets: SlgFormationPresetView[];
  attrs: SlgAttrPanelView;
  serverTimeMs: number;
}

export interface SlgRallyView {
  rallyId: string;
  serverId: number;
  allianceId: string;
  leaderPlayerId: string;
  leaderName: string;
  leaderCityX: number;
  leaderCityY: number;
  targetObjId: string;
  targetName: string;
  targetX: number;
  targetY: number;
  state: number;
  launchTimeMs: number;
  totalTroops: number;
  maxTroops: number;
  members: Array<{
    playerId: string;
    nickname: string;
    leadHeroId: number;
    troops: number;
    arrived: boolean;
    arriveTimeMs: number;
  }>;
}

export interface SlgBookmarkView {
  id: string;
  label: string;
  serverId: number;
  x: number;
  y: number;
  tag: number;
}

export interface SlgAttackWarnView {
  serverId: number;
  attackerTroopId: string;
  attackerName: string;
  marchType: number;
  targetX: number;
  targetY: number;
  arriveTimeMs: number;
  active: boolean;
}

export interface SlgMigrateTargetView {
  sectorId: number;
  sectorName: string;
  allowMigrateIn: boolean;
  hasExistingRole: boolean;
  healthy: boolean;
  rejectReason: string;
}

export interface SlgKvkInfoView {
  seasonId: number;
  seasonName: string;
  phase: number;
  phaseEndTimeMs: number;
  kvkServerId: number;
  inKvkNow: boolean;
  myKvkScore: number;
  sectorScores: Array<{
    sectorId: number;
    sectorName: string;
    totalScore: number;
    totalKills: number;
    wonderHeld: boolean;
  }>;
}

// ==================== Proto -> CamelCase View 转换器 ====================

export function mapObjBrief(raw: simplegoactor.client.ISlgMapObjBrief | null | undefined): SlgMapObjView {
  return {
    objId: String(raw?.obj_id ?? '0'),
    objType: Number(raw?.obj_type ?? 0),
    configId: Number(raw?.config_id ?? 0),
    x: Number(raw?.x ?? 0),
    y: Number(raw?.y ?? 0),
    footprint: Number(raw?.footprint ?? 1),
    level: Number(raw?.level ?? 1),
    name: raw?.name || '',
    ownerPlayerId: String(raw?.owner_player_id ?? '0'),
    ownerName: raw?.owner_name || '',
    guildId: String(raw?.alliance_id ?? '0'),
    guildName: raw?.alliance_tag || '',
    homeSectorId: Number(raw?.home_sector_id ?? 0),
    shieldEndMs: Number(raw?.shield_end_ms ?? 0),
    shieldEndTimeMs: Number(raw?.shield_end_ms ?? 0),
    burning: Boolean(raw?.burning),
    crossShadow: Boolean(raw?.cross_shadow),
    hpRatioPermille: Number(raw?.hp_ratio_permille ?? 1000),
    battleId: String(raw?.battle_id ?? '0'),
  };
}

export function mapObjDetail(raw: simplegoactor.client.ISlgMapObjDetail | null | undefined): SlgMapObjDetailView {
  return {
    brief: mapObjBrief(raw?.brief),
    remainResource: Number(raw?.remain_resource ?? 0),
    totalResource: Number(raw?.total_resource ?? 0),
    garrisonTroopCount: Number(raw?.garrison_troop_count ?? 0),
    buildProgressPermille: Number(raw?.build_progress_permille ?? 0),
    occupyAllianceName: raw?.occupy_alliance_name || '',
    power: Number(raw?.power ?? 0),
    resourceItemId: Number(raw?.resource_item_id ?? 0),
    baseGatherRatePm: Number(raw?.base_gather_rate_pm ?? 0),
    gatheringTroopId: String(raw?.gathering_troop_id ?? '0'),
    gatheringPlayerId: String(raw?.gathering_player_id ?? '0'),
    gatheringPlayerName: raw?.gathering_player_name || '',
    gatheringTroopCount: Number(raw?.gathering_troop_count ?? 0),
    gatheredAmount: Number(raw?.gathered_amount ?? 0),
    gatherLoadCap: Number(raw?.gather_load_cap ?? 0),
    gatherSpeedPm: Number(raw?.gather_speed_pm ?? 0),
    gatherRemainSec: Number(raw?.gather_remain_sec ?? 0),
    wallHp: Number(raw?.wall_hp ?? 0),
    maxWallHp: Number(raw?.max_wall_hp ?? 0),
    burnEndMs: Number(raw?.burn_end_ms ?? 0),
  };
}

export function mapTroopBrief(raw: simplegoactor.client.ISlgTroopBrief | null | undefined): SlgTroopView {
  return {
    troopId: String(raw?.troop_id ?? '0'),
    ownerPlayerId: String(raw?.owner_player_id ?? '0'),
    ownerName: raw?.owner_name || '',
    guildId: String(raw?.alliance_id ?? '0'),
    homeSectorId: Number(raw?.home_sector_id ?? 0),
    marchType: Number(raw?.march_type ?? 0),
    state: Number(raw?.state ?? 0),
    primaryUnitClass: Number(raw?.primary_unit_class ?? 1),
    leadHeroId: Number(raw?.lead_hero_id ?? 0),
    heroIds: (raw?.hero_ids ?? []).map(Number),
    curX: Number(raw?.cur_x ?? 0),
    curY: Number(raw?.cur_y ?? 0),
    targetX: Number(raw?.target_x ?? 0),
    targetY: Number(raw?.target_y ?? 0),
    currentTroops: Number(raw?.current_troops ?? 0),
    maxTroops: Number(raw?.max_troops ?? 0),
    attackRangeX100: Number(raw?.attack_range_x100 ?? 150),
    battleId: String(raw?.battle_id ?? '0'),
    rallyId: String(raw?.rally_id ?? '0'),
    departTimeMs: Number(raw?.depart_time_ms ?? 0),
    arriveTimeMs: Number(raw?.arrive_time_ms ?? 0),
    waypoints: (raw?.waypoints ?? []).map((w) => ({ x: Number(w.x ?? 0), y: Number(w.y ?? 0) })),
    carriedResourceItemId: Number(raw?.carried_resource_item_id ?? 0),
    carriedAmount: Number(raw?.carried_amount ?? 0),
    loadCap: Number(raw?.load_cap ?? 0),
    gatherRatePm: Number(raw?.gather_rate_pm ?? 0),
    gatherRatePerMin: Number(raw?.gather_rate_pm ?? 0),
    targetObjId: String(raw?.target_obj_id ?? '0'),
  };
}

export function mapMarchLine(raw: simplegoactor.client.ISlgMarchLine | null | undefined): SlgMarchLineView {
  return {
    troopId: String(raw?.troop_id ?? '0'),
    ownerPlayerId: String(raw?.owner_player_id ?? '0'),
    guildId: String(raw?.alliance_id ?? '0'),
    marchType: Number(raw?.march_type ?? 0),
    lineStyle: Number(raw?.line_style ?? 1),
    departTimeMs: Number(raw?.depart_time_ms ?? 0),
    arriveTimeMs: Number(raw?.arrive_time_ms ?? 0),
    waypoints: (raw?.waypoints ?? []).map((w) => ({ x: Number(w.x ?? 0), y: Number(w.y ?? 0) })),
  };
}

export function mapBattleFrame(raw: simplegoactor.client.ISlgBattleFramePush): SlgBattleRenderFrame {
  return {
    battleId: String(raw.battle_id ?? '0'),
    round: Number(raw.round ?? 0),
    x100: Number(raw.center_x ?? 0) * 100,
    y100: Number(raw.center_y ?? 0) * 100,
    finished: Boolean(raw.finished),
    winnerSide: 0,
    units: (raw.units ?? []).map((u) => ({
      unitEntityId: String(u.unit_entity_id ?? '0'),
      side: Number(u.side ?? 1),
      ownerPlayerId: String(u.owner_player_id ?? '0'),
      name: u.name || '',
      leadHeroId: Number(u.lead_hero_id ?? 0),
      unitClass: Number(u.unit_class ?? 1),
      x100: Number(u.x100 ?? 0),
      y100: Number(u.y100 ?? 0),
      currentTroops: Number(u.current_troops ?? 0),
      maxTroops: Number(u.max_troops ?? 0),
      shieldPool: Number(u.shield_pool ?? 0),
      rage: Number(u.rage ?? 0),
      lockTargetId: String(u.lock_target_id ?? '0'),
      buffs: (u.buffs ?? []).map((b) => ({
        buffId: Number(b.buff_id ?? 0),
        stacks: Number(b.stacks ?? 1),
        remainRounds: Number(b.remain_rounds ?? 0),
        isDebuff: Boolean(b.is_debuff),
      })),
    })),
    events: (raw.events ?? []).map((e) => ({
      eventType: Number(e.event_type ?? 1),
      sourceId: String(e.source_id ?? '0'),
      targetId: String(e.target_id ?? '0'),
      skillId: Number(e.skill_id ?? 0),
      value: Number(e.value ?? 0),
      crit: Boolean(e.crit),
      aoeRadiusX100: Number(e.aoe_radius_x100 ?? 0),
      label: e.label || '',
    })),
    receivedAtMs: performance.now(),
  };
}

export function mapMacroMap(raw: simplegoactor.client.ISlgMacroMapPush): SlgMacroMapView {
  return {
    serverId: Number(raw.server_id ?? 0),
    territories: (raw.territories ?? []).map((t) => ({
      guildId: String(t.alliance_id ?? '0'),
      guildName: t.alliance_name || '',
      centerX: Number(t.center_x ?? 0),
      centerY: Number(t.center_y ?? 0),
      radius: Number(t.radius ?? 20),
      homeSectorId: Number(t.home_sector_id ?? 0),
    })),
    hotspots: (raw.hotspots ?? []).map((h) => ({
      hotspotType: Number(h.hotspot_type ?? 0),
      x: Number(h.x ?? 0),
      y: Number(h.y ?? 0),
      label: h.label || '',
      ownerGuildId: String(h.owner_alliance_id ?? '0'),
    })),
    serverTimeMs: Number(raw.server_time_ms ?? 0),
  };
}

function toNumMap(raw: Record<string, unknown> | null | undefined): Record<number, number> {
  const out: Record<number, number> = {};
  if (!raw) return out;
  for (const [k, v] of Object.entries(raw)) {
    out[Number(k)] = Number(v ?? 0);
  }
  return out;
}

export function mapAttrPanel(raw: simplegoactor.client.ISlgAttrPanel | null | undefined): SlgAttrPanelView {
  const totalAttrs: Record<number, number> = {};
  const bySource: Record<number, Record<number, number>> = { 1: {}, 2: {}, 3: {}, 4: {}, 5: {} };
  for (const e of raw?.entries ?? []) {
    const at = Number(e.attr_type ?? 0);
    totalAttrs[at] = Number(e.total_value ?? 0);
    if (Number(e.from_build ?? 0)) bySource[1][at] = Number(e.from_build);
    if (Number(e.from_tech ?? 0)) bySource[2][at] = Number(e.from_tech);
    if (Number(e.from_hero ?? 0)) bySource[3][at] = Number(e.from_hero);
    if (Number(e.from_alliance ?? 0)) bySource[4][at] = Number(e.from_alliance);
    if (Number(e.from_buff ?? 0)) bySource[5][at] = Number(e.from_buff);
  }
  const sourceBreakdowns = Object.entries(bySource)
    .filter(([, m]) => Object.keys(m).length > 0)
    .map(([st, attrs]) => ({ sourceType: Number(st), attrs }));
  return {
    power: Number(raw?.total_power ?? 0),
    totalAttrs,
    sourceBreakdowns,
    warehouseProtectCap: Number(raw?.warehouse_protect_cap ?? 0),
  };
}

export function mapCitySnapshot(raw: simplegoactor.client.ISlgCitySnapshot | null | undefined): SlgCitySnapshotView {
  return {
    homeSectorId: Number(raw?.home_sector_id ?? 1),
    currentServerId: Number(raw?.current_server_id ?? 1),
    cityObjId: String(raw?.city_obj_id ?? '0'),
    cityX: Number(raw?.city_x ?? 100),
    cityY: Number(raw?.city_y ?? 100),
    food: Number(raw?.food ?? 0),
    wood: Number(raw?.wood ?? 0),
    stone: Number(raw?.stone ?? 0),
    gold: Number(raw?.gold ?? 0),
    stamina: Number(raw?.stamina ?? 0),
    maxStamina: Number(raw?.max_stamina ?? 200),
    shieldEndMs: Number(raw?.shield_end_ms ?? 0),
    wallHp: Number(raw?.wall_hp ?? 10000),
    maxWallHp: Number(raw?.max_wall_hp ?? 10000),
    burnEndMs: Number(raw?.burn_end_ms ?? 0),
    buildings: (raw?.buildings ?? []).map((b) => ({
      buildingType: Number(b.building_type ?? 0),
      level: Number(b.level ?? 1),
      pendingResource: Number(b.pending_resource ?? 0),
    })),
    queues: (raw?.queues ?? []).map((q) => ({
      queueId: q.queue_id || '',
      queueType: Number(q.queue_type ?? 1),
      targetId: Number(q.target_id ?? 0),
      targetLevel: Number(q.target_level ?? 1),
      startTimeMs: Number(q.start_time_ms ?? 0),
      finishTimeMs: Number(q.finish_time_ms ?? 0),
      helpCount: Number(q.help_count ?? 0),
      maxHelpCount: Number(q.max_help_count ?? 10),
      helpRequested: Boolean(q.help_requested),
    })),
    techLevels: toNumMap(raw?.tech_levels as Record<string, number>),
    idleTroops: toNumMap(raw?.idle_troops as Record<string, number>),
    woundedTroops: toNumMap(raw?.wounded_troops as Record<string, number>),
    heroes: (raw?.heroes ?? []).map((h) => ({
      heroId: Number(h.hero_id ?? 0),
      level: Number(h.level ?? 1),
      exp: Number(h.exp ?? 0),
      star: Number(h.star ?? 1),
      activeSkillLv: Number(h.active_skill_lv ?? 1),
      passiveSkillLv: Number(h.passive_skill_lv ?? 1),
      leadCapacity: Number(h.lead_capacity ?? 2000),
      deployedTroopId: String(h.deployed_troop_id ?? '0'),
    })),
    presets: (raw?.presets ?? []).map((p) => ({
      slotIndex: Number(p.slot_index ?? 1),
      name: p.name || '',
      heroIds: (p.hero_ids ?? []).map(Number),
      unitId2CountMap: toNumMap(p.unit_id_2_count_map as Record<string, number>),
    })),
    attrs: mapAttrPanel(raw?.attrs),
    serverTimeMs: Number(raw?.server_time_ms ?? 0),
  };
}

export function mapRallyInfo(raw: simplegoactor.client.ISlgRallyInfo): SlgRallyView {
  return {
    rallyId: String(raw.rally_id ?? '0'),
    serverId: Number(raw.server_id ?? 0),
    allianceId: String(raw.alliance_id ?? '0'),
    leaderPlayerId: String(raw.leader_player_id ?? '0'),
    leaderName: raw.leader_name || '',
    leaderCityX: Number(raw.leader_city_x ?? 0),
    leaderCityY: Number(raw.leader_city_y ?? 0),
    targetObjId: String(raw.target_obj_id ?? '0'),
    targetName: raw.target_name || '',
    targetX: Number(raw.target_x ?? 0),
    targetY: Number(raw.target_y ?? 0),
    state: Number(raw.state ?? 1),
    launchTimeMs: Number(raw.launch_time_ms ?? 0),
    totalTroops: Number(raw.total_troops ?? 0),
    maxTroops: Number(raw.max_troops ?? 0),
    members: (raw.members ?? []).map((m) => ({
      playerId: String(m.player_id ?? '0'),
      nickname: m.nickname || '',
      leadHeroId: Number(m.lead_hero_id ?? 0),
      troops: Number(m.troops ?? 0),
      arrived: Boolean(m.arrived),
      arriveTimeMs: Number(m.arrive_time_ms ?? 0),
    })),
  };
}
