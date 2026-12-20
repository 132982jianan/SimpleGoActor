<script setup lang="ts">
import { computed } from 'vue';
import type { MovePointView } from '../../stores/gameStore';

const props = defineProps<{
  boardSize: number;
  cells: number[];
  lastMove: MovePointView | null;
  winningLine: MovePointView[];
  myColor: number;
  canPlay: boolean;
}>();

const emit = defineEmits<{
  (e: 'place', row: number, col: number): void;
}>();

const colLabels = ['A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M', 'N', 'O'];
const starPoints = new Set(['3,3', '3,11', '7,7', '11,3', '11,11']);

const winningSet = computed(() => {
  const set = new Set<string>();
  for (const pt of props.winningLine) {
    set.add(`${pt.row},${pt.col}`);
  }
  return set;
});

function cellColor(row: number, col: number): number {
  return props.cells[row * props.boardSize + col] || 0;
}

function isLastMove(row: number, col: number): boolean {
  return props.lastMove !== null && props.lastMove.row === row && props.lastMove.col === col;
}

function isWinningCell(row: number, col: number): boolean {
  return winningSet.value.has(`${row},${col}`);
}

function onCellClick(row: number, col: number) {
  if (!props.canPlay) return;
  if (cellColor(row, col) !== 0) return;
  emit('place', row, col);
}
</script>

<template>
  <div class="board-frame">
    <div class="board-surface">
      <!-- 15x15 棋盘线网格（SVG 精准对齐每个交叉点中心） -->
      <svg class="grid-svg" viewBox="0 0 150 150" aria-hidden="true">
        <g stroke="#5e4326" stroke-width="0.45">
          <line v-for="i in 15" :key="'h' + i" x1="5" :y1="(i - 1) * 10 + 5" x2="145" :y2="(i - 1) * 10 + 5" />
          <line v-for="i in 15" :key="'v' + i" :x1="(i - 1) * 10 + 5" y1="5" :x2="(i - 1) * 10 + 5" y2="145" />
        </g>
        <!-- 天元与四角星位 -->
        <circle cx="35" cy="35" r="1.2" fill="#462f18" />
        <circle cx="115" cy="35" r="1.2" fill="#462f18" />
        <circle cx="75" cy="75" r="1.35" fill="#462f18" />
        <circle cx="35" cy="115" r="1.2" fill="#462f18" />
        <circle cx="115" cy="115" r="1.2" fill="#462f18" />
      </svg>

      <!-- 225 个可交互交叉点 -->
      <div class="cells-grid">
        <template v-for="r in 15" :key="r">
          <button
            v-for="c in 15"
            :key="`${r - 1}-${c - 1}`"
            type="button"
            class="cell-btn"
            :class="{
              playable: canPlay && cellColor(r - 1, c - 1) === 0,
              'preview-black': canPlay && myColor === 1 && cellColor(r - 1, c - 1) === 0,
              'preview-white': canPlay && myColor === 2 && cellColor(r - 1, c - 1) === 0,
            }"
            :title="`${colLabels[c - 1]}${15 - (r - 1)}`"
            @click="onCellClick(r - 1, c - 1)"
          >
            <span
              v-if="cellColor(r - 1, c - 1) === 1"
              class="stone black"
              :class="{
                'last-move': isLastMove(r - 1, c - 1),
                winning: isWinningCell(r - 1, c - 1),
              }"
            ></span>
            <span
              v-else-if="cellColor(r - 1, c - 1) === 2"
              class="stone white"
              :class="{
                'last-move': isLastMove(r - 1, c - 1),
                winning: isWinningCell(r - 1, c - 1),
              }"
            ></span>
            <span v-else-if="starPoints.has(`${r - 1},${c - 1}`)" class="sr-only">星位</span>
          </button>
        </template>
      </div>
    </div>
  </div>
</template>

<style scoped>
.board-frame {
  width: 100%;
  max-width: 580px;
  aspect-ratio: 1 / 1;
  padding: 14px;
  border-radius: 16px;
  background: linear-gradient(145deg, #c99a5b 0%, #a9763a 100%);
  box-shadow:
    0 18px 42px rgba(64, 42, 16, 0.28),
    inset 0 1px 2px rgba(255, 244, 214, 0.6);
}

.board-surface {
  position: relative;
  width: 100%;
  height: 100%;
  border-radius: 8px;
  background: linear-gradient(135deg, #ebd09b 0%, #dfb978 52%, #d6ac66 100%);
  box-shadow: inset 0 0 18px rgba(102, 68, 28, 0.18);
  overflow: hidden;
}

.grid-svg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  pointer-events: none;
}

.cells-grid {
  position: relative;
  width: 100%;
  height: 100%;
  display: grid;
  grid-template-columns: repeat(15, 1fr);
  grid-template-rows: repeat(15, 1fr);
}

.cell-btn {
  position: relative;
  border: none;
  background: transparent;
  padding: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: default;
}

.cell-btn.playable {
  cursor: pointer;
}

.cell-btn.preview-black:hover::after {
  content: '';
  width: 78%;
  height: 78%;
  border-radius: 50%;
  background: rgba(24, 24, 24, 0.34);
}

.cell-btn.preview-white:hover::after {
  content: '';
  width: 78%;
  height: 78%;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.56);
  border: 1px solid rgba(110, 95, 75, 0.35);
}

.stone {
  position: relative;
  width: 84%;
  height: 84%;
  border-radius: 50%;
  display: block;
}

.stone.black {
  background: radial-gradient(circle at 32% 30%, #595959 0%, #232323 48%, #090909 100%);
  box-shadow: 1.5px 2px 4px rgba(0, 0, 0, 0.45);
}

.stone.white {
  background: radial-gradient(circle at 32% 28%, #ffffff 0%, #f1ede4 58%, #cfc7b8 100%);
  box-shadow: 1.5px 2px 4px rgba(56, 40, 18, 0.32);
  border: 1px solid rgba(154, 141, 121, 0.45);
}

.stone.last-move::after {
  content: '';
  position: absolute;
  top: 50%;
  left: 50%;
  width: 28%;
  height: 28%;
  border-radius: 50%;
  transform: translate(-50%, -50%);
  background: #e8453c;
  box-shadow: 0 0 0 2px rgba(255, 255, 255, 0.75);
}

.stone.winning {
  box-shadow:
    0 0 0 2.5px #ffd24c,
    0 0 12px rgba(255, 196, 0, 0.9);
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
}
</style>
