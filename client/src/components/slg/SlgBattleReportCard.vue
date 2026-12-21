<script setup lang="ts">
import { computed } from 'vue';
import { getItemName } from '../../config/slgConfig';

const props = defineProps<{
  reportJson: string;
}>();

const parsed = computed<Record<string, any> | null>(() => {
  if (!props.reportJson) return null;
  try {
    return JSON.parse(props.reportJson);
  } catch {
    return null;
  }
});
</script>

<template>
  <div v-if="parsed" class="report-card">
    <div class="report-header">
      <span class="report-badge">
        {{ parsed.type === 'scout' ? '🔍 斥候侦查情报' : parsed.type === 'gather' ? '⛏️ 野外采集报告' : '⚔️ 实时战报摘要' }}
      </span>
      <span v-if="parsed.x !== undefined" class="coord">坐标 ({{ parsed.x }}, {{ parsed.y }})</span>
      <span v-if="parsed.rounds" class="rounds">总回合 {{ parsed.rounds }} 拍</span>
    </div>

    <div v-if="parsed.winnerSide" class="winner-banner" :class="parsed.winnerSide === 1 ? 'atk' : 'def'">
      {{ parsed.winnerSide === 1 ? '🏆 攻方取得胜利' : '🛡️ 守方坚守胜利' }}
    </div>

    <div v-if="parsed.participants && parsed.participants.length" class="part-table">
      <div class="part-row head">
        <span>参战方</span>
        <span>初始兵力</span>
        <span>存活</span>
        <span>重伤进院</span>
        <span>击杀</span>
      </div>
      <div v-for="(p, idx) in parsed.participants" :key="idx" class="part-row">
        <span :class="p.side === 1 ? 'atk-txt' : 'def-txt'">
          {{ p.side === 1 ? '[攻]' : '[守]' }} {{ p.name }}
        </span>
        <span>{{ p.initialTroops ?? p.maxTroops ?? 0 }}</span>
        <span class="green">{{ p.survivedTroops ?? p.currentTroops ?? 0 }}</span>
        <span class="amber">{{ p.wounded ?? 0 }}</span>
        <span class="sky">{{ p.kills ?? 0 }}</span>
      </div>
    </div>

    <div v-if="parsed.loot && Object.keys(parsed.loot).length" class="extra-row">
      <span class="label">战利品 / 收获：</span>
      <span v-for="(cnt, id) in parsed.loot" :key="id" class="pill">
        {{ getItemName(Number(id)) }} ×{{ Number(cnt).toLocaleString() }}
      </span>
    </div>

    <div v-if="parsed.targetName" class="scout-grid">
      <div>目标名称：<strong>{{ parsed.targetName }}</strong></div>
      <div v-if="parsed.level">等级：Lv.{{ parsed.level }}</div>
      <div v-if="parsed.garrison !== undefined">守军兵力：{{ parsed.garrison }}</div>
      <div v-if="parsed.remainResource !== undefined">剩余资源：{{ Number(parsed.remainResource).toLocaleString() }}</div>
      <div v-if="parsed.wallHp !== undefined">城墙耐久：{{ parsed.wallHp }}</div>
    </div>

    <div v-if="parsed.highlights && parsed.highlights.length" class="highlights">
      <div class="label">关键战况日志：</div>
      <div v-for="(h, i) in parsed.highlights.slice(0, 8)" :key="i" class="log-item">• {{ h }}</div>
    </div>
  </div>
</template>

<style scoped>
.report-card {
  margin-top: 10px;
  padding: 12px;
  border-radius: 10px;
  background: rgba(15, 23, 42, 0.82);
  border: 1px solid var(--border-gold);
  font-size: 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.report-header {
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--gold-bright);
  font-weight: 600;
}
.coord,
.rounds {
  color: var(--text-dim);
  font-weight: 400;
}
.winner-banner {
  padding: 6px 10px;
  border-radius: 6px;
  font-weight: 700;
  text-align: center;
}
.winner-banner.atk {
  background: rgba(16, 185, 129, 0.18);
  color: #34d399;
}
.winner-banner.def {
  background: rgba(56, 189, 248, 0.18);
  color: #38bdf8;
}
.part-table {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.part-row {
  display: grid;
  grid-template-columns: 1.8fr 1fr 1fr 1fr 1fr;
  gap: 6px;
  padding: 4px 6px;
  border-radius: 4px;
  background: rgba(30, 41, 59, 0.55);
}
.part-row.head {
  background: transparent;
  color: var(--text-dim);
  font-weight: 600;
}
.atk-txt { color: #6ee7b7; }
.def-txt { color: #fca5a5; }
.green { color: #34d399; }
.amber { color: #fbbf24; }
.sky { color: #38bdf8; }
.extra-row {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
}
.pill {
  padding: 2px 8px;
  border-radius: 99px;
  background: rgba(229, 185, 99, 0.16);
  color: var(--gold-bright);
}
.scout-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 6px;
}
.highlights {
  color: var(--text-dim);
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.label {
  color: var(--gold);
  font-weight: 600;
}
</style>
