<script setup lang="ts">
import { computed } from 'vue';
import { simplegoactor } from '../../proto/clientProto';
import { useGameStore } from '../../stores/gameStore';
import GomokuBoard from './GomokuBoard.vue';

const pb = simplegoactor.client;
const store = useGameStore();

const turnLabel = computed(() => {
  if (!store.room) return '';
  if (store.room.gameOver) return '本局已结束';
  const colorName =
    store.room.currentTurn === pb.GomokuColor.GOMOKU_COLOR_BLACK ? '黑棋' : '白棋';
  return store.isMyTurn ? `轮到您落子（${colorName}）` : `等待对手落子（${colorName}）`;
});

const gameOverTitle = computed(() => {
  const over = store.room?.gameOver;
  if (!over || !store.profile) return '';
  if (over.winnerColor === pb.GomokuColor.GOMOKU_COLOR_NONE) {
    return '本局和棋';
  }
  return over.winnerPlayerId === store.profile.playerId ? '恭喜获胜！' : '遗憾落败';
});

const gameOverReasonText = computed(() => {
  const over = store.room?.gameOver;
  if (!over) return '';
  switch (over.reason) {
    case pb.GomokuEndReason.GOMOKU_END_FIVE_IN_ROW:
      return '五子连珠决出胜负';
    case pb.GomokuEndReason.GOMOKU_END_RESIGN:
      return '一方主动认输';
    case pb.GomokuEndReason.GOMOKU_END_DRAW_AGREED:
      return '双方协商一致和棋';
    case pb.GomokuEndReason.GOMOKU_END_BOARD_FULL:
      return '棋盘 225 格满盘和棋';
    default:
      return '对局结束';
  }
});

function handleResign() {
  if (window.confirm('确认主动认输结束本局吗？')) {
    store.sendResign();
  }
}
</script>

<template>
  <div v-if="store.room" class="room-page">
    <header class="room-header">
      <div>
        <span class="room-badge">房间 #{{ store.room.roomId }}</span>
        <span class="step-badge">第 {{ store.room.moveCount }} 手</span>
      </div>
      <div class="turn-pill" :class="{ active: store.isMyTurn, ended: Boolean(store.room.gameOver) }">
        {{ turnLabel }}
      </div>
      <div class="header-right">
        <span class="gateway-small">{{ store.connectedGateway }}</span>
      </div>
    </header>

    <div class="room-layout">
      <div class="board-column">
        <GomokuBoard
          :board-size="store.room.boardSize"
          :cells="store.room.cells"
          :last-move="store.room.lastMove"
          :winning-line="store.room.gameOver?.winningLine || []"
          :my-color="store.myColor"
          :can-play="store.isMyTurn"
          @place="(row, col) => store.sendMove(row, col)"
        />
      </div>

      <aside class="side-column">
        <!-- 黑棋玩家卡片 -->
        <div
          v-if="store.room.blackPlayer"
          class="player-card"
          :class="{
            'is-turn': !store.room.gameOver && store.room.currentTurn === 1,
            'is-me': store.room.blackPlayer.playerId === store.profile?.playerId,
          }"
        >
          <div class="player-row">
            <span class="piece-dot black"></span>
            <div class="player-meta">
              <div class="player-name">
                {{ store.room.blackPlayer.nickname }}
                <span v-if="store.room.blackPlayer.playerId === store.profile?.playerId" class="me-tag">我</span>
              </div>
              <div class="player-sub">
                执黑先手 · 积分 {{ store.room.blackPlayer.score }}
              </div>
            </div>
            <span class="online-tag" :class="store.room.blackPlayer.online ? 'online' : 'offline'">
              {{ store.room.blackPlayer.online ? '在线' : '断线中' }}
            </span>
          </div>
        </div>

        <!-- 白棋玩家卡片 -->
        <div
          v-if="store.room.whitePlayer"
          class="player-card"
          :class="{
            'is-turn': !store.room.gameOver && store.room.currentTurn === 2,
            'is-me': store.room.whitePlayer.playerId === store.profile?.playerId,
          }"
        >
          <div class="player-row">
            <span class="piece-dot white"></span>
            <div class="player-meta">
              <div class="player-name">
                {{ store.room.whitePlayer.nickname }}
                <span v-if="store.room.whitePlayer.playerId === store.profile?.playerId" class="me-tag">我</span>
              </div>
              <div class="player-sub">
                执白后手 · 积分 {{ store.room.whitePlayer.score }}
              </div>
            </div>
            <span class="online-tag" :class="store.room.whitePlayer.online ? 'online' : 'offline'">
              {{ store.room.whitePlayer.online ? '在线' : '断线中' }}
            </span>
          </div>
        </div>

        <!-- 对手发起求和交互框 -->
        <div v-if="store.incomingDrawOffer" class="draw-offer-card">
          <div class="draw-title">对手请求和棋</div>
          <div class="draw-desc">是否同意本局按和棋结算（双方积分不变）？</div>
          <div class="draw-btns">
            <button class="accept-btn" @click="store.sendDrawRespond(true)">同意和棋</button>
            <button class="reject-btn" @click="store.sendDrawRespond(false)">拒绝继续</button>
          </div>
        </div>

        <!-- 对局中操作按钮 -->
        <div v-if="!store.room.gameOver" class="action-card">
          <button
            class="action-btn draw"
            :disabled="store.waitingDrawResponse || store.incomingDrawOffer"
            @click="store.sendDrawOffer"
          >
            {{ store.waitingDrawResponse ? '已发起求和，等待回应...' : '发起求和' }}
          </button>
          <button class="action-btn resign" @click="handleResign">主动认输</button>
          <div class="reconnect-tip">
            提示：关闭或刷新页面不会判负，重新登录可自动恢复棋局。
          </div>
        </div>

        <!-- 终局结算卡片 -->
        <div v-else class="gameover-card">
          <h3 class="gameover-title">{{ gameOverTitle }}</h3>
          <div class="gameover-reason">{{ gameOverReasonText }}</div>
          <div class="score-summary">
            <div>
              积分变化：
              <strong
                :class="{
                  pos: store.room.gameOver.myScoreDelta > 0,
                  neg: store.room.gameOver.myScoreDelta < 0,
                }"
              >
                {{ store.room.gameOver.myScoreDelta > 0 ? '+' : '' }}{{ store.room.gameOver.myScoreDelta }}
              </strong>
            </div>
            <div>最新积分：<strong>{{ store.room.gameOver.myNewScore }}</strong></div>
            <div>当前欢乐豆：<strong>{{ store.room.gameOver.myBeans }}</strong></div>
          </div>
          <button class="back-lobby-btn" @click="store.returnToLobby">返回大厅</button>
        </div>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.room-page {
  min-height: 100vh;
  max-width: 1040px;
  margin: 0 auto;
  padding: 18px 24px 36px;
}

.room-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding: 12px 18px;
  background: rgba(255, 253, 248, 0.95);
  border: 1px solid #e4d5bc;
  border-radius: 14px;
  margin-bottom: 20px;
}

.room-badge {
  font-weight: 700;
  color: #362719;
  margin-right: 10px;
}

.step-badge {
  font-size: 13px;
  color: #77634d;
  background: #f5ead6;
  padding: 3px 9px;
  border-radius: 8px;
}

.turn-pill {
  padding: 6px 16px;
  border-radius: 999px;
  font-size: 14px;
  font-weight: 700;
  background: #f3e8d6;
  color: #6b5237;
}

.turn-pill.active {
  background: #2f7d48;
  color: #fff;
}

.turn-pill.ended {
  background: #3d2f22;
  color: #ffe3a8;
}

.gateway-small {
  font-size: 12px;
  color: #826d55;
}

.room-layout {
  display: grid;
  grid-template-columns: minmax(0, 580px) 1fr;
  gap: 24px;
  align-items: start;
}

@media (max-width: 880px) {
  .room-layout {
    grid-template-columns: 1fr;
  }
}

.board-column {
  display: flex;
  justify-content: center;
}

.side-column {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.player-card {
  background: rgba(255, 253, 248, 0.96);
  border: 1.5px solid #e4d5bc;
  border-radius: 14px;
  padding: 16px;
  transition: border-color 0.2s, box-shadow 0.2s;
}

.player-card.is-turn {
  border-color: #2f7d48;
  box-shadow: 0 0 0 3px rgba(47, 125, 72, 0.15);
}

.player-row {
  display: flex;
  align-items: center;
  gap: 12px;
}

.piece-dot {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  flex-shrink: 0;
}

.piece-dot.black {
  background: radial-gradient(circle at 30% 30%, #555, #111);
}

.piece-dot.white {
  background: radial-gradient(circle at 30% 30%, #fff, #d5cec0);
  border: 1px solid #b5aa96;
}

.player-meta {
  flex: 1;
  min-width: 0;
}

.player-name {
  font-weight: 700;
  color: #2b2118;
  font-size: 15px;
  display: flex;
  align-items: center;
  gap: 6px;
}

.me-tag {
  font-size: 11px;
  background: #8b5a2b;
  color: #fff;
  padding: 1px 6px;
  border-radius: 6px;
}

.player-sub {
  font-size: 12px;
  color: #77634d;
  margin-top: 3px;
}

.online-tag {
  font-size: 12px;
  font-weight: 600;
  padding: 4px 10px;
  border-radius: 999px;
}

.online-tag.online {
  background: #e6f6ec;
  color: #1f7a3e;
}

.online-tag.offline {
  background: #fff0e6;
  color: #c25e1a;
}

.draw-offer-card {
  background: #fff8e6;
  border: 1.5px solid #e6ba5c;
  border-radius: 14px;
  padding: 16px;
}

.draw-title {
  font-weight: 700;
  color: #7a4c0b;
  margin-bottom: 4px;
}

.draw-desc {
  font-size: 13px;
  color: #7a6035;
  margin-bottom: 12px;
}

.draw-btns {
  display: flex;
  gap: 10px;
}

.accept-btn,
.reject-btn {
  flex: 1;
  padding: 9px 12px;
  border-radius: 8px;
  font-weight: 600;
  cursor: pointer;
  border: none;
}

.accept-btn {
  background: #2f7d48;
  color: #fff;
}

.reject-btn {
  background: #e8dcc8;
  color: #4f3d2b;
}

.action-card {
  background: rgba(255, 253, 248, 0.96);
  border: 1px solid #e4d5bc;
  border-radius: 14px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.action-btn {
  width: 100%;
  padding: 11px 14px;
  border-radius: 10px;
  font-weight: 600;
  font-size: 14px;
  cursor: pointer;
}

.action-btn.draw {
  border: 1.5px solid #c9923e;
  background: #fff8ea;
  color: #865712;
}

.action-btn.draw:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.action-btn.resign {
  border: 1.5px solid #cc4b4b;
  background: #fff4f4;
  color: #b02d2d;
}

.reconnect-tip {
  font-size: 12px;
  color: #826d56;
  line-height: 1.5;
  margin-top: 2px;
}

.gameover-card {
  background: linear-gradient(160deg, #fffaf0, #f7ead0);
  border: 1.5px solid #dbb978;
  border-radius: 16px;
  padding: 20px;
  text-align: center;
}

.gameover-title {
  margin: 0;
  font-size: 24px;
  color: #2b2118;
}

.gameover-reason {
  margin: 6px 0 14px;
  font-size: 13px;
  color: #776043;
}

.score-summary {
  background: rgba(255, 255, 255, 0.72);
  border-radius: 10px;
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 14px;
  color: #3a2b1c;
  margin-bottom: 16px;
}

.pos {
  color: #1f7a3e;
}

.neg {
  color: #b53838;
}

.back-lobby-btn {
  width: 100%;
  padding: 12px 16px;
  border: none;
  border-radius: 10px;
  background: linear-gradient(135deg, #35271a, #714b27);
  color: #fff;
  font-size: 15px;
  font-weight: 700;
  cursor: pointer;
}
</style>
