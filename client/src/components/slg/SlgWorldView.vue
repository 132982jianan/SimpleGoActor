<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, computed } from 'vue';
import { useGameStore } from '../../stores/gameStore';
import { useSlgStore } from '../../stores/slgStore';
import {
  SlgMarchType,
  SlgMapObjType,
  type SlgMapObjView,
  type SlgRallyView,
  type SlgTroopView,
} from '../../stores/slgTypes';
import {
  renderSlgWorldFrame,
  screenToWorld,
  worldToScreen,
  computeVisibleWorldBounds,
  type SlgCameraState,
  type SlgSpriteAtlas,
} from '../../slg/slgWorldRenderer';

import SlgInnerCityView from './SlgInnerCityView.vue';
import SlgMarchModal from './SlgMarchModal.vue';
import SlgAllianceWarModal from './SlgAllianceWarModal.vue';
import SlgMigrateDialog from './SlgMigrateDialog.vue';
import SlgKvkDialog from './SlgKvkDialog.vue';
import AllianceModal from '../panels/AllianceModal.vue';
import BagModal from '../panels/BagModal.vue';
import MailModal from '../panels/MailModal.vue';
import BulletinModal from '../panels/BulletinModal.vue';
import RankModal from '../panels/RankModal.vue';
import ChatDrawer from '../panels/ChatDrawer.vue';
import GmDebugDrawer from '../panels/GmDebugDrawer.vue';

// 静态导入全部 2.5D 大地图精灵（38 个美术资源由 Vite 打包）
import spCastle from '../../assets/slg/castle.png';
import spWonder from '../../assets/slg/wonder.png';
import spDragonLair from '../../assets/slg/dragon_lair.png';
import spFarm from '../../assets/slg/farm.png';
import spBarbarian from '../../assets/slg/barbarian_camp.png';
import spEnvTrees from '../../assets/slg/env_trees.png';
import spEnvMountain from '../../assets/slg/env_mountain.png';
import spWood from '../../assets/slg/city/b_wood.png';
import spStone from '../../assets/slg/city/b_stone.png';
import spGold from '../../assets/slg/city/b_gold.png';
import spWall from '../../assets/slg/city/b_wall.png';
import spEmbassy from '../../assets/slg/city/b_embassy.png';
import spMage from '../../assets/slg/city/b_mage.png';
import spAcademy from '../../assets/slg/city/b_academy.png';
import spUnitInf from '../../assets/slg/unit_infantry.png';
import spUnitCav from '../../assets/slg/unit_cavalry.png';
import spUnitArc from '../../assets/slg/unit_archer.png';
import spUnitMag from '../../assets/slg/unit_mage.png';
import spInfWalk from '../../assets/slg/world/unit_infantry_walk.png';
import spCavWalk from '../../assets/slg/world/unit_cavalry_walk.png';
import spArcWalk from '../../assets/slg/world/unit_archer_walk.png';
import spMagWalk from '../../assets/slg/world/unit_mage_walk.png';
import spInfBack from '../../assets/slg/world/unit_infantry_walk_back.png';
import spCavBack from '../../assets/slg/world/unit_cavalry_walk_back.png';
import spArcBack from '../../assets/slg/world/unit_archer_walk_back.png';
import spMagBack from '../../assets/slg/world/unit_mage_walk_back.png';
import spInfAtk from '../../assets/slg/world/unit_infantry_attack.png';
import spCavAtk from '../../assets/slg/world/unit_cavalry_attack.png';
import spArcAtk from '../../assets/slg/world/unit_archer_attack.png';
import spMagAtk from '../../assets/slg/world/unit_mage_attack.png';

const game = useGameStore();
const slg = useSlgStore();

const canvasRef = ref<HTMLCanvasElement | null>(null);
const camera = ref<SlgCameraState>({
  centerX: 100,
  centerY: 100,
  zoom: 1.0,
  targetZoom: 1.0,
});

// UI 弹窗与抽屉状态
const showInnerCity = ref(false);
const showWarModal = ref(false);
const showAllianceModal = ref(false);
const showBagModal = ref(false);
const showMailModal = ref(false);
const showBulletinModal = ref(false);
const showRankModal = ref(false);
const showMigrateModal = ref(false);
const showKvkModal = ref(false);
const showChatDrawer = ref(false);
const showGmModal = ref(false);
const showRadarBox = ref(false);
const showGridCoords = ref(false);

// 选中状态（实体 / 部队 / 空地）
const selectedObjId = ref<string | null>(null);
const selectedTroopId = ref<string | null>(null);
const selectedTile = ref<{ x: number; y: number } | null>(null);
const redirectModeTroopId = ref<string | null>(null);

// 出征 / 集结弹窗参数
const marchModal = ref({
  visible: false,
  mode: 'march' as 'march' | 'rallyCreate' | 'rallyJoin',
  marchType: SlgMarchType.SLG_MARCH_ATTACK_MONSTER as number,
  targetObjId: '0',
  targetTroopId: '0',
  rallyId: '0',
  targetName: '',
  targetX: 0,
  targetY: 0,
});

// 坐标跳转输入
const jumpX = ref(300);
const jumpY = ref(300);
const clockText = ref('');
const logicalNowMs = ref(game.logicalNowMs());
let lastRallyExpireRefreshMs = 0;

// 精灵图集
const sprites: SlgSpriteAtlas = {};
function loadSprite(key: keyof SlgSpriteAtlas, src: string) {
  const img = new Image();
  img.src = src;
  img.onload = () => {
    sprites[key] = img;
  };
}

const selectedObj = computed<SlgMapObjView | null>(() =>
  selectedObjId.value ? slg.objsMap[selectedObjId.value] || null : null,
);
const selectedTroop = computed<SlgTroopView | null>(() =>
  selectedTroopId.value ? slg.troopsMap[selectedTroopId.value] || null : null,
);
const isAllyObj = computed<boolean>(() => {
  const obj = selectedObj.value;
  if (!obj) return false;
  if (obj.ownerPlayerId && obj.ownerPlayerId === game.myPlayerId) return true;
  return Boolean(game.myAllianceId && obj.guildId && obj.guildId === game.myAllianceId);
});
const isAllyTroop = computed<boolean>(() => {
  const tr = selectedTroop.value;
  if (!tr) return false;
  if (tr.ownerPlayerId === game.myPlayerId) return true;
  return Boolean(game.myAllianceId && tr.guildId && tr.guildId === game.myAllianceId);
});

let rafId = 0;
let clockTimer = 0;
let rallyPollTimer = 0;
let lastSubTime = 0;
let lastSubKey = '';
let lastSubLod = -1;
let isDragging = false;
let dragMoved = false;
let dragStartX = 0;
let dragStartY = 0;
let dragStartCamX = 0;
let dragStartCamY = 0;
let zoomAnchor: { sx: number; sy: number; wx: number; wy: number } | null = null;

function resolveZoomLod(zoom: number): number {
  // 与 protobuf/client/slg_map.proto 保持一致：0=近景战术 1=中景穿云 2=远景战略沙盘
  if (zoom < 0.38) return 2;
  if (zoom < 0.9) return 1;
  return 0;
}

function syncViewportIfNeeded(force = false) {
  const canvas = canvasRef.value;
  if (!canvas || canvas.clientWidth <= 0 || canvas.clientHeight <= 0 || !game.socket.isConnected()) return;

  // 若正在从穿云沙盘拉近至战术层，提前用 targetZoom 预拉取实体，避免穿云瞬间空屏
  const effectiveZoom =
    camera.value.zoom < 0.38 && camera.value.targetZoom >= 0.38
      ? camera.value.targetZoom
      : camera.value.zoom;
  const lod = resolveZoomLod(effectiveZoom);
  const now = performance.now();
  const lodChanged = lod !== lastSubLod;
  if (!force && !lodChanged && now - lastSubTime < 280) return;

  const queryCam: SlgCameraState =
    effectiveZoom === camera.value.zoom
      ? camera.value
      : { ...camera.value, zoom: effectiveZoom };
  const bounds = computeVisibleWorldBounds(queryCam, canvas.clientWidth, canvas.clientHeight, 600);
  const key =
    lod >= 2
      ? `macro,${lod}`
      : `${Math.floor(bounds.minX / 8)},${Math.floor(bounds.minY / 8)},${Math.floor(bounds.maxX / 8)},${Math.floor(bounds.maxY / 8)},${lod}`;
  if (!force && key === lastSubKey) return;

  lastSubTime = now;
  lastSubKey = key;
  lastSubLod = lod;
  void slg.subscribeViewport(bounds.minX, bounds.minY, bounds.maxX, bounds.maxY, lod);
}

function focusOn(x: number, y: number, zoom?: number) {
  zoomAnchor = null;
  const clampedX = Math.max(0, Math.min(599, x));
  const clampedY = Math.max(0, Math.min(599, y));
  camera.value.centerX = clampedX;
  camera.value.centerY = clampedY;
  jumpX.value = Math.round(clampedX);
  jumpY.value = Math.round(clampedY);
  if (zoom !== undefined) {
    camera.value.targetZoom = Math.max(0.12, Math.min(2.35, zoom));
  }
  syncViewportIfNeeded(true);
}

function switchZoomPreset(targetZoom: number) {
  zoomAnchor = null;
  camera.value.targetZoom = Math.max(0.12, Math.min(2.35, targetZoom));
  syncViewportIfNeeded(true);
}

watch(
  () => [slg.city?.cityObjId, slg.city?.cityX, slg.city?.cityY] as const,
  ([newObjId, newX, newY], oldVal) => {
    const [oldObjId, oldX, oldY] = oldVal ?? [];
    if (newObjId && newX !== undefined && newY !== undefined && (newObjId !== oldObjId || newX !== oldX || newY !== oldY)) {
      focusOn(newX, newY, 1.05);
    }
  },
  { immediate: true },
);

watch(
  () => slg.focusRequest?.seq,
  () => {
    if (slg.focusRequest) {
      focusOn(slg.focusRequest.x, slg.focusRequest.y, slg.focusRequest.zoom);
    }
  },
);

function renderLoop(nowMs: number) {
  const canvas = canvasRef.value;
  if (canvas) {
    const dpr = window.devicePixelRatio || 1;
    const w = canvas.clientWidth;
    const h = canvas.clientHeight;
    if (canvas.width !== Math.floor(w * dpr) || canvas.height !== Math.floor(h * dpr)) {
      canvas.width = Math.floor(w * dpr);
      canvas.height = Math.floor(h * dpr);
    }
    const ctx = canvas.getContext('2d');
    if (ctx) {
      // 指数平滑缩放阻尼 + 鼠标指针世界坐标锚定（实现真正指哪放哪的无极缩放）
      const diff = camera.value.targetZoom - camera.value.zoom;
      if (Math.abs(diff) > 0.0005) {
        camera.value.zoom += diff * 0.22;
        if (zoomAnchor && camera.value.zoom >= 0.36) {
          const after = screenToWorld(zoomAnchor.sx, zoomAnchor.sy, camera.value, w, h);
          camera.value.centerX = Math.max(0, Math.min(599, camera.value.centerX + (zoomAnchor.wx - after.wx)));
          camera.value.centerY = Math.max(0, Math.min(599, camera.value.centerY + (zoomAnchor.wy - after.wy)));
        }
      } else {
        camera.value.zoom = camera.value.targetZoom;
        zoomAnchor = null;
      }

      // 仅在己方主城附近继续深度放大 >= 2.25 时自动穿入内城视图（观察其他目标时保持战术特写）
      if (camera.value.zoom >= 2.25 && !showInnerCity.value && slg.city) {
        const distToMyCity = Math.hypot(camera.value.centerX - slg.city.cityX, camera.value.centerY - slg.city.cityY);
        if (distToMyCity <= 18) {
          zoomAnchor = null;
          camera.value.targetZoom = 1.35;
          camera.value.zoom = 1.35;
          showInnerCity.value = true;
        }
      }

      ctx.save();
      ctx.scale(dpr, dpr);
      renderSlgWorldFrame({
        ctx,
        width: w,
        height: h,
        mapSize: 600,
        camera: camera.value,
        nowMs,
        serverTimeOffsetMs: game.serverTimeOffsetMs,
        myPlayerId: game.myPlayerId,
        myGuildId: game.myAllianceId,
        selectedObjId: selectedObjId.value,
        selectedTroopId: selectedTroopId.value,
        objs: slg.objsList,
        troops: slg.troopsList,
        troopSyncAtMs: slg.troopSyncAtMs,
        lines: slg.linesList,
        rallies: slg.rallies,
        battles: slg.battlesList,
        macro: slg.macroMap,
        sprites,
        showGridCoords: showGridCoords.value,
        searchBeacon: slg.searchBeacon,
        selectedTile: selectedTile.value,
      });
      ctx.restore();
    }
    syncViewportIfNeeded(false);
  }
  rafId = window.requestAnimationFrame(renderLoop);
}

onMounted(() => {
  loadSprite('castle', spCastle);
  loadSprite('wonder', spWonder);
  loadSprite('dragonLair', spDragonLair);
  loadSprite('farm', spFarm);
  loadSprite('wood', spWood);
  loadSprite('stone', spStone);
  loadSprite('gold', spGold);
  loadSprite('barbarian', spBarbarian);
  loadSprite('wall', spWall);
  loadSprite('embassy', spEmbassy);
  loadSprite('mage', spMage);
  loadSprite('academy', spAcademy);
  loadSprite('envTrees', spEnvTrees);
  loadSprite('envMountain', spEnvMountain);
  loadSprite('unitInfantry', spUnitInf);
  loadSprite('unitCavalry', spUnitCav);
  loadSprite('unitArcher', spUnitArc);
  loadSprite('unitMage', spUnitMag);
  loadSprite('unitInfantryWalk', spInfWalk);
  loadSprite('unitCavalryWalk', spCavWalk);
  loadSprite('unitArcherWalk', spArcWalk);
  loadSprite('unitMageWalk', spMagWalk);
  loadSprite('unitInfantryWalkBack', spInfBack);
  loadSprite('unitCavalryWalkBack', spCavBack);
  loadSprite('unitArcherWalkBack', spArcBack);
  loadSprite('unitMageWalkBack', spMagBack);
  loadSprite('unitInfantryAttack', spInfAtk);
  loadSprite('unitCavalryAttack', spCavAtk);
  loadSprite('unitArcherAttack', spArcAtk);
  loadSprite('unitMageAttack', spMagAtk);

  if (slg.city) {
    focusOn(slg.city.cityX, slg.city.cityY, 1.05);
  } else {
    syncViewportIfNeeded(true);
  }

  clockTimer = window.setInterval(() => {
    const cur = game.logicalNowMs();
    logicalNowMs.value = cur;
    const d = new Date(cur);
    clockText.value = d.toTimeString().slice(0, 8);
    if (
      game.myAllianceId &&
      slg.rallies.some((r) => r.state === 1 && cur >= r.launchTimeMs) &&
      Date.now() - lastRallyExpireRefreshMs >= 2000
    ) {
      lastRallyExpireRefreshMs = Date.now();
      void slg.fetchRallies();
    }
  }, 500);

  if (game.myAllianceId) {
    void slg.fetchRallies();
  }
  rallyPollTimer = window.setInterval(() => {
    if (game.myAllianceId && game.socket.isConnected()) {
      void slg.fetchRallies();
    }
  }, 8000);

  rafId = window.requestAnimationFrame(renderLoop);
});

onUnmounted(() => {
  window.cancelAnimationFrame(rafId);
  window.clearInterval(clockTimer);
  window.clearInterval(rallyPollTimer);
});

// ==================== 画布交互（拖拽 / 滚轮无极缩放 / 点击选点） ====================

function onPointerDown(e: PointerEvent) {
  zoomAnchor = null;
  isDragging = true;
  dragMoved = false;
  dragStartX = e.clientX;
  dragStartY = e.clientY;
  dragStartCamX = camera.value.centerX;
  dragStartCamY = camera.value.centerY;
}

function onPointerMove(e: PointerEvent) {
  if (!isDragging) return;
  const dx = e.clientX - dragStartX;
  const dy = e.clientY - dragStartY;
  if (Math.hypot(dx, dy) > 5) dragMoved = true;

  const canvas = canvasRef.value;
  if (!canvas) return;
  const p0 = screenToWorld(dragStartX, dragStartY, { ...camera.value, centerX: dragStartCamX, centerY: dragStartCamY }, canvas.clientWidth, canvas.clientHeight);
  const p1 = screenToWorld(e.clientX, e.clientY, { ...camera.value, centerX: dragStartCamX, centerY: dragStartCamY }, canvas.clientWidth, canvas.clientHeight);
  camera.value.centerX = Math.max(0, Math.min(599, dragStartCamX - (p1.wx - p0.wx)));
  camera.value.centerY = Math.max(0, Math.min(599, dragStartCamY - (p1.wy - p0.wy)));
}

function onPointerUp(e: PointerEvent) {
  if (!isDragging) return;
  isDragging = false;
  if (!dragMoved) {
    handleCanvasClick(e.clientX, e.clientY);
  }
}

function onWheel(e: WheelEvent) {
  e.preventDefault();
  if (e.deltaY === 0) return;

  const canvas = canvasRef.value;
  if (canvas && canvas.clientWidth > 0 && canvas.clientHeight > 0 && camera.value.zoom >= 0.36) {
    const rect = canvas.getBoundingClientRect();
    const sx = e.clientX - rect.left;
    const sy = e.clientY - rect.top;
    const worldPt = screenToWorld(sx, sy, camera.value, canvas.clientWidth, canvas.clientHeight);
    zoomAnchor = {
      sx,
      sy,
      wx: Math.max(0, Math.min(599, worldPt.wx)),
      wy: Math.max(0, Math.min(599, worldPt.wy)),
    };
  } else {
    zoomAnchor = null;
  }

  // 按 deltaY 比例连续指数缩放，同时兼容鼠标滚轮与高精度触控板
  const clampedDelta = Math.max(-140, Math.min(140, e.deltaY));
  const factor = Math.exp(-clampedDelta * 0.0018);
  camera.value.targetZoom = Math.max(0.12, Math.min(2.35, camera.value.targetZoom * factor));
}

function handleCanvasClick(clientX: number, clientY: number) {
  const canvas = canvasRef.value;
  if (!canvas) return;
  const rect = canvas.getBoundingClientRect();
  const sx = clientX - rect.left;
  const sy = clientY - rect.top;
  const w = canvas.clientWidth;
  const h = canvas.clientHeight;

  // 穿云战略沙盘模式：点击沙盘内任意坐标直接飞入战术视角
  if (camera.value.zoom < 0.34) {
    const pad = 54;
    const size = Math.min(w - pad * 2, h - pad * 2);
    const ox = (w - size) * 0.5;
    const oy = (h - size) * 0.5;
    if (size > 0 && sx >= ox && sx <= ox + size && sy >= oy && sy <= oy + size) {
      const tx = Math.max(0, Math.min(599, Math.round(((sx - ox) / size) * 600)));
      const ty = Math.max(0, Math.min(599, Math.round(((sy - oy) / size) * 600)));
      focusOn(tx, ty, 1.05);
    }
    return;
  }

  const { wx, wy } = screenToWorld(sx, sy, camera.value, w, h);
  const tx = Math.max(0, Math.min(599, Math.round(wx)));
  const ty = Math.max(0, Math.min(599, Math.round(wy)));

  // 若正处于改道/换目标模式，优先执行自由行军改道！
  if (redirectModeTroopId.value) {
    const tid = redirectModeTroopId.value;
    redirectModeTroopId.value = null;
    // 检查是否点击了敌方部队
    let hitTroopId = '0';
    for (const tr of slg.troopsList) {
      if (tr.troopId === tid) continue;
      const p = worldToScreen(tr.curX / 100, tr.curY / 100, camera.value, w, h);
      if (Math.hypot(p.sx - sx, p.sy - sy) < 32) {
        hitTroopId = tr.troopId;
        break;
      }
    }
    void slg.redirectMarch(tid, tx, ty, '0', hitTroopId);
    return;
  }

  // 1. 优先命中在外部队
  for (const tr of slg.troopsList) {
    const p = worldToScreen(tr.curX / 100, tr.curY / 100, camera.value, w, h);
    if (Math.hypot(p.sx - sx, p.sy - sy) < 28) {
      selectedTroopId.value = tr.troopId;
      selectedObjId.value = null;
      selectedTile.value = null;
      return;
    }
  }

  // 2. 命中大地图实体
  let bestObj: SlgMapObjView | null = null;
  let bestDist = 42;
  for (const obj of slg.objsList) {
    const p = worldToScreen(obj.x, obj.y, camera.value, w, h);
    const d = Math.hypot(p.sx - sx, p.sy - sy);
    if (d < bestDist) {
      bestDist = d;
      bestObj = obj;
    }
  }
  if (bestObj) {
    selectedObjId.value = bestObj.objId;
    selectedTroopId.value = null;
    selectedTile.value = null;
    void slg.fetchObjDetail(bestObj.objId);
    return;
  }

  // 3. 选中空地格
  selectedObjId.value = null;
  selectedTroopId.value = null;
  slg.selectedObjDetail = null;
  selectedTile.value = { x: tx, y: ty };
}

function openMarch(marchType: number, targetName: string, x: number, y: number, targetObjId = '0', targetTroopId = '0') {
  marchModal.value = {
    visible: true,
    mode: 'march',
    marchType,
    targetObjId,
    targetTroopId,
    rallyId: '0',
    targetName,
    targetX: x,
    targetY: y,
  };
}

function openRallyCreate(obj: SlgMapObjView) {
  if (!game.myAllianceId) {
    game.showToast('请先加入或创建联盟后再发起联盟集结！');
    showAllianceModal.value = true;
    return;
  }
  marchModal.value = {
    visible: true,
    mode: 'rallyCreate',
    marchType: SlgMarchType.SLG_MARCH_RALLY_START,
    targetObjId: obj.objId,
    targetTroopId: '0',
    rallyId: '0',
    targetName: obj.name,
    targetX: obj.x,
    targetY: obj.y,
  };
}

function openRallyJoin(rallyId: string, targetName: string, x: number, y: number) {
  marchModal.value = {
    visible: true,
    mode: 'rallyJoin',
    marchType: SlgMarchType.SLG_MARCH_RALLY_JOIN,
    targetObjId: '0',
    targetTroopId: '0',
    rallyId,
    targetName,
    targetX: x,
    targetY: y,
  };
}

function rallyRemainSec(launchTimeMs: number): number {
  return Math.max(0, Math.ceil((launchTimeMs - logicalNowMs.value) / 1000));
}

function myRallyMember(rally: SlgRallyView) {
  return rally.members.find((m) => m.playerId === game.myPlayerId) ?? null;
}

function onMarchSubmitted() {
  if (marchModal.value.mode === 'rallyJoin' && slg.city) {
    focusOn(slg.city.cityX, slg.city.cityY, 0.95);
  }
}

function isRallyMarchType(marchType: number): boolean {
  return (
    marchType === SlgMarchType.SLG_MARCH_RALLY_JOIN ||
    marchType === SlgMarchType.SLG_MARCH_RALLY_START
  );
}

function isResourceNode(objType: number): boolean {
  return objType >= SlgMapObjType.SLG_MAP_OBJ_FARM_NODE && objType <= SlgMapObjType.SLG_MAP_OBJ_GOLD_NODE;
}

function isStrategicBuilding(objType: number): boolean {
  return objType >= SlgMapObjType.SLG_MAP_OBJ_ALLIANCE_FLAG && objType <= SlgMapObjType.SLG_MAP_OBJ_WONDER;
}
</script>

<template>
  <div class="world-container">
    <canvas
      ref="canvasRef"
      class="world-canvas"
      @pointerdown="onPointerDown"
      @pointermove="onPointerMove"
      @pointerup="onPointerUp"
      @pointerleave="isDragging = false"
      @wheel.prevent="onWheel"
    />

    <!-- 顶部帝国 HUD -->
    <div class="top-hud">
      <div class="lord-pill" @click="slg.city && focusOn(slg.city.cityX, slg.city.cityY, 1.1)">
        <div class="srv-badge" :class="{ kvk: game.isKvkServer }">
          {{ game.isKvkServer ? `⚔️ KvK S${game.currentServerId}` : `S${game.currentServerId}` }}
        </div>
        <div class="lord-info">
          <div class="l-name">
            <span v-if="game.brief?.allianceTag" class="a-tag">[{{ game.brief.allianceTag }}]</span>
            {{ game.brief?.nickname || game.account }}
          </div>
          <div class="l-sub">
            主城 Lv.{{ game.brief?.castleLevel || 1 }} · ⚔️ {{ (slg.city?.attrs.power ?? game.brief?.power ?? 0).toLocaleString() }}
          </div>
        </div>
      </div>

      <div class="res-bar" v-if="slg.city">
        <span class="res-chip">🌾 {{ slg.city.food.toLocaleString() }}</span>
        <span class="res-chip">🪵 {{ slg.city.wood.toLocaleString() }}</span>
        <span class="res-chip">🪨 {{ slg.city.stone.toLocaleString() }}</span>
        <span class="res-chip">🪙 {{ slg.city.gold.toLocaleString() }}</span>
        <span class="res-chip stamina">⚡ {{ slg.city.stamina }}/{{ slg.city.maxStamina }}</span>
      </div>

      <div class="right-meta">
        <span class="clock-pill">🕒 {{ clockText }}</span>
        <button class="slg-btn-secondary mini" @click="game.logoutToLogin()">换服</button>
      </div>
    </div>

    <!-- 敌袭告警横幅 -->
    <div v-if="slg.attackWarns.length > 0" class="attack-warn-banner">
      ⚠️ 敌袭告警：{{ slg.attackWarns[0].attackerName }} 正在逼近 ({{ slg.attackWarns[0].targetX }}, {{ slg.attackWarns[0].targetY }})！
      <button class="slg-btn-secondary mini" @click="focusOn(slg.attackWarns[0].targetX, slg.attackWarns[0].targetY, 1.2)">定位</button>
    </div>

    <!-- 改道模式提示 -->
    <div v-if="redirectModeTroopId" class="redirect-banner">
      🎯 自由行军改道中：点击大地图任意坐标或敌军部队即可立即改道！
      <button class="slg-btn-secondary mini" @click="redirectModeTroopId = null">取消</button>
    </div>

    <!-- 左侧：坐标跳转 + 雷达搜索 + 我的在外部队 -->
    <div class="left-stack">
      <div class="mini-panel">
        <div class="coord-row">
          <input type="number" v-model.number="jumpX" class="coord-in" />
          <input type="number" v-model.number="jumpY" class="coord-in" />
          <button class="slg-btn mini" @click="focusOn(jumpX, jumpY, 1.1)">飞往</button>
          <button class="slg-btn-secondary mini" @click="slg.city && focusOn(slg.city.cityX, slg.city.cityY, 1.1)">回城</button>
        </div>
        <div class="coord-row">
          <button
            :class="camera.targetZoom < 0.38 ? 'slg-btn mini' : 'slg-btn-secondary mini'"
            @click="switchZoomPreset(0.22)"
          >
            🔭 穿云沙盘
          </button>
          <button
            :class="camera.targetZoom >= 0.38 ? 'slg-btn mini' : 'slg-btn-secondary mini'"
            @click="switchZoomPreset(1.05)"
          >
            🔍 战术视角
          </button>
          <button class="slg-btn-secondary mini" @click="showRadarBox = !showRadarBox">📡 雷达</button>
          <button class="slg-btn-secondary mini" @click="showGridCoords = !showGridCoords">网格</button>
        </div>
      </div>

      <!-- 雷达快速搜索 -->
      <div v-if="showRadarBox" class="mini-panel radar-box">
        <div class="panel-t">📡 周边目标雷达搜索</div>
        <div class="radar-grid">
          <button class="slg-btn-secondary mini" @click="slg.searchMapObj(6, 0)">👹 蛮族野怪</button>
          <button class="slg-btn-secondary mini" @click="slg.searchMapObj(7, 0)">🐉 暗焰巨龙</button>
          <button class="slg-btn-secondary mini" @click="slg.searchMapObj(2, 0)">🌾 粮食矿</button>
          <button class="slg-btn-secondary mini" @click="slg.searchMapObj(3, 0)">🪵 木材矿</button>
          <button class="slg-btn-secondary mini" @click="slg.searchMapObj(4, 0)">🪨 石料矿</button>
          <button class="slg-btn-secondary mini" @click="slg.searchMapObj(5, 0)">🪙 金矿</button>
          <button class="slg-btn-secondary mini" @click="slg.searchMapObj(13, 0)">✨ 远古遗迹</button>
          <button class="slg-btn-secondary mini" @click="focusOn(300, 300, 1.0)">👑 帝国王座</button>
        </div>
      </div>

      <!-- 书签快捷 -->
      <div v-if="slg.bookmarks.length > 0" class="mini-panel">
        <div class="panel-t">⭐ 坐标书签 ({{ slg.bookmarks.length }})</div>
        <div v-for="bm in slg.bookmarks.slice(0, 4)" :key="bm.id" class="bm-row">
          <span class="bm-link" @click="focusOn(bm.x, bm.y, 1.1)">{{ bm.label }} ({{ bm.x }},{{ bm.y }})</span>
          <button class="x-btn" @click="slg.removeBookmark(bm.id)">×</button>
        </div>
      </div>

      <!-- 己方活跃部队与参与中的集结队列 -->
      <div
        v-if="slg.myParticipatingRallies.length > 0 || slg.myTroops.length > 0 || slg.myAllyRallyArmies.length > 0"
        class="mini-panel"
      >
        <div class="panel-t">
          ⚔️ 我的在外部队 ({{ slg.myParticipatingRallies.length + slg.myTroops.length + slg.myAllyRallyArmies.length }})
        </div>

        <!-- 集结准备队列（队长待命 / 盟友驰援或已入城待命） -->
        <div v-for="r in slg.myParticipatingRallies" :key="`rally-${r.rallyId}`" class="troop-item rally-queue-item">
          <div
            class="tr-head"
            @click="focusOn(r.leaderCityX > 0 ? r.leaderCityX : r.targetX, r.leaderCityY > 0 ? r.leaderCityY : r.targetY, 1.15)"
          >
            <strong>🚩 集结 · {{ r.targetName }}</strong>
            <span class="rally-cd-pill">
              {{ rallyRemainSec(r.launchTimeMs) > 0 ? `${rallyRemainSec(r.launchTimeMs)}s 发车` : '发车中...' }}
            </span>
          </div>
          <div class="tr-sub">
            {{
              r.leaderPlayerId === game.myPlayerId
                ? '👑 队长待命'
                : myRallyMember(r)?.arrived
                  ? '✓ 已入队长城待命'
                  : '🏃 驰援队长城中'
            }}
            · 我方 {{ (myRallyMember(r)?.troops ?? 0).toLocaleString() }} / 总 {{ r.totalTroops.toLocaleString() }}
          </div>
          <div class="tr-ops">
            <button
              v-if="r.leaderCityX > 0 || r.leaderCityY > 0"
              class="slg-btn-secondary mini"
              @click="focusOn(r.leaderCityX, r.leaderCityY, 1.15)"
            >
              队长城
            </button>
            <button class="slg-btn-secondary mini" @click="focusOn(r.targetX, r.targetY, 1.15)">目标</button>
            <button class="slg-btn-secondary mini" @click="showWarModal = true">详情</button>
            <button
              v-if="r.leaderPlayerId === game.myPlayerId"
              class="slg-btn-danger mini"
              @click="slg.kickOrCancelRally(r.rallyId, true)"
            >
              解散
            </button>
          </div>
        </div>

        <!-- 大地图上的己方行军/采集/战斗部队 -->
        <div v-for="tr in slg.myTroops" :key="tr.troopId" class="troop-item">
          <div class="tr-head" @click="focusOn(tr.curX / 100, tr.curY / 100, 1.25); selectedTroopId = tr.troopId">
            <strong>
              {{
                tr.marchType === SlgMarchType.SLG_MARCH_RALLY_START
                  ? '🚩 集结大军'
                  : tr.marchType === SlgMarchType.SLG_MARCH_RALLY_JOIN
                    ? '🚩 驰援集结'
                    : `部队 #${tr.troopId.slice(-4)}`
              }}
            </strong>
            <span>兵力 {{ tr.currentTroops }}/{{ tr.maxTroops }}</span>
          </div>
          <div class="tr-ops">
            <button v-if="!isRallyMarchType(tr.marchType)" class="slg-btn-secondary mini" @click="redirectModeTroopId = tr.troopId">改道</button>
            <button class="slg-btn-secondary mini" @click="slg.speedupMarch(tr.troopId)">加速</button>
            <button class="slg-btn-danger mini" @click="slg.recallMarch(tr.troopId)">撤军</button>
          </div>
        </div>

        <!-- 同盟已发车集结大军（供参战盟友实时追踪集结大军位置与兵力） -->
        <div v-for="tr in slg.myAllyRallyArmies" :key="`ally-rally-${tr.troopId}`" class="troop-item rally-queue-item">
          <div class="tr-head" @click="focusOn(tr.curX / 100, tr.curY / 100, 1.25); selectedTroopId = tr.troopId">
            <strong>🚩 {{ tr.ownerName }}</strong>
            <span>兵力 {{ tr.currentTroops }}/{{ tr.maxTroops }}</span>
          </div>
          <div class="tr-ops">
            <button class="slg-btn-secondary mini" @click="focusOn(tr.curX / 100, tr.curY / 100, 1.25)">追踪大军</button>
          </div>
        </div>
      </div>
    </div>

    <!-- 右下浮动交互卡片：选中实体 / 部队 / 空地 -->
    <div v-if="selectedObj" class="inspect-card">
      <div class="ic-head">
        <div>
          <strong>{{ selectedObj.name || `实体#${selectedObj.objId}` }}</strong>
          <span class="ic-lv"> Lv.{{ selectedObj.level }}</span>
          <div class="ic-sub">
            坐标 ({{ selectedObj.x }}, {{ selectedObj.y }})
            <span v-if="selectedObj.guildName"> · [{{ selectedObj.guildName }}]</span>
            <span v-if="selectedObj.crossShadow"> · 👻 跨服虚影免战中</span>
          </div>
        </div>
        <button class="modal-close" @click="selectedObjId = null">×</button>
      </div>

      <div v-if="slg.selectedObjDetail && slg.selectedObjDetail.brief.objId === selectedObj.objId" class="ic-detail">
        <div v-if="slg.selectedObjDetail.totalResource > 0">
          矿点储量：{{ slg.selectedObjDetail.remainResource.toLocaleString() }} / {{ slg.selectedObjDetail.totalResource.toLocaleString() }}
          <span v-if="slg.selectedObjDetail.gatheringPlayerName">（{{ slg.selectedObjDetail.gatheringPlayerName }} 采集中）</span>
        </div>
        <div v-if="slg.selectedObjDetail.garrisonTroopCount > 0">
          守军/驻防兵力：{{ slg.selectedObjDetail.garrisonTroopCount.toLocaleString() }}
        </div>
        <div v-if="slg.selectedObjDetail.maxWallHp > 0">
          城墙耐久：{{ slg.selectedObjDetail.wallHp }} / {{ slg.selectedObjDetail.maxWallHp }}
        </div>
      </div>

      <div class="ic-actions">
        <!-- 己方主城 -->
        <template v-if="selectedObj.objType === 1 && selectedObj.ownerPlayerId === game.myPlayerId">
          <button class="slg-btn" @click="showInnerCity = true">🏰 进入内城</button>
          <button class="slg-btn-secondary" @click="slg.openPeaceShield(50101)">🛡️ 开启护盾</button>
          <button class="slg-btn-secondary" @click="slg.relocateCity(1)">🎲 随机迁城</button>
        </template>
        <!-- 资源矿点 -->
        <template v-else-if="isResourceNode(selectedObj.objType)">
          <button class="slg-btn" @click="openMarch(SlgMarchType.SLG_MARCH_GATHER_RESOURCE, selectedObj.name, selectedObj.x, selectedObj.y, selectedObj.objId)">
            ⛏️ 派兵采集
          </button>
        </template>
        <!-- 远古遗迹 -->
        <template v-else-if="selectedObj.objType === 13">
          <button class="slg-btn" @click="openMarch(SlgMarchType.SLG_MARCH_EXPLORE_DISCOVERY, selectedObj.name, selectedObj.x, selectedObj.y, selectedObj.objId)">
            ✨ 探索遗迹
          </button>
        </template>
        <!-- 野怪 / 巨龙 Boss / 敌方主城 / 盟友主城 / 战略据点 -->
        <template v-else>
          <button
            v-if="!isAllyObj"
            class="slg-btn"
            @click="
              openMarch(
                selectedObj.objType === 1
                  ? SlgMarchType.SLG_MARCH_ATTACK_CITY
                  : isStrategicBuilding(selectedObj.objType)
                    ? SlgMarchType.SLG_MARCH_ATTACK_BUILDING
                    : SlgMarchType.SLG_MARCH_ATTACK_MONSTER,
                selectedObj.name,
                selectedObj.x,
                selectedObj.y,
                selectedObj.objId,
              )
            "
          >
            ⚔️ 攻击
          </button>
          <button v-if="!isAllyObj" class="slg-btn-secondary" @click="openRallyCreate(selectedObj)">🚩 发起集结</button>
          <button v-if="!isAllyObj" class="slg-btn-secondary" @click="slg.scoutTarget(selectedObj.objId, selectedObj.x, selectedObj.y)">🔍 斥候侦查</button>
          <button
            v-if="isAllyObj"
            class="slg-btn"
            @click="openMarch(SlgMarchType.SLG_MARCH_REINFORCE_GARRISON, selectedObj.name, selectedObj.x, selectedObj.y, selectedObj.objId)"
          >
            🛡️ 增援驻防
          </button>
        </template>
        <button class="slg-btn-secondary" @click="slg.addBookmark(selectedObj.name || '标记点', selectedObj.x, selectedObj.y)">⭐ 收藏</button>
      </div>
    </div>

    <!-- 选中部队悬浮卡 -->
    <div v-else-if="selectedTroop" class="inspect-card">
      <div class="ic-head">
        <div>
          <strong>{{ selectedTroop.ownerName }} 的部队</strong>
          <div class="ic-sub">
            兵力 {{ selectedTroop.currentTroops }}/{{ selectedTroop.maxTroops }} · 位置 ({{ Math.round(selectedTroop.curX / 100) }}, {{ Math.round(selectedTroop.curY / 100) }})
          </div>
        </div>
        <button class="modal-close" @click="selectedTroopId = null">×</button>
      </div>
      <div class="ic-actions">
        <template v-if="selectedTroop.ownerPlayerId === game.myPlayerId">
          <button
            v-if="!isRallyMarchType(selectedTroop.marchType)"
            class="slg-btn"
            @click="redirectModeTroopId = selectedTroop.troopId; selectedTroopId = null"
          >
            🎯 自由改道
          </button>
          <button class="slg-btn-secondary" @click="slg.speedupMarch(selectedTroop.troopId)">⚡ 加速</button>
          <button class="slg-btn-danger" @click="slg.recallMarch(selectedTroop.troopId)">🏠 撤军回城</button>
        </template>
        <template v-else-if="!isAllyTroop">
          <button
            class="slg-btn-danger"
            @click="openMarch(SlgMarchType.SLG_MARCH_ATTACK_TROOP, selectedTroop.ownerName, Math.round(selectedTroop.curX / 100), Math.round(selectedTroop.curY / 100), '0', selectedTroop.troopId)"
          >
            ⚔️ 野外截击 PvP
          </button>
        </template>
      </div>
    </div>

    <!-- 选中空地悬浮卡 -->
    <div v-else-if="selectedTile" class="inspect-card">
      <div class="ic-head">
        <div>
          <strong>野外空地 ({{ selectedTile.x }}, {{ selectedTile.y }})</strong>
          <div class="ic-sub">可自由行军扎营、定点迁城或插联盟旗帜</div>
        </div>
        <button class="modal-close" @click="selectedTile = null">×</button>
      </div>
      <div class="ic-actions">
        <button class="slg-btn" @click="openMarch(SlgMarchType.SLG_MARCH_MOVE_AND_CAMP, `空地(${selectedTile.x},${selectedTile.y})`, selectedTile.x, selectedTile.y)">
          ⛺ 行军扎营
        </button>
        <button class="slg-btn-secondary" @click="slg.relocateCity(2, selectedTile.x, selectedTile.y); selectedTile = null">
          🏰 定点迁城
        </button>
        <button v-if="game.myAllianceId" class="slg-btn-secondary" @click="game.buildAllianceFlag(8, selectedTile.x, selectedTile.y); selectedTile = null">
          🚩 建联盟旗
        </button>
        <button class="slg-btn-secondary" @click="slg.addBookmark(`(${selectedTile.x},${selectedTile.y})`, selectedTile.x, selectedTile.y)">
          ⭐ 收藏
        </button>
      </div>
    </div>

    <!-- 底部功能导航栏 -->
    <div class="bottom-dock">
      <button class="dock-btn primary" @click="showInnerCity = true">🏰 内城</button>
      <button class="dock-btn" @click="showWarModal = true">
        ⚔️ 战争/集结
        <span v-if="slg.rallies.length > 0" class="red-dot">{{ slg.rallies.length }}</span>
      </button>
      <button class="dock-btn" @click="showAllianceModal = true">🚩 联盟</button>
      <button class="dock-btn" @click="showBagModal = true">🎒 背包</button>
      <button class="dock-btn" @click="showMailModal = true">
        ✉️ 邮件
        <span v-if="game.unreadMailCount > 0" class="red-dot">{{ game.unreadMailCount }}</span>
      </button>
      <button class="dock-btn" @click="showBulletinModal = true">📢 公告</button>
      <button class="dock-btn" @click="showRankModal = true">🏆 排行</button>
      <button class="dock-btn" @click="showMigrateModal = true">🌍 迁服</button>
      <button class="dock-btn kvk-btn" @click="showKvkModal = true">🔥 KvK</button>
      <button class="dock-btn" @click="showChatDrawer = !showChatDrawer">💬 聊天</button>
      <button class="dock-btn gm-btn" @click="showGmModal = true">🛠️ GM</button>
    </div>

    <!-- 全屏 2.5D 交互式内城实景视图 -->
    <SlgInnerCityView
      v-if="showInnerCity"
      @exit-city="showInnerCity = false"
      @open-alliance="showInnerCity = false; showAllianceModal = true"
      @open-migrate="showInnerCity = false; showMigrateModal = true"
      @open-kvk="showInnerCity = false; showKvkModal = true"
    />

    <!-- 所有 SLG 交互弹窗 -->
    <SlgMarchModal
      :visible="marchModal.visible"
      :mode="marchModal.mode"
      :march-type="marchModal.marchType"
      :target-obj-id="marchModal.targetObjId"
      :target-troop-id="marchModal.targetTroopId"
      :rally-id="marchModal.rallyId"
      :target-name="marchModal.targetName"
      :target-x="marchModal.targetX"
      :target-y="marchModal.targetY"
      @submitted="onMarchSubmitted"
      @close="marchModal.visible = false"
    />
    <SlgAllianceWarModal
      :visible="showWarModal"
      @close="showWarModal = false"
      @join-rally="openRallyJoin"
      @jump-to="(x, y) => focusOn(x, y, 1.15)"
    />
    <SlgMigrateDialog :visible="showMigrateModal" @close="showMigrateModal = false" />
    <SlgKvkDialog :visible="showKvkModal" @close="showKvkModal = false" />
    <AllianceModal :visible="showAllianceModal" @close="showAllianceModal = false" />
    <BagModal :visible="showBagModal" @close="showBagModal = false" />
    <MailModal :visible="showMailModal" @close="showMailModal = false" />
    <BulletinModal
      :visible="showBulletinModal"
      :sector-id="game.currentServerId"
      @close="showBulletinModal = false"
    />
    <RankModal :visible="showRankModal" @close="showRankModal = false" />
    <ChatDrawer :visible="showChatDrawer" @close="showChatDrawer = false" />
    <GmDebugDrawer :visible="showGmModal" @close="showGmModal = false" />
  </div>
</template>

<style scoped>
.world-container {
  position: relative;
  width: 100vw;
  height: 100vh;
  overflow: hidden;
  background: #1b2217;
}
.world-canvas {
  width: 100%;
  height: 100%;
  display: block;
  cursor: grab;
}
.world-canvas:active {
  cursor: grabbing;
}
.top-hud {
  position: fixed;
  top: 10px;
  left: 12px;
  right: 12px;
  z-index: 400;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  pointer-events: none;
  flex-wrap: wrap;
}
.lord-pill,
.res-bar,
.right-meta {
  pointer-events: auto;
  display: flex;
  align-items: center;
  gap: 8px;
  background: rgba(15, 21, 32, 0.9);
  border: 1px solid var(--border-gold);
  border-radius: 12px;
  padding: 6px 12px;
  backdrop-filter: blur(6px);
}
.lord-pill {
  cursor: pointer;
}
.srv-badge {
  padding: 4px 9px;
  border-radius: 8px;
  font-size: 12px;
  font-weight: 800;
  background: rgba(56, 189, 248, 0.2);
  color: #7dd3fc;
}
.srv-badge.kvk {
  background: rgba(249, 115, 22, 0.28);
  color: #fdba74;
}
.l-name {
  font-size: 13px;
  font-weight: 700;
  color: var(--gold-bright);
}
.a-tag {
  color: #38bdf8;
  margin-right: 4px;
}
.l-sub {
  font-size: 11px;
  color: var(--text-dim);
}
.res-chip {
  font-size: 12px;
  font-weight: 600;
  padding: 2px 6px;
}
.res-chip.stamina {
  color: #fde047;
}
.clock-pill {
  font-family: Consolas, monospace;
  font-size: 12px;
  color: var(--gold-bright);
}
.attack-warn-banner,
.redirect-banner {
  position: fixed;
  top: 66px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 410;
  padding: 8px 16px;
  border-radius: 999px;
  font-size: 13px;
  font-weight: 700;
  display: flex;
  align-items: center;
  gap: 10px;
}
.attack-warn-banner {
  background: rgba(185, 28, 28, 0.92);
  border: 1px solid #fca5a5;
  color: #fff;
}
.redirect-banner {
  background: rgba(14, 116, 144, 0.94);
  border: 1px solid #67e8f9;
  color: #fff;
}
.left-stack {
  position: fixed;
  top: 72px;
  left: 12px;
  z-index: 390;
  width: 248px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: calc(100vh - 150px);
  overflow-y: auto;
}
.mini-panel {
  background: rgba(15, 21, 32, 0.88);
  border: 1px solid var(--border-subtle);
  border-radius: 10px;
  padding: 8px 10px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  backdrop-filter: blur(6px);
}
.panel-t {
  font-size: 12px;
  font-weight: 700;
  color: var(--gold-bright);
}
.coord-row {
  display: flex;
  gap: 5px;
  align-items: center;
  flex-wrap: wrap;
}
.coord-in {
  width: 58px;
  padding: 4px 6px;
  font-size: 12px;
}
.radar-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 5px;
}
.bm-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 12px;
}
.bm-link {
  cursor: pointer;
  color: #7dd3fc;
}
.x-btn {
  background: transparent;
  color: var(--text-dim);
  font-size: 14px;
}
.troop-item {
  background: rgba(30, 41, 59, 0.72);
  border-radius: 7px;
  padding: 6px 8px;
  font-size: 12px;
  display: flex;
  flex-direction: column;
  gap: 5px;
}
.rally-queue-item {
  border: 1px solid rgba(251, 191, 36, 0.45);
  background: rgba(45, 34, 15, 0.62);
}
.rally-cd-pill {
  font-size: 11px;
  color: #fde68a;
  background: rgba(245, 158, 11, 0.25);
  padding: 1px 6px;
  border-radius: 99px;
  white-space: nowrap;
}
.tr-sub {
  font-size: 11px;
  color: var(--text-dim);
}
.tr-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  color: var(--gold-bright);
}
.tr-ops {
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}
.mini {
  padding: 4px 8px;
  font-size: 11px;
}
.inspect-card {
  position: fixed;
  right: 16px;
  bottom: 78px;
  z-index: 420;
  width: min(370px, 92vw);
  background: rgba(15, 21, 32, 0.95);
  border: 1px solid var(--border-gold);
  border-radius: 14px;
  padding: 12px 14px;
  box-shadow: 0 18px 46px rgba(0, 0, 0, 0.6);
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.ic-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  font-size: 14px;
  color: var(--gold-bright);
}
.ic-lv {
  font-size: 12px;
  color: #34d399;
}
.ic-sub {
  font-size: 11px;
  color: var(--text-dim);
  margin-top: 2px;
}
.ic-detail {
  font-size: 12px;
  color: var(--text-main);
  background: rgba(30, 41, 59, 0.65);
  padding: 8px 10px;
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.ic-actions {
  display: flex;
  gap: 7px;
  flex-wrap: wrap;
}
.bottom-dock {
  position: fixed;
  bottom: 12px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 410;
  display: flex;
  gap: 6px;
  padding: 6px 10px;
  border-radius: 14px;
  background: rgba(15, 21, 32, 0.92);
  border: 1px solid var(--border-gold);
  backdrop-filter: blur(8px);
  max-width: 96vw;
  overflow-x: auto;
}
.dock-btn {
  position: relative;
  padding: 8px 12px;
  border-radius: 9px;
  font-size: 12px;
  font-weight: 700;
  white-space: nowrap;
  background: rgba(30, 41, 59, 0.85);
  color: var(--text-main);
  border: 1px solid var(--border-subtle);
}
.dock-btn:hover {
  border-color: var(--gold);
  color: var(--gold-bright);
}
.dock-btn.primary {
  background: linear-gradient(135deg, #b88732, #e5b963);
  color: #161108;
  border-color: transparent;
}
.dock-btn.kvk-btn {
  background: rgba(234, 88, 12, 0.25);
  border-color: rgba(251, 146, 60, 0.65);
  color: #fed7aa;
}
.dock-btn.gm-btn {
  background: rgba(139, 92, 246, 0.22);
  border-color: rgba(167, 139, 250, 0.55);
  color: #ddd6fe;
}
.red-dot {
  position: absolute;
  top: -4px;
  right: -4px;
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: 99px;
  background: #ef4444;
  color: #fff;
  font-size: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
