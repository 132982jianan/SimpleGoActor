<script setup lang="ts">
import { ref, computed } from 'vue';
import { useGameStore } from '../../stores/gameStore';
import { useSlgStore } from '../../stores/slgStore';
import {
  getSlgTables,
  BUILDING_TYPE_NAMES,
  ATTR_TYPE_NAMES,
  getHeroName,
  getUnitName,
} from '../../config/slgConfig';

import cityBgUrl from '../../assets/slg/city/city_bg.jpg';
import bCastle from '../../assets/slg/city/b_castle.png';
import bFarm from '../../assets/slg/city/b_farm.png';
import bWood from '../../assets/slg/city/b_wood.png';
import bStone from '../../assets/slg/city/b_stone.png';
import bGold from '../../assets/slg/city/b_gold.png';
import bAcademy from '../../assets/slg/city/b_academy.png';
import bInfantry from '../../assets/slg/city/b_infantry.png';
import bCavalry from '../../assets/slg/city/b_cavalry.png';
import bArcher from '../../assets/slg/city/b_archer.png';
import bMage from '../../assets/slg/city/b_mage.png';
import bHospital from '../../assets/slg/city/b_hospital.png';
import bWall from '../../assets/slg/city/b_wall.png';
import bEmbassy from '../../assets/slg/city/b_embassy.png';
import bWarhall from '../../assets/slg/city/b_warhall.png';

const emit = defineEmits<{ (e: 'exitCity'): void }>();

const game = useGameStore();
const slg = useSlgStore();
const tables = getSlgTables();

const activeTab = ref<'buildings' | 'tech' | 'train' | 'hospital' | 'heroes' | 'attrs'>('buildings');
const trainCounts = ref<Record<number, number>>({});

const buildingSprites: Record<number, string> = {
  1: bCastle,
  2: bFarm,
  3: bWood,
  4: bStone,
  5: bGold,
  6: bAcademy,
  7: bInfantry,
  8: bCavalry,
  9: bArcher,
  10: bMage,
  11: bHospital,
  12: bWarhall,
  13: bWall,
  14: bEmbassy,
};

const allTechs = computed(() =>
  tables.TbSlgTechConfig.getDataList().filter((t: { techId: number }) => Number(t.techId) < 300),
);
const allUnits = computed(() => tables.TbSlgUnitConfig.getDataList());
const allHeroes = computed(() => tables.TbSlgHeroConfig.getDataList());

const woundedEntries = computed(() =>
  Object.entries(slg.city?.woundedTroops ?? {})
    .map(([id, cnt]) => ({ unitId: Number(id), count: Number(cnt) }))
    .filter((x) => x.count > 0),
);

const sourceNames: Record<number, string> = {
  1: '内城建筑',
  2: '学院科技',
  3: '英雄养成',
  4: '联盟科技',
  5: '奇观增益',
  6: '临时增益',
};

function queueLabel(q: { queueType: number; targetId: number; targetLevel: number }): string {
  if (q.queueType === 1) return `${BUILDING_TYPE_NAMES[q.targetId] || '建筑'} → Lv.${q.targetLevel}`;
  if (q.queueType === 2) return `科技 #${q.targetId} → Lv.${q.targetLevel}`;
  if (q.queueType === 3) return `训练 ${getUnitName(q.targetId)} ×${q.targetLevel}`;
  return `医院治疗重伤兵`;
}

function queueRemainSec(finishMs: number): number {
  return Math.max(0, Math.ceil((finishMs - game.logicalNowMs()) / 1000));
}

function ownedHero(heroId: number) {
  return slg.city?.heroes.find((h) => h.heroId === heroId) || null;
}

function nextBuildCost(bType: number, curLv: number) {
  return tables.TbSlgBuildingConfig.get(bType * 100 + curLv + 1) || null;
}

function healAllWounded() {
  const m: Record<number, number> = {};
  for (const w of woundedEntries.value) m[w.unitId] = w.count;
  void slg.healWounded(m);
}
</script>

<template>
  <div class="inner-city-overlay" :style="{ backgroundImage: `linear-gradient(rgba(10,14,22,0.82), rgba(10,14,22,0.92)), url(${cityBgUrl})` }">
    <div class="city-top">
      <div class="left">
        <h2>🏰 领主内城（S{{ game.currentServerId }} · 坐标 {{ slg.city?.cityX }}, {{ slg.city?.cityY }}）</h2>
        <span class="sub">城墙耐久：{{ slg.city?.wallHp ?? 0 }}/{{ slg.city?.maxWallHp ?? 0 }} · 仓库保护上限：{{ (slg.city?.attrs.warehouseProtectCap ?? 0).toLocaleString() }}</span>
      </div>
      <div class="right">
        <button class="slg-btn" @click="slg.collectResources(0)">🌾 一键收菜</button>
        <button class="slg-btn-secondary" @click="slg.openPeaceShield(50101)">🛡️ 开启8h护盾</button>
        <button class="slg-btn-secondary" @click="emit('exitCity')">🌍 返回 2.5D 大地图</button>
      </div>
    </div>

    <!-- 进行中队列条 -->
    <div v-if="(slg.city?.queues.length ?? 0) > 0" class="queues-strip">
      <div v-for="q in slg.city?.queues" :key="q.queueId" class="q-pill">
        <div>
          <strong>{{ queueLabel(q) }}</strong>
          <span class="q-sec">剩余 {{ queueRemainSec(q.finishTimeMs) }}s</span>
          <span class="q-help">帮助 {{ q.helpCount }}/{{ q.maxHelpCount }}</span>
        </div>
        <div class="q-ops">
          <button
            v-if="game.myAllianceId && !q.helpRequested"
            class="slg-btn-secondary sm"
            @click="game.requestAllianceHelp(q.queueId)"
          >
            🤝 求助
          </button>
          <button class="slg-btn sm" @click="slg.speedupQueue(q.queueId, 50001, 1)">⚡ 5m加速</button>
          <button class="slg-btn-secondary sm" @click="slg.speedupQueue(q.queueId, 50002, 1)">15m</button>
        </div>
      </div>
    </div>

    <div class="city-main">
      <div class="tabs-bar">
        <button class="tab-btn" :class="{ active: activeTab === 'buildings' }" @click="activeTab = 'buildings'">🏛️ 14座建筑</button>
        <button class="tab-btn" :class="{ active: activeTab === 'tech' }" @click="activeTab = 'tech'">📜 学院科技</button>
        <button class="tab-btn" :class="{ active: activeTab === 'train' }" @click="activeTab = 'train'">⚔️ 四兵营训兵</button>
        <button class="tab-btn" :class="{ active: activeTab === 'hospital' }" @click="activeTab = 'hospital'">
          🏥 医院治疗 ({{ woundedEntries.reduce((s, w) => s + w.count, 0) }})
        </button>
        <button class="tab-btn" :class="{ active: activeTab === 'heroes' }" @click="activeTab = 'heroes'">🦸 奇幻英雄 ({{ slg.city?.heroes.length ?? 0 }}/8)</button>
        <button class="tab-btn" :class="{ active: activeTab === 'attrs' }" @click="activeTab = 'attrs'">📊 6来源属性面板</button>
      </div>

      <!-- 1. 建筑 -->
      <div v-if="activeTab === 'buildings'" class="cards-grid">
        <div v-for="b in slg.city?.buildings ?? []" :key="b.buildingType" class="b-card">
          <div class="b-head">
            <img :src="buildingSprites[b.buildingType]" class="b-icon" alt="" />
            <div>
              <div class="b-name">{{ BUILDING_TYPE_NAMES[b.buildingType] || `#${b.buildingType}` }}</div>
              <div class="b-lv">Lv.{{ b.level }}</div>
            </div>
          </div>
          <div v-if="b.pendingResource > 0" class="pending-res">
            可收取：+{{ b.pendingResource.toLocaleString() }}
          </div>
          <div v-if="nextBuildCost(b.buildingType, b.level)" class="cost-line">
            升级消耗：粮{{ nextBuildCost(b.buildingType, b.level)!.costFood }} 木{{ nextBuildCost(b.buildingType, b.level)!.costWood }} 石{{ nextBuildCost(b.buildingType, b.level)!.costStone }}
          </div>
          <div class="b-ops">
            <button v-if="b.pendingResource > 0" class="slg-btn-secondary sm" @click="slg.collectResources(b.buildingType)">收取</button>
            <button
              class="slg-btn sm"
              :disabled="!nextBuildCost(b.buildingType, b.level)"
              @click="slg.upgradeBuilding(b.buildingType)"
            >
              {{ nextBuildCost(b.buildingType, b.level) ? `升至 Lv.${b.level + 1}` : '已满级' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 2. 科技 -->
      <div v-else-if="activeTab === 'tech'" class="cards-grid">
        <div v-for="t in allTechs" :key="t.techId" class="b-card">
          <div class="b-name">{{ t.name }}</div>
          <div class="b-lv">Lv.{{ slg.city?.techLevels[t.techId] || 0 }} / {{ t.maxLevel }}</div>
          <div class="cost-line">
            每级战力 +{{ t.powerPerLv }} · {{ ATTR_TYPE_NAMES[Number(t.attrType)] || '属性' }} +{{ t.attrValuePerLv }}
          </div>
          <button
            class="slg-btn sm"
            :disabled="(slg.city?.techLevels[t.techId] || 0) >= t.maxLevel"
            @click="slg.researchTech(t.techId)"
          >
            研发下一级
          </button>
        </div>
      </div>

      <!-- 3. 兵营训兵 -->
      <div v-else-if="activeTab === 'train'" class="cards-grid">
        <div v-for="u in allUnits" :key="u.unitId" class="b-card">
          <div class="b-name">T{{ u.tier }} · {{ u.name }}</div>
          <div class="b-lv">空闲在城：{{ (slg.city?.idleTroops[u.unitId] || 0).toLocaleString() }}</div>
          <div class="cost-line">
            攻{{ u.atk }} 防{{ u.def }} 血{{ u.hp }} 射程{{ (u.attackRangeX100 / 100).toFixed(1) }} 负重{{ u.loadCap }}
          </div>
          <div class="train-row">
            <input
              type="number"
              :value="trainCounts[u.unitId] ?? 500"
              min="10"
              max="10000"
              style="width: 90px; padding: 4px 6px"
              @input="trainCounts[u.unitId] = Number(($event.target as HTMLInputElement).value)"
            />
            <button class="slg-btn sm" @click="slg.trainTroop(u.unitId, trainCounts[u.unitId] || 500)">训练</button>
          </div>
        </div>
      </div>

      <!-- 4. 医院 -->
      <div v-else-if="activeTab === 'hospital'" class="hospital-box">
        <div v-if="woundedEntries.length === 0" class="empty">医院当前空置，暂无重伤士兵。</div>
        <template v-else>
          <div class="cards-grid">
            <div v-for="w in woundedEntries" :key="w.unitId" class="b-card">
              <div class="b-name">{{ getUnitName(w.unitId) }}</div>
              <div class="b-lv" style="color: #fbbf24">重伤：{{ w.count.toLocaleString() }}</div>
            </div>
          </div>
          <button class="slg-btn" style="margin-top: 14px" @click="healAllWounded">💊 一键治疗全部重伤兵</button>
        </template>
      </div>

      <!-- 5. 英雄 -->
      <div v-else-if="activeTab === 'heroes'" class="cards-grid">
        <div v-for="hc in allHeroes" :key="hc.heroId" class="b-card">
          <div class="b-name">{{ hc.name }} <span class="dim">(#{{ hc.heroId }})</span></div>
          <template v-if="ownedHero(hc.heroId)">
            <div class="b-lv">
              Lv.{{ ownedHero(hc.heroId)!.level }} · ★{{ ownedHero(hc.heroId)!.star }} · 带兵 {{ ownedHero(hc.heroId)!.leadCapacity }}
            </div>
            <div class="cost-line">
              主动技 Lv.{{ ownedHero(hc.heroId)!.activeSkillLv }} · 被动技 Lv.{{ ownedHero(hc.heroId)!.passiveSkillLv }}
              {{ ownedHero(hc.heroId)!.deployedTroopId !== '0' ? ' · ⚔️出征中' : '' }}
            </div>
            <div class="b-ops">
              <button class="slg-btn sm" @click="slg.upgradeHero(hc.heroId, 1)">经验书升级</button>
              <button class="slg-btn-secondary sm" @click="slg.starUpHero(hc.heroId)">升星</button>
              <button class="slg-btn-secondary sm" @click="slg.skillUpHero(hc.heroId, 1)">技能+</button>
            </div>
          </template>
          <template v-else>
            <div class="cost-line">未招募 · 消耗 10 传说英雄信物即可招募</div>
            <button class="slg-btn sm" @click="slg.recruitHero(hc.heroId)">✨ 招募 {{ getHeroName(hc.heroId) }}</button>
          </template>
        </div>
      </div>

      <!-- 6. 6来源属性聚合面板 -->
      <div v-else class="attrs-box" v-if="slg.city">
        <div class="power-banner">
          综合战力：<strong>{{ slg.city.attrs.power.toLocaleString() }}</strong>
        </div>
        <div class="attr-total-grid">
          <div v-for="(val, k) in slg.city.attrs.totalAttrs" :key="k" class="attr-chip">
            <span>{{ ATTR_TYPE_NAMES[Number(k)] || `属性#${k}` }}</span>
            <strong>+{{ Number(val).toLocaleString() }}</strong>
          </div>
        </div>
        <h4 class="sub-h">6 大独立来源拆解（SlgAttrTable 零残留精准替换）</h4>
        <div class="cards-grid">
          <div v-for="sb in slg.city.attrs.sourceBreakdowns" :key="sb.sourceType" class="b-card">
            <div class="b-name">{{ sourceNames[sb.sourceType] || `来源#${sb.sourceType}` }}</div>
            <div v-for="(val, ak) in sb.attrs" :key="ak" class="cost-line">
              {{ ATTR_TYPE_NAMES[Number(ak)] || `#${ak}` }}：+{{ Number(val).toLocaleString() }}
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.inner-city-overlay {
  position: fixed;
  inset: 0;
  z-index: 480;
  background-size: cover;
  background-position: center;
  display: flex;
  flex-direction: column;
  padding: 16px 22px;
  gap: 12px;
  overflow: hidden;
}
.city-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  padding: 12px 16px;
  border-radius: 12px;
  background: var(--bg-panel);
  border: 1px solid var(--border-gold);
}
.city-top h2 {
  font-size: 18px;
  color: var(--gold-bright);
}
.sub {
  font-size: 12px;
  color: var(--text-dim);
}
.right {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.queues-strip {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}
.q-pill {
  flex: 1;
  min-width: 280px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
  padding: 9px 12px;
  border-radius: 10px;
  background: rgba(229, 185, 99, 0.14);
  border: 1px solid var(--border-gold);
  font-size: 12px;
}
.q-sec {
  margin-left: 8px;
  color: #fde047;
  font-weight: 700;
}
.q-help {
  margin-left: 8px;
  color: #38bdf8;
}
.q-ops {
  display: flex;
  gap: 6px;
}
.city-main {
  flex: 1;
  min-height: 0;
  background: var(--bg-panel);
  border: 1px solid var(--border-subtle);
  border-radius: 14px;
  padding: 14px 16px;
  overflow-y: auto;
}
.cards-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(235px, 1fr));
  gap: 10px;
}
.b-card {
  background: var(--bg-card);
  border: 1px solid var(--border-subtle);
  border-radius: 10px;
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.b-head {
  display: flex;
  align-items: center;
  gap: 10px;
}
.b-icon {
  width: 46px;
  height: 46px;
  object-fit: contain;
  border-radius: 8px;
  background: rgba(15, 23, 42, 0.65);
  padding: 3px;
}
.b-name {
  font-size: 14px;
  font-weight: 700;
  color: var(--gold-bright);
}
.b-lv {
  font-size: 12px;
  color: #34d399;
  font-weight: 600;
}
.dim {
  font-size: 11px;
  color: var(--text-dim);
  font-weight: 400;
}
.pending-res {
  font-size: 12px;
  color: #fde047;
}
.cost-line {
  font-size: 11px;
  color: var(--text-dim);
}
.b-ops,
.train-row {
  display: flex;
  gap: 6px;
  align-items: center;
  margin-top: auto;
  flex-wrap: wrap;
}
.sm {
  padding: 5px 10px;
  font-size: 12px;
}
.empty {
  text-align: center;
  padding: 40px;
  color: var(--text-dim);
}
.power-banner {
  font-size: 16px;
  padding: 12px 16px;
  border-radius: 10px;
  background: rgba(229, 185, 99, 0.14);
  border: 1px solid var(--border-gold);
  margin-bottom: 12px;
}
.power-banner strong {
  color: var(--gold-bright);
  font-size: 20px;
}
.attr-total-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(170px, 1fr));
  gap: 8px;
  margin-bottom: 16px;
}
.attr-chip {
  display: flex;
  justify-content: space-between;
  padding: 8px 10px;
  border-radius: 8px;
  background: var(--bg-card);
  font-size: 12px;
}
.attr-chip strong {
  color: #34d399;
}
.sub-h {
  font-size: 13px;
  color: var(--gold);
  margin-bottom: 8px;
}
</style>
