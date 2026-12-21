<script setup lang="ts">
import { watch } from 'vue';
import { useGameStore } from '../../stores/gameStore';

const props = defineProps<{ visible: boolean }>();
const emit = defineEmits<{ (e: 'close'): void }>();

const game = useGameStore();

watch(
  () => props.visible,
  (open) => {
    if (open) void game.refreshClusterStatus();
  },
);
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-panel gm-panel">
      <div class="modal-header">
        <h3>🛠️ GM 调试控制台（逻辑时钟 / KvK 推进 / 快捷发奖 / 8容器状态）</h3>
        <button class="modal-close" @click="emit('close')">×</button>
      </div>
      <div class="modal-body">
        <div class="gm-sec">
          <h4>1. 全集群分布式逻辑时钟快进（驱动建造/科研/采集/迁服冷却/KvK 阶段）</h4>
          <div class="btn-row">
            <button class="slg-btn" @click="game.runGmClockAdvance(600)">+10 分钟</button>
            <button class="slg-btn" @click="game.runGmClockAdvance(3600)">+1 小时</button>
            <button class="slg-btn" @click="game.runGmClockAdvance(86400)">+24 小时</button>
            <button class="slg-btn-secondary" @click="game.runGmClockAdvance(0, true)">时钟归零</button>
          </div>
        </div>

        <div class="gm-sec">
          <h4>2. KvK 跨服赛程一键切换</h4>
          <div class="btn-row">
            <button class="slg-btn-secondary" @click="game.runGmKvkAdvance(0)">休赛期(0)</button>
            <button class="slg-btn-secondary" @click="game.runGmKvkAdvance(2)">备战期(2)</button>
            <button class="slg-btn" @click="game.runGmKvkAdvance(3)">🔥 激战期(3)</button>
            <button class="slg-btn-danger" @click="game.runGmKvkAdvance(4)">结算强制返乡(4)</button>
          </div>
        </div>

        <div class="gm-sec">
          <h4>3. 一键给自己发资源 + 兵力 + 加速卡 + 移民令 + 跨服令</h4>
          <button class="slg-btn" @click="game.runGmGrantSelf()">🎁 立即发放豪华测试礼包</button>
        </div>

        <div class="gm-sec">
          <div class="sec-head">
            <h4>4. 8 容器实时健康与大地图负载监控</h4>
            <button class="slg-btn-secondary" @click="game.refreshClusterStatus()">刷新状态</button>
          </div>
          <div v-if="game.clusterStatus" class="status-grid">
            <div v-for="g in game.clusterStatus.games" :key="g.serverId" class="node-card">
              <div class="n-title">Game S{{ g.serverId }} ({{ g.serverMode }})</div>
              <div class="n-meta">WS: {{ g.wsUrl }}</div>
              <div class="n-stats">
                <span>在线: {{ g.onlinePlayers ?? 0 }}</span>
                <span>实体: {{ g.mapObjCount ?? 0 }}</span>
                <span>部队: {{ g.activeTroops ?? 0 }}</span>
                <span>战斗: {{ g.activeBattles ?? 0 }}</span>
                <span>集结: {{ g.activeRallies ?? 0 }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.gm-panel { width: min(760px, 95vw); }
.gm-sec {
  background: var(--bg-card);
  border: 1px solid var(--border-subtle);
  border-radius: 10px;
  padding: 12px 14px;
  margin-bottom: 12px;
}
.gm-sec h4 {
  font-size: 13px;
  color: var(--gold-bright);
  margin-bottom: 10px;
}
.sec-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}
.sec-head h4 { margin: 0; }
.btn-row { display: flex; gap: 8px; flex-wrap: wrap; }
.status-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 8px;
}
.node-card {
  padding: 10px;
  border-radius: 8px;
  background: rgba(15, 23, 42, 0.8);
  border: 1px solid rgba(52, 211, 153, 0.35);
  font-size: 12px;
}
.n-title { font-weight: 700; color: #34d399; }
.n-meta { font-size: 11px; color: var(--text-dim); margin: 3px 0 6px; font-family: Consolas, monospace; }
.n-stats { display: flex; flex-wrap: wrap; gap: 8px; font-size: 11px; color: var(--text-main); }
</style>
