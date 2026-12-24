<script setup lang="ts">
import { useGameStore } from './stores/gameStore';
import LoginView from './components/LoginView.vue';
import SlgWorldView from './components/slg/SlgWorldView.vue';

const store = useGameStore();
</script>

<template>
  <div class="app-shell">
    <transition name="toast">
      <div v-if="store.marqueeText" class="global-marquee">
        <div class="marquee-track">{{ store.marqueeText }}</div>
      </div>
    </transition>

    <transition name="toast">
      <div v-if="store.toastMessage" class="global-toast">
        {{ store.toastMessage }}
      </div>
    </transition>

    <!-- 同构切服 / 迁服 / KvK 穿云无缝重连过场 -->
    <transition name="cloud">
      <div v-if="store.redirecting" class="cloud-transfer-overlay">
        <div class="cloud-spinner" />
        <h2>穿越云层 · 同构切服重连中</h2>
        <p>{{ store.redirectNotice || '正在校验一次性切服票据并加载目标大地图...' }}</p>
      </div>
    </transition>

    <LoginView v-if="store.phase === 'login'" />
    <SlgWorldView v-else />
  </div>
</template>

<style scoped>
.app-shell {
  width: 100vw;
  height: 100vh;
  overflow: hidden;
  position: relative;
}

.global-marquee {
  position: fixed;
  top: 14px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 1250;
  width: min(680px, 86vw);
  overflow: hidden;
  background: linear-gradient(90deg, rgba(15, 23, 42, 0.92), rgba(120, 53, 15, 0.94), rgba(15, 23, 42, 0.92));
  border: 1px solid rgba(251, 191, 36, 0.7);
  border-radius: 999px;
  padding: 6px 18px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.45);
  pointer-events: none;
}

.marquee-track {
  display: inline-block;
  white-space: nowrap;
  color: #fde68a;
  font-size: 13px;
  font-weight: 700;
  padding-left: 100%;
  animation: marquee-scroll 11s linear infinite;
}

@keyframes marquee-scroll {
  0% {
    transform: translateX(0);
  }
  100% {
    transform: translateX(-100%);
  }
}

.global-toast {
  position: fixed;
  top: 64px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 1200;
  background: rgba(15, 23, 42, 0.96);
  border: 1px solid var(--border-gold);
  color: var(--gold-bright);
  padding: 10px 22px;
  border-radius: 999px;
  font-size: 13px;
  font-weight: 600;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.5);
  max-width: 90vw;
  text-align: center;
  pointer-events: none;
}

.cloud-transfer-overlay {
  position: fixed;
  inset: 0;
  z-index: 1100;
  background: radial-gradient(circle at center, rgba(226, 232, 240, 0.94), rgba(15, 23, 42, 0.97));
  color: #0f172a;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 14px;
  text-align: center;
}

.cloud-transfer-overlay h2 {
  font-size: 24px;
  letter-spacing: 2px;
  color: #1e293b;
}

.cloud-transfer-overlay p {
  font-size: 14px;
  color: #334155;
  max-width: 480px;
}

.cloud-spinner {
  width: 52px;
  height: 52px;
  border-radius: 50%;
  border: 4px solid rgba(184, 135, 50, 0.28);
  border-top-color: #b88732;
  animation: spin 0.9s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.toast-enter-active,
.toast-leave-active,
.cloud-enter-active,
.cloud-leave-active {
  transition: opacity 0.25s ease;
}

.toast-enter-from,
.toast-leave-to,
.cloud-enter-from,
.cloud-leave-to {
  opacity: 0;
}
</style>
