<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import { useSlgStore } from '../../stores/slgStore';
import { getHeroName, getUnitName } from '../../config/slgConfig';

const props = defineProps<{
  visible: boolean;
  mode: 'march' | 'rallyCreate' | 'rallyJoin';
  marchType: number;
  targetObjId?: string;
  targetTroopId?: string;
  rallyId?: string;
  targetName: string;
  targetX: number;
  targetY: number;
}>();

const emit = defineEmits<{
  (e: 'close'): void;
  (e: 'submitted'): void;
}>();

const slg = useSlgStore();

const selectedHeroes = ref<number[]>([]);
const selectedUnits = ref<Record<number, number>>({});
const prepareSec = ref(60);

const availableHeroes = computed(() =>
  (slg.city?.heroes ?? []).filter((h) => h.deployedTroopId === '0' || !h.deployedTroopId),
);

const idleUnitEntries = computed(() =>
  Object.entries(slg.city?.idleTroops ?? {})
    .map(([id, cnt]) => ({ unitId: Number(id), count: Number(cnt) }))
    .filter((u) => u.count > 0)
    .sort((a, b) => a.unitId - b.unitId),
);

const totalSelectedTroops = computed(() =>
  Object.values(selectedUnits.value).reduce((sum, n) => sum + Math.max(0, Number(n || 0)), 0),
);

const maxCapacity = computed(() => {
  if (selectedHeroes.value.length === 0) return 5000;
  let cap = 0;
  for (const hid of selectedHeroes.value) {
    const h = slg.city?.heroes.find((x) => x.heroId === hid);
    if (h) cap += h.leadCapacity;
  }
  return Math.max(cap, 2000);
});

watch(
  () => props.visible,
  (open) => {
    if (!open) return;
    selectedHeroes.value = availableHeroes.value.slice(0, 2).map((h) => h.heroId);
    const next: Record<number, number> = {};
    let rem = maxCapacity.value;
    for (const u of idleUnitEntries.value) {
      const take = Math.min(u.count, rem, 1000);
      if (take > 0) {
        next[u.unitId] = take;
        rem -= take;
      }
    }
    selectedUnits.value = next;
  },
);

function toggleHero(heroId: number) {
  const idx = selectedHeroes.value.indexOf(heroId);
  if (idx >= 0) {
    selectedHeroes.value.splice(idx, 1);
  } else if (selectedHeroes.value.length < 2) {
    selectedHeroes.value.push(heroId);
  }
}

function applyPreset(slotIndex: number) {
  const p = slg.city?.presets.find((x) => x.slotIndex === slotIndex);
  if (!p) return;
  selectedHeroes.value = p.heroIds.filter((hid) => availableHeroes.value.some((h) => h.heroId === hid)).slice(0, 2);
  const next: Record<number, number> = {};
  for (const [uidStr, cnt] of Object.entries(p.unitId2CountMap)) {
    const uid = Number(uidStr);
    const have = slg.city?.idleTroops[uid] ?? 0;
    if (have > 0) next[uid] = Math.min(have, Number(cnt));
  }
  selectedUnits.value = next;
}

function fillMax() {
  const next: Record<number, number> = {};
  let rem = maxCapacity.value;
  for (const u of idleUnitEntries.value) {
    const take = Math.min(u.count, rem);
    if (take > 0) {
      next[u.unitId] = take;
      rem -= take;
    }
  }
  selectedUnits.value = next;
}

async function submit() {
  const units: Record<number, number> = {};
  for (const [uidStr, cnt] of Object.entries(selectedUnits.value)) {
    const n = Math.floor(Number(cnt || 0));
    if (n > 0) units[Number(uidStr)] = n;
  }
  let ok = false;
  if (props.mode === 'rallyCreate') {
    ok = await slg.createRally(props.targetObjId || '0', props.targetX, props.targetY, prepareSec.value, selectedHeroes.value, units);
  } else if (props.mode === 'rallyJoin') {
    ok = await slg.joinRally(props.rallyId || '0', selectedHeroes.value, units);
  } else {
    ok = await slg.createMarch({
      marchType: props.marchType,
      targetObjId: props.targetObjId,
      targetTroopId: props.targetTroopId,
      targetX: props.targetX,
      targetY: props.targetY,
      heroIds: selectedHeroes.value,
      units,
    });
  }
  if (ok) {
    emit('submitted');
    emit('close');
  }
}
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-panel march-modal">
      <div class="modal-header">
        <h3>
          {{ mode === 'rallyCreate' ? '⚔️ 发起联盟集结' : mode === 'rallyJoin' ? '🚩 驰援加入集结' : '⚔️ 整军出征' }}
          · {{ targetName }} ({{ targetX }}, {{ targetY }})
        </h3>
        <button class="modal-close" @click="emit('close')">×</button>
      </div>

      <div class="modal-body">
        <div v-if="mode === 'rallyCreate'" class="section">
          <div class="rally-tip">
            发起后进入集结倒计时，盟友可从「战争/集结」派兵奔赴你的主城汇合；倒计时归零自动合成集结大军发车，战毕各回各家！
          </div>
          <div class="sec-title">集结准备倒计时</div>
          <div class="preset-row">
            <button
              v-for="sec in [30, 60, 180, 300]"
              :key="sec"
              class="tab-btn"
              :class="{ active: prepareSec === sec }"
              @click="prepareSec = sec"
            >
              {{ sec < 60 ? `${sec}秒` : `${sec / 60}分钟` }}
            </button>
          </div>
        </div>

        <div v-if="mode === 'rallyJoin'" class="section">
          <div class="rally-tip">
            部队将从你的主城出发，沿琥珀金色集结光轨行军至队长主城 ({{ targetX }}, {{ targetY }}) 汇合；倒计时结束前抵达即可随集结大军统一出征！
          </div>
        </div>

        <div v-if="(slg.city?.presets.length ?? 0) > 0" class="section">
          <div class="sec-title">快速载入编队预设</div>
          <div class="preset-row">
            <button
              v-for="p in slg.city?.presets"
              :key="p.slotIndex"
              class="slg-btn-secondary"
              @click="applyPreset(p.slotIndex)"
            >
              编队{{ p.slotIndex }} · {{ p.name }}
            </button>
            <button class="slg-btn-secondary" @click="fillMax">一键满编</button>
          </div>
        </div>

        <div class="section">
          <div class="sec-title">选择出战主副将（最多 2 名，当前已选 {{ selectedHeroes.length }}/2）</div>
          <div class="hero-chips">
            <button
              v-for="h in availableHeroes"
              :key="h.heroId"
              class="hero-chip"
              :class="{ selected: selectedHeroes.includes(h.heroId) }"
              @click="toggleHero(h.heroId)"
            >
              <div class="h-name">{{ getHeroName(h.heroId) }}</div>
              <div class="h-meta">Lv.{{ h.level }} · ★{{ h.star }} · 带兵 {{ h.leadCapacity }}</div>
            </button>
            <div v-if="availableHeroes.length === 0" class="empty-tip">暂无空闲英雄（全部在野外）</div>
          </div>
        </div>

        <div class="section">
          <div class="sec-title">
            配置出征兵力（已选 <strong class="gold">{{ totalSelectedTroops }}</strong> / 上限 {{ maxCapacity }}）
          </div>
          <div class="unit-list">
            <div v-for="u in idleUnitEntries" :key="u.unitId" class="unit-row">
              <div class="u-label">
                <span>{{ getUnitName(u.unitId) }}</span>
                <span class="dim">空闲 {{ u.count }}</span>
              </div>
              <input
                type="range"
                :min="0"
                :max="u.count"
                :value="selectedUnits[u.unitId] || 0"
                @input="selectedUnits[u.unitId] = Number(($event.target as HTMLInputElement).value)"
              />
              <input
                type="number"
                class="num-input"
                :min="0"
                :max="u.count"
                v-model.number="selectedUnits[u.unitId]"
              />
            </div>
            <div v-if="idleUnitEntries.length === 0" class="empty-tip">主城暂无空闲士兵，请前往兵营训练或使用 GM 发兵</div>
          </div>
        </div>

        <div class="footer-actions">
          <button class="slg-btn-secondary" @click="emit('close')">取消</button>
          <button class="slg-btn" :disabled="totalSelectedTroops <= 0" @click="submit">
            确认出征（{{ totalSelectedTroops }} 兵力）
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.march-modal {
  width: min(640px, 95vw);
}
.section {
  margin-bottom: 16px;
}
.rally-tip {
  font-size: 12px;
  line-height: 1.5;
  color: #fde68a;
  background: rgba(245, 158, 11, 0.14);
  border: 1px solid rgba(251, 191, 36, 0.35);
  border-radius: 8px;
  padding: 8px 10px;
  margin-bottom: 10px;
}
.sec-title {
  font-size: 13px;
  color: var(--text-dim);
  margin-bottom: 8px;
}
.gold {
  color: var(--gold-bright);
}
.preset-row {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.hero-chips {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(175px, 1fr));
  gap: 8px;
}
.hero-chip {
  text-align: left;
  padding: 9px 11px;
  border-radius: 10px;
  background: rgba(30, 41, 59, 0.85);
  border: 1px solid var(--border-subtle);
  color: var(--text-main);
}
.hero-chip.selected {
  border-color: var(--gold);
  background: rgba(229, 185, 99, 0.16);
}
.h-name {
  font-size: 13px;
  font-weight: 700;
  color: var(--gold-bright);
}
.h-meta {
  font-size: 11px;
  color: var(--text-dim);
  margin-top: 2px;
}
.unit-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.unit-row {
  display: grid;
  grid-template-columns: 160px 1fr 82px;
  gap: 10px;
  align-items: center;
  background: rgba(30, 41, 59, 0.65);
  padding: 8px 10px;
  border-radius: 8px;
}
.u-label {
  display: flex;
  flex-direction: column;
  font-size: 12px;
}
.dim {
  font-size: 11px;
  color: var(--text-dim);
}
.num-input {
  width: 80px;
  text-align: right;
  padding: 4px 6px;
}
.empty-tip {
  font-size: 12px;
  color: var(--text-dim);
  padding: 10px;
  text-align: center;
}
.footer-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--border-subtle);
}
</style>
