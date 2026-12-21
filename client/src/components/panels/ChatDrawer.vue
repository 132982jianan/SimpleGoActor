<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import { useGameStore } from '../../stores/gameStore';

const props = defineProps<{ visible: boolean }>();
const emit = defineEmits<{ (e: 'close'): void }>();

const game = useGameStore();
const channel = ref(1);
const inputText = ref('');

const messages = computed(() => game.chatMessages[channel.value] ?? []);

watch(
  () => props.visible,
  (open) => {
    if (open) void game.fetchChatHistory(channel.value);
  },
);

function switchChannel(ch: number) {
  channel.value = ch;
  void game.fetchChatHistory(ch);
}

async function send() {
  if (!inputText.value.trim()) return;
  const ok = await game.sendChat(channel.value, inputText.value);
  if (ok) inputText.value = '';
}
</script>

<template>
  <div v-if="visible" class="chat-drawer">
    <div class="modal-header">
      <h3>💬 战区聊天</h3>
      <button class="modal-close" @click="emit('close')">×</button>
    </div>

    <div class="chat-tabs">
      <button class="tab-btn" :class="{ active: channel === 1 }" @click="switchChannel(1)">本服世界</button>
      <button class="tab-btn" :class="{ active: channel === 2 }" @click="switchChannel(2)">联盟跨服</button>
      <button class="tab-btn" :class="{ active: channel === 3 }" @click="switchChannel(3)">跨服战区</button>
    </div>

    <div class="chat-list">
      <div v-if="messages.length === 0" class="empty">暂无消息，打个招呼吧！</div>
      <div v-for="m in messages" :key="m.msgId" class="msg-item" :class="{ mine: m.senderId === game.myPlayerId }">
        <div class="m-meta">
          <span class="srv">[S{{ m.senderSector }}]</span>
          <span v-if="m.allianceTag" class="tag">[{{ m.allianceTag }}]</span>
          <strong>{{ m.senderName }}</strong>
        </div>
        <div class="m-body">{{ m.content }}</div>
      </div>
    </div>

    <div class="chat-input">
      <input v-model="inputText" placeholder="输入消息回车发送..." @keyup.enter="send" />
      <button class="slg-btn" @click="send">发送</button>
    </div>
  </div>
</template>

<style scoped>
.chat-drawer {
  position: fixed;
  left: 14px;
  bottom: 72px;
  width: min(380px, 92vw);
  height: 430px;
  z-index: 550;
  background: var(--bg-panel);
  border: 1px solid var(--border-gold);
  border-radius: 14px;
  box-shadow: 0 20px 50px rgba(0, 0, 0, 0.6);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.chat-tabs {
  display: flex;
  gap: 6px;
  padding: 8px 12px;
  border-bottom: 1px solid var(--border-subtle);
}
.chat-list {
  flex: 1;
  overflow-y: auto;
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.msg-item {
  background: rgba(30, 41, 59, 0.72);
  padding: 7px 10px;
  border-radius: 8px;
  font-size: 12px;
}
.msg-item.mine {
  background: rgba(229, 185, 99, 0.14);
  border: 1px solid rgba(229, 185, 99, 0.3);
}
.m-meta {
  font-size: 11px;
  color: var(--text-dim);
  margin-bottom: 3px;
}
.srv { color: #38bdf8; margin-right: 4px; }
.tag { color: #fde68a; margin-right: 4px; }
.m-body { word-break: break-word; }
.chat-input {
  display: flex;
  gap: 8px;
  padding: 10px 12px;
  border-top: 1px solid var(--border-subtle);
}
.chat-input input { flex: 1; }
.empty { text-align: center; padding: 30px; color: var(--text-dim); font-size: 12px; }
</style>
