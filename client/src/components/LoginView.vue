<script setup lang="ts">
import { onMounted } from 'vue';
import { useGameStore } from '../stores/gameStore';

const store = useGameStore();
const quickAccounts = ['alice', 'bob', 'charlie', 'david'];

onMounted(() => {
  void store.loadSectors();
});

function selectQuick(acc: string) {
  store.account = acc;
  void store.loadSectors(acc);
}
</script>

<template>
  <div class="login-page">
    <div class="login-card">
      <div class="brand-header">
        <div class="brand-badge">SimpleGoActor · 一服一进程 SLG</div>
        <h1>帝国苍穹 · 分布式 SLG 战区</h1>
        <p class="subtitle">
          600×600 大地图 · 36 Region 并行空间分块 · 1Hz 实时团战 · 独立联盟服 · 1服/2服迁服与 S1001 KvK 同构切换
        </p>
      </div>

      <div class="account-row">
        <div class="field">
          <label>调试账号</label>
          <input
            v-model="store.account"
            placeholder="输入账号（如 alice / bob）"
            @keyup.enter="store.loadSectors()"
          />
        </div>
        <div class="field">
          <label>首次创角昵称（可选）</label>
          <input v-model="store.nickname" placeholder="留空自动生成领主名" />
        </div>
        <button class="slg-btn query-btn" :disabled="store.loading" @click="store.loadSectors()">
          {{ store.loading ? '查询中...' : '刷新区服' }}
        </button>
      </div>

      <div class="quick-bar">
        <span>快捷测试账号：</span>
        <button
          v-for="acc in quickAccounts"
          :key="acc"
          class="chip-btn"
          :class="{ active: store.account === acc }"
          @click="selectQuick(acc)"
        >
          {{ acc }}
        </button>
        <span class="cluster-pill" :class="store.clusterReady ? 'ok' : 'warn'">
          {{ store.clusterReady ? '● 8容器集群在线' : '○ 集群检测中' }}
        </span>
      </div>

      <div class="sector-grid">
        <div
          v-for="s in store.sectors"
          :key="s.sectorId"
          class="sector-card"
          :class="{ offline: !s.healthy, kvk: s.inKvk }"
        >
          <div class="sector-top">
            <div>
              <div class="sector-name">{{ s.name }}</div>
              <div class="sector-url">{{ s.connectWsUrl || '节点离线' }}</div>
            </div>
            <span class="status-tag" :class="s.healthy ? (s.inKvk ? 'tag-kvk' : 'tag-ok') : 'tag-off'">
              {{ !s.healthy ? '维护中' : s.inKvk ? '⚔️ KvK战场中' : '畅通' }}
            </span>
          </div>

          <div class="role-box" v-if="s.hasRole">
            <div class="role-line">
              <strong>{{ s.nickname || '领主' }}</strong>
              <span>主城 Lv.{{ s.castleLevel || 1 }}</span>
            </div>
            <div class="role-line dim">
              <span>战力 {{ (s.power || 0).toLocaleString() }}</span>
              <span>当前所在：S{{ s.currentServerId }}</span>
            </div>
          </div>
          <div class="role-box empty" v-else>
            尚未在此服建角，点击直接落地新主城
          </div>

          <button
            class="slg-btn enter-btn"
            :disabled="!s.healthy || store.loading"
            @click="store.enterSector(s)"
          >
            {{ s.inKvk ? `直连 KvK 战场 (S${s.currentServerId})` : s.hasRole ? `进入 ${s.name}` : `创角并进入 ${s.name}` }}
          </button>
        </div>
      </div>

      <div class="footer-tip">
        提示：打开两个浏览器标签页分别登录 <code>alice</code>（1服）与 <code>bob</code>（2服），即可完整体验联盟互助、大地图 1Hz 实操交战、永久迁服与 KvK 跨服王座战。
      </div>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  width: 100%;
  height: 100%;
  background: radial-gradient(circle at 20% 20%, rgba(229, 185, 99, 0.16), transparent 55%),
    radial-gradient(circle at 80% 80%, rgba(56, 189, 248, 0.14), transparent 55%),
    #0b0f17;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  overflow-y: auto;
}

.login-card {
  width: min(860px, 96vw);
  background: rgba(18, 24, 36, 0.94);
  border: 1px solid var(--border-gold);
  border-radius: 18px;
  padding: 28px 32px;
  box-shadow: 0 28px 80px rgba(0, 0, 0, 0.65);
}

.brand-header {
  text-align: center;
  margin-bottom: 24px;
}

.brand-badge {
  display: inline-block;
  padding: 4px 14px;
  border-radius: 999px;
  background: rgba(229, 185, 99, 0.16);
  border: 1px solid var(--border-gold);
  color: var(--gold-bright);
  font-size: 12px;
  font-weight: 600;
  margin-bottom: 10px;
}

.brand-header h1 {
  font-size: 28px;
  color: var(--gold-bright);
  margin-bottom: 8px;
}

.subtitle {
  font-size: 13px;
  color: var(--text-dim);
}

.account-row {
  display: grid;
  grid-template-columns: 1fr 1fr auto;
  gap: 12px;
  align-items: end;
  margin-bottom: 14px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.field label {
  font-size: 12px;
  color: var(--text-dim);
}

.query-btn {
  height: 36px;
}

.quick-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 20px;
  font-size: 12px;
  color: var(--text-dim);
}

.chip-btn {
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 12px;
  background: rgba(30, 41, 59, 0.9);
  color: var(--text-main);
  border: 1px solid var(--border-subtle);
}

.chip-btn.active {
  border-color: var(--gold);
  color: var(--gold-bright);
  background: rgba(229, 185, 99, 0.18);
}

.cluster-pill {
  margin-left: auto;
  padding: 4px 10px;
  border-radius: 999px;
  font-weight: 600;
}

.cluster-pill.ok {
  background: rgba(16, 185, 129, 0.16);
  color: #34d399;
}

.cluster-pill.warn {
  background: rgba(245, 158, 11, 0.16);
  color: #fbbf24;
}

.sector-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
  gap: 16px;
  margin-bottom: 18px;
}

.sector-card {
  background: rgba(26, 34, 49, 0.9);
  border: 1px solid var(--border-subtle);
  border-radius: 14px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.sector-card.kvk {
  border-color: rgba(249, 115, 22, 0.65);
  box-shadow: 0 0 24px rgba(249, 115, 22, 0.14);
}

.sector-card.offline {
  opacity: 0.6;
}

.sector-top {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 8px;
}

.sector-name {
  font-size: 17px;
  font-weight: 700;
  color: var(--gold-bright);
}

.sector-url {
  font-size: 11px;
  color: var(--text-dim);
  font-family: Consolas, monospace;
  margin-top: 2px;
}

.status-tag {
  font-size: 11px;
  padding: 3px 9px;
  border-radius: 999px;
  font-weight: 600;
}

.tag-ok {
  background: rgba(16, 185, 129, 0.18);
  color: #34d399;
}

.tag-kvk {
  background: rgba(249, 115, 22, 0.22);
  color: #fdba74;
}

.tag-off {
  background: rgba(239, 68, 68, 0.2);
  color: #fca5a5;
}

.role-box {
  background: rgba(15, 23, 42, 0.65);
  border-radius: 10px;
  padding: 10px 12px;
  font-size: 13px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.role-box.empty {
  color: var(--text-dim);
  font-size: 12px;
  text-align: center;
  padding: 14px 12px;
}

.role-line {
  display: flex;
  justify-content: space-between;
}

.role-line.dim {
  font-size: 12px;
  color: var(--text-dim);
}

.enter-btn {
  width: 100%;
  padding: 10px;
  font-size: 14px;
}

.footer-tip {
  font-size: 12px;
  color: var(--text-dim);
  text-align: center;
  line-height: 1.6;
}

.footer-tip code {
  color: var(--gold-bright);
  background: rgba(229, 185, 99, 0.14);
  padding: 1px 6px;
  border-radius: 4px;
}
</style>
