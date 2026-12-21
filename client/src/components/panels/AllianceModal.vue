<script setup lang="ts">
import { ref, watch } from 'vue';
import { useGameStore } from '../../stores/gameStore';
import { useSlgStore } from '../../stores/slgStore';
import { getTechName } from '../../config/slgConfig';

const props = defineProps<{ visible: boolean }>();
const emit = defineEmits<{ (e: 'close'): void }>();

const game = useGameStore();
const slg = useSlgStore();

const tab = ref<'overview' | 'members' | 'help' | 'tech' | 'applies'>('overview');
const searchKeyword = ref('');
const createName = ref('');
const createTag = ref('');
const createNotice = ref('团结一致，剑指帝国王座！');
const flagX = ref(120);
const flagY = ref(120);

const allianceTechIds = [301, 302, 303];

watch(
  () => props.visible,
  (open) => {
    if (!open) return;
    if (game.myAllianceId) {
      void game.fetchAllianceInfo();
      void game.fetchAllianceHelps();
      if (slg.city) {
        flagX.value = slg.city.cityX + 4;
        flagY.value = slg.city.cityY + 4;
      }
    } else {
      void game.fetchAllianceList('');
    }
  },
);

async function doCreate() {
  if (!createName.value.trim() || !createTag.value.trim()) {
    game.showToast('请输入联盟名称和 2~4 字简称');
    return;
  }
  const ok = await game.createAlliance(createName.value.trim(), createTag.value.trim(), createNotice.value.trim());
  if (ok) {
    tab.value = 'overview';
  }
}
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-panel">
      <div class="modal-header">
        <h3>🚩 独立联盟系统（分服隔离 · KvK 实时互通）</h3>
        <button class="modal-close" @click="emit('close')">×</button>
      </div>

      <div class="modal-body">
        <!-- 未入盟：本服联盟列表 + 创建联盟 -->
        <template v-if="!game.allianceDetail">
          <div class="create-box">
            <h4>创建新联盟（归属本服 S{{ game.brief?.homeSectorId || 1 }}）</h4>
            <div class="create-row">
              <input v-model="createName" maxlength="16" placeholder="联盟名称（2~16字）" />
              <input v-model="createTag" maxlength="4" placeholder="简称（2~4字，如 GOD）" style="max-width: 150px" />
              <input v-model="createNotice" placeholder="联盟公告" />
              <button class="slg-btn" @click="doCreate">创建联盟</button>
            </div>
          </div>

          <div class="search-row">
            <input v-model="searchKeyword" placeholder="搜索本服联盟名或简称" @keyup.enter="game.fetchAllianceList(searchKeyword)" />
            <button class="slg-btn-secondary" @click="game.fetchAllianceList(searchKeyword)">刷新列表</button>
          </div>

          <div class="list-col">
            <div v-if="game.allianceList.length === 0" class="empty">本服暂无其他联盟，欢迎创建第一个联盟！</div>
            <div v-for="a in game.allianceList" :key="a.allianceId" class="card-row">
              <div>
                <div class="title">[{{ a.tag }}] {{ a.name }}</div>
                <div class="dim">盟主：{{ a.leaderName }} · 成员 {{ a.memberCount }}/{{ a.maxMembers }} · 战力 {{ a.power.toLocaleString() }}</div>
              </div>
              <button class="slg-btn" @click="game.applyAlliance(a.allianceId)">申请加入</button>
            </div>
          </div>
        </template>

        <!-- 已入盟：详情/成员/互助/科技/审批 -->
        <template v-else>
          <div class="tabs-bar">
            <button class="tab-btn" :class="{ active: tab === 'overview' }" @click="tab = 'overview'; game.fetchAllianceInfo()">总览与领地</button>
            <button class="tab-btn" :class="{ active: tab === 'members' }" @click="tab = 'members'; game.fetchAllianceInfo()">
              成员 ({{ game.allianceDetail.members.length }})
            </button>
            <button class="tab-btn" :class="{ active: tab === 'help' }" @click="tab = 'help'; game.fetchAllianceHelps()">
              盟友互助 ({{ game.allianceHelps.length }})
            </button>
            <button class="tab-btn" :class="{ active: tab === 'tech' }" @click="tab = 'tech'; game.fetchAllianceInfo()">联盟科技</button>
            <button class="tab-btn" :class="{ active: tab === 'applies' }" @click="tab = 'applies'; game.fetchAllianceInfo()">
              入盟审批 ({{ game.allianceDetail.applies.length }})
            </button>
          </div>

          <div v-if="tab === 'overview'" class="overview-box">
            <div class="banner">
              <div>
                <div class="title">[{{ game.allianceDetail.brief.tag }}] {{ game.allianceDetail.brief.name }} · Lv.{{ game.allianceDetail.level }}</div>
                <div class="dim">
                  所属区服：S{{ game.allianceDetail.brief.sectorId }} · 战力 {{ game.allianceDetail.brief.power.toLocaleString() }} · 领地 {{ game.allianceDetail.territoryCount }}/{{ game.allianceDetail.territoryLimit }}
                </div>
                <div class="notice">公告：{{ game.allianceDetail.brief.notice || '暂无公告' }}</div>
              </div>
              <button class="slg-btn-danger" @click="game.leaveOrKickAlliance('0')">退出联盟</button>
            </div>

            <div class="flag-box">
              <strong>放置联盟领地旗帜 / 要塞（当前地图 S{{ game.currentServerId }}）：</strong>
              <div class="flag-row">
                <input type="number" v-model.number="flagX" style="width: 90px" placeholder="X" />
                <input type="number" v-model.number="flagY" style="width: 90px" placeholder="Y" />
                <button class="slg-btn" @click="game.buildAllianceFlag(8, flagX, flagY)">放置旗帜 (1×1)</button>
                <button class="slg-btn-secondary" @click="game.buildAllianceFlag(9, flagX, flagY)">放置要塞 (2×2)</button>
              </div>
            </div>

            <div class="logs-box">
              <div class="sub-h">最近联盟日志</div>
              <div v-for="(l, idx) in game.allianceDetail.logs.slice(0, 10)" :key="idx" class="log-line">
                • {{ l.content }}
              </div>
            </div>
          </div>

          <div v-else-if="tab === 'members'" class="list-col">
            <div v-for="m in game.allianceDetail.members" :key="m.playerId" class="card-row">
              <div>
                <div class="title">
                  <span class="rank-pill">R{{ m.rank }}</span> {{ m.nickname }}
                  <span class="srv-pill" :class="{ kvk: m.currentServerId >= 1000 }">S{{ m.currentServerId }}</span>
                  <span class="dot" :class="m.online ? 'on' : 'off'">{{ m.online ? '在线' : '离线' }}</span>
                </div>
                <div class="dim">战力 {{ m.power.toLocaleString() }} · 捐献积分 {{ m.donatePoints }}</div>
              </div>
              <div class="row-actions" v-if="m.playerId !== game.myPlayerId">
                <button class="slg-btn-secondary" @click="game.setAllianceRank(m.playerId, m.rank < 4 ? 4 : 1)">
                  {{ m.rank < 4 ? '升R4' : '降R1' }}
                </button>
                <button class="slg-btn-danger" @click="game.leaveOrKickAlliance(m.playerId)">踢出</button>
              </div>
            </div>
          </div>

          <div v-else-if="tab === 'help'" class="list-col">
            <div class="help-bar">
              <span class="dim">每次帮助实时跨服减少盟友队列耗时，哪怕对方身处 S1001 KvK 战场！</span>
              <button class="slg-btn" :disabled="game.allianceHelps.length === 0" @click="game.clickAllianceHelpAll()">
                🤝 一键帮助全部 ({{ game.allianceHelps.length }})
              </button>
            </div>
            <div v-if="game.allianceHelps.length === 0" class="empty">当前暂无盟友求助队列</div>
            <div v-for="h in game.allianceHelps" :key="h.helpId" class="card-row">
              <div>
                <div class="title">{{ h.nickname }}</div>
                <div class="dim">队列类型 #{{ h.queueType }} · 已获帮助 {{ h.helpCount }}/{{ h.maxHelpCount }}</div>
              </div>
              <button class="slg-btn-secondary" @click="game.clickAllianceHelpAll()">帮助</button>
            </div>
          </div>

          <div v-else-if="tab === 'tech'" class="list-col">
            <div class="dim" style="margin-bottom: 6px">联盟科技升级后，独立联盟服会主动广播全盟所有在线成员（含 KvK 战场）立即重算战力！</div>
            <div v-for="tid in allianceTechIds" :key="tid" class="card-row">
              <div>
                <div class="title">{{ getTechName(tid) }} · Lv.{{ game.allianceDetail.techLevels[tid] || 0 }}</div>
                <div class="dim">当前经验：{{ game.allianceDetail.techExp[tid] || 0 }}</div>
              </div>
              <div class="row-actions">
                <button class="slg-btn" @click="game.donateAllianceTech(tid, 1001)">捐粮食 5000</button>
                <button class="slg-btn-secondary" @click="game.donateAllianceTech(tid, 1002)">捐木材 5000</button>
              </div>
            </div>
          </div>

          <div v-else class="list-col">
            <div v-if="game.allianceDetail.applies.length === 0" class="empty">暂无待审批入盟申请</div>
            <div v-for="ap in game.allianceDetail.applies" :key="ap.playerId" class="card-row">
              <div>
                <div class="title">{{ ap.nickname }}</div>
                <div class="dim">战力 {{ ap.power.toLocaleString() }} · 附言：{{ ap.message }}</div>
              </div>
              <div class="row-actions">
                <button class="slg-btn" @click="game.approveAllianceApply(ap.playerId, true)">同意</button>
                <button class="slg-btn-danger" @click="game.approveAllianceApply(ap.playerId, false)">拒绝</button>
              </div>
            </div>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>

<style scoped>
.create-box {
  background: var(--bg-card);
  border: 1px solid var(--border-gold);
  border-radius: 10px;
  padding: 12px;
  margin-bottom: 14px;
}
.create-box h4 {
  font-size: 13px;
  color: var(--gold-bright);
  margin-bottom: 8px;
}
.create-row,
.search-row,
.flag-row,
.row-actions,
.help-bar {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}
.create-row input,
.search-row input {
  flex: 1;
  min-width: 140px;
}
.search-row,
.help-bar {
  margin-bottom: 12px;
  justify-content: space-between;
}
.list-col {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.card-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--bg-card);
  border: 1px solid var(--border-subtle);
}
.banner {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
  padding: 14px;
  border-radius: 10px;
  background: linear-gradient(135deg, rgba(229, 185, 99, 0.14), rgba(30, 41, 59, 0.85));
  border: 1px solid var(--border-gold);
  margin-bottom: 12px;
}
.flag-box,
.logs-box {
  background: var(--bg-card);
  border-radius: 10px;
  padding: 12px;
  margin-bottom: 12px;
  font-size: 13px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.title {
  font-size: 14px;
  font-weight: 700;
  color: var(--gold-bright);
}
.dim {
  font-size: 12px;
  color: var(--text-dim);
  margin-top: 2px;
}
.notice {
  font-size: 12px;
  margin-top: 6px;
}
.rank-pill {
  padding: 1px 6px;
  border-radius: 4px;
  background: rgba(229, 185, 99, 0.22);
  color: var(--gold-bright);
  font-size: 11px;
  margin-right: 4px;
}
.srv-pill {
  margin-left: 6px;
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 4px;
  background: rgba(56, 189, 248, 0.16);
  color: #7dd3fc;
}
.srv-pill.kvk {
  background: rgba(249, 115, 22, 0.24);
  color: #fdba74;
}
.dot {
  margin-left: 6px;
  font-size: 11px;
}
.dot.on { color: #34d399; }
.dot.off { color: #64748b; }
.sub-h {
  font-weight: 600;
  color: var(--gold);
}
.log-line {
  font-size: 12px;
  color: var(--text-dim);
}
.empty {
  text-align: center;
  padding: 24px;
  color: var(--text-dim);
  font-size: 13px;
}
</style>
