<template>
  <div class="page-card">
    <div class="page-toolbar">
      <el-input v-model="query.account" placeholder="账号名（支持模糊）" style="width: 180px" clearable @keyup.enter="search" />
      <el-input v-model="query.playerId" placeholder="玩家 ID" style="width: 140px" clearable @keyup.enter="search" />
      <el-input v-model="query.serverId" placeholder="所在服号 (1~5/1001)" style="width: 160px" clearable @keyup.enter="search" />
      <el-button type="primary" icon="Search" :loading="loading" @click="search">查询玩家</el-button>
      <el-button v-if="authStore.canWrite" type="success" plain icon="Present" @click="openGrantDialog()">
        自定义发奖
      </el-button>
    </div>

    <el-table :data="players" v-loading="loading" border stripe>
      <el-table-column prop="playerId" label="玩家 ID" width="100" />
      <el-table-column prop="account" label="账号" width="130" />
      <el-table-column prop="nickname" label="昵称" width="130" />
      <el-table-column label="归属 / 当前服" width="130">
        <template #default="{ row }">
          <span>S{{ row.homeSectorId }} → S{{ row.currentServerId }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.online ? 'success' : 'info'" size="small">{{ row.online ? '在线' : '离线' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="castleLevel" label="主城 Lv" width="85" />
      <el-table-column prop="power" label="战力" width="110" />
      <el-table-column label="联盟" width="110">
        <template #default="{ row }">{{ row.allianceTag ? `[${row.allianceTag}]` : '-' }}</template>
      </el-table-column>
      <el-table-column label="主城坐标" width="105">
        <template #default="{ row }">({{ row.cityX }}, {{ row.cityY }})</template>
      </el-table-column>
      <el-table-column prop="stamina" label="体力" width="75" />
      <el-table-column label="操作" width="180" fixed="right">
        <template #default="{ row }">
          <el-button v-if="authStore.canWrite" link type="primary" @click="quickGrant(row)">一键发测试礼包</el-button>
          <el-button v-if="authStore.canWrite" link type="success" @click="openGrantDialog(row)">发奖</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="grantVisible" title="GM 发放资源 / 道具 / 兵力" width="520px" destroy-on-close>
      <el-form :model="grantForm" label-width="100px">
        <el-form-item label="目标账号">
          <el-input v-model="grantForm.account" placeholder="账号名" />
        </el-form-item>
        <el-form-item label="玩家 ID">
          <el-input-number v-model="grantForm.playerId" :min="0" style="width: 100%" />
        </el-form-item>
        <el-form-item label="目标服号">
          <el-input-number v-model="grantForm.serverId" :min="0" style="width: 100%" />
        </el-form-item>
        <el-form-item label="增加体力">
          <el-input-number v-model="grantForm.addStamina" :min="0" :max="10000" />
        </el-form-item>
        <el-form-item label="道具 JSON">
          <el-input
            v-model="grantForm.itemsJson"
            type="textarea"
            :rows="3"
            class="mono-text"
            placeholder='如 {"1001": 500000}，留空发默认礼包'
          />
        </el-form-item>
        <el-form-item label="兵力 JSON">
          <el-input
            v-model="grantForm.troopsJson"
            type="textarea"
            :rows="2"
            class="mono-text"
            placeholder='如 {"11": 3000}，留空发默认礼包'
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="grantVisible = false">取消</el-button>
        <el-button type="primary" :loading="granting" @click="submitGrant">确认发放</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { playerApi, type PlayerSummaryItem } from '@/api/modules'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const loading = ref(false)
const players = ref<PlayerSummaryItem[]>([])
const query = reactive({
  account: '',
  playerId: '',
  serverId: ''
})

const grantVisible = ref(false)
const granting = ref(false)
const grantForm = reactive({
  account: '',
  playerId: 0,
  serverId: 0,
  addStamina: 0,
  itemsJson: '',
  troopsJson: ''
})

async function search() {
  loading.value = true
  try {
    players.value = await playerApi.search({
      account: query.account.trim() || undefined,
      playerId: query.playerId ? Number(query.playerId) : undefined,
      serverId: query.serverId ? Number(query.serverId) : undefined
    })
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

function openGrantDialog(row?: PlayerSummaryItem) {
  grantForm.account = row?.account || ''
  grantForm.playerId = row?.playerId || 0
  grantForm.serverId = row?.currentServerId || 0
  grantForm.addStamina = 0
  grantForm.itemsJson = ''
  grantForm.troopsJson = ''
  grantVisible.value = true
}

async function quickGrant(row: PlayerSummaryItem) {
  try {
    const res = await playerApi.grant({
      account: row.account,
      playerId: row.playerId,
      serverId: row.currentServerId
    })
    ElMessage.success(`S${res.serverId}: ${res.message}`)
    await search()
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}

async function submitGrant() {
  granting.value = true
  try {
    let items: Record<number, number> | undefined
    let troops: Record<number, number> | undefined
    if (grantForm.itemsJson.trim()) {
      items = JSON.parse(grantForm.itemsJson)
    }
    if (grantForm.troopsJson.trim()) {
      troops = JSON.parse(grantForm.troopsJson)
    }
    const res = await playerApi.grant({
      account: grantForm.account.trim() || undefined,
      playerId: grantForm.playerId || undefined,
      serverId: grantForm.serverId || undefined,
      items,
      troops,
      addStamina: grantForm.addStamina || undefined
    })
    ElMessage.success(`发奖成功 (S${res.serverId}): ${res.message}`)
    grantVisible.value = false
    await search()
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    granting.value = false
  }
}

onMounted(search)
</script>
