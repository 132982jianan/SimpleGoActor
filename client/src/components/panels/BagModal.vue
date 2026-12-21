<script setup lang="ts">
import { computed, watch } from 'vue';
import { useGameStore } from '../../stores/gameStore';
import { getSlgTables } from '../../config/slgConfig';

const props = defineProps<{ visible: boolean }>();
const emit = defineEmits<{ (e: 'close'): void }>();

const game = useGameStore();

watch(
  () => props.visible,
  (open) => {
    if (open) void game.fetchBagInfo();
  },
);

const itemsList = computed(() => {
  const tb = getSlgTables().TbItemConfig;
  return Object.entries(game.bagItems)
    .map(([idStr, cnt]) => {
      const id = Number(idStr);
      const cfg = tb.get(id);
      return {
        itemId: id,
        count: Number(cnt),
        name: cfg?.name || `道具 #${id}`,
        desc: cfg?.desc || '',
        usable: Boolean(cfg?.usable),
      };
    })
    .filter((x) => x.count > 0)
    .sort((a, b) => a.itemId - b.itemId);
});
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-panel">
      <div class="modal-header">
        <h3>🎒 领主行囊（四资源 / 加速 / 护盾 / 迁城 / 移民令 / 跨服令）</h3>
        <button class="modal-close" @click="emit('close')">×</button>
      </div>
      <div class="modal-body">
        <div class="bag-grid">
          <div v-for="it in itemsList" :key="it.itemId" class="item-card">
            <div class="it-top">
              <strong>{{ it.name }}</strong>
              <span class="cnt">×{{ it.count.toLocaleString() }}</span>
            </div>
            <div class="it-desc">{{ it.desc || `ID: ${it.itemId}` }}</div>
            <div class="it-foot">
              <span class="id-tag">#{{ it.itemId }}</span>
              <button v-if="it.usable" class="slg-btn" @click="game.useItem(it.itemId, 1)">使用</button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.bag-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 10px;
}
.item-card {
  background: var(--bg-card);
  border: 1px solid var(--border-subtle);
  border-radius: 10px;
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.it-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 13px;
  color: var(--gold-bright);
}
.cnt {
  color: #34d399;
  font-weight: 700;
}
.it-desc {
  font-size: 11px;
  color: var(--text-dim);
  min-height: 28px;
}
.it-foot {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: auto;
}
.id-tag {
  font-size: 11px;
  color: #64748b;
  font-family: Consolas, monospace;
}
</style>
