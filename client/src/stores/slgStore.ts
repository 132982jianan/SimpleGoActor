import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import { simplegoactor } from '../proto/clientProto';
import { getErrorText } from '../net/errorText';
import { useGameStore } from './gameStore';
import {
  mapObjBrief,
  mapObjDetail,
  mapTroopBrief,
  mapMarchLine,
  mapBattleFrame,
  mapMacroMap,
  mapCitySnapshot,
  mapAttrPanel,
  mapRallyInfo,
  type SlgMapObjView,
  type SlgMapObjDetailView,
  type SlgTroopView,
  type SlgMarchLineView,
  type SlgBattleRenderFrame,
  type SlgMacroMapView,
  type SlgCitySnapshotView,
  type SlgRallyView,
  type SlgBookmarkView,
  type SlgAttackWarnView,
  type SlgMigrateTargetView,
  type SlgKvkInfoView,
} from './slgTypes';

export type { SlgBattleRenderFrame } from './slgTypes';

const C = simplegoactor.client;
const MsgId = C.MsgId;
const ErrorCode = C.ErrorCode;

export const useSlgStore = defineStore('slg', () => {
  const city = ref<SlgCitySnapshotView | null>(null);
  const objsMap = ref<Record<string, SlgMapObjView>>({});
  const troopsMap = ref<Record<string, SlgTroopView>>({});
  const troopSyncAtMs = ref<Record<string, number>>({});
  const linesMap = ref<Record<string, SlgMarchLineView>>({});
  const battlesMap = ref<Record<string, SlgBattleRenderFrame>>({});
  const macroMap = ref<SlgMacroMapView | null>(null);

  const selectedObjDetail = ref<SlgMapObjDetailView | null>(null);
  const rallies = ref<SlgRallyView[]>([]);
  const bookmarks = ref<SlgBookmarkView[]>([]);
  const attackWarns = ref<SlgAttackWarnView[]>([]);
  const wonderInfo = ref<{
    wonderAllianceId: string;
    wonderAllianceName: string;
    kingName: string;
    occupyStartMs: number;
    nodes: Array<{
      objId: string;
      objType: number;
      name: string;
      x: number;
      y: number;
      ownerAllianceId: string;
      ownerAllianceName: string;
    }>;
  } | null>(null);

  const migratePreview = ref<{
    currentSectorId: number;
    cooldownEndMs: number;
    hasAlliance: boolean;
    hasActiveMarch: boolean;
    needItemId: number;
    haveItemCount: number;
    targets: SlgMigrateTargetView[];
  } | null>(null);

  const kvkInfo = ref<SlgKvkInfoView | null>(null);
  const searchBeacon = ref<{ objId: string; x: number; y: number; name: string; setAtMs: number } | null>(null);
  const focusRequest = ref<{ x: number; y: number; zoom?: number; seq: number } | null>(null);
  let focusSeq = 1;

  const objsList = computed(() => Object.values(objsMap.value));
  const troopsList = computed(() => Object.values(troopsMap.value));
  const linesList = computed(() => Object.values(linesMap.value));
  const battlesList = computed(() => Object.values(battlesMap.value));
  const myTroops = computed(() => {
    const pid = useGameStore().myPlayerId;
    return troopsList.value.filter((t) => t.ownerPlayerId === pid);
  });
  const myParticipatingRallies = computed(() => {
    const pid = useGameStore().myPlayerId;
    if (!pid) return [];
    return rallies.value.filter(
      (r) => r.state === 1 && r.members.some((m) => m.playerId === pid),
    );
  });
  const myAllyRallyArmies = computed(() => {
    const game = useGameStore();
    if (!game.myAllianceId) return [];
    return troopsList.value.filter(
      (t) =>
        t.marchType === 7 &&
        t.guildId === game.myAllianceId &&
        t.ownerPlayerId !== game.myPlayerId,
    );
  });

  function resetWorldState(): void {
    city.value = null;
    objsMap.value = {};
    troopsMap.value = {};
    troopSyncAtMs.value = {};
    linesMap.value = {};
    battlesMap.value = {};
    macroMap.value = null;
    selectedObjDetail.value = null;
    rallies.value = [];
    attackWarns.value = [];
    searchBeacon.value = null;
  }

  function requestFocus(x: number, y: number, zoom?: number): void {
    focusRequest.value = { x, y, zoom, seq: focusSeq++ };
  }

  function handleSlgPush(msgId: number, body: Uint8Array): void {
    const game = useGameStore();
    switch (msgId) {
      case MsgId.SLG_CITY_UPDATE_PUSH: {
        const push = C.SlgCityUpdatePush.decode(body);
        if (push.city) {
          city.value = mapCitySnapshot(push.city);
          game.syncServerTime(city.value.serverTimeMs);
        }
        break;
      }
      case MsgId.SLG_QUEUE_FINISH_PUSH: {
        const push = C.SlgQueueFinishPush.decode(body);
        if (push.city) city.value = mapCitySnapshot(push.city);
        const typeNames: Record<number, string> = { 1: '建筑升级', 2: '科技研发', 3: '兵营训练', 4: '医院治疗' };
        game.showToast(`${typeNames[Number(push.queue_type)] || '内城队列'}已完工！`);
        break;
      }
      case MsgId.SLG_ATTR_UPDATE_PUSH: {
        const push = C.SlgAttrUpdatePush.decode(body);
        if (city.value && push.attrs) {
          city.value = {
            ...city.value,
            attrs: mapAttrPanel(push.attrs),
          };
        }
        break;
      }
      case MsgId.SLG_VIEWPORT_SNAPSHOT_PUSH: {
        const push = C.SlgViewportSnapshotPush.decode(body);
        game.syncServerTime(Number(push.server_time_ms || 0));
        const nextObjs: Record<string, SlgMapObjView> = {};
        for (const o of push.objs ?? []) {
          const v = mapObjBrief(o);
          nextObjs[v.objId] = v;
        }
        const nowPerf = performance.now();
        const nextTroops: Record<string, SlgTroopView> = {};
        const nextSync: Record<string, number> = {};
        for (const t of push.troops ?? []) {
          const v = mapTroopBrief(t);
          nextTroops[v.troopId] = v;
          nextSync[v.troopId] = nowPerf;
        }
        const nextLines: Record<string, SlgMarchLineView> = {};
        for (const l of push.lines ?? []) {
          const v = mapMarchLine(l);
          nextLines[v.troopId] = v;
        }
        objsMap.value = nextObjs;
        troopsMap.value = nextTroops;
        troopSyncAtMs.value = nextSync;
        linesMap.value = nextLines;
        break;
      }
      case MsgId.SLG_MAP_DELTA_PUSH: {
        const push = C.SlgMapDeltaPush.decode(body);
        game.syncServerTime(Number(push.server_time_ms || 0));
        if ((push.enter_objs?.length ?? 0) > 0 || (push.leave_obj_ids?.length ?? 0) > 0) {
          const nextObjs = { ...objsMap.value };
          for (const o of push.enter_objs ?? []) {
            const v = mapObjBrief(o);
            nextObjs[v.objId] = v;
          }
          for (const rid of push.leave_obj_ids ?? []) {
            delete nextObjs[String(rid)];
          }
          objsMap.value = nextObjs;
        }
        if ((push.enter_troops?.length ?? 0) > 0 || (push.leave_troop_ids?.length ?? 0) > 0) {
          const nowPerf = performance.now();
          const nextTroops = { ...troopsMap.value };
          const nextSync = { ...troopSyncAtMs.value };
          for (const t of push.enter_troops ?? []) {
            const v = mapTroopBrief(t);
            nextTroops[v.troopId] = v;
            nextSync[v.troopId] = nowPerf;
          }
          for (const rid of push.leave_troop_ids ?? []) {
            delete nextTroops[String(rid)];
            delete nextSync[String(rid)];
          }
          troopsMap.value = nextTroops;
          troopSyncAtMs.value = nextSync;
        }
        if ((push.enter_lines?.length ?? 0) > 0 || (push.leave_line_ids?.length ?? 0) > 0) {
          const nextLines = { ...linesMap.value };
          for (const l of push.enter_lines ?? []) {
            const v = mapMarchLine(l);
            nextLines[v.troopId] = v;
          }
          for (const rid of push.leave_line_ids ?? []) {
            delete nextLines[String(rid)];
          }
          linesMap.value = nextLines;
        }
        break;
      }
      case MsgId.SLG_BATTLE_FRAME_PUSH: {
        const push = C.SlgBattleFramePush.decode(body);
        const frame = mapBattleFrame(push);
        const next = { ...battlesMap.value };
        next[frame.battleId] = frame;
        battlesMap.value = next;
        if (frame.finished) {
          window.setTimeout(() => {
            const cur = { ...battlesMap.value };
            if (cur[frame.battleId]?.finished) {
              delete cur[frame.battleId];
              battlesMap.value = cur;
            }
          }, 2600);
        }
        break;
      }
      case MsgId.SLG_ATTACK_WARN_PUSH: {
        const push = C.SlgAttackWarnPush.decode(body);
        const tid = String(push.attacker_troop_id ?? '0');
        if (!push.active) {
          attackWarns.value = attackWarns.value.filter((w) => w.attackerTroopId !== tid);
        } else {
          const w: SlgAttackWarnView = {
            serverId: Number(push.server_id ?? 0),
            attackerTroopId: tid,
            attackerName: push.attacker_name || '敌军',
            marchType: Number(push.march_type ?? 0),
            targetX: Number(push.target_x ?? 0),
            targetY: Number(push.target_y ?? 0),
            arriveTimeMs: Number(push.arrive_time_ms ?? 0),
            active: true,
          };
          attackWarns.value = [w, ...attackWarns.value.filter((x) => x.attackerTroopId !== tid)];
          game.showToast(`⚠️ 敌袭告警：${w.attackerName} 正向 (${w.targetX}, ${w.targetY}) 进军！`, 4500);
        }
        break;
      }
      case MsgId.SLG_MACRO_MAP_PUSH: {
        const push = C.SlgMacroMapPush.decode(body);
        macroMap.value = mapMacroMap(push);
        break;
      }
      case MsgId.SLG_KVK_STATE_PUSH: {
        const push = C.SlgKvkStatePush.decode(body);
        if (push.notice) game.showToast(push.notice, 4500);
        void fetchKvkInfo();
        break;
      }
    }
  }

  // ==================== 内城养成接口（12 个） ====================

  async function fetchCityInfo(): Promise<void> {
    const game = useGameStore();
    const respBytes = await game.socket.request(MsgId.SLG_CITY_INFO_REQ, MsgId.SLG_CITY_INFO_RESP, new Uint8Array());
    const resp = C.SlgCityInfoResp.decode(respBytes);
    if (resp.code === ErrorCode.ERROR_CODE_OK && resp.city) {
      city.value = mapCitySnapshot(resp.city);
      game.syncServerTime(city.value.serverTimeMs);
    }
  }

  async function collectResources(buildingType = 0): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgResourceCollectReq.encode(
      C.SlgResourceCollectReq.create({ building_type: buildingType }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_RESOURCE_COLLECT_REQ, MsgId.SLG_RESOURCE_COLLECT_RESP, reqBytes);
    const resp = C.SlgResourceCollectResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '收取资源失败'));
      return;
    }
    if (resp.city) city.value = mapCitySnapshot(resp.city);
    game.showToast(`收取成功：粮+${resp.gained_food} 木+${resp.gained_wood} 石+${resp.gained_stone} 金+${resp.gained_gold}`);
  }

  async function upgradeBuilding(buildingType: number): Promise<boolean> {
    const game = useGameStore();
    const reqBytes = C.SlgBuildUpgradeReq.encode(C.SlgBuildUpgradeReq.create({ building_type: buildingType })).finish();
    const respBytes = await game.socket.request(MsgId.SLG_BUILD_UPGRADE_REQ, MsgId.SLG_BUILD_UPGRADE_RESP, reqBytes);
    const resp = C.SlgBuildUpgradeResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '建筑升级失败'));
      return false;
    }
    if (resp.city) city.value = mapCitySnapshot(resp.city);
    game.showToast('开始建筑升级队列！');
    return true;
  }

  async function speedupQueue(queueId: string, itemId: number, count = 1): Promise<boolean> {
    const game = useGameStore();
    const reqBytes = C.SlgQueueSpeedupReq.encode(
      C.SlgQueueSpeedupReq.create({ queue_id: queueId, item_id: itemId, count }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_QUEUE_SPEEDUP_REQ, MsgId.SLG_QUEUE_SPEEDUP_RESP, reqBytes);
    const resp = C.SlgQueueSpeedupResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '队列加速失败'));
      return false;
    }
    if (resp.city) city.value = mapCitySnapshot(resp.city);
    game.showToast('加速成功！');
    return true;
  }

  async function researchTech(techId: number): Promise<boolean> {
    const game = useGameStore();
    const reqBytes = C.SlgTechResearchReq.encode(C.SlgTechResearchReq.create({ tech_id: techId })).finish();
    const respBytes = await game.socket.request(MsgId.SLG_TECH_RESEARCH_REQ, MsgId.SLG_TECH_RESEARCH_RESP, reqBytes);
    const resp = C.SlgTechResearchResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '研发失败'));
      return false;
    }
    if (resp.city) city.value = mapCitySnapshot(resp.city);
    game.showToast('开始科技研发！');
    return true;
  }

  async function trainTroop(unitId: number, count: number): Promise<boolean> {
    const game = useGameStore();
    const reqBytes = C.SlgTrainTroopReq.encode(C.SlgTrainTroopReq.create({ unit_id: unitId, count })).finish();
    const respBytes = await game.socket.request(MsgId.SLG_TRAIN_TROOP_REQ, MsgId.SLG_TRAIN_TROOP_RESP, reqBytes);
    const resp = C.SlgTrainTroopResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '训练士兵失败'));
      return false;
    }
    if (resp.city) city.value = mapCitySnapshot(resp.city);
    game.showToast(`开始训练 ${count} 名士兵！`);
    return true;
  }

  async function healWounded(units: Record<number, number>): Promise<boolean> {
    const game = useGameStore();
    const reqBytes = C.SlgHealWoundedReq.encode(C.SlgHealWoundedReq.create({ unit_id_2_count_map: units })).finish();
    const respBytes = await game.socket.request(MsgId.SLG_HEAL_WOUNDED_REQ, MsgId.SLG_HEAL_WOUNDED_RESP, reqBytes);
    const resp = C.SlgHealWoundedResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '治疗失败'));
      return false;
    }
    if (resp.city) city.value = mapCitySnapshot(resp.city);
    game.showToast('已开始治疗医院重伤兵！');
    return true;
  }

  async function recruitHero(heroId: number): Promise<boolean> {
    const game = useGameStore();
    const reqBytes = C.SlgHeroRecruitReq.encode(C.SlgHeroRecruitReq.create({ hero_id: heroId })).finish();
    const respBytes = await game.socket.request(MsgId.SLG_HERO_RECRUIT_REQ, MsgId.SLG_HERO_RECRUIT_RESP, reqBytes);
    const resp = C.SlgHeroRecruitResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '招募英雄失败'));
      return false;
    }
    await fetchCityInfo();
    game.showToast('成功招募传奇英雄！');
    return true;
  }

  async function upgradeHero(heroId: number, bookCount = 1): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgHeroUpgradeReq.encode(
      C.SlgHeroUpgradeReq.create({ hero_id: heroId, book_count: bookCount }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_HERO_UPGRADE_REQ, MsgId.SLG_HERO_UPGRADE_RESP, reqBytes);
    const resp = C.SlgHeroUpgradeResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '英雄升级失败'));
      return;
    }
    await fetchCityInfo();
    game.showToast('英雄升级成功！');
  }

  async function starUpHero(heroId: number): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgHeroStarUpReq.encode(C.SlgHeroStarUpReq.create({ hero_id: heroId })).finish();
    const respBytes = await game.socket.request(MsgId.SLG_HERO_STAR_UP_REQ, MsgId.SLG_HERO_STAR_UP_RESP, reqBytes);
    const resp = C.SlgHeroStarUpResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '升星失败'));
      return;
    }
    await fetchCityInfo();
    game.showToast('英雄升星突破成功！');
  }

  async function skillUpHero(heroId: number, slot: number): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgHeroSkillUpReq.encode(
      C.SlgHeroSkillUpReq.create({ hero_id: heroId, skill_slot: slot }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_HERO_SKILL_UP_REQ, MsgId.SLG_HERO_SKILL_UP_RESP, reqBytes);
    const resp = C.SlgHeroSkillUpResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '技能升级失败'));
      return;
    }
    await fetchCityInfo();
    game.showToast('英雄技能等级提升！');
  }

  async function saveFormation(slotIndex: number, name: string, heroIds: number[], units: Record<number, number>): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgFormationSaveReq.encode(
      C.SlgFormationSaveReq.create({
        preset: { slot_index: slotIndex, name, hero_ids: heroIds, unit_id_2_count_map: units },
      }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_FORMATION_SAVE_REQ, MsgId.SLG_FORMATION_SAVE_RESP, reqBytes);
    const resp = C.SlgFormationSaveResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '保存编队失败'));
      return;
    }
    await fetchCityInfo();
    game.showToast('编队预设已保存');
  }

  // ==================== 大地图与实时战斗接口（17 个） ====================

  async function subscribeViewport(minX: number, minY: number, maxX: number, maxY: number, zoomLod: number): Promise<void> {
    const game = useGameStore();
    if (!game.socket.isConnected()) return;
    const reqBytes = C.SlgViewportSubscribeReq.encode(
      C.SlgViewportSubscribeReq.create({ min_x: minX, min_y: minY, max_x: maxX, max_y: maxY, zoom_lod: zoomLod }),
    ).finish();
    try {
      await game.socket.request(MsgId.SLG_VIEWPORT_SUBSCRIBE_REQ, MsgId.SLG_VIEWPORT_SUBSCRIBE_RESP, reqBytes, 8000);
    } catch {
      // 视口高频拖动允许忽略过期超时
    }
  }

  async function fetchObjDetail(objId: string): Promise<SlgMapObjDetailView | null> {
    const game = useGameStore();
    const reqBytes = C.SlgObjDetailReq.encode(C.SlgObjDetailReq.create({ obj_id: Number(objId) })).finish();
    const respBytes = await game.socket.request(MsgId.SLG_OBJ_DETAIL_REQ, MsgId.SLG_OBJ_DETAIL_RESP, reqBytes);
    const resp = C.SlgObjDetailResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK || !resp.detail) {
      game.showToast(getErrorText(resp.code, '实体不存在'));
      return null;
    }
    selectedObjDetail.value = mapObjDetail(resp.detail);
    return selectedObjDetail.value;
  }

  async function searchMapObj(objType: number, level = 0): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgMapSearchReq.encode(C.SlgMapSearchReq.create({ obj_type: objType, level })).finish();
    const respBytes = await game.socket.request(MsgId.SLG_MAP_SEARCH_REQ, MsgId.SLG_MAP_SEARCH_RESP, reqBytes);
    const resp = C.SlgMapSearchResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK || !resp.found || !resp.target) {
      game.showToast('附近未搜索到符合条件的目标');
      return;
    }
    const t = mapObjBrief(resp.target);
    searchBeacon.value = { objId: t.objId, x: t.x, y: t.y, name: t.name, setAtMs: performance.now() };
    requestFocus(t.x, t.y, 1.15);
    game.showToast(`已定位：Lv.${t.level} ${t.name} (${t.x}, ${t.y})`);
  }

  async function createMarch(params: {
    marchType: number;
    targetObjId?: string;
    targetTroopId?: string;
    targetX: number;
    targetY: number;
    heroIds: number[];
    units: Record<number, number>;
    rallyId?: string;
    tradeItems?: Record<number, number>;
  }): Promise<boolean> {
    const game = useGameStore();
    const reqBytes = C.SlgMarchCreateReq.encode(
      C.SlgMarchCreateReq.create({
        march_type: params.marchType,
        target_obj_id: Number(params.targetObjId || 0),
        target_troop_id: Number(params.targetTroopId || 0),
        target_x: params.targetX,
        target_y: params.targetY,
        hero_ids: params.heroIds,
        unit_id_2_count_map: params.units,
        rally_id: Number(params.rallyId || 0),
        trade_res_map: params.tradeItems || {},
      }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_MARCH_CREATE_REQ, MsgId.SLG_MARCH_CREATE_RESP, reqBytes);
    const resp = C.SlgMarchCreateResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '派兵出征失败'));
      return false;
    }
    if (resp.troop) {
      const tv = mapTroopBrief(resp.troop);
      troopsMap.value = { ...troopsMap.value, [tv.troopId]: tv };
      troopSyncAtMs.value = { ...troopSyncAtMs.value, [tv.troopId]: performance.now() };
    }
    game.showToast('部队已整军出发！');
    return true;
  }

  async function redirectMarch(troopId: string, targetX: number, targetY: number, targetObjId = '0', targetTroopId = '0'): Promise<boolean> {
    const game = useGameStore();
    const reqBytes = C.SlgMarchRedirectReq.encode(
      C.SlgMarchRedirectReq.create({
        troop_id: Number(troopId),
        target_x: targetX,
        target_y: targetY,
        target_obj_id: Number(targetObjId),
        target_troop_id: Number(targetTroopId),
      }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_MARCH_REDIRECT_REQ, MsgId.SLG_MARCH_REDIRECT_RESP, reqBytes);
    const resp = C.SlgMarchRedirectResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '改道失败'));
      return false;
    }
    game.showToast(`部队已改道前往 (${targetX}, ${targetY})`);
    return true;
  }

  async function speedupMarch(troopId: string, itemId = 50011): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgMarchSpeedupReq.encode(
      C.SlgMarchSpeedupReq.create({ troop_id: Number(troopId), item_id: itemId }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_MARCH_SPEEDUP_REQ, MsgId.SLG_MARCH_SPEEDUP_RESP, reqBytes);
    const resp = C.SlgMarchSpeedupResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '行军加速失败'));
      return;
    }
    game.showToast('行军加速成功（剩余行程缩短 30%）！');
  }

  async function recallMarch(troopId: string): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgMarchRecallReq.encode(C.SlgMarchRecallReq.create({ troop_id: Number(troopId) })).finish();
    const respBytes = await game.socket.request(MsgId.SLG_MARCH_RECALL_REQ, MsgId.SLG_MARCH_RECALL_RESP, reqBytes);
    const resp = C.SlgMarchRecallResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '撤军失败'));
      return;
    }
    game.showToast('部队正在撤回主城');
  }

  async function scoutTarget(targetObjId: string, targetX: number, targetY: number): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgScoutReq.encode(
      C.SlgScoutReq.create({
        target_obj_id: Number(targetObjId || 0),
        target_x: targetX,
        target_y: targetY,
      }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_SCOUT_REQ, MsgId.SLG_SCOUT_RESP, reqBytes);
    const resp = C.SlgScoutResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '侦查失败'));
      return;
    }
    if (resp.troop) {
      const tv = mapTroopBrief(resp.troop);
      troopsMap.value = { ...troopsMap.value, [tv.troopId]: tv };
      troopSyncAtMs.value = { ...troopSyncAtMs.value, [tv.troopId]: performance.now() };
    }
    game.showToast('高速斥候已出发，抵达后将发送侦查战报邮件！');
  }

  async function relocateCity(mode: number, targetX = 0, targetY = 0): Promise<boolean> {
    const game = useGameStore();
    const reqBytes = C.SlgCityRelocateReq.encode(
      C.SlgCityRelocateReq.create({ relocate_mode: mode, target_x: targetX, target_y: targetY }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_CITY_RELOCATE_REQ, MsgId.SLG_CITY_RELOCATE_RESP, reqBytes);
    const resp = C.SlgCityRelocateResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '迁城失败'));
      return false;
    }
    await fetchCityInfo();
    game.showToast(`主城已迁至 (${resp.new_x}, ${resp.new_y})！`);
    return true;
  }

  async function openPeaceShield(itemId = 50101): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgPeaceShieldReq.encode(C.SlgPeaceShieldReq.create({ item_id: itemId })).finish();
    const respBytes = await game.socket.request(MsgId.SLG_PEACE_SHIELD_REQ, MsgId.SLG_PEACE_SHIELD_RESP, reqBytes);
    const resp = C.SlgPeaceShieldResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '开启护盾失败'));
      return;
    }
    await fetchCityInfo();
    game.showToast('和平护盾已激活！');
  }

  async function fetchBookmarks(): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgBookmarkOpReq.encode(C.SlgBookmarkOpReq.create({ op: 0 })).finish();
    const respBytes = await game.socket.request(MsgId.SLG_BOOKMARK_OP_REQ, MsgId.SLG_BOOKMARK_OP_RESP, reqBytes);
    const resp = C.SlgBookmarkOpResp.decode(respBytes);
    if (resp.code === ErrorCode.ERROR_CODE_OK) {
      bookmarks.value = (resp.bookmarks ?? []).map((b) => ({
        id: b.id || '',
        label: b.label || '',
        serverId: Number(b.server_id ?? 1),
        x: Number(b.x ?? 0),
        y: Number(b.y ?? 0),
        tag: Number(b.tag ?? 0),
      }));
    }
  }

  async function addBookmark(label: string, x: number, y: number, tag = 1): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgBookmarkOpReq.encode(
      C.SlgBookmarkOpReq.create({ op: 1, label, server_id: game.currentServerId, x, y, tag }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_BOOKMARK_OP_REQ, MsgId.SLG_BOOKMARK_OP_RESP, reqBytes);
    const resp = C.SlgBookmarkOpResp.decode(respBytes);
    if (resp.code === ErrorCode.ERROR_CODE_OK) {
      bookmarks.value = (resp.bookmarks ?? []).map((b) => ({
        id: b.id || '',
        label: b.label || '',
        serverId: Number(b.server_id ?? 1),
        x: Number(b.x ?? 0),
        y: Number(b.y ?? 0),
        tag: Number(b.tag ?? 0),
      }));
      game.showToast(`已收藏坐标 (${x}, ${y})`);
    }
  }

  async function removeBookmark(id: string): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgBookmarkOpReq.encode(C.SlgBookmarkOpReq.create({ op: 2, id })).finish();
    const respBytes = await game.socket.request(MsgId.SLG_BOOKMARK_OP_REQ, MsgId.SLG_BOOKMARK_OP_RESP, reqBytes);
    const resp = C.SlgBookmarkOpResp.decode(respBytes);
    if (resp.code === ErrorCode.ERROR_CODE_OK) {
      bookmarks.value = (resp.bookmarks ?? []).map((b) => ({
        id: b.id || '',
        label: b.label || '',
        serverId: Number(b.server_id ?? 1),
        x: Number(b.x ?? 0),
        y: Number(b.y ?? 0),
        tag: Number(b.tag ?? 0),
      }));
    }
  }

  async function fetchRallies(): Promise<void> {
    const game = useGameStore();
    const respBytes = await game.socket.request(MsgId.SLG_RALLY_LIST_REQ, MsgId.SLG_RALLY_LIST_RESP, new Uint8Array());
    const resp = C.SlgRallyListResp.decode(respBytes);
    if (resp.code === ErrorCode.ERROR_CODE_OK) {
      rallies.value = (resp.rallies ?? []).map(mapRallyInfo);
    }
  }

  async function createRally(
    targetObjId: string,
    targetX: number,
    targetY: number,
    prepareSec: number,
    heroIds: number[],
    units: Record<number, number>,
  ): Promise<boolean> {
    const game = useGameStore();
    const reqBytes = C.SlgRallyCreateReq.encode(
      C.SlgRallyCreateReq.create({
        target_obj_id: Number(targetObjId || 0),
        target_x: targetX,
        target_y: targetY,
        prepare_sec: prepareSec,
        hero_ids: heroIds,
        unit_id_2_count_map: units,
      }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_RALLY_CREATE_REQ, MsgId.SLG_RALLY_CREATE_RESP, reqBytes);
    const resp = C.SlgRallyCreateResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '发起集结失败'));
      return false;
    }
    await fetchRallies();
    game.showToast('联盟集结已发起，等待盟友响应！');
    return true;
  }

  async function joinRally(rallyId: string, heroIds: number[], units: Record<number, number>): Promise<boolean> {
    const game = useGameStore();
    const reqBytes = C.SlgRallyJoinReq.encode(
      C.SlgRallyJoinReq.create({ rally_id: Number(rallyId), hero_ids: heroIds, unit_id_2_count_map: units }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_RALLY_JOIN_REQ, MsgId.SLG_RALLY_JOIN_RESP, reqBytes);
    const resp = C.SlgRallyJoinResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '加入集结失败'));
      return false;
    }
    await fetchRallies();
    game.showToast('部队已出发汇合集结！');
    return true;
  }

  async function kickOrCancelRally(rallyId: string, cancelAll: boolean, targetPlayerId = '0'): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgRallyKickOrCancelReq.encode(
      C.SlgRallyKickOrCancelReq.create({
        rally_id: Number(rallyId),
        cancel_all: cancelAll,
        target_player_id: Number(targetPlayerId),
      }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_RALLY_KICK_CANCEL_REQ, MsgId.SLG_RALLY_KICK_CANCEL_RESP, reqBytes);
    const resp = C.SlgRallyKickOrCancelResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '操作集结失败'));
      return;
    }
    await fetchRallies();
    game.showToast(cancelAll ? '集结已解散' : '已移出该成员');
  }

  async function fetchWonderInfo(): Promise<void> {
    const game = useGameStore();
    const respBytes = await game.socket.request(MsgId.SLG_WONDER_INFO_REQ, MsgId.SLG_WONDER_INFO_RESP, new Uint8Array());
    const resp = C.SlgWonderInfoResp.decode(respBytes);
    if (resp.code === ErrorCode.ERROR_CODE_OK) {
      wonderInfo.value = {
        wonderAllianceId: String(resp.king_alliance_id ?? '0'),
        wonderAllianceName: resp.king_alliance_name || '无主',
        kingName: resp.king_nickname || '虚位以待',
        occupyStartMs: Number(resp.occupy_start_ms ?? 0),
        nodes: (resp.nodes ?? []).map((n) => ({
          objId: String(n.obj_id ?? '0'),
          objType: Number(n.obj_type ?? 0),
          name: n.name || '',
          x: Number(n.x ?? 0),
          y: Number(n.y ?? 0),
          ownerAllianceId: String(n.owner_alliance_id ?? '0'),
          ownerAllianceName: n.owner_alliance_name || '中立',
        })),
      };
    }
  }

  async function startMonsterSiege(waveLevel = 1): Promise<void> {
    const game = useGameStore();
    const reqBytes = C.SlgMonsterSiegeStartReq.encode(
      C.SlgMonsterSiegeStartReq.create({ wave_level: waveLevel }),
    ).finish();
    const respBytes = await game.socket.request(
      MsgId.SLG_MONSTER_SIEGE_START_REQ,
      MsgId.SLG_MONSTER_SIEGE_START_RESP,
      reqBytes,
    );
    const resp = C.SlgMonsterSiegeStartResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '触发兽潮失败'));
      return;
    }
    game.showToast(`暗影兽潮第 ${waveLevel} 波正向你的主城扑来，请迎战！`);
  }

  // ==================== 永久迁服 & KvK 跨服战场（5 个） ====================

  async function fetchMigratePreview(): Promise<void> {
    const game = useGameStore();
    const respBytes = await game.socket.request(MsgId.SLG_MIGRATE_PREVIEW_REQ, MsgId.SLG_MIGRATE_PREVIEW_RESP, new Uint8Array());
    const resp = C.SlgMigratePreviewResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '获取迁服预检失败'));
      return;
    }
    const cdSec = Number(resp.cooldown_remain_sec ?? 0);
    migratePreview.value = {
      currentSectorId: Number(resp.current_sector_id ?? 1),
      cooldownEndMs: cdSec > 0 ? game.logicalNowMs() + cdSec * 1000 : 0,
      hasAlliance: !resp.no_alliance_ok,
      hasActiveMarch: !resp.no_march_ok,
      needItemId: 50401,
      haveItemCount: Number(resp.migrate_item_count ?? 0),
      targets: (resp.targets ?? []).map((t) => ({
        sectorId: Number(t.sector_id ?? 0),
        sectorName: t.sector_name || '',
        allowMigrateIn: Boolean(t.allow_migrate_in),
        hasExistingRole: Boolean(t.has_role),
        healthy: Number(t.status ?? 1) === 1,
        rejectReason: t.has_role ? '目标服已存在角色' : !t.allow_migrate_in ? '目标服暂未开放迁入' : '',
      })),
    };
  }

  async function executeMigrateServer(targetSectorId: number): Promise<boolean> {
    const game = useGameStore();
    const reqBytes = C.SlgMigrateServerReq.encode(
      C.SlgMigrateServerReq.create({ target_sector_id: targetSectorId }),
    ).finish();
    const respBytes = await game.socket.request(MsgId.SLG_MIGRATE_SERVER_REQ, MsgId.SLG_MIGRATE_SERVER_RESP, reqBytes);
    const resp = C.SlgMigrateServerResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '永久迁服失败'));
      return false;
    }
    return true;
  }

  async function fetchKvkInfo(): Promise<void> {
    const game = useGameStore();
    const respBytes = await game.socket.request(MsgId.SLG_KVK_INFO_REQ, MsgId.SLG_KVK_INFO_RESP, new Uint8Array());
    const resp = C.SlgKvkInfoResp.decode(respBytes);
    if (resp.code === ErrorCode.ERROR_CODE_OK) {
      kvkInfo.value = {
        seasonId: Number(resp.season_id ?? 1),
        seasonName: resp.season_name || 'S1 王座之战',
        phase: Number(resp.phase ?? 0),
        phaseEndTimeMs: Number(resp.phase_end_time_ms ?? 0),
        kvkServerId: Number(resp.kvk_server_id ?? 1001),
        inKvkNow: Boolean(resp.in_kvk_server),
        myKvkScore: Number(resp.my_kvk_score ?? 0),
        sectorScores: (resp.sector_scores ?? []).map((s) => ({
          sectorId: Number(s.sector_id ?? 0),
          sectorName: s.sector_name || '',
          totalScore: Number(s.score ?? 0),
          totalKills: Number(s.total_kills ?? 0),
          wonderHeld: false,
        })),
      };
    }
  }

  async function enterKvk(): Promise<boolean> {
    const game = useGameStore();
    const respBytes = await game.socket.request(MsgId.SLG_KVK_ENTER_REQ, MsgId.SLG_KVK_ENTER_RESP, new Uint8Array());
    const resp = C.SlgKvkEnterResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '进入 KvK 战场失败'));
      return false;
    }
    return true;
  }

  async function exitKvk(): Promise<boolean> {
    const game = useGameStore();
    const respBytes = await game.socket.request(MsgId.SLG_KVK_EXIT_REQ, MsgId.SLG_KVK_EXIT_RESP, new Uint8Array());
    const resp = C.SlgKvkExitResp.decode(respBytes);
    if (resp.code !== ErrorCode.ERROR_CODE_OK) {
      game.showToast(getErrorText(resp.code, '返回本服失败'));
      return false;
    }
    return true;
  }

  return {
    city,
    objsMap,
    troopsMap,
    troopSyncAtMs,
    linesMap,
    battlesMap,
    macroMap,
    selectedObjDetail,
    rallies,
    bookmarks,
    attackWarns,
    wonderInfo,
    migratePreview,
    kvkInfo,
    searchBeacon,
    focusRequest,
    objsList,
    troopsList,
    linesList,
    battlesList,
    myTroops,
    myParticipatingRallies,
    myAllyRallyArmies,
    resetWorldState,
    requestFocus,
    handleSlgPush,
    fetchCityInfo,
    collectResources,
    upgradeBuilding,
    speedupQueue,
    researchTech,
    trainTroop,
    healWounded,
    recruitHero,
    upgradeHero,
    starUpHero,
    skillUpHero,
    saveFormation,
    subscribeViewport,
    fetchObjDetail,
    searchMapObj,
    createMarch,
    redirectMarch,
    speedupMarch,
    recallMarch,
    scoutTarget,
    relocateCity,
    openPeaceShield,
    fetchBookmarks,
    addBookmark,
    removeBookmark,
    fetchRallies,
    createRally,
    joinRally,
    kickOrCancelRally,
    fetchWonderInfo,
    startMonsterSiege,
    fetchMigratePreview,
    executeMigrateServer,
    fetchKvkInfo,
    enterKvk,
    exitKvk,
  };
});
