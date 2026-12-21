<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import { useGameStore, type MailItemView } from '../../stores/gameStore';
import { getItemName } from '../../config/slgConfig';
import SlgBattleReportCard from '../slg/SlgBattleReportCard.vue';

const props = defineProps<{ visible: boolean }>();
const emit = defineEmits<{ (e: 'close'): void }>();

const game = useGameStore();
const category = ref(0);
const selectedId = ref<string>('');

const filteredMails = computed(() =>
  category.value === 0 ? game.mails : game.mails.filter((m) => m.category === category.value),
);

const selectedMail = computed<MailItemView | null>(
  () => filteredMails.value.find((m) => m.mailId === selectedId.value) ?? filteredMails.value[0] ?? null,
);

watch(
  () => props.visible,
  (open) => {
    if (open) void game.fetchMailList(0);
  },
);

function selectMail(m: MailItemView) {
  selectedId.value = m.mailId;
  if (!m.read) {
    void game.readMail(m.mailId);
  }
}

function fmtTime(ts: number): string {
  return new Date(ts).toLocaleString();
}
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-panel mail-panel">
      <div class="modal-header">
        <h3>✉️ 跨服战报与系统邮箱（未读 {{ game.unreadMailCount }}）</h3>
        <button class="modal-close" @click="emit('close')">×</button>
      </div>
      <div class="modal-body mail-body">
        <div class="toolbar">
          <div class="tabs-bar" style="margin: 0; border: none; padding: 0">
            <button v-for="(label, idx) in ['全部', '系统', '战报', '侦查', '采集']" :key="idx" class="tab-btn" :class="{ active: category === idx }" @click="category = idx">
              {{ label }}
            </button>
          </div>
          <div class="ops">
            <button class="slg-btn-secondary" @click="game.readMail('0')">全部已读</button>
            <button class="slg-btn" @click="game.claimMail('0')">一键领奖</button>
            <button class="slg-btn-danger" @click="game.deleteMail('0')">清理已读</button>
          </div>
        </div>

        <div class="mail-split">
          <div class="mail-list">
            <div v-if="filteredMails.length === 0" class="empty">暂无邮件</div>
            <div
              v-for="m in filteredMails"
              :key="m.mailId"
              class="mail-row"
              :class="{ active: selectedMail?.mailId === m.mailId, unread: !m.read }"
              @click="selectMail(m)"
            >
              <div class="m-title">{{ !m.read ? '● ' : '' }}{{ m.title }}</div>
              <div class="m-time">{{ fmtTime(m.createdAt) }}</div>
            </div>
          </div>

          <div class="mail-detail" v-if="selectedMail">
            <div class="d-head">
              <h4>{{ selectedMail.title }}</h4>
              <span class="m-time">{{ fmtTime(selectedMail.createdAt) }}</span>
            </div>
            <p class="d-content">{{ selectedMail.content }}</p>

            <SlgBattleReportCard v-if="selectedMail.reportJson" :report-json="selectedMail.reportJson" />

            <div v-if="selectedMail.attachments.length > 0" class="att-box">
              <div class="att-title">附件奖励：</div>
              <div class="att-list">
                <span v-for="a in selectedMail.attachments" :key="a.itemId" class="att-chip">
                  {{ getItemName(a.itemId) }} ×{{ a.count.toLocaleString() }}
                </span>
              </div>
              <button
                class="slg-btn"
                :disabled="selectedMail.claimed"
                @click="game.claimMail(selectedMail.mailId)"
              >
                {{ selectedMail.claimed ? '✓ 已领取' : '领取附件' }}
              </button>
            </div>
          </div>
          <div v-else class="mail-detail empty">请选择左侧邮件查看详情</div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.mail-panel {
  width: min(920px, 96vw);
  height: 78vh;
}
.mail-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
  overflow: hidden;
}
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.ops {
  display: flex;
  gap: 6px;
}
.mail-split {
  display: grid;
  grid-template-columns: 280px 1fr;
  gap: 12px;
  flex: 1;
  min-height: 0;
}
.mail-list {
  overflow-y: auto;
  border-right: 1px solid var(--border-subtle);
  padding-right: 8px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.mail-row {
  padding: 9px 10px;
  border-radius: 8px;
  background: var(--bg-card);
  border: 1px solid transparent;
  cursor: pointer;
}
.mail-row.active {
  border-color: var(--gold);
  background: rgba(229, 185, 99, 0.14);
}
.mail-row.unread .m-title {
  color: var(--gold-bright);
  font-weight: 700;
}
.m-title {
  font-size: 13px;
}
.m-time {
  font-size: 11px;
  color: var(--text-dim);
  margin-top: 2px;
}
.mail-detail {
  overflow-y: auto;
  padding: 4px 6px;
}
.d-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--border-subtle);
}
.d-head h4 {
  font-size: 15px;
  color: var(--gold-bright);
}
.d-content {
  font-size: 13px;
  line-height: 1.7;
  white-space: pre-wrap;
}
.att-box {
  margin-top: 14px;
  padding: 12px;
  border-radius: 10px;
  background: var(--bg-card);
  border: 1px solid var(--border-gold);
  display: flex;
  flex-direction: column;
  gap: 8px;
  align-items: flex-start;
}
.att-title {
  font-size: 12px;
  color: var(--gold);
  font-weight: 600;
}
.att-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.att-chip {
  font-size: 12px;
  padding: 3px 9px;
  border-radius: 99px;
  background: rgba(229, 185, 99, 0.16);
  color: var(--gold-bright);
}
.empty {
  text-align: center;
  padding: 30px;
  color: var(--text-dim);
  font-size: 13px;
}
</style>
