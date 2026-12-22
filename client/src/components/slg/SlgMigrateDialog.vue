<script setup lang="ts">
import { ref, watch, computed, onUnmounted } from 'vue';
import { useGameStore } from '../../stores/gameStore';
import { useSlgStore } from '../../stores/slgStore';

const props = defineProps<{ visible: boolean }>();
const emit = defineEmits<{ (e: 'close'): void }>();

const game = useGameStore();
const slg = useSlgStore();
const nowMs = ref(game.logicalNowMs());
let tickTimer: number | null = null;

function stopTimer() {
  if (tickTimer !== null) {
    window.clearInterval(tickTimer);
    tickTimer = null;
  }
}

watch(
  () => props.visible,
  (open) => {
    stopTimer();
    if (!open) return;
    nowMs.value = game.logicalNowMs();
    tickTimer = window.setInterval(() => {
      nowMs.value = game.logicalNowMs();
    }, 1000);
    void slg.fetchMigratePreview();
  },
  { immediate: true },
);

onUnmounted(() => {
  stopTimer();
});

const cooldownRemainSec = computed(() => {
  const end = slg.migratePreview?.cooldownEndMs || 0;
  return Math.max(0, Math.ceil((end - nowMs.value) / 1000));
});

async function doMigrate(targetSectorId: number) {
  const ok = await slg.executeMigrateServer(targetSectorId);
  if (ok) {
    emit('close');
  }
}
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-panel migrate-panel">
      <div class="modal-header">
        <h3>🌍 王国永久迁服（跨服同构切服）</h3>
        <button class="modal-close" @click="emit('close')">×</button>
      </div>

      <div class="modal-body" v-if="slg.migratePreview">
        <div class="checks-grid">
          <div class="chk" :class="{ bad: game.isKvkServer }">
            当前服：S{{ game.currentServerId }} {{ game.isKvkServer ? '（KvK 期间禁止迁服）' : '✓ 常规服' }}
          </div>
          <div class="chk" :class="{ bad: slg.migratePreview.hasAlliance }">
            联盟状态：{{ slg.migratePreview.hasAlliance ? '✗ 请先退出当前联盟' : '✓ 无联盟' }}
          </div>
          <div class="chk" :class="{ bad: slg.migratePreview.hasActiveMarch }">
            在外部队：{{ slg.migratePreview.hasActiveMarch ? '✗ 存在在外部队' : '✓ 全员在城' }}
          </div>
          <div class="chk" :class="{ bad: slg.migratePreview.haveItemCount < 1 }">
            王国移民令：{{ slg.migratePreview.haveItemCount }} / 1
          </div>
          <div class="chk" :class="{ bad: cooldownRemainSec > 0 }">
            迁服冷却：{{ cooldownRemainSec > 0 ? `剩余 ${cooldownRemainSec} 秒（可用 GM 时钟快进）` : '✓ 冷却就绪' }}
          </div>
        </div>

        <div class="targets-box">
          <div v-for="t in slg.migratePreview.targets" :key="t.sectorId" class="target-card">
            <div>
              <div class="t-name">{{ t.sectorName }} (S{{ t.sectorId }})</div>
              <div class="t-meta">
                {{ t.rejectReason ? `不可迁入：${t.rejectReason}` : '目标服健康，迁入后将自动落城并穿云重连！' }}
              </div>
            </div>
            <button
              class="slg-btn"
              :disabled="
                game.isKvkServer ||
                slg.migratePreview.hasAlliance ||
                slg.migratePreview.hasActiveMarch ||
                slg.migratePreview.haveItemCount < 1 ||
                cooldownRemainSec > 0 ||
                !t.healthy ||
                !t.allowMigrateIn ||
                t.hasExistingRole ||
                Boolean(t.rejectReason)
              "
              @click="doMigrate(t.sectorId)"
            >
              立即永久迁入 S{{ t.sectorId }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.migrate-panel {
  width: min(620px, 95vw);
}
.checks-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
  gap: 8px;
  margin-bottom: 16px;
}
.chk {
  padding: 9px 12px;
  border-radius: 8px;
  font-size: 12px;
  background: rgba(16, 185, 129, 0.14);
  border: 1px solid rgba(52, 211, 153, 0.35);
  color: #a7f3d0;
}
.chk.bad {
  background: rgba(239, 68, 68, 0.14);
  border-color: rgba(248, 113, 113, 0.4);
  color: #fca5a5;
}
.targets-box {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.target-card {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding: 14px;
  border-radius: 10px;
  background: var(--bg-card);
  border: 1px solid var(--border-gold);
}
.t-name {
  font-size: 15px;
  font-weight: 700;
  color: var(--gold-bright);
}
.t-meta {
  font-size: 12px;
  color: var(--text-dim);
  margin-top: 3px;
}
</style>
