<script setup lang="ts">
import { ref, watch } from 'vue';
import { useGameStore } from '../../stores/gameStore';
import { useSlgStore } from '../../stores/slgStore';

const props = defineProps<{ visible: boolean }>();
const emit = defineEmits<{
  (e: 'close'): void;
  (e: 'joinRally', rallyId: string, targetName: string, x: number, y: number): void;
  (e: 'jumpTo', x: number, y: number): void;
}>();

const game = useGameStore();
const slg = useSlgStore();
const tab = ref<'rallies' | 'wonder' | 'siege'>('rallies');
const siegeWave = ref(1);

watch(
  () => props.visible,
  (open) => {
    if (!open) return;
    void slg.fetchRallies();
    void slg.fetchWonderInfo();
  },
);

function remainSec(tsMs: number): number {
  return Math.max(0, Math.ceil((tsMs - game.logicalNowMs()) / 1000));
}
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-panel">
      <div class="modal-header">
        <h3>⚔️ 战争大厅 · 联盟集结 / 帝国王座 / 兽潮防守</h3>
        <button class="modal-close" @click="emit('close')">×</button>
      </div>

      <div class="modal-body">
        <div class="tabs-bar">
          <button class="tab-btn" :class="{ active: tab === 'rallies' }" @click="tab = 'rallies'; slg.fetchRallies()">
            联盟集结 ({{ slg.rallies.length }})
          </button>
          <button class="tab-btn" :class="{ active: tab === 'wonder' }" @click="tab = 'wonder'; slg.fetchWonderInfo()">
            王座与关隘圣坛
          </button>
          <button class="tab-btn" :class="{ active: tab === 'siege' }" @click="tab = 'siege'">
            暗影兽潮攻城
          </button>
        </div>

        <!-- 集结列表 -->
        <div v-if="tab === 'rallies'" class="list-box">
          <div v-if="slg.rallies.length === 0" class="empty">
            当前联盟暂无进行中的集结。点击大地图任意野怪/Boss/敌方主城/关隘即可发起集结！
          </div>
          <div v-for="r in slg.rallies" :key="r.rallyId" class="card">
            <div class="card-top">
              <div>
                <strong>{{ r.leaderName }}</strong> 发起对 <strong class="gold">{{ r.targetName }}</strong>
                <span class="dim"> ({{ r.targetX }}, {{ r.targetY }})</span>
              </div>
              <span class="badge">{{ r.state === 1 ? `准备中 ${remainSec(r.launchTimeMs)}s` : r.state === 2 ? '行军中' : '交战中' }}</span>
            </div>
            <div class="card-meta">
              总兵力：{{ r.totalTroops }} / {{ r.maxTroops }} · 参与成员 {{ r.members.length }} 人
            </div>
            <div class="members-row">
              <span v-for="m in r.members" :key="m.playerId" class="m-chip">
                {{ m.nickname }} ({{ m.troops }}) {{ m.arrived ? '✓' : '行军中' }}
              </span>
            </div>
            <div class="card-actions">
              <button class="slg-btn-secondary" @click="emit('jumpTo', r.targetX, r.targetY); emit('close')">定位目标</button>
              <button
                v-if="r.state === 1"
                class="slg-btn"
                @click="emit('joinRally', r.rallyId, r.targetName, r.targetX, r.targetY); emit('close')"
              >
                加入集结
              </button>
              <button
                v-if="r.leaderPlayerId === game.myPlayerId && r.state === 1"
                class="slg-btn-danger"
                @click="slg.kickOrCancelRally(r.rallyId, true)"
              >
                解散集结
              </button>
            </div>
          </div>
        </div>

        <!-- 王座与战略据点 -->
        <div v-else-if="tab === 'wonder'" class="list-box">
          <div class="wonder-banner" v-if="slg.wonderInfo">
            <div>👑 中心帝国王座归属：<strong class="gold">{{ slg.wonderInfo.wonderAllianceName }}</strong></div>
            <div>现任国王：<strong>{{ slg.wonderInfo.kingName }}</strong></div>
            <button class="slg-btn" @click="emit('jumpTo', 300, 300); emit('close')">飞往帝国王座 (300,300)</button>
          </div>
          <div class="node-grid">
            <div v-for="n in slg.wonderInfo?.nodes ?? []" :key="n.objId" class="card">
              <div class="card-top">
                <strong>{{ n.name }}</strong>
                <span class="dim">({{ n.x }}, {{ n.y }})</span>
              </div>
              <div class="card-meta">当前占领：{{ n.ownerAllianceName || '中立守军' }}</div>
              <button class="slg-btn-secondary" @click="emit('jumpTo', n.x, n.y); emit('close')">前往查看</button>
            </div>
          </div>
        </div>

        <!-- 兽潮攻城 -->
        <div v-else class="siege-box">
          <p class="dim">
            主动召唤一波暗影兽潮从野外向你的主城发起反向行军攻城，体验敌袭红光告警、城墙燃烧与 1Hz 守城反击！
          </p>
          <div class="wave-row">
            <button
              v-for="w in [1, 2, 3, 4, 5]"
              :key="w"
              class="tab-btn"
              :class="{ active: siegeWave === w }"
              @click="siegeWave = w"
            >
              第 {{ w }} 波（{{ w * 400 }} 兽军）
            </button>
          </div>
          <button class="slg-btn" @click="slg.startMonsterSiege(siegeWave); emit('close')">
            🔥 立即触发第 {{ siegeWave }} 波兽潮攻城
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.list-box {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.empty {
  padding: 28px;
  text-align: center;
  color: var(--text-dim);
  font-size: 13px;
}
.card {
  background: var(--bg-card);
  border: 1px solid var(--border-subtle);
  border-radius: 10px;
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.card-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 13px;
}
.card-meta {
  font-size: 12px;
  color: var(--text-dim);
}
.gold {
  color: var(--gold-bright);
}
.dim {
  color: var(--text-dim);
  font-size: 12px;
}
.badge {
  padding: 2px 8px;
  border-radius: 99px;
  font-size: 11px;
  background: rgba(245, 158, 11, 0.2);
  color: #fbbf24;
}
.members-row {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}
.m-chip {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 6px;
  background: rgba(15, 23, 42, 0.7);
}
.card-actions {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}
.wonder-banner {
  background: linear-gradient(135deg, rgba(229, 185, 99, 0.2), rgba(30, 41, 59, 0.8));
  border: 1px solid var(--border-gold);
  border-radius: 12px;
  padding: 14px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  font-size: 14px;
}
.node-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(230px, 1fr));
  gap: 10px;
}
.siege-box {
  display: flex;
  flex-direction: column;
  gap: 14px;
  align-items: flex-start;
}
.wave-row {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
</style>
