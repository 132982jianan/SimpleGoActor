<template>
  <section
    class="rok-city-scene"
    @wheel.prevent="onWheel"
    @mousedown="onDragStart"
    @mousemove="onDragMove"
    @mouseup="onDragEnd"
    @mouseleave="onDragEnd"
  >
    <!-- 可拖拽/缩放的 2.5D 等距内城实景画布舞台 -->
    <div class="city-stage-viewport" @click="selectedBuildingType = null">
      <div
        class="city-stage"
        :style="{
          transform: `translate(${panX}px, ${panY}px) scale(${zoom})`,
        }"
      >
        <img :src="cityBgUrl" class="city-terrain-img" alt="帝国主城" draggable="false" />

        <!-- 14 座高精度 2.5D 等距建筑实体（按纵深 y 自动排序） -->
        <div
          v-for="b in sortedBuildings"
          :key="b.type"
          class="city-building"
          :class="{
            selected: selectedBuildingType === b.type,
            busy: !!queueForBuilding(b.type),
          }"
          :style="{
            left: `${b.xPct}%`,
            top: `${b.yPct}%`,
            width: `${b.sizePx}px`,
            zIndex: Math.round(b.yPct * 10) + (selectedBuildingType === b.type ? 200 : 0),
          }"
          @click.stop="selectBuilding(b.type)"
        >
          <!-- 建筑脚下柔和地面阴影 -->
          <div class="ground-shadow"></div>

          <!-- 选中光环 -->
          <div v-if="selectedBuildingType === b.type" class="select-ring"></div>

          <!-- 资源建筑头顶悬浮可点击收获气泡（升级施工中自动隐藏，避免与进度条重叠） -->
          <button
            v-if="b.harvestIcon && !queueForBuilding(b.type)"
            class="harvest-bubble"
            :title="`点击收取${b.name}产出`"
            @click.stop="slg.collectResources(b.type)"
          >
            <span class="bubble-emoji">{{ b.harvestIcon }}</span>
          </button>

          <!-- 正在升级/训练/研究/治疗的头顶施工进度条 -->
          <div v-if="queueForBuilding(b.type)" class="building-progress-pill" @click.stop>
            <span>🔨 {{ remainSec(queueForBuilding(b.type)?.finishTimeMs) }}s</span>
            <button
              class="fast-btn"
              title="使用 5 分钟加速"
              @click="slg.speedupQueue(queueForBuilding(b.type)?.queueId || '', 50001, 1)"
            >
              ⚡
            </button>
            <button
              v-if="game.myAllianceId && !queueForBuilding(b.type)?.helpRequested"
              class="help-btn"
              title="向联盟求助加速"
              @click="game.requestAllianceHelp(queueForBuilding(b.type)?.queueId || '')"
            >
              🤝
            </button>
          </div>

          <!-- 2.5D 透明建筑精灵 -->
          <img :src="b.sprite" :alt="b.name" class="building-sprite" draggable="false" />

          <!-- 建筑铭牌与等级角标 -->
          <div class="building-plate">
            <i class="lv-gem">{{ b.level }}</i>
            <span>{{ b.name }}</span>
          </div>

          <!-- 万国觉醒风格：点击建筑后在脚下展开的圆形操作气泡菜单 -->
          <div v-if="selectedBuildingType === b.type" class="radial-menu" @click.stop>
            <!-- 正在升级施工中：仅展示加速与联盟求助 -->
            <template v-if="queueForBuilding(b.type)">
              <button
                class="radial-btn upgrade"
                @click="slg.speedupQueue(queueForBuilding(b.type)?.queueId || '', 50001, 1)"
              >
                <span class="r-ico">⚡</span>
                <small>立即加速</small>
              </button>
              <button
                v-if="game.myAllianceId && !queueForBuilding(b.type)?.helpRequested"
                class="radial-btn blue"
                @click="game.requestAllianceHelp(queueForBuilding(b.type)?.queueId || '')"
              >
                <span class="r-ico">🤝</span>
                <small>联盟求助</small>
              </button>
            </template>

            <template v-else>
              <button class="radial-btn upgrade" @click="onClickUpgrade(b)">
                <span class="r-ico">⬆</span>
                <small>升级 Lv.{{ b.level + 1 }}</small>
              </button>
              <button
                v-if="b.actionKind === 'castle'"
                class="radial-btn blue"
                @click="slg.openPeaceShield(50101)"
              >
                <span class="r-ico">🛡</span>
                <small>开启护盾</small>
              </button>
              <button
                v-if="b.actionKind === 'train'"
                class="radial-btn blue"
                @click="openSubPanel('barracks', b.unitClass)"
              >
                <span class="r-ico">⚔</span>
                <small>训练士兵</small>
              </button>
              <button
                v-if="b.actionKind === 'tech'"
                class="radial-btn blue"
                @click="openSubPanel('academy')"
              >
                <span class="r-ico">🔬</span>
                <small>科技研究</small>
              </button>
              <button
                v-if="b.actionKind === 'heal'"
                class="radial-btn green"
                @click="openSubPanel('hospital')"
              >
                <span class="r-ico">🏥</span>
                <small>治疗伤兵({{ totalWounded }})</small>
              </button>
              <button
                v-if="b.harvestIcon"
                class="radial-btn green"
                @click="slg.collectResources(b.type)"
              >
                <span class="r-ico">{{ b.harvestIcon }}</span>
                <small>收获产出</small>
              </button>
              <button
                v-if="b.actionKind === 'alliance'"
                class="radial-btn gold"
                @click="emit('open-alliance')"
              >
                <span class="r-ico">🚩</span>
                <small>联盟战争</small>
              </button>
            </template>
          </div>
        </div>
      </div>
    </div>

    <!-- ==================== 《万国觉醒》风格 HUD 布局 ==================== -->

    <!-- 左上角：皇家蓝金头像徽章 + 战力银牌 + 市政厅等级 & 坐标 -->
    <header class="rok-top-left">
      <div class="rok-avatar-crest">
        <div class="avatar-circle">👑</div>
        <span class="castle-lv-ribbon">Lv.{{ castleLevel }}</span>
      </div>
      <div class="rok-power-stack">
        <div class="power-bar-pill">
          <span class="sword-ico">⚔</span>
          <strong>{{ (slg.city?.attrs.power ?? game.brief?.power ?? 0).toLocaleString() }}</strong>
        </div>
        <div class="vip-row">
          <span class="vip-pill">🛡 S{{ game.currentServerId }}</span>
          <span class="coord-mini">X:{{ slg.city?.cityX ?? 0 }} Y:{{ slg.city?.cityY ?? 0 }}</span>
          <button class="mini-collect-btn" title="一键收取全城产出" @click="slg.collectResources(0)">🌾 全收</button>
        </div>
      </div>
    </header>

    <!-- 右上角：半透明资源条（粮/木/石/金/体力） -->
    <aside class="rok-top-right" v-if="slg.city">
      <div class="rok-res-pill"><i class="res-dot">🌾</i><b>{{ formatRes(slg.city.food) }}</b></div>
      <div class="rok-res-pill"><i class="res-dot">🪵</i><b>{{ formatRes(slg.city.wood) }}</b></div>
      <div class="rok-res-pill"><i class="res-dot">🪨</i><b>{{ formatRes(slg.city.stone) }}</b></div>
      <div class="rok-res-pill"><i class="res-dot">🪙</i><b>{{ formatRes(slg.city.gold) }}</b></div>
      <div class="rok-res-pill stamina"><i class="res-dot">⚡</i><b>{{ slg.city.stamina }}/{{ slg.city.maxStamina }}</b></div>
    </aside>

    <!-- 左侧中上方：进行中的内城建造/研究/训练队列卡片 -->
    <aside v-if="queues.length" class="rok-queue-column">
      <div v-for="q in queues" :key="q.queueId" class="rok-queue-card">
        <div class="q-info">
          <strong>{{ queueLabel(q) }}</strong>
          <small>剩余 {{ remainSec(q.finishTimeMs) }}s · 帮助 {{ q.helpCount }}/{{ q.maxHelpCount }}</small>
        </div>
        <div class="q-btns">
          <button class="q-btn gold" @click="slg.speedupQueue(q.queueId, 50001, 1)">⚡加速</button>
          <button
            v-if="game.myAllianceId && !q.helpRequested"
            class="q-btn blue"
            @click="game.requestAllianceHelp(q.queueId)"
          >
            🤝求助
          </button>
        </div>
      </div>
    </aside>

    <!-- 左下角：《万国觉醒》标志性蓝金圆形【大地图】大按钮 + 建筑总览锤子钮 + 播报提示条 -->
    <div class="rok-bottom-left">
      <div class="bl-button-col">
        <button class="rok-sub-circle" title="快速训练与总览" @click="openSubPanel('barracks', 0)">
          <span>🔨</span>
          <em v-if="queues.length" class="red-badge">{{ queues.length }}</em>
        </button>
        <button class="rok-big-map-btn" title="前往 2.5D 开放世界大地图" @click="emit('exitCity')">
          <span class="big-ico">🗺</span>
          <span class="big-lbl">大地图</span>
        </button>
      </div>
      <div class="rok-chat-ticker">
        <span class="chat-ico">💬</span>
        <div class="ticker-lines">
          <div><b>王国播报：</b>点击任意 2.5D 建筑可升级/征兵/科研，点击资源气泡即可收获</div>
          <div><b>无极缩放：</b>滚轮缩小突破边界可无缝切回 2.5D 大地图，支持拖拽浏览全城</div>
        </div>
      </div>
    </div>

    <!-- 右下角：《万国觉醒》标志性皇家蓝金圆形功能徽章排 -->
    <nav class="rok-bottom-right">
      <button class="rok-medallion" @click="openSubPanel('barracks', 0)">
        <span class="m-ico">⚔</span>
        <small>兵营</small>
      </button>
      <button class="rok-medallion" @click="openSubPanel('academy')">
        <span class="m-ico">🔬</span>
        <small>学院</small>
      </button>
      <button class="rok-medallion" @click="openSubPanel('heroes')">
        <span class="m-ico">🦸</span>
        <small>统帅</small>
      </button>
      <button class="rok-medallion" @click="openSubPanel('attrs')">
        <span class="m-ico">📊</span>
        <small>属性</small>
      </button>
      <button class="rok-medallion" @click="emit('open-alliance')">
        <span class="m-ico">🚩</span>
        <small>联盟</small>
      </button>
      <button class="rok-medallion" @click="emit('open-migrate')">
        <span class="m-ico">⛵</span>
        <small>迁服</small>
      </button>
      <button class="rok-medallion crimson" @click="emit('open-kvk')">
        <span class="m-ico">🔥</span>
        <small>KvK</small>
      </button>
      <button class="rok-medallion exit" @click="game.logoutToLogin()">
        <span class="m-ico">🚪</span>
        <small>换服</small>
      </button>
    </nav>

    <!-- 建筑功能弹窗（兵营征兵 / 学院科技 / 圣光医院 / 奇幻英雄 / 6来源属性） -->
    <div v-if="activeSubPanel" class="sub-modal-mask" @click.self="activeSubPanel = null">
      <div class="sub-modal">
        <header class="sub-head">
          <h3>
            {{
              activeSubPanel === 'barracks'
                ? '⚔ 兵营征兵（步/骑/弓/法全开放）'
                : activeSubPanel === 'academy'
                  ? '🔬 皇家学院科技研究'
                  : activeSubPanel === 'hospital'
                    ? '🏥 圣光医院伤兵治疗'
                    : activeSubPanel === 'heroes'
                      ? `🦸 奇幻传奇统帅 (${slg.city?.heroes.length ?? 0}/${allHeroes.length})`
                      : '📊 6 大来源属性聚合面板'
            }}
          </h3>
          <button class="close-x" @click="activeSubPanel = null">✕</button>
        </header>

        <div class="sub-body">
          <!-- 1) 兵营征兵 -->
          <div v-if="activeSubPanel === 'barracks'" class="sub-grid">
            <article v-for="u in filteredUnitCards" :key="u.unitId" class="sub-card">
              <div class="sub-card-top">
                <span class="sub-ico">{{ unitIcon(Number(u.unitClass)) }}</span>
                <div>
                  <strong>T{{ u.tier }} · {{ u.name }}</strong>
                  <small>
                    攻{{ u.atk }} 防{{ u.def }} 血{{ u.hp }} 射程{{ (u.attackRangeX100 / 100).toFixed(1) }} · 空闲
                    <b>{{ idleCount(u.unitId).toLocaleString() }}</b>
                  </small>
                </div>
              </div>
              <div class="sub-btns">
                <button class="gold-btn sm" @click="onClickTrain(u.unitId, 500)">训练 500</button>
                <button class="blue-btn sm" @click="onClickTrain(u.unitId, 1500)">训练 1500</button>
              </div>
            </article>
          </div>

          <!-- 2) 学院科技 -->
          <div v-else-if="activeSubPanel === 'academy'" class="sub-grid">
            <article v-for="t in allTechs" :key="t.techId" class="sub-card">
              <div class="sub-card-top">
                <span class="sub-ico">📜</span>
                <div>
                  <strong>{{ t.name }}（Lv.{{ techLevel(t.techId) }} / {{ t.maxLevel }}）</strong>
                  <small>每级战力 +{{ t.powerPerLv }} · {{ ATTR_TYPE_NAMES[Number(t.attrType)] || '属性' }} +{{ t.attrValuePerLv }}</small>
                </div>
              </div>
              <button
                class="gold-btn sm"
                :disabled="techLevel(t.techId) >= t.maxLevel"
                @click="onClickResearch(t.techId)"
              >
                {{ techLevel(t.techId) >= t.maxLevel ? '已满级' : '立即研究' }}
              </button>
            </article>
          </div>

          <!-- 3) 圣光医院 -->
          <div v-else-if="activeSubPanel === 'hospital'" class="hospital-panel">
            <p>当前医院收治重伤兵总数：<strong>{{ totalWounded.toLocaleString() }}</strong></p>
            <div v-if="woundedEntries.length > 0" class="wounded-chips">
              <span v-for="w in woundedEntries" :key="w.unitId" class="wounded-chip">
                {{ getUnitName(w.unitId) }}：{{ w.count.toLocaleString() }}
              </span>
            </div>
            <p v-if="totalWounded === 0" class="muted">全军状态完好，暂无重伤士兵需要治疗。</p>
            <button v-else class="gold-btn" @click="healAll">💊 一键治疗全部重伤兵</button>
          </div>

          <!-- 4) 奇幻英雄 -->
          <div v-else-if="activeSubPanel === 'heroes'" class="sub-grid">
            <article v-for="hc in allHeroes" :key="hc.heroId" class="sub-card">
              <div class="sub-card-top">
                <span class="sub-ico">🦸</span>
                <div>
                  <strong>{{ hc.name }}</strong>
                  <small v-if="ownedHero(hc.heroId)">
                    Lv.{{ ownedHero(hc.heroId)!.level }} · ★{{ ownedHero(hc.heroId)!.star }} · 带兵 {{ ownedHero(hc.heroId)!.leadCapacity }}
                    {{ ownedHero(hc.heroId)!.deployedTroopId !== '0' ? ' · ⚔️出征中' : '' }}
                  </small>
                  <small v-else>未招募 · 消耗 10 传说英雄信物即可招募</small>
                </div>
              </div>
              <div v-if="ownedHero(hc.heroId)" class="sub-btns">
                <button class="gold-btn sm" @click="slg.upgradeHero(hc.heroId, 1)">升级</button>
                <button class="blue-btn sm" @click="slg.starUpHero(hc.heroId)">升星</button>
                <button class="blue-btn sm" @click="slg.skillUpHero(hc.heroId, 1)">技能+</button>
              </div>
              <button v-else class="gold-btn sm" @click="slg.recruitHero(hc.heroId)">
                ✨ 招募 {{ getHeroName(hc.heroId) }}
              </button>
            </article>
          </div>

          <!-- 5) 6 来源属性面板 -->
          <div v-else-if="slg.city" class="attrs-panel">
            <div class="power-summary">
              <span>综合战力：<strong>{{ slg.city.attrs.power.toLocaleString() }}</strong></span>
              <span>仓库保护上限：<b>{{ slg.city.attrs.warehouseProtectCap.toLocaleString() }}</b></span>
              <span>城墙耐久：<b>{{ slg.city.wallHp }}/{{ slg.city.maxWallHp }}</b></span>
            </div>
            <div class="attr-chip-grid">
              <div v-for="(val, k) in slg.city.attrs.totalAttrs" :key="k" class="attr-pill">
                <span>{{ ATTR_TYPE_NAMES[Number(k)] || `属性#${k}` }}</span>
                <b>+{{ Number(val).toLocaleString() }}</b>
              </div>
            </div>
            <div class="sub-grid" style="margin-top: 12px">
              <article v-for="sb in slg.city.attrs.sourceBreakdowns" :key="sb.sourceType" class="sub-card">
                <strong>{{ sourceNames[sb.sourceType] || `来源#${sb.sourceType}` }}</strong>
                <div v-for="(val, ak) in sb.attrs" :key="ak" class="attr-line">
                  {{ ATTR_TYPE_NAMES[Number(ak)] || `#${ak}` }}：+{{ Number(val).toLocaleString() }}
                </div>
              </article>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 建筑升级 / 科技研究 / 士兵训练：前置条件与资源缺口明细弹窗 -->
    <div v-if="requirementModal" class="sub-modal-mask" @click.self="requirementIntent = null">
      <div class="sub-modal prereq-modal">
        <header class="sub-head">
          <div>
            <h3>{{ requirementModal.title }}</h3>
            <small class="req-sub-meta">⏱ 预计耗时 {{ requirementModal.durationSec }}s</small>
          </div>
          <button class="close-x" @click="requirementIntent = null">✕</button>
        </header>
        <div class="sub-body prereq-body">
          <!-- 1) 前置建筑 / 科技条件 -->
          <div v-if="requirementModal.prereqs.length > 0" class="req-section">
            <div class="req-section-title">
              🏛 前置条件
              <span v-if="requirementModal.unmetPrereqCount > 0" class="req-warn-pill">
                {{ requirementModal.unmetPrereqCount }} 项未满足
              </span>
              <span v-else class="req-ok-pill">已全部满足</span>
            </div>
            <div class="prereq-list">
              <div
                v-for="req in requirementModal.prereqs"
                :key="req.key"
                class="prereq-row"
                :class="{ met: req.met }"
              >
                <div class="prereq-left">
                  <span class="prereq-status">{{ req.met ? '✔' : '✘' }}</span>
                  <div>
                    <strong>{{ req.name }}</strong>
                    <small>
                      当前 <b>Lv.{{ req.currentLevel }}</b> / 需要 <b>Lv.{{ req.requiredLevel }}</b>
                      <span v-if="!req.met" class="lack-text">（还差 {{ req.requiredLevel - req.currentLevel }} 级）</span>
                      <span v-if="req.upgrading" class="upgrading-tag">（进行中）</span>
                    </small>
                  </div>
                </div>
                <button
                  v-if="!req.met && req.jumpBuildingType > 0"
                  class="jump-prereq-btn"
                  @click="jumpToBuilding(req.jumpBuildingType)"
                >
                  ➜ 前往升级
                </button>
                <button
                  v-else-if="!req.met && req.jumpAcademy"
                  class="jump-prereq-btn"
                  @click="jumpToAcademy()"
                >
                  ➜ 前往学院
                </button>
                <span v-else class="met-badge">已满足</span>
              </div>
            </div>
          </div>

          <!-- 2) 资源需求明细 -->
          <div class="req-section">
            <div class="req-section-title">
              📦 资源需求明细
              <span v-if="requirementModal.unmetResCount > 0" class="req-warn-pill">
                {{ requirementModal.unmetResCount }} 项资源不足
              </span>
              <span v-else class="req-ok-pill">资源充足</span>
            </div>
            <div class="res-table">
              <div class="res-table-head">
                <span>资源</span>
                <span class="num-col">当前拥有</span>
                <span class="num-col">总共需要</span>
                <span class="status-col">状态 / 还差</span>
              </div>
              <div
                v-for="row in requirementModal.resources"
                :key="row.key"
                class="res-row"
                :class="{ lack: !row.met }"
              >
                <div class="res-row-main">
                  <span class="res-name">{{ row.icon }} {{ row.label }}</span>
                  <span class="num-col" :class="row.met ? 'have-ok' : 'have-lack'">
                    {{ row.have.toLocaleString() }}
                  </span>
                  <span class="num-col need-val">{{ row.need.toLocaleString() }}</span>
                  <span class="status-col">
                    <span v-if="row.met" class="met-badge">✔ 已满足</span>
                    <span v-else class="shortage-badge">差 {{ row.missing.toLocaleString() }}</span>
                  </span>
                </div>
                <div class="res-progress-track">
                  <div
                    class="res-progress-fill"
                    :class="{ lack: !row.met }"
                    :style="{ width: `${row.pct}%` }"
                  ></div>
                </div>
              </div>
            </div>
          </div>

          <!-- 3) 快捷补资源与执行栏 -->
          <div class="req-actions">
            <button
              v-if="requirementModal.unmetResCount > 0"
              class="blue-btn sm"
              @click="slg.collectResources(0)"
            >
              🌾 一键收获城内产出
            </button>
            <button
              v-if="requirementModal.unmetResCount > 0"
              class="blue-btn sm"
              @click="goGatherOnWorld()"
            >
              🗺 前往大地图采集
            </button>
            <button
              class="gold-btn sm req-confirm-btn"
              :disabled="!requirementModal.allMet"
              @click="confirmRequirementAction()"
            >
              {{ requirementModal.allMet ? requirementModal.actionLabel : '条件未满足' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { useGameStore } from '../../stores/gameStore';
import { useSlgStore } from '../../stores/slgStore';
import {
  getSlgTables,
  ATTR_TYPE_NAMES,
  getHeroName,
  getUnitName,
  getTechName,
} from '../../config/slgConfig';
import rawBuildingConfigs from '../../config/json/tbslgbuildingconfig.json';
import rawTechConfigs from '../../config/json/tbslgtechconfig.json';
import rawUnitConfigs from '../../config/json/tbslgunitconfig.json';

import cityBgUrl from '../../assets/slg/city/city_bg.jpg';
import bCastle from '../../assets/slg/city/b_castle.png';
import bWall from '../../assets/slg/city/b_wall.png';
import bFarm from '../../assets/slg/city/b_farm.png';
import bWood from '../../assets/slg/city/b_wood.png';
import bStone from '../../assets/slg/city/b_stone.png';
import bGold from '../../assets/slg/city/b_gold.png';
import bInfantry from '../../assets/slg/city/b_infantry.png';
import bCavalry from '../../assets/slg/city/b_cavalry.png';
import bArcher from '../../assets/slg/city/b_archer.png';
import bMage from '../../assets/slg/city/b_mage.png';
import bAcademy from '../../assets/slg/city/b_academy.png';
import bHospital from '../../assets/slg/city/b_hospital.png';
import bWarhall from '../../assets/slg/city/b_warhall.png';
import bEmbassy from '../../assets/slg/city/b_embassy.png';

const emit = defineEmits<{
  (e: 'exitCity'): void;
  (e: 'open-alliance'): void;
  (e: 'open-migrate'): void;
  (e: 'open-kvk'): void;
}>();

const game = useGameStore();
const slg = useSlgStore();
const tables = getSlgTables();

const nowMs = ref(game.logicalNowMs());
const selectedBuildingType = ref<number | null>(null);
const activeSubPanel = ref<'barracks' | 'academy' | 'hospital' | 'heroes' | 'attrs' | null>(null);
const filterUnitClass = ref(0);

interface BuildingConfigRow {
  buildingType: number;
  name: string;
  level: number;
  reqCastleLevel: number;
  costFood: number;
  costWood: number;
  costStone: number;
  costGold: number;
  upgradeSec: number;
}

interface TechConfigRow {
  techId: number;
  name: string;
  maxLevel: number;
  preTechId: number;
  reqAcademyLevel: number;
  baseFood: number;
  baseWood: number;
  baseStone: number;
  baseGold: number;
  baseResearchSec: number;
}

interface UnitConfigRow {
  unitId: number;
  unitClass: number;
  tier: number;
  name: string;
  atk: number;
  def: number;
  hp: number;
  attackRangeX100: number;
  reqTechId: number;
  costFood: number;
  costWood: number;
  costStone: number;
  costGold: number;
  trainSecPerTen: number;
}

interface PrereqRow {
  key: string;
  name: string;
  currentLevel: number;
  requiredLevel: number;
  met: boolean;
  upgrading: boolean;
  jumpBuildingType: number;
  jumpAcademy: boolean;
}

interface ResourceNeedRow {
  key: 'food' | 'wood' | 'stone' | 'gold';
  icon: string;
  label: string;
  have: number;
  need: number;
  missing: number;
  met: boolean;
  pct: number;
}

type RequirementIntent =
  | { kind: 'building'; buildingType: number }
  | { kind: 'tech'; techId: number }
  | { kind: 'train'; unitId: number; count: number };

const buildingConfigRows = rawBuildingConfigs as BuildingConfigRow[];
const techConfigRows = rawTechConfigs as TechConfigRow[];
const unitConfigRows = rawUnitConfigs as UnitConfigRow[];
const requirementIntent = ref<RequirementIntent | null>(null);

// 2.5D 内城摄像机平移与缩放
const zoom = ref(1.04);
const panX = ref(0);
const panY = ref(0);
let dragging = false;
let lastX = 0;
let lastY = 0;
let timer: number | undefined;

onMounted(() => {
  timer = window.setInterval(() => {
    nowMs.value = game.logicalNowMs();
  }, 1000);
});
onBeforeUnmount(() => {
  if (timer) clearInterval(timer);
});

interface BuildingPlot {
  type: number;
  name: string;
  sprite: string;
  xPct: number;
  yPct: number;
  sizePx: number;
  harvestIcon?: string;
  actionKind?: 'castle' | 'train' | 'tech' | 'heal' | 'alliance';
  unitClass?: number;
}

// 14 座建筑严格对齐服务端 tbslgbuildingconfig.json (buildingType 1~14)，落位在 city_bg.jpg 日光草坪石板路地块上
const buildingPlots: BuildingPlot[] = [
  { type: 1, name: '市政厅城堡', sprite: bCastle, xPct: 36, yPct: 33, sizePx: 215, actionKind: 'castle' },
  { type: 13, name: '帝国城门', sprite: bWall, xPct: 18, yPct: 26, sizePx: 158 },
  { type: 2, name: '风车农田', sprite: bFarm, xPct: 61, yPct: 26, sizePx: 142, harvestIcon: '🌾' },
  { type: 3, name: '林地伐木场', sprite: bWood, xPct: 75, yPct: 36, sizePx: 142, harvestIcon: '🪵' },
  { type: 4, name: '晶石采石场', sprite: bStone, xPct: 84, yPct: 51, sizePx: 144, harvestIcon: '🪨' },
  { type: 5, name: '皇家金矿', sprite: bGold, xPct: 71, yPct: 69, sizePx: 146, harvestIcon: '🪙' },
  { type: 10, name: '皇家学院', sprite: bAcademy, xPct: 49, yPct: 45, sizePx: 162, actionKind: 'tech' },
  { type: 6, name: '圣盾步兵营', sprite: bInfantry, xPct: 42, yPct: 58, sizePx: 158, actionKind: 'train', unitClass: 1 },
  { type: 7, name: '疾风骑兵营', sprite: bCavalry, xPct: 24, yPct: 53, sizePx: 154, actionKind: 'train', unitClass: 2 },
  { type: 8, name: '银月弓兵营', sprite: bArcher, xPct: 11, yPct: 44, sizePx: 148, actionKind: 'train', unitClass: 3 },
  { type: 9, name: '奥术法师塔', sprite: bMage, xPct: 63, yPct: 50, sizePx: 156, actionKind: 'train', unitClass: 4 },
  { type: 11, name: '圣光医院', sprite: bHospital, xPct: 29, yPct: 72, sizePx: 152, actionKind: 'heal' },
  { type: 14, name: '战争大厅', sprite: bWarhall, xPct: 47, yPct: 75, sizePx: 156, actionKind: 'alliance' },
  { type: 12, name: '帝国仓库', sprite: bEmbassy, xPct: 60, yPct: 65, sizePx: 152 },
];

const sourceNames: Record<number, string> = {
  1: '内城建筑',
  2: '学院科技',
  3: '英雄养成',
  4: '联盟科技',
  5: '奇观增益',
  6: '临时增益',
};

const allTechs = computed(() =>
  tables.TbSlgTechConfig.getDataList().filter((t: { techId: number }) => Number(t.techId) < 300),
);
const allHeroes = computed(() => tables.TbSlgHeroConfig.getDataList());

const sortedBuildings = computed(() => {
  const lvMap = new Map((slg.city?.buildings ?? []).map((b) => [Number(b.buildingType), Number(b.level || 1)]));
  return buildingPlots
    .map((p) => ({ ...p, level: lvMap.get(p.type) ?? 1 }))
    .sort((a, b) => a.yPct - b.yPct);
});

const filteredUnitCards = computed(() =>
  filterUnitClass.value > 0
    ? unitConfigRows.filter((u) => Number(u.unitClass) === filterUnitClass.value)
    : unitConfigRows,
);

const castleLevel = computed(() => sortedBuildings.value.find((b) => b.type === 1)?.level ?? 1);
const queues = computed(() => slg.city?.queues ?? []);
const woundedEntries = computed(() =>
  Object.entries(slg.city?.woundedTroops ?? {})
    .map(([id, cnt]) => ({ unitId: Number(id), count: Number(cnt) }))
    .filter((x) => x.count > 0),
);
const totalWounded = computed(() => woundedEntries.value.reduce((s, w) => s + w.count, 0));

function unitIcon(unitClass: number): string {
  if (unitClass === 1) return '🛡';
  if (unitClass === 2) return '🐴';
  if (unitClass === 3) return '🏹';
  return '🔮';
}

function ownedHero(heroId: number) {
  return slg.city?.heroes.find((h) => h.heroId === heroId) || null;
}

function selectBuilding(bType: number) {
  selectedBuildingType.value = selectedBuildingType.value === bType ? null : bType;
}

function getBuildingLevel(bType: number): number {
  return sortedBuildings.value.find((item) => item.type === bType)?.level ?? 1;
}

function buildResourceRows(costFood: number, costWood: number, costStone: number, costGold: number): ResourceNeedRow[] {
  const defs: Array<{ key: 'food' | 'wood' | 'stone' | 'gold'; icon: string; label: string; have: number; need: number }> = [
    { key: 'food', icon: '🌾', label: '粮食', have: Number(slg.city?.food || 0), need: Math.max(0, Math.round(costFood)) },
    { key: 'wood', icon: '🪵', label: '木材', have: Number(slg.city?.wood || 0), need: Math.max(0, Math.round(costWood)) },
    { key: 'stone', icon: '🪨', label: '石料', have: Number(slg.city?.stone || 0), need: Math.max(0, Math.round(costStone)) },
    { key: 'gold', icon: '🪙', label: '金币', have: Number(slg.city?.gold || 0), need: Math.max(0, Math.round(costGold)) },
  ];
  return defs
    .filter((d) => d.need > 0)
    .map((d) => {
      const missing = Math.max(0, d.need - d.have);
      const pct = d.need > 0 ? Math.min(100, Math.round((d.have / d.need) * 100)) : 100;
      return { ...d, missing, met: missing === 0, pct };
    });
}

function evaluateRequirement(intent: RequirementIntent) {
  if (intent.kind === 'building') {
    const plot = buildingPlots.find((p) => p.type === intent.buildingType);
    const curLv = getBuildingLevel(intent.buildingType);
    const nextLv = curLv + 1;
    const cfg = buildingConfigRows.find((r) => r.buildingType === intent.buildingType && r.level === nextLv);
    if (!cfg) return null;
    const prereqs: PrereqRow[] = [];
    if (cfg.reqCastleLevel > 0) {
      const castleLv = getBuildingLevel(1);
      prereqs.push({
        key: 'b-1',
        name: '市政厅城堡',
        currentLevel: castleLv,
        requiredLevel: cfg.reqCastleLevel,
        met: castleLv >= cfg.reqCastleLevel,
        upgrading: !!queueForBuilding(1),
        jumpBuildingType: 1,
        jumpAcademy: false,
      });
    }
    const resources = buildResourceRows(cfg.costFood, cfg.costWood, cfg.costStone, cfg.costGold);
    const unmetPrereqCount = prereqs.filter((p) => !p.met).length;
    const unmetResCount = resources.filter((r) => !r.met).length;
    return {
      title: `🔒 ${plot?.name ?? cfg.name} 升级至 Lv.${nextLv} — 条件详情`,
      durationSec: cfg.upgradeSec,
      prereqs,
      resources,
      unmetPrereqCount,
      unmetResCount,
      allMet: unmetPrereqCount === 0 && unmetResCount === 0,
      actionLabel: `⬆ 立即升级 Lv.${nextLv}`,
    };
  }
  if (intent.kind === 'tech') {
    const cfg = techConfigRows.find((r) => r.techId === intent.techId);
    if (!cfg) return null;
    const curLv = techLevel(intent.techId);
    if (curLv >= cfg.maxLevel) return null;
    const nextLv = curLv + 1;
    const prereqs: PrereqRow[] = [];
    if (cfg.reqAcademyLevel > 0) {
      const acaLv = getBuildingLevel(10);
      prereqs.push({
        key: 'b-10',
        name: '皇家学院',
        currentLevel: acaLv,
        requiredLevel: cfg.reqAcademyLevel,
        met: acaLv >= cfg.reqAcademyLevel,
        upgrading: !!queueForBuilding(10),
        jumpBuildingType: 10,
        jumpAcademy: false,
      });
    }
    if (cfg.preTechId > 0) {
      const preCfg = techConfigRows.find((r) => r.techId === cfg.preTechId);
      const preLv = techLevel(cfg.preTechId);
      prereqs.push({
        key: `t-${cfg.preTechId}`,
        name: `前置科技：${preCfg?.name ?? `#${cfg.preTechId}`}`,
        currentLevel: preLv,
        requiredLevel: 1,
        met: preLv >= 1,
        upgrading: false,
        jumpBuildingType: 0,
        jumpAcademy: true,
      });
    }
    const resources = buildResourceRows(
      cfg.baseFood * nextLv,
      cfg.baseWood * nextLv,
      cfg.baseStone * nextLv,
      cfg.baseGold * nextLv,
    );
    const unmetPrereqCount = prereqs.filter((p) => !p.met).length;
    const unmetResCount = resources.filter((r) => !r.met).length;
    return {
      title: `🔬 ${cfg.name} 研究至 Lv.${nextLv} — 条件详情`,
      durationSec: cfg.baseResearchSec * nextLv,
      prereqs,
      resources,
      unmetPrereqCount,
      unmetResCount,
      allMet: unmetPrereqCount === 0 && unmetResCount === 0,
      actionLabel: `🔬 立即研究 Lv.${nextLv}`,
    };
  }
  const uCfg = unitConfigRows.find((r) => r.unitId === intent.unitId);
  if (!uCfg) return null;
  const prereqs: PrereqRow[] = [];
  if (uCfg.reqTechId > 0) {
    const preCfg = techConfigRows.find((r) => r.techId === uCfg.reqTechId);
    const preLv = techLevel(uCfg.reqTechId);
    prereqs.push({
      key: `t-${uCfg.reqTechId}`,
      name: `前置科技：${preCfg?.name ?? `#${uCfg.reqTechId}`}`,
      currentLevel: preLv,
      requiredLevel: 1,
      met: preLv >= 1,
      upgrading: false,
      jumpBuildingType: 0,
      jumpAcademy: true,
    });
  }
  const resources = buildResourceRows(
    uCfg.costFood * intent.count,
    uCfg.costWood * intent.count,
    uCfg.costStone * intent.count,
    uCfg.costGold * intent.count,
  );
  const unmetPrereqCount = prereqs.filter((p) => !p.met).length;
  const unmetResCount = resources.filter((r) => !r.met).length;
  return {
    title: `⚔ 训练 ${uCfg.name} × ${intent.count.toLocaleString()} — 条件详情`,
    durationSec: Math.max(5, Math.ceil(intent.count / 10) * uCfg.trainSecPerTen),
    prereqs,
    resources,
    unmetPrereqCount,
    unmetResCount,
    allMet: unmetPrereqCount === 0 && unmetResCount === 0,
    actionLabel: `⚔ 立即训练 × ${intent.count.toLocaleString()}`,
  };
}

const requirementModal = computed(() => {
  if (!requirementIntent.value) return null;
  return evaluateRequirement(requirementIntent.value);
});

function onClickUpgrade(b: { type: number; name: string; level: number }) {
  const intent: RequirementIntent = { kind: 'building', buildingType: b.type };
  const detail = evaluateRequirement(intent);
  if (detail && !detail.allMet) {
    requirementIntent.value = intent;
    return;
  }
  void slg.upgradeBuilding(b.type);
}

function onClickResearch(techId: number) {
  const intent: RequirementIntent = { kind: 'tech', techId };
  const detail = evaluateRequirement(intent);
  if (detail && !detail.allMet) {
    requirementIntent.value = intent;
    return;
  }
  void slg.researchTech(techId);
}

function onClickTrain(unitId: number, count: number) {
  const intent: RequirementIntent = { kind: 'train', unitId, count };
  const detail = evaluateRequirement(intent);
  if (detail && !detail.allMet) {
    requirementIntent.value = intent;
    return;
  }
  void slg.trainTroop(unitId, count);
}

function confirmRequirementAction() {
  const intent = requirementIntent.value;
  if (!intent) return;
  requirementIntent.value = null;
  if (intent.kind === 'building') {
    void slg.upgradeBuilding(intent.buildingType);
  } else if (intent.kind === 'tech') {
    void slg.researchTech(intent.techId);
  } else {
    void slg.trainTroop(intent.unitId, intent.count);
  }
}

function jumpToBuilding(targetType: number) {
  requirementIntent.value = null;
  activeSubPanel.value = null;
  const plot = buildingPlots.find((p) => p.type === targetType);
  if (plot) {
    const stageW = Math.max(window.innerWidth, window.innerHeight * 1.78);
    const stageH = (stageW * 9) / 16;
    const dx = ((plot.xPct - 50) / 100) * stageW;
    const dy = ((plot.yPct - 50) / 100) * stageH;
    panX.value = Math.max(-280, Math.min(280, Math.round(-dx * zoom.value)));
    panY.value = Math.max(-180, Math.min(180, Math.round(-dy * zoom.value)));
  }
  selectedBuildingType.value = targetType;
}

function jumpToAcademy() {
  requirementIntent.value = null;
  activeSubPanel.value = 'academy';
}

function goGatherOnWorld() {
  requirementIntent.value = null;
  activeSubPanel.value = null;
  emit('exitCity');
}

function openSubPanel(panel: 'barracks' | 'academy' | 'hospital' | 'heroes' | 'attrs', unitClass = 0) {
  filterUnitClass.value = unitClass;
  activeSubPanel.value = panel;
  selectedBuildingType.value = null;
}

function queueForBuilding(bType: number) {
  return queues.value.find((q) => {
    const qt = Number(q.queueType || 0);
    const tid = Number(q.targetId || 0);
    if (qt === 1 && tid === bType) return true;
    if (qt === 2 && bType === 10) return true;
    if (qt === 4 && bType === 11) return true;
    if (qt === 3) {
      const cls = Math.floor(tid / 10);
      if (cls === 1 && bType === 6) return true;
      if (cls === 2 && bType === 7) return true;
      if (cls === 3 && bType === 8) return true;
      if (cls === 4 && bType === 9) return true;
    }
    return false;
  });
}

function formatRes(n: number): string {
  if (n >= 100000) return `${(n / 10000).toFixed(1)}万`;
  return n.toLocaleString();
}

function idleCount(unitId: number): number {
  return Number(slg.city?.idleTroops?.[unitId] ?? 0);
}

function techLevel(techId: number): number {
  return Number(slg.city?.techLevels?.[techId] ?? 0);
}

function remainSec(endMs?: number | string | null): number {
  return Math.max(0, Math.ceil((Number(endMs ?? 0) - nowMs.value) / 1000));
}

function queueLabel(q: { queueType?: number | null; targetId?: number | string | null }): string {
  const t = Number(q.queueType || 1);
  const tid = Number(q.targetId || 0);
  if (t === 1) {
    const bName = buildingPlots.find((p) => p.type === tid)?.name;
    return bName ? `升级${bName}` : `升级建筑#${tid}`;
  }
  if (t === 2) {
    return `研究${getTechName(tid)}`;
  }
  if (t === 3) {
    return `训练${getUnitName(tid)}`;
  }
  return '医院治疗';
}

function healAll() {
  const req: Record<number, number> = {};
  for (const w of woundedEntries.value) {
    req[w.unitId] = w.count;
  }
  void slg.healWounded(req);
}

function onWheel(e: WheelEvent) {
  if (e.deltaY === 0) return;
  const clampedDelta = Math.max(-140, Math.min(140, e.deltaY));
  const next = zoom.value * Math.exp(-clampedDelta * 0.0014);
  if (next < 0.72) {
    // 缩小突破边界平滑切出大地图（复刻万国觉醒无极缩放）
    emit('exitCity');
    return;
  }
  zoom.value = Math.max(0.76, Math.min(1.55, next));
}

function onDragStart(e: MouseEvent) {
  if ((e.target as HTMLElement).closest('button, .sub-modal')) return;
  dragging = true;
  lastX = e.clientX;
  lastY = e.clientY;
}

function onDragMove(e: MouseEvent) {
  if (!dragging) return;
  panX.value = Math.max(-280, Math.min(280, panX.value + (e.clientX - lastX)));
  panY.value = Math.max(-180, Math.min(180, panY.value + (e.clientY - lastY)));
  lastX = e.clientX;
  lastY = e.clientY;
}

function onDragEnd() {
  dragging = false;
}
</script>

<style scoped>
.rok-city-scene {
  position: fixed;
  inset: 0;
  overflow: hidden;
  background: #6c8f43;
  user-select: none;
  z-index: 480;
}
.city-stage-viewport {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  cursor: grab;
}
.city-stage-viewport:active {
  cursor: grabbing;
}
.city-stage {
  position: relative;
  width: max(100vw, 178vh);
  aspect-ratio: 16 / 9;
  transition: transform 0.08s ease-out;
  transform-origin: center center;
}
.city-terrain-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  pointer-events: none;
  filter: saturate(1.08) contrast(1.03);
}

/* 2.5D 等距建筑实体 */
.city-building {
  position: absolute;
  transform: translate(-50%, -62%);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  align-items: center;
  transition: filter 0.16s ease, transform 0.16s ease;
}
.city-building:hover {
  filter: brightness(1.08) drop-shadow(0 0 12px rgba(254, 240, 138, 0.55));
  transform: translate(-50%, -64%) scale(1.03);
}
.city-building.selected {
  filter: brightness(1.1) drop-shadow(0 0 16px rgba(251, 191, 36, 0.85));
}
.ground-shadow {
  position: absolute;
  bottom: 14%;
  width: 78%;
  height: 24%;
  border-radius: 50%;
  background: radial-gradient(ellipse at center, rgba(24, 42, 16, 0.45) 0%, rgba(24, 42, 16, 0) 72%);
  pointer-events: none;
}
.select-ring {
  position: absolute;
  bottom: 10%;
  width: 86%;
  height: 30%;
  border-radius: 50%;
  border: 3px solid #fde047;
  box-shadow: 0 0 18px rgba(250, 204, 21, 0.8), inset 0 0 12px rgba(250, 204, 21, 0.4);
  pointer-events: none;
}
.building-sprite {
  width: 100%;
  height: auto;
  display: block;
  pointer-events: none;
  filter: drop-shadow(0 8px 10px rgba(15, 28, 12, 0.35));
}
.building-plate {
  margin-top: -12px;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 9px 2px 3px;
  border-radius: 999px;
  background: rgba(18, 28, 42, 0.82);
  border: 1.5px solid rgba(244, 207, 115, 0.78);
  color: #fffbeb;
  font-size: 11px;
  font-weight: 700;
  white-space: nowrap;
  box-shadow: 0 3px 8px rgba(0, 0, 0, 0.45);
}
.lv-gem {
  display: inline-grid;
  place-items: center;
  min-width: 18px;
  height: 18px;
  border-radius: 50%;
  background: linear-gradient(180deg, #38bdf8, #1d4ed8);
  border: 1px solid #fde68a;
  font-style: normal;
  font-size: 10px;
  font-weight: 800;
  color: #fff;
}

/* 悬浮收获气泡 */
.harvest-bubble {
  position: absolute;
  top: -14px;
  z-index: 5;
  width: 38px;
  height: 38px;
  border-radius: 50% 50% 50% 4px;
  transform: rotate(-45deg);
  background: linear-gradient(180deg, #ffffff, #fef3c7);
  border: 2px solid #d97706;
  box-shadow: 0 6px 14px rgba(0, 0, 0, 0.35);
  display: grid;
  place-items: center;
  cursor: pointer;
  animation: bobBubble 2s ease-in-out infinite;
}
.bubble-emoji {
  transform: rotate(45deg);
  font-size: 18px;
  line-height: 1;
}
@keyframes bobBubble {
  0%, 100% { transform: rotate(-45deg) translate(0, 0); }
  50% { transform: rotate(-45deg) translate(3px, -3px); }
}

.building-progress-pill {
  position: absolute;
  top: -16px;
  z-index: 8;
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 3px 8px;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.92);
  border: 1.5px solid #fbbf24;
  color: #fef08a;
  font-size: 11px;
  font-weight: 700;
  white-space: nowrap;
}
.fast-btn, .help-btn {
  border: none;
  border-radius: 50%;
  width: 20px;
  height: 20px;
  cursor: pointer;
  font-size: 11px;
  display: grid;
  place-items: center;
}
.fast-btn { background: #f59e0b; color: #1c130a; }
.help-btn { background: #0ea5e9; color: #fff; }

/* 建筑选中圆形操作气泡菜单 */
.radial-menu {
  position: absolute;
  top: calc(100% + 4px);
  display: flex;
  gap: 10px;
  padding: 8px 12px;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.88);
  border: 2px solid #f59e0b;
  box-shadow: 0 12px 28px rgba(0, 0, 0, 0.55);
  z-index: 30;
}
.radial-btn {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  background: linear-gradient(180deg, #3b82f6, #1d4ed8);
  border: 2px solid #fde68a;
  color: #fff;
  border-radius: 12px;
  padding: 5px 10px;
  min-width: 68px;
  cursor: pointer;
  white-space: nowrap;
}
.radial-btn.upgrade { background: linear-gradient(180deg, #f59e0b, #b45309); }
.radial-btn.green { background: linear-gradient(180deg, #10b981, #047857); }
.radial-btn.gold { background: linear-gradient(180deg, #eab308, #a16207); }
.radial-btn .r-ico { font-size: 16px; }
.radial-btn small { font-size: 11px; font-weight: 700; }

/* ==================== ROK 经典 HUD ==================== */
.rok-top-left {
  position: fixed;
  top: 10px;
  left: 10px;
  display: flex;
  align-items: flex-start;
  gap: 8px;
  z-index: 510;
}
.rok-avatar-crest {
  position: relative;
  width: 60px;
  height: 66px;
  background: linear-gradient(180deg, #1d4ed8, #1e3a8a);
  border: 2.5px solid #f5d07a;
  border-radius: 10px 10px 30px 30px;
  display: grid;
  place-items: center;
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.5);
}
.avatar-circle {
  width: 46px;
  height: 46px;
  border-radius: 50%;
  background: radial-gradient(circle at 35% 30%, #fef08a, #b45309);
  border: 2px solid #fffbeb;
  display: grid;
  place-items: center;
  font-size: 24px;
}
.castle-lv-ribbon {
  position: absolute;
  bottom: -6px;
  padding: 1px 8px;
  border-radius: 999px;
  background: #b91c1c;
  border: 1.5px solid #fde68a;
  color: #fff;
  font-size: 10px;
  font-weight: 800;
}
.rok-power-stack {
  display: grid;
  gap: 5px;
  padding-top: 2px;
}
.power-bar-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 14px 4px 8px;
  border-radius: 6px;
  background: linear-gradient(180deg, rgba(226, 232, 240, 0.94), rgba(148, 163, 184, 0.92));
  border: 1.5px solid #475569;
  color: #0f172a;
  font-size: 15px;
  box-shadow: 0 4px 10px rgba(0, 0, 0, 0.35);
}
.vip-row {
  display: flex;
  align-items: center;
  gap: 6px;
}
.vip-pill {
  padding: 2px 8px;
  border-radius: 6px;
  background: linear-gradient(180deg, #92400e, #451a03);
  border: 1px solid #fbbf24;
  color: #fde68a;
  font-size: 11px;
  font-weight: 800;
}
.coord-mini {
  padding: 2px 8px;
  border-radius: 6px;
  background: rgba(15, 23, 42, 0.72);
  color: #e2e8f0;
  font-size: 11px;
}
.mini-collect-btn {
  padding: 2px 8px;
  border-radius: 6px;
  background: linear-gradient(180deg, #22c55e, #15803d);
  border: 1px solid #bbf7d0;
  color: #fff;
  font-size: 11px;
  font-weight: 700;
  cursor: pointer;
}

.rok-top-right {
  position: fixed;
  top: 10px;
  right: 12px;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  z-index: 510;
}
.rok-res-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 12px 4px 6px;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.78);
  border: 1.5px solid rgba(244, 207, 115, 0.65);
  color: #fffbeb;
  font-size: 13px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.35);
}
.rok-res-pill.stamina b {
  color: #fde047;
}
.res-dot {
  font-style: normal;
  font-size: 15px;
}

.rok-queue-column {
  position: fixed;
  top: 94px;
  left: 12px;
  display: grid;
  gap: 6px;
  width: 240px;
  z-index: 505;
}
.rok-queue-card {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 6px;
  padding: 7px 10px;
  border-radius: 10px;
  background: rgba(15, 23, 42, 0.86);
  border: 1.5px solid #f59e0b;
  color: #fef3c7;
  font-size: 12px;
}
.q-info small {
  display: block;
  color: #fcd34d;
  font-size: 11px;
}
.q-btns {
  display: flex;
  gap: 4px;
}
.q-btn {
  border: none;
  border-radius: 6px;
  padding: 3px 7px;
  font-size: 11px;
  font-weight: 700;
  cursor: pointer;
}
.q-btn.gold { background: #f59e0b; color: #1c130a; }
.q-btn.blue { background: #0284c7; color: #fff; }

/* 左下角：大圆形【大地图】切换钮 + 锤子钮 + 播报栏 */
.rok-bottom-left {
  position: fixed;
  bottom: 12px;
  left: 12px;
  display: flex;
  align-items: flex-end;
  gap: 10px;
  z-index: 510;
}
.bl-button-col {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}
.rok-sub-circle {
  position: relative;
  width: 50px;
  height: 50px;
  border-radius: 50%;
  background: radial-gradient(circle at 35% 30%, #38bdf8, #1d4ed8 72%, #172554);
  border: 2.5px solid #f5d07a;
  color: #fff;
  font-size: 22px;
  display: grid;
  place-items: center;
  cursor: pointer;
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.5);
}
.red-badge {
  position: absolute;
  top: -3px;
  right: -3px;
  min-width: 18px;
  height: 18px;
  border-radius: 999px;
  background: #dc2626;
  border: 1.5px solid #fff;
  color: #fff;
  font-style: normal;
  font-size: 11px;
  font-weight: 800;
  display: grid;
  place-items: center;
}
.rok-big-map-btn {
  width: 78px;
  height: 78px;
  border-radius: 50%;
  background: radial-gradient(circle at 35% 28%, #60a5fa, #1d4ed8 65%, #1e3a8a);
  border: 3.5px solid #f5d07a;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.55), inset 0 2px 6px rgba(255, 255, 255, 0.45);
  color: #fffbeb;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: transform 0.14s ease;
}
.rok-big-map-btn:hover {
  transform: scale(1.06);
  filter: brightness(1.1);
}
.big-ico {
  font-size: 28px;
  line-height: 1;
}
.big-lbl {
  font-size: 12px;
  font-weight: 800;
  margin-top: 2px;
  text-shadow: 0 1px 4px #000;
}
.rok-chat-ticker {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 12px;
  border-radius: 10px;
  background: rgba(15, 23, 42, 0.72);
  border: 1px solid rgba(244, 207, 115, 0.38);
  color: #e2e8f0;
  font-size: 11px;
  max-width: 390px;
}
.chat-ico { font-size: 18px; }
.ticker-lines b { color: #fde047; }

/* 右下角：圆形蓝金功能徽章排 */
.rok-bottom-right {
  position: fixed;
  bottom: 12px;
  right: 12px;
  display: flex;
  gap: 8px;
  z-index: 510;
}
.rok-medallion {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  background: radial-gradient(circle at 35% 28%, #38bdf8, #1d4ed8 72%, #172554);
  border: 2.5px solid #f5d07a;
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.5), inset 0 2px 4px rgba(255, 255, 255, 0.35);
  color: #fffbeb;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: transform 0.14s ease;
}
.rok-medallion:hover {
  transform: translateY(-3px) scale(1.05);
}
.rok-medallion.crimson {
  background: radial-gradient(circle at 35% 28%, #fb7185, #b91c1c 72%, #7f1d1d);
}
.rok-medallion.exit {
  background: radial-gradient(circle at 35% 28%, #64748b, #334155 72%, #0f172a);
}
.m-ico { font-size: 20px; line-height: 1; }
.rok-medallion small { font-size: 10px; font-weight: 800; margin-top: 2px; text-shadow: 0 1px 3px #000; }

/* 子功能弹窗 */
.sub-modal-mask {
  position: fixed;
  inset: 0;
  background: rgba(8, 13, 22, 0.72);
  display: grid;
  place-items: center;
  z-index: 620;
}
.sub-modal {
  width: min(720px, 94vw);
  max-height: 82vh;
  display: flex;
  flex-direction: column;
  background: linear-gradient(180deg, #241c15, #14110e);
  border: 2px solid #d9a441;
  border-radius: 14px;
  color: #fef3c7;
  overflow: hidden;
  box-shadow: 0 22px 54px rgba(0, 0, 0, 0.72);
}
.sub-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 13px 18px;
  background: linear-gradient(90deg, #3b2a19, #241b12);
  border-bottom: 1px solid rgba(217, 164, 65, 0.45);
}
.sub-head h3 { margin: 0; font-size: 15px; }
.close-x { background: none; border: none; color: #fcd34d; font-size: 18px; cursor: pointer; }
.sub-body { padding: 14px 18px; overflow-y: auto; }
.sub-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 10px; }
.sub-card {
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(217, 164, 65, 0.35);
  border-radius: 10px;
  padding: 11px 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.sub-card-top { display: flex; gap: 10px; align-items: center; }
.sub-ico {
  width: 36px;
  height: 36px;
  border-radius: 9px;
  background: rgba(217, 164, 65, 0.18);
  display: grid;
  place-items: center;
  font-size: 18px;
  flex-shrink: 0;
}
.sub-card-top small { display: block; color: #cbd5e1; font-size: 12px; margin-top: 2px; }
.sub-btns { display: flex; gap: 8px; flex-wrap: wrap; }
.gold-btn, .blue-btn {
  border: none;
  border-radius: 8px;
  padding: 7px 14px;
  font-weight: 700;
  cursor: pointer;
}
.gold-btn {
  background: linear-gradient(180deg, #f59e0b, #b45309);
  color: #fffbeb;
  border: 1px solid #fde68a;
}
.gold-btn:disabled {
  opacity: 0.48;
  cursor: not-allowed;
}
.blue-btn {
  background: linear-gradient(180deg, #3b82f6, #1d4ed8);
  color: #fff;
  border: 1px solid #93c5fd;
}
.sm {
  padding: 5px 11px;
  font-size: 12px;
}
.hospital-panel { text-align: center; padding: 20px 0; display: flex; flex-direction: column; align-items: center; gap: 12px; }
.muted { color: #94a3b8; font-size: 13px; }
.wounded-chips { display: flex; flex-wrap: wrap; gap: 8px; justify-content: center; }
.wounded-chip {
  padding: 4px 10px;
  border-radius: 999px;
  background: rgba(245, 158, 11, 0.18);
  border: 1px solid rgba(251, 191, 36, 0.5);
  color: #fde68a;
  font-size: 12px;
}
.attrs-panel { display: flex; flex-direction: column; gap: 10px; }
.power-summary {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  align-items: center;
  padding: 10px 14px;
  border-radius: 10px;
  background: rgba(217, 164, 65, 0.16);
  border: 1px solid rgba(217, 164, 65, 0.45);
  font-size: 13px;
}
.power-summary strong { color: #fde047; font-size: 18px; }
.attr-chip-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(165px, 1fr));
  gap: 8px;
}
.attr-pill {
  display: flex;
  justify-content: space-between;
  padding: 7px 10px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(148, 163, 184, 0.25);
  font-size: 12px;
}
.attr-pill b { color: #4ade80; }
.attr-line { font-size: 12px; color: #cbd5e1; }

/* 前置条件与资源缺口明细弹窗 */
.prereq-modal { width: min(540px, 94vw); }
.req-sub-meta { display: block; margin-top: 3px; font-size: 12px; color: #cbd5e1; font-weight: 500; }
.prereq-body { display: flex; flex-direction: column; gap: 14px; }
.req-section { display: flex; flex-direction: column; gap: 8px; }
.req-section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
  font-weight: 800;
  color: #fde68a;
}
.req-warn-pill {
  font-size: 11px;
  font-weight: 700;
  padding: 2px 9px;
  border-radius: 999px;
  background: rgba(239, 68, 68, 0.22);
  border: 1px solid rgba(248, 113, 113, 0.55);
  color: #fca5a5;
}
.req-ok-pill {
  font-size: 11px;
  font-weight: 700;
  padding: 2px 9px;
  border-radius: 999px;
  background: rgba(34, 197, 94, 0.2);
  border: 1px solid rgba(74, 222, 128, 0.5);
  color: #86efac;
}
.lack-text { color: #fca5a5; font-weight: 700; margin-left: 4px; }
.upgrading-tag { color: #fde047; margin-left: 4px; }
.res-table {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px 12px;
  border-radius: 10px;
  background: rgba(15, 23, 42, 0.5);
  border: 1px solid rgba(217, 164, 65, 0.28);
}
.res-table-head {
  display: grid;
  grid-template-columns: 1.1fr 1fr 1fr 1.15fr;
  align-items: center;
  font-size: 11px;
  color: #94a3b8;
  padding-bottom: 6px;
  border-bottom: 1px solid rgba(148, 163, 184, 0.2);
}
.res-row {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 8px 10px;
  border-radius: 8px;
  background: rgba(34, 197, 94, 0.08);
  border: 1px solid rgba(74, 222, 128, 0.24);
}
.res-row.lack {
  background: rgba(239, 68, 68, 0.12);
  border-color: rgba(248, 113, 113, 0.45);
}
.res-row-main {
  display: grid;
  grid-template-columns: 1.1fr 1fr 1fr 1.15fr;
  align-items: center;
  font-size: 13px;
}
.res-name { font-weight: 700; color: #fef3c7; }
.num-col { text-align: right; font-variant-numeric: tabular-nums; font-weight: 700; }
.have-ok { color: #86efac; }
.have-lack { color: #fca5a5; }
.need-val { color: #e2e8f0; }
.status-col { text-align: right; }
.met-badge {
  display: inline-block;
  font-size: 11px;
  font-weight: 700;
  color: #86efac;
  background: rgba(34, 197, 94, 0.22);
  border: 1px solid rgba(74, 222, 128, 0.45);
  padding: 2px 8px;
  border-radius: 999px;
}
.shortage-badge {
  display: inline-block;
  font-size: 12px;
  font-weight: 800;
  color: #fecaca;
  background: rgba(220, 38, 38, 0.35);
  border: 1px solid rgba(248, 113, 113, 0.65);
  padding: 2px 9px;
  border-radius: 999px;
}
.res-progress-track {
  height: 5px;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.75);
  overflow: hidden;
}
.res-progress-fill {
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(90deg, #22c55e, #4ade80);
  transition: width 0.2s ease;
}
.res-progress-fill.lack {
  background: linear-gradient(90deg, #dc2626, #f87171);
}
.req-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 8px;
  padding-top: 4px;
}
.req-confirm-btn:disabled {
  opacity: 0.48;
  cursor: not-allowed;
  filter: grayscale(0.4);
}
.prereq-list { display: flex; flex-direction: column; gap: 10px; }
.prereq-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  border-radius: 10px;
  background: rgba(239, 68, 68, 0.12);
  border: 1px solid rgba(248, 113, 113, 0.45);
}
.prereq-row.met {
  background: rgba(34, 197, 94, 0.1);
  border-color: rgba(74, 222, 128, 0.35);
}
.prereq-left { display: flex; align-items: center; gap: 10px; }
.prereq-left small { display: block; color: #cbd5e1; font-size: 12px; margin-top: 2px; }
.prereq-status { font-size: 16px; font-weight: 800; }
.jump-prereq-btn {
  border: none;
  border-radius: 8px;
  padding: 6px 12px;
  background: linear-gradient(180deg, #3b82f6, #1d4ed8);
  color: #fff;
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
  white-space: nowrap;
}
</style>
