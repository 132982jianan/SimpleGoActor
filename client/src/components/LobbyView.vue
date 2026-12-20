<script setup lang="ts">
import { computed } from 'vue';
import { useGameStore } from '../stores/gameStore';

const store = useGameStore();

const totalGames = computed(() => {
  if (!store.profile) return 0;
  return store.profile.winCount + store.profile.loseCount + store.profile.drawCount;
});

const winRate = computed(() => {
  if (!store.profile || totalGames.value === 0) return '0%';
  return `${Math.round((store.profile.winCount / totalGames.value) * 100)}%`;
});
</script>

<template>
  <div class="lobby-page">
    <header class="top-bar">
      <div class="top-brand">
        <span class="stone-icon black"></span>
        <span class="stone-icon white"></span>
        <span class="top-title">SimpleGoActor · 经典五子棋大厅</span>
      </div>
      <div class="top-right">
        <span class="gateway-tag">网关 {{ store.connectedGateway }}</span>
        <button class="ghost-btn" @click="store.logout">退出登录</button>
      </div>
    </header>

    <main v-if="store.profile" class="lobby-grid">
      <section class="panel profile-panel">
        <div class="profile-head">
          <div class="avatar">{{ store.profile.nickname.slice(0, 2) }}</div>
          <div>
            <h2 class="nickname">{{ store.profile.nickname }}</h2>
            <div class="meta-line">
              账号：<strong>{{ store.profile.account }}</strong> · 角色ID：<code>{{ store.profile.playerId }}</code>
            </div>
          </div>
        </div>

        <div class="stats-grid">
          <div class="stat-card highlight">
            <div class="stat-label">欢乐豆</div>
            <div class="stat-value">{{ store.profile.beans }}</div>
          </div>
          <div class="stat-card">
            <div class="stat-label">五子棋积分</div>
            <div class="stat-value">{{ store.profile.score }}</div>
          </div>
          <div class="stat-card">
            <div class="stat-label">总场次 / 胜率</div>
            <div class="stat-value small">{{ totalGames }} 场 · {{ winRate }}</div>
          </div>
          <div class="stat-card">
            <div class="stat-label">胜 / 负 / 平</div>
            <div class="stat-value small">
              <span class="win">{{ store.profile.winCount }}胜</span> /
              <span class="lose">{{ store.profile.loseCount }}负</span> /
              <span class="draw">{{ store.profile.drawCount }}平</span>
            </div>
          </div>
        </div>

        <div class="daily-bar">
          <div>
            <div class="daily-title">每日领豆福利</div>
            <div class="daily-desc">
              按上海时区自然日每人每日可免费领取 200 欢乐豆
              <span v-if="store.profile.lastClaimDay">（上次领取：{{ store.profile.lastClaimDay }}）</span>
            </div>
          </div>
          <button
            class="claim-btn"
            :disabled="!store.profile.canClaimToday"
            @click="store.claimDailyBeans"
          >
            {{ store.profile.canClaimToday ? '领取 +200 豆' : '今日已领取' }}
          </button>
        </div>
      </section>

      <section class="panel match-panel">
        <div class="mode-tag">15 × 15 标准无禁手 · 经典对弈</div>
        <h2 class="match-title">全局实时匹配对战</h2>
        <ul class="rules-list">
          <li>入场消耗 <strong>50 欢乐豆</strong>（匹配取消经 Center 确认后全额退还）</li>
          <li>凑满 2 人随机分配黑白先手，轮询分配健康 Room 节点开局</li>
          <li>横/竖/斜连成 ≥ 5 子判胜，225 格满盘判和；支持认输与协商求和</li>
          <li>积分结算：胜 <strong>+10</strong> / 负 <strong>-10</strong>（最低 0）/ 和 <strong>±0</strong></li>
          <li>支持纯内存断线重连：刷新页面重新登录即自动续弈</li>
        </ul>

        <div class="match-actions">
          <template v-if="!store.profile.matching">
            <button
              class="start-match-btn"
              :disabled="store.profile.beans < 50"
              @click="store.startMatch"
            >
              {{ store.profile.beans < 50 ? '欢乐豆不足 50（请先领豆）' : '开始匹配（消耗 50 欢乐豆）' }}
            </button>
          </template>
          <template v-else>
            <div class="matching-banner">
              <span class="pulse-dot"></span>
              <span>正在全局匹配队列中寻找对手... 已等待 {{ store.matchElapsedSec }} 秒</span>
            </div>
            <button class="cancel-match-btn" @click="store.cancelMatch">
              取消匹配（确认移出后退还 50 豆）
            </button>
          </template>
        </div>
      </section>
    </main>
  </div>
</template>

<style scoped>
.lobby-page {
  min-height: 100vh;
  max-width: 1040px;
  margin: 0 auto;
  padding: 20px 24px 40px;
}

.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 14px 20px;
  background: rgba(255, 253, 248, 0.94);
  border: 1px solid #e4d5bc;
  border-radius: 14px;
  margin-bottom: 24px;
}

.top-brand {
  display: flex;
  align-items: center;
  gap: 8px;
}

.stone-icon {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  display: inline-block;
}

.stone-icon.black {
  background: radial-gradient(circle at 30% 30%, #555, #111);
}

.stone-icon.white {
  background: radial-gradient(circle at 30% 30%, #fff, #d6d0c4);
  border: 1px solid #b9ae9a;
}

.top-title {
  font-weight: 700;
  color: #2b2118;
  font-size: 16px;
}

.top-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.gateway-tag {
  font-size: 12px;
  color: #715b43;
  background: #f5ead6;
  padding: 5px 10px;
  border-radius: 8px;
}

.ghost-btn {
  padding: 7px 14px;
  border-radius: 8px;
  border: 1px solid #d4c0a0;
  background: transparent;
  color: #5c452e;
  cursor: pointer;
  font-size: 13px;
}

.ghost-btn:hover {
  background: #f6ecd9;
}

.lobby-grid {
  display: grid;
  grid-template-columns: 1.05fr 1fr;
  gap: 24px;
}

@media (max-width: 820px) {
  .lobby-grid {
    grid-template-columns: 1fr;
  }
}

.panel {
  background: rgba(255, 253, 248, 0.96);
  border: 1px solid #e4d5bc;
  border-radius: 18px;
  padding: 26px;
  box-shadow: 0 12px 32px rgba(74, 52, 24, 0.08);
}

.profile-head {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 22px;
}

.avatar {
  width: 56px;
  height: 56px;
  border-radius: 16px;
  background: linear-gradient(135deg, #4b3621, #8b5a2b);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  font-weight: 700;
}

.nickname {
  margin: 0 0 4px;
  font-size: 22px;
  color: #2b2118;
}

.meta-line {
  font-size: 13px;
  color: #77634d;
}

.meta-line code {
  background: #f3e8d4;
  padding: 1px 6px;
  border-radius: 4px;
  color: #56371a;
}

.stats-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-bottom: 22px;
}

.stat-card {
  background: #fbf6ec;
  border: 1px solid #eadcc4;
  border-radius: 12px;
  padding: 14px 16px;
}

.stat-card.highlight {
  background: linear-gradient(135deg, #fff5dc, #fae8be);
  border-color: #e6c67c;
}

.stat-label {
  font-size: 12px;
  color: #7a644a;
  margin-bottom: 6px;
}

.stat-value {
  font-size: 26px;
  font-weight: 700;
  color: #2c2015;
}

.stat-value.small {
  font-size: 16px;
}

.win {
  color: #1f7a3e;
}

.lose {
  color: #b53838;
}

.draw {
  color: #786958;
}

.daily-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 16px;
  background: #f8f1e4;
  border: 1px solid #e4d4b9;
  border-radius: 12px;
}

.daily-title {
  font-weight: 700;
  font-size: 14px;
  color: #3a2a1a;
}

.daily-desc {
  margin-top: 4px;
  font-size: 12px;
  color: #76624a;
}

.claim-btn {
  white-space: nowrap;
  padding: 10px 16px;
  border-radius: 10px;
  border: none;
  background: #c77b24;
  color: #fff;
  font-weight: 600;
  font-size: 13px;
  cursor: pointer;
}

.claim-btn:disabled {
  background: #cabca6;
  cursor: not-allowed;
}

.mode-tag {
  display: inline-block;
  font-size: 12px;
  font-weight: 600;
  color: #8b5a2b;
  background: #f5ead6;
  padding: 4px 10px;
  border-radius: 999px;
}

.match-title {
  margin: 12px 0 14px;
  font-size: 24px;
  color: #2b2118;
}

.rules-list {
  margin: 0 0 24px;
  padding-left: 18px;
  color: #5b4a38;
  font-size: 13.5px;
  line-height: 1.85;
}

.match-actions {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.start-match-btn {
  width: 100%;
  padding: 15px 20px;
  border: none;
  border-radius: 12px;
  background: linear-gradient(135deg, #2b2118 0%, #6f4826 100%);
  color: #fff;
  font-size: 16px;
  font-weight: 700;
  cursor: pointer;
  box-shadow: 0 10px 24px rgba(62, 41, 20, 0.22);
}

.start-match-btn:disabled {
  background: #bfb29e;
  box-shadow: none;
  cursor: not-allowed;
}

.matching-banner {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 14px;
  border-radius: 12px;
  background: #fff6e0;
  border: 1px solid #e9cb88;
  color: #774d12;
  font-weight: 600;
  font-size: 14px;
}

.pulse-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: #d98218;
  animation: pulse 1.2s infinite;
}

@keyframes pulse {
  0% {
    transform: scale(0.9);
    opacity: 0.6;
  }
  50% {
    transform: scale(1.3);
    opacity: 1;
  }
  100% {
    transform: scale(0.9);
    opacity: 0.6;
  }
}

.cancel-match-btn {
  width: 100%;
  padding: 12px 16px;
  border-radius: 10px;
  border: 1.5px solid #c94a4a;
  background: #fff5f5;
  color: #b02e2e;
  font-weight: 600;
  font-size: 14px;
  cursor: pointer;
}

.cancel-match-btn:hover {
  background: #ffe7e7;
}
</style>
