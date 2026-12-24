<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useGameStore } from '../stores/gameStore';
import { fetchBulletins } from '../net/portalApi';
import BulletinModal from './panels/BulletinModal.vue';

const store = useGameStore();
const quickAccounts = ['alice', 'bob', 'charlie', 'david'];
const selectedSectorId = ref<number>(0);
const showAllSectors = ref(false);
const showBulletinModal = ref(false);
const activeBulletinCount = ref(0);

onMounted(async () => {
  try {
    const resp = await fetchBulletins(0);
    activeBulletinCount.value = resp.items?.length ?? 0;
  } catch {
    // 忽略登录页预拉取失败，点开公告弹窗仍可手动刷新
  }
});

// 每次拉取到新的服务器列表后，优先自动选中该账号已有角色的区服（其次默认 1 服）
watch(
  () => store.sectors,
  (list) => {
    if (!list.length) {
      selectedSectorId.value = 0;
      return;
    }
    const existingSelected = list.find((s) => s.sectorId === selectedSectorId.value);
    if (existingSelected) return;
    const withRole = list.find((s) => s.hasRole);
    selectedSectorId.value = withRole ? withRole.sectorId : list[0].sectorId;
  },
  { immediate: true },
);

const selectedSector = computed(
  () => store.sectors.find((s) => s.sectorId === selectedSectorId.value) || store.sectors[0] || null,
);

const roleCount = computed(() => store.sectors.filter((s) => s.hasRole).length);

function fillQuickAccount(acc: string) {
  store.account = acc;
}

async function handleAccountLogin() {
  showAllSectors.value = false;
  await store.loginAccount();
}

function chooseSector(sectorId: number) {
  selectedSectorId.value = sectorId;
  showAllSectors.value = false;
}
</script>

<template>
  <div class="login-page">
    <div class="login-card" :class="{ compact: store.loginStage === 'account' }">
      <button type="button" class="bulletin-corner-btn" @click="showBulletinModal = true">
        📢 公告
        <span v-if="activeBulletinCount > 0" class="bulletin-badge">{{ activeBulletinCount }}</span>
      </button>

      <div class="brand-header">
        <div class="brand-badge">SimpleGoActor · 一服一进程 SLG</div>
        <h1>万国争霸 · 分布式 SLG 战区</h1>
        <p class="subtitle">
          600×600 大地图 · 36 Region 并行空间分块 · 1Hz 实时团战 · 4 节点独立联盟服 · 迁服与 KvK 同构切换
        </p>
      </div>

      <!-- 阶段 1：账号登录（未登录时不请求、不展示服务器列表） -->
      <form v-if="store.loginStage === 'account'" class="account-stage" @submit.prevent="handleAccountLogin">
        <div class="field">
          <label>领主账号</label>
          <input
            v-model="store.account"
            placeholder="请输入账号名（如 alice / bob）"
            autocomplete="username"
            maxlength="32"
          />
        </div>

        <div class="quick-bar">
          <span>快捷测试账号：</span>
          <button
            v-for="acc in quickAccounts"
            :key="acc"
            type="button"
            class="chip-btn"
            :class="{ active: store.account === acc }"
            @click="fillQuickAccount(acc)"
          >
            {{ acc }}
          </button>
        </div>

        <button type="submit" class="slg-btn primary-enter-btn" :disabled="store.loading || !store.account.trim()">
          {{ store.loading ? '正在登录并拉取服务器列表...' : '登录账号' }}
        </button>

        <div class="footer-tip">
          登录账号后将单独请求服务器列表协议（<code>GET /api/sectors</code>），实时查询当前账号在 1~5 服的角色建档状态。
        </div>
      </form>

      <!-- 阶段 2：已登录账号 -> 独立服务器列表选服进入 -->
      <div v-else class="sector-stage">
        <div class="account-status-bar">
          <div class="acc-info">
            <span class="acc-badge">👑 {{ store.account }}</span>
            <span class="role-summary" v-if="store.sectorsLoaded">
              {{ roleCount > 0 ? `已在 ${roleCount} 个战区建角` : '暂无角色，选服即可落地建城' }}
            </span>
          </div>
          <div class="acc-actions">
            <span class="cluster-pill" :class="store.clusterReady ? 'ok' : 'warn'">
              {{ store.clusterReady ? '● 14容器集群在线' : '○ 集群检测中' }}
            </span>
            <button class="slg-btn-secondary mini" :disabled="store.loading" @click="store.loadSectors()">
              {{ store.loading ? '刷新中...' : '刷新服务器列表' }}
            </button>
            <button class="slg-btn-secondary mini" @click="store.switchAccount()">切换账号</button>
          </div>
        </div>

        <!-- 当前选中区服主卡 -->
        <div v-if="selectedSector" class="selected-sector-box" :class="{ kvk: selectedSector.inKvk, offline: !selectedSector.healthy }">
          <div class="sector-top">
            <div>
              <div class="sector-name">
                {{ selectedSector.name }}
                <span v-if="selectedSector.hasRole" class="has-role-tag">已有角色</span>
                <span v-else class="new-role-tag">可新建角色</span>
              </div>
              <div class="sector-url">{{ selectedSector.connectWsUrl || '节点离线' }}</div>
            </div>
            <div class="top-right-tags">
              <span class="status-tag" :class="selectedSector.healthy ? (selectedSector.inKvk ? 'tag-kvk' : 'tag-ok') : 'tag-off'">
                {{ !selectedSector.healthy ? '维护中' : selectedSector.inKvk ? '⚔️ KvK战场中' : '畅通' }}
              </span>
              <button class="slg-btn-secondary mini" @click="showAllSectors = !showAllSectors">
                {{ showAllSectors ? '收起区服列表 ▲' : '切换战区 ▼' }}
              </button>
            </div>
          </div>

          <div v-if="selectedSector.hasRole" class="role-box">
            <div class="role-line">
              <strong>{{ selectedSector.nickname || '领主' }}</strong>
              <span>主城 Lv.{{ selectedSector.castleLevel || 1 }}</span>
            </div>
            <div class="role-line dim">
              <span>战力 {{ (selectedSector.power || 0).toLocaleString() }}</span>
              <span>当前所在：S{{ selectedSector.currentServerId }}</span>
            </div>
          </div>
          <div v-else class="new-role-form">
            <div class="role-box empty">尚未在此服建角，进入后将自动落地全新领主主城</div>
            <div class="field inline-nick">
              <label>首次创角昵称（可选）</label>
              <input v-model="store.nickname" placeholder="留空自动生成领主名" maxlength="20" />
            </div>
          </div>

          <button
            class="slg-btn primary-enter-btn"
            :disabled="!selectedSector.healthy || store.loading"
            @click="store.enterSector(selectedSector)"
          >
            {{
              selectedSector.inKvk
                ? `直连 KvK 战场 (S${selectedSector.currentServerId})`
                : selectedSector.hasRole
                  ? `进入游戏 · ${selectedSector.name}`
                  : `创角并进入 · ${selectedSector.name}`
            }}
          </button>
        </div>

        <div v-else class="empty-sectors">
          {{ store.loading ? '正在通过独立协议请求服务器列表...' : '暂未获取到可用服务器列表，请点击上方「刷新服务器列表」重试' }}
        </div>

        <!-- 全部 1~5 战区完整列表（展示每个服务器是否有角色） -->
        <div v-if="store.sectors.length > 0 && (showAllSectors || roleCount === 0)" class="all-sectors-wrap">
          <div class="list-title">全部战区列表（共 {{ store.sectors.length }} 服）</div>
          <div class="sector-grid">
            <div
              v-for="s in store.sectors"
              :key="s.sectorId"
              class="sector-card"
              :class="{
                active: selectedSector?.sectorId === s.sectorId,
                offline: !s.healthy,
                kvk: s.inKvk,
              }"
              @click="chooseSector(s.sectorId)"
            >
              <div class="sector-top">
                <div>
                  <div class="sector-name sm">{{ s.name }}</div>
                  <div class="sector-url">{{ s.connectWsUrl || '节点离线' }}</div>
                </div>
                <span class="status-tag" :class="s.healthy ? (s.inKvk ? 'tag-kvk' : 'tag-ok') : 'tag-off'">
                  {{ !s.healthy ? '维护中' : s.inKvk ? '⚔️ KvK' : '畅通' }}
                </span>
              </div>

              <div v-if="s.hasRole" class="mini-role-line has">
                <span>👑 {{ s.nickname || '领主' }} · Lv.{{ s.castleLevel || 1 }}</span>
                <span>战力 {{ (s.power || 0).toLocaleString() }}</span>
              </div>
              <div v-else class="mini-role-line">
                <span>尚未建角</span>
                <span>点击选中</span>
              </div>
            </div>
          </div>
        </div>

        <div class="footer-tip">
          提示：打开两个浏览器标签页分别登录 <code>alice</code>（1服）与 <code>bob</code>（2服），即可完整体验联盟互助、大地图 1Hz 实操交战、永久迁服与 KvK 跨服王座战。
        </div>
      </div>
    </div>

    <BulletinModal
      :visible="showBulletinModal"
      :sector-id="selectedSector?.sectorId"
      @close="showBulletinModal = false"
    />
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
  position: relative;
  width: min(860px, 96vw);
  background: rgba(18, 24, 36, 0.94);
  border: 1px solid var(--border-gold);
  border-radius: 18px;
  padding: 28px 32px;
  box-shadow: 0 28px 80px rgba(0, 0, 0, 0.65);
  transition: width 0.2s ease;
}

.bulletin-corner-btn {
  position: absolute;
  top: 16px;
  right: 18px;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 12px;
  border-radius: 999px;
  background: rgba(229, 185, 99, 0.14);
  border: 1px solid var(--border-gold);
  color: var(--gold-bright);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.15s ease, transform 0.15s ease;
}

.bulletin-corner-btn:hover {
  background: rgba(229, 185, 99, 0.26);
  transform: translateY(-1px);
}

.bulletin-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 17px;
  height: 17px;
  padding: 0 5px;
  border-radius: 999px;
  background: #ef4444;
  color: #ffffff;
  font-size: 11px;
  font-weight: 700;
  line-height: 1;
}

.login-card.compact {
  width: min(520px, 94vw);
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

.account-stage,
.sector-stage {
  display: flex;
  flex-direction: column;
  gap: 16px;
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

.quick-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  font-size: 12px;
  color: var(--text-dim);
}

.chip-btn {
  padding: 4px 12px;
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

.primary-enter-btn {
  width: 100%;
  padding: 12px;
  font-size: 15px;
}

.account-status-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  padding: 10px 14px;
  border-radius: 12px;
  background: rgba(15, 23, 42, 0.72);
  border: 1px solid var(--border-subtle);
}

.acc-info,
.acc-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.acc-badge {
  font-weight: 700;
  color: var(--gold-bright);
  font-size: 14px;
}

.role-summary {
  font-size: 12px;
  color: #34d399;
}

.mini {
  padding: 5px 10px;
  font-size: 12px;
}

.cluster-pill {
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 12px;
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

.selected-sector-box {
  background: rgba(26, 34, 49, 0.92);
  border: 1.5px solid var(--border-gold);
  border-radius: 14px;
  padding: 18px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.selected-sector-box.kvk {
  border-color: rgba(249, 115, 22, 0.8);
}

.selected-sector-box.offline {
  opacity: 0.7;
}

.top-right-tags {
  display: flex;
  align-items: center;
  gap: 8px;
}

.has-role-tag,
.new-role-tag {
  margin-left: 8px;
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 999px;
  vertical-align: middle;
}

.has-role-tag {
  background: rgba(250, 204, 21, 0.2);
  color: #fde047;
  border: 1px solid rgba(250, 204, 21, 0.5);
}

.new-role-tag {
  background: rgba(56, 189, 248, 0.16);
  color: #7dd3fc;
  border: 1px solid rgba(56, 189, 248, 0.4);
}

.new-role-form {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.all-sectors-wrap {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.list-title {
  font-size: 12px;
  font-weight: 700;
  color: var(--text-dim);
}

.sector-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 10px;
}

.sector-card {
  background: rgba(22, 30, 44, 0.9);
  border: 1px solid var(--border-subtle);
  border-radius: 12px;
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  cursor: pointer;
  transition: border-color 0.15s ease, transform 0.15s ease;
}

.sector-card:hover {
  border-color: var(--gold);
  transform: translateY(-1px);
}

.sector-card.active {
  border-color: var(--gold-bright);
  background: rgba(229, 185, 99, 0.12);
}

.sector-card.kvk {
  border-color: rgba(249, 115, 22, 0.65);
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
  font-size: 18px;
  font-weight: 700;
  color: var(--gold-bright);
}

.sector-name.sm {
  font-size: 15px;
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
  white-space: nowrap;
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
  padding: 10px 12px;
}

.role-line {
  display: flex;
  justify-content: space-between;
}

.role-line.dim {
  font-size: 12px;
  color: var(--text-dim);
}

.mini-role-line {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: var(--text-dim);
  padding-top: 4px;
  border-top: 1px solid rgba(148, 163, 184, 0.14);
}

.mini-role-line.has {
  color: #fde68a;
  font-weight: 600;
}

.empty-sectors {
  text-align: center;
  padding: 28px;
  color: var(--text-dim);
  font-size: 13px;
  background: rgba(15, 23, 42, 0.55);
  border-radius: 12px;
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
