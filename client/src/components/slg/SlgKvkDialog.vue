<script setup lang="ts">
import { watch } from 'vue';
import { useGameStore } from '../../stores/gameStore';
import { useSlgStore } from '../../stores/slgStore';

const props = defineProps<{ visible: boolean }>();
const emit = defineEmits<{ (e: 'close'): void }>();

const game = useGameStore();
const slg = useSlgStore();

const phaseNames = ['休赛期 (IDLE)', '匹配公示期 (MATCHING)', '备战期 (PREPARE)', '🔥 激战期 (FIGHTING)', '结算返乡期 (SETTLING)'];

watch(
  () => props.visible,
  (open) => {
    if (open) void slg.fetchKvkInfo();
  },
);

async function doEnter() {
  const ok = await slg.enterKvk();
  if (ok) emit('close');
}

async function doExit() {
  const ok = await slg.exitKvk();
  if (ok) emit('close');
}
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-panel kvk-panel">
      <div class="modal-header">
        <h3>🔥 KvK 跨服王座战（1服 vs 2服 · 独立 S1001 战场进程）</h3>
        <button class="modal-close" @click="emit('close')">×</button>
      </div>

      <div class="modal-body" v-if="slg.kvkInfo">
        <div class="season-head">
          <div>
            <div class="s-title">{{ slg.kvkInfo.seasonName }}</div>
            <div class="s-sub">当前阶段：<strong>{{ phaseNames[slg.kvkInfo.phase] || slg.kvkInfo.phase }}</strong> · 我的积分：{{ slg.kvkInfo.myKvkScore.toLocaleString() }}</div>
          </div>
          <button class="slg-btn-secondary" @click="game.runGmKvkAdvance(3)">⚡ GM 直切激战期</button>
        </div>

        <div class="phase-track">
          <div
            v-for="(label, idx) in phaseNames"
            :key="idx"
            class="p-step"
            :class="{ active: slg.kvkInfo.phase === idx, done: slg.kvkInfo.phase > idx }"
          >
            {{ label }}
          </div>
        </div>

        <div class="score-grid">
          <div v-for="sc in slg.kvkInfo.sectorScores" :key="sc.sectorId" class="score-card">
            <div class="sc-name">
              S{{ sc.sectorId }} · {{ sc.sectorName }}
              <span v-if="sc.wonderHeld" class="crown">👑 占领王座</span>
            </div>
            <div class="sc-nums">
              <span>阵营积分：<strong>{{ sc.totalScore.toLocaleString() }}</strong></span>
              <span>总击杀：<strong>{{ sc.totalKills.toLocaleString() }}</strong></span>
            </div>
          </div>
        </div>

        <div class="kvk-actions">
          <template v-if="!game.isKvkServer">
            <button
              class="slg-btn big-btn"
              :disabled="slg.kvkInfo.phase !== 3"
              @click="doEnter"
            >
              ⚔️ 穿梭进入 KvK 跨服战场（S{{ slg.kvkInfo.kvkServerId }}）
            </button>
            <div class="tip">
              进入 KvK 时原服主城将保留为<strong>免战虚影（CROSS_WAR_SHADOW）</strong>，完整建筑/英雄/兵力/背包快照随身带入 S1001，联盟实时互通！
            </div>
          </template>
          <template v-else>
            <button class="slg-btn big-btn" @click="doExit">
              🏠 离开 KvK 战场 · 带回全部战果返回 S{{ game.brief?.homeSectorId || 1 }} 本服
            </button>
            <div class="tip">
              主动离开或赛终 SETTLING 时，系统会将最新兵力/战损/资源快照完整回写本服库并解除本服主城虚影保护！
            </div>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.kvk-panel {
  width: min(680px, 95vw);
}
.season-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
  margin-bottom: 14px;
}
.s-title {
  font-size: 18px;
  font-weight: 700;
  color: var(--gold-bright);
}
.s-sub {
  font-size: 13px;
  color: var(--text-dim);
  margin-top: 3px;
}
.phase-track {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 6px;
  margin-bottom: 16px;
}
.p-step {
  padding: 7px 6px;
  border-radius: 8px;
  text-align: center;
  font-size: 11px;
  background: rgba(30, 41, 59, 0.7);
  color: var(--text-dim);
  border: 1px solid transparent;
}
.p-step.active {
  background: rgba(249, 115, 22, 0.22);
  border-color: rgba(251, 146, 60, 0.8);
  color: #fed7aa;
  font-weight: 700;
}
.p-step.done {
  background: rgba(16, 185, 129, 0.14);
  color: #6ee7b7;
}
.score-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
  margin-bottom: 18px;
}
.score-card {
  padding: 14px;
  border-radius: 12px;
  background: var(--bg-card);
  border: 1px solid var(--border-subtle);
}
.sc-name {
  font-size: 15px;
  font-weight: 700;
  color: var(--gold-bright);
  margin-bottom: 8px;
}
.crown {
  margin-left: 6px;
  font-size: 12px;
  color: #fde047;
}
.sc-nums {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: var(--text-dim);
}
.sc-nums strong {
  color: var(--text-main);
}
.kvk-actions {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}
.big-btn {
  width: 100%;
  padding: 12px;
  font-size: 15px;
}
.tip {
  font-size: 12px;
  color: var(--text-dim);
  line-height: 1.6;
  text-align: center;
}
</style>
