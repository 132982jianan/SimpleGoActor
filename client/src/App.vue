<script setup lang="ts">
import { useGameStore } from './stores/gameStore';
import LoginView from './components/LoginView.vue';
import LobbyView from './components/LobbyView.vue';
import GomokuRoomView from './components/gomoku/GomokuRoomView.vue';

const store = useGameStore();
</script>

<template>
  <div class="app-shell">
    <transition name="toast">
      <div v-if="store.toastMessage" class="global-toast">
        {{ store.toastMessage }}
      </div>
    </transition>

    <LoginView v-if="store.phase === 'login'" />
    <LobbyView v-else-if="store.phase === 'lobby'" />
    <GomokuRoomView v-else />
  </div>
</template>

<style scoped>
.app-shell {
  min-height: 100vh;
}

.global-toast {
  position: fixed;
  top: 20px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 999;
  background: rgba(38, 28, 19, 0.94);
  color: #fff8eb;
  padding: 10px 20px;
  border-radius: 999px;
  font-size: 14px;
  font-weight: 500;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.25);
  max-width: 90vw;
  text-align: center;
}

.toast-enter-active,
.toast-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translate(-50%, -10px);
}
</style>
