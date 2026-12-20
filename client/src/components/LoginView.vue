<script setup lang="ts">
import { ref } from 'vue';
import { useGameStore } from '../stores/gameStore';

const store = useGameStore();
const accountInput = ref('player_a');

function handleSubmit() {
  store.loginWithAccount(accountInput.value);
}

function quickFill(name: string) {
  accountInput.value = name;
}

function randomAccount() {
  const suffix = Math.floor(1000 + Math.random() * 9000);
  accountInput.value = `go_player_${suffix}`;
}
</script>

<template>
  <div class="login-page">
    <div class="login-card">
      <div class="brand-badge">Go Actor 分布式架构 · 经典五子棋</div>
      <h1 class="brand-title">SimpleGoActor</h1>
      <p class="brand-subtitle">
        Portal 网关轮询 · RSA/AES 全帧加密 · etcd 服务发现 · 纯内存断线重连
      </p>

      <form class="login-form" @submit.prevent="handleSubmit">
        <label class="field-label" for="account-input">调试账号</label>
        <input
          id="account-input"
          v-model="accountInput"
          type="text"
          maxlength="64"
          autocomplete="off"
          placeholder="请输入任意调试账号名，如 player_a"
          :disabled="store.connecting"
          class="text-input"
        />

        <div class="quick-accounts">
          <button type="button" class="chip-btn" :disabled="store.connecting" @click="quickFill('player_a')">
            账号 player_a
          </button>
          <button type="button" class="chip-btn" :disabled="store.connecting" @click="quickFill('player_b')">
            账号 player_b
          </button>
          <button type="button" class="chip-btn" :disabled="store.connecting" @click="randomAccount">
            随机账号
          </button>
        </div>

        <button type="submit" class="primary-btn" :disabled="store.connecting">
          {{ store.connecting ? '连接登录中...' : '进入经典五子棋 1 服' }}
        </button>
      </form>

      <div v-if="store.statusBanner" class="status-box info">
        {{ store.statusBanner }}
      </div>
      <div v-if="store.errorMessage" class="status-box error">
        {{ store.errorMessage }}
      </div>

      <div class="tips-block">
        <div>联机提示：可打开两个浏览器标签页（分别用 <code>player_a</code> 和 <code>player_b</code>）体验跨节点匹配对战、断线重连与同账号互踢。</div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
}

.login-card {
  width: 100%;
  max-width: 460px;
  background: rgba(255, 253, 248, 0.96);
  border: 1px solid #e5d8c0;
  border-radius: 20px;
  padding: 36px 32px;
  box-shadow: 0 20px 50px rgba(74, 52, 24, 0.14);
}

.brand-badge {
  display: inline-block;
  font-size: 12px;
  font-weight: 600;
  color: #8b5a2b;
  background: #f5ead6;
  padding: 4px 12px;
  border-radius: 999px;
  margin-bottom: 12px;
}

.brand-title {
  margin: 0;
  font-size: 32px;
  color: #2b2118;
  letter-spacing: -0.5px;
}

.brand-subtitle {
  margin: 8px 0 24px;
  font-size: 13px;
  color: #6e5c49;
  line-height: 1.5;
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.field-label {
  font-size: 13px;
  font-weight: 600;
  color: #4a3a2a;
}

.text-input {
  width: 100%;
  padding: 12px 14px;
  border: 1.5px solid #d9c7aa;
  border-radius: 10px;
  font-size: 15px;
  background: #fff;
  color: #2b2118;
  outline: none;
  transition: border-color 0.2s, box-shadow 0.2s;
}

.text-input:focus {
  border-color: #9c6632;
  box-shadow: 0 0 0 3px rgba(156, 102, 50, 0.15);
}

.quick-accounts {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.chip-btn {
  padding: 6px 12px;
  font-size: 12px;
  border: 1px solid #dccbb0;
  background: #faf4e8;
  color: #6b4c2e;
  border-radius: 8px;
  cursor: pointer;
  transition: background 0.15s;
}

.chip-btn:hover:not(:disabled) {
  background: #f1e3ca;
}

.primary-btn {
  margin-top: 6px;
  padding: 13px 16px;
  font-size: 15px;
  font-weight: 600;
  color: #fff;
  background: linear-gradient(135deg, #3a2d21 0%, #6b4728 100%);
  border: none;
  border-radius: 12px;
  cursor: pointer;
  transition: transform 0.1s, opacity 0.2s;
}

.primary-btn:hover:not(:disabled) {
  opacity: 0.94;
}

.primary-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.status-box {
  margin-top: 16px;
  padding: 10px 14px;
  border-radius: 10px;
  font-size: 13px;
  line-height: 1.5;
}

.status-box.info {
  background: #eef6ff;
  color: #1f5080;
  border: 1px solid #c5dff8;
}

.status-box.error {
  background: #fff0f0;
  color: #a62626;
  border: 1px solid #f4c2c2;
}

.tips-block {
  margin-top: 22px;
  padding-top: 16px;
  border-top: 1px dashed #e0d2ba;
  font-size: 12px;
  color: #7c6a55;
  line-height: 1.6;
}

.tips-block code {
  background: #f3e8d4;
  padding: 1px 5px;
  border-radius: 4px;
  color: #5b3b1e;
}
</style>
