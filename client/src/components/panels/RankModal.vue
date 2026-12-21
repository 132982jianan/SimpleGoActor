<script setup lang="ts">
import { watch } from 'vue';
import { useGameStore } from '../../stores/gameStore';

const props = defineProps<{ visible: boolean }>();
const emit = defineEmits<{ (e: 'close'): void }>();

const game = useGameStore();

const rankTabs = [
  { type: 1, label: '本服战力榜' },
  { type: 2, label: '本服击杀榜' },
  { type: 3, label: '本服联盟榜' },
  { type: 4, label: 'KvK 个人积分' },
  { type: 5, label: 'KvK 联盟积分' },
  { type: 6, label: 'KvK 阵营总分' },
];

watch(
  () => props.visible,
  (open) => {
    if (open) void game.fetchRankList(game.currentRankType || 1);
  },
);
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-panel">
      <div class="modal-header">
        <h3>🏆 内存跳表排行榜（本服三榜 + KvK 跨服三榜）</h3>
        <button class="modal-close" @click="emit('close')">×</button>
      </div>
      <div class="modal-body">
        <div class="tabs-bar">
          <button
            v-for="t in rankTabs"
            :key="t.type"
            class="tab-btn"
            :class="{ active: game.currentRankType === t.type }"
            @click="game.fetchRankList(t.type)"
          >
            {{ t.label }}
          </button>
        </div>

        <div v-if="game.myRankEntry" class="my-bar">
          <span>我的排名：<strong>{{ game.myRankEntry.rank > 0 ? `#${game.myRankEntry.rank}` : '未上榜' }}</strong></span>
          <span>{{ game.myRankEntry.name }}</span>
          <span class="gold">分值：{{ game.myRankEntry.score.toLocaleString() }}</span>
        </div>

        <div class="rank-table">
          <div v-if="game.rankEntries.length === 0" class="empty">该榜单暂无上榜数据</div>
          <div v-for="r in game.rankEntries" :key="r.entityId" class="rank-row">
            <span class="pos" :class="{ top: r.rank <= 3 }">#{{ r.rank }}</span>
            <span class="name">
              <span v-if="r.tag" class="tag">[{{ r.tag }}]</span>
              {{ r.name }}
            </span>
            <span class="srv">S{{ r.sectorId }}</span>
            <span class="score">{{ r.score.toLocaleString() }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.my-bar {
  display: flex;
  justify-content: space-between;
  padding: 10px 14px;
  border-radius: 10px;
  background: rgba(229, 185, 99, 0.14);
  border: 1px solid var(--border-gold);
  margin-bottom: 12px;
  font-size: 13px;
}
.gold { color: var(--gold-bright); font-weight: 700; }
.rank-table {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.rank-row {
  display: grid;
  grid-template-columns: 56px 1fr 70px 120px;
  align-items: center;
  padding: 9px 12px;
  border-radius: 8px;
  background: var(--bg-card);
  font-size: 13px;
}
.pos { font-weight: 700; color: var(--text-dim); }
.pos.top { color: #fde047; }
.tag { color: #38bdf8; margin-right: 4px; }
.srv { font-size: 12px; color: var(--text-dim); }
.score { text-align: right; font-weight: 700; color: var(--gold-bright); }
.empty { text-align: center; padding: 28px; color: var(--text-dim); font-size: 13px; }
</style>
