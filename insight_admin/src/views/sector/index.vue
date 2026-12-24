<template>
  <div class="page-card">
    <div class="page-toolbar">
      <el-button type="primary" icon="Refresh" :loading="loading" @click="loadSectors">刷新区服</el-button>
    </div>

    <el-table :data="sectors" v-loading="loading" border stripe>
      <el-table-column prop="sectorId" label="区服号" width="90" />
      <el-table-column prop="name" label="区服名称" width="160" />
      <el-table-column label="节点在线" width="100">
        <template #default="{ row }">
          <el-tag :type="row.nodeHealthy ? 'success' : 'danger'" size="small">
            {{ row.nodeHealthy ? '在线' : '离线' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="运营状态" width="140">
        <template #default="{ row }">
          <el-select
            v-if="authStore.canWrite"
            :model-value="row.status"
            size="small"
            @change="(val: number) => updateSector(row.sectorId, { status: val })"
          >
            <el-option :value="1" label="1 · 流畅" />
            <el-option :value="2" label="2 · 繁忙" />
            <el-option :value="3" label="3 · 维护" />
          </el-select>
          <el-tag v-else :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="允许迁入" width="110">
        <template #default="{ row }">
          <el-switch
            :model-value="row.allowMigrateIn"
            :disabled="!authStore.canWrite"
            @change="(val: boolean) => updateSector(row.sectorId, { allowMigrateIn: val })"
          />
        </template>
      </el-table-column>
      <el-table-column prop="registeredCount" label="累计注册" width="100" />
      <el-table-column prop="onlinePlayers" label="当前在线" width="100" />
      <el-table-column prop="wsUrl" label="客户端直连 WS" min-width="200" class-name="mono-text" />
    </el-table>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { sectorApi, type SectorAdminItem } from '@/api/modules'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const loading = ref(false)
const sectors = ref<SectorAdminItem[]>([])

function statusLabel(status: number) {
  if (status === 1) return '流畅'
  if (status === 2) return '繁忙'
  return '维护'
}

function statusTagType(status: number) {
  if (status === 1) return 'success'
  if (status === 2) return 'warning'
  return 'danger'
}

async function loadSectors() {
  loading.value = true
  try {
    sectors.value = await sectorApi.list()
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

async function updateSector(sectorId: number, payload: { status?: number; allowMigrateIn?: boolean }) {
  try {
    await sectorApi.updateStatus(sectorId, payload)
    ElMessage.success(`区服 S${sectorId} 配置已更新`)
    await loadSectors()
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}

onMounted(loadSectors)
</script>
