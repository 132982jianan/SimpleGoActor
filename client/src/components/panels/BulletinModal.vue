<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { fetchBulletins, type PublicBulletinItem } from '../../net/portalApi';

const props = defineProps<{
  visible: boolean;
  sectorId?: number;
}>();
const emit = defineEmits<{ (e: 'close'): void }>();

const loading = ref(false);
const errorText = ref('');
const bulletins = ref<PublicBulletinItem[]>([]);
const activeTab = ref<number>(0); // 0=全部 1=登录公告 2=滚屏公告
const selectedId = ref<number>(0);

const filteredBulletins = computed(() =>
  activeTab.value === 0 ? bulletins.value : bulletins.value.filter((b) => b.type === activeTab.value),
);

const selectedBulletin = computed<PublicBulletinItem | null>(
  () => filteredBulletins.value.find((b) => b.bulletinId === selectedId.value) ?? filteredBulletins.value[0] ?? null,
);

async function loadBulletins() {
  loading.value = true;
  errorText.value = '';
  try {
    const resp = await fetchBulletins(0, props.sectorId);
    bulletins.value = resp.items ?? [];
    if (bulletins.value.length > 0 && !bulletins.value.some((b) => b.bulletinId === selectedId.value)) {
      selectedId.value = bulletins.value[0].bulletinId;
    }
  } catch (err) {
    errorText.value = (err as Error).message || '加载公告失败';
  } finally {
    loading.value = false;
  }
}

watch(
  () => props.visible,
  (open) => {
    if (open) {
      void loadBulletins();
    }
  },
);

function fmtTime(ts: number): string {
  return ts ? new Date(ts).toLocaleString('zh-CN', { hour12: false }) : '-';
}
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-panel bulletin-panel">
      <div class="modal-header">
        <h3>📢 王国公告栏（共 {{ bulletins.length }} 条生效）</h3>
        <button class="modal-close" @click="emit('close')">×</button>
      </div>
      <div class="modal-body bulletin-body">
        <div class="toolbar">
          <div class="tabs-bar" style="margin: 0; border: none; padding: 0">
            <button
              v-for="tab in [
                { id: 0, label: '全部公告' },
                { id: 1, label: '登录公告' },
                { id: 2, label: '滚屏公告' },
              ]"
              :key="tab.id"
              class="tab-btn"
              :class="{ active: activeTab === tab.id }"
              @click="activeTab = tab.id"
            >
              {{ tab.label }}
            </button>
          </div>
          <button class="slg-btn-secondary mini" :disabled="loading" @click="loadBulletins">
            {{ loading ? '刷新中...' : '刷新公告' }}
          </button>
        </div>

        <div v-if="errorText" class="err-box">{{ errorText }}</div>

        <div class="bulletin-split">
          <div class="bulletin-list">
            <div v-if="!loading && filteredBulletins.length === 0" class="empty">当前暂无生效中的公告</div>
            <div
              v-for="b in filteredBulletins"
              :key="b.bulletinId"
              class="bulletin-row"
              :class="{ active: selectedBulletin?.bulletinId === b.bulletinId }"
              @click="selectedId = b.bulletinId"
            >
              <div class="b-head">
                <span class="b-tag" :class="b.type === 1 ? 'tag-login' : 'tag-scroll'">
                  {{ b.type === 1 ? '登录' : '滚屏' }}
                </span>
                <span class="b-title">{{ b.title || '系统滚屏公告' }}</span>
              </div>
              <div class="b-time">{{ fmtTime(b.beginTime) }}</div>
            </div>
          </div>

          <div class="bulletin-detail" v-if="selectedBulletin">
            <div class="d-head">
              <div>
                <span class="b-tag" :class="selectedBulletin.type === 1 ? 'tag-login' : 'tag-scroll'">
                  {{ selectedBulletin.type === 1 ? '登录公告' : '滚屏公告' }}
                </span>
                <h4>{{ selectedBulletin.title || '系统滚屏公告' }}</h4>
              </div>
              <div class="d-window">
                生效时间：{{ fmtTime(selectedBulletin.beginTime) }} ~ {{ fmtTime(selectedBulletin.endTime) }}
              </div>
            </div>
            <div class="d-content">{{ selectedBulletin.content }}</div>
          </div>
          <div v-else class="bulletin-detail empty">
            {{ loading ? '正在拉取最新王国公告...' : '暂无可查看的公告内容' }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.bulletin-panel {
  width: min(820px, 95vw);
  height: min(560px, 80vh);
}

.bulletin-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
  overflow: hidden;
}

.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
}

.mini {
  padding: 5px 12px;
  font-size: 12px;
}

.err-box {
  padding: 8px 12px;
  border-radius: 8px;
  background: rgba(239, 68, 68, 0.16);
  border: 1px solid rgba(239, 68, 68, 0.45);
  color: #fca5a5;
  font-size: 12px;
}

.bulletin-split {
  display: grid;
  grid-template-columns: 250px 1fr;
  gap: 14px;
  flex: 1;
  min-height: 0;
}

.bulletin-list {
  overflow-y: auto;
  border-right: 1px solid var(--border-subtle);
  padding-right: 10px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.bulletin-row {
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--bg-card);
  border: 1px solid transparent;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.bulletin-row:hover {
  border-color: rgba(229, 185, 99, 0.45);
}

.bulletin-row.active {
  border-color: var(--gold);
  background: rgba(229, 185, 99, 0.14);
}

.b-head {
  display: flex;
  align-items: center;
  gap: 6px;
}

.b-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--gold-bright);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.b-time {
  font-size: 11px;
  color: var(--text-dim);
}

.b-tag {
  display: inline-block;
  padding: 1px 6px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;
}

.tag-login {
  background: rgba(56, 189, 248, 0.18);
  color: #7dd3fc;
}

.tag-scroll {
  background: rgba(245, 158, 11, 0.2);
  color: #fcd34d;
}

.bulletin-detail {
  overflow-y: auto;
  padding: 4px 6px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.d-head {
  border-bottom: 1px solid var(--border-subtle);
  padding-bottom: 10px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.d-head h4 {
  margin: 4px 0 0;
  font-size: 17px;
  color: var(--gold-bright);
}

.d-window {
  font-size: 12px;
  color: var(--text-dim);
}

.d-content {
  font-size: 14px;
  line-height: 1.75;
  color: var(--text-main);
  white-space: pre-wrap;
  word-break: break-word;
}

.empty {
  color: var(--text-dim);
  font-size: 13px;
  text-align: center;
  padding: 36px 12px;
}
</style>
