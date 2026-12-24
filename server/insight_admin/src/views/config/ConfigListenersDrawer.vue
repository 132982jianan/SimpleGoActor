<template>
  <el-drawer
    :model-value="visible"
    :title="`监听与生效状态：${namespace} / ${group} / ${dataId}`"
    size="920px"
    destroy-on-close
    @update:model-value="$emit('update:visible', $event)"
  >
    <div v-loading="loading" class="listeners-body">
      <div v-if="listenerData" class="summary-bar">
        <div class="summary-chips">
          <el-tag :type="listenerData.hotReloadable ? 'success' : 'info'">
            {{ listenerData.hotReloadable ? 'Watch 动态热更新' : '冷加载（需重启生效）' }}
          </el-tag>
          <el-tag v-if="listenerData.etcdExists" type="primary" effect="plain" class="mono-text">
            etcd MD5: {{ listenerData.etcdMd5.slice(0, 12) }} (Rev {{ listenerData.etcdModRevision }})
          </el-tag>
          <el-tag v-else type="warning">etcd 尚无生效配置（节点当前处于本地/内嵌兜底态）</el-tag>
        </div>

        <el-button size="small" icon="Refresh" :loading="loading" @click="loadListeners">
          重新采集
        </el-button>
      </div>

      <div v-if="listenerData" class="progress-card">
        <div class="progress-header">
          <span>全集群在线节点一致率</span>
          <span class="mono-text">
            已同步 {{ listenerData.syncedNodes }} / {{ listenerData.totalNodes }} 节点
          </span>
        </div>
        <el-progress
          :percentage="syncPercentage"
          :status="syncProgressStatus"
          :stroke-width="10"
        />
      </div>

      <el-table :data="listenerData?.nodes || []" border stripe size="small">
        <el-table-column prop="processName" label="节点进程" width="130" class-name="mono-text" />
        <el-table-column label="生效分组" width="145" class-name="mono-text">
          <template #default="{ row }">
            <span>{{ row.activeGroup || '-' }}</span>
            <el-tooltip
              v-if="row.overrideGroup && row.activeGroup === row.overrideGroup"
              content="该节点命中了单服专属覆写分组"
              placement="top"
            >
              <el-tag size="small" type="warning" style="margin-left: 4px">覆写</el-tag>
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column label="生效来源" width="90" align="center">
          <template #default="{ row }">
            <el-tag size="small" :type="sourceTag(row.source)" effect="plain">{{ row.source }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="内存 MD5" width="115" class-name="mono-text">
          <template #default="{ row }">
            <el-tooltip :content="row.activeMd5 || '-'" placement="top">
              <span>{{ row.activeMd5 ? row.activeMd5.slice(0, 10) : '-' }}</span>
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column label="同步状态" width="118" align="center">
          <template #default="{ row }">
            <el-tag size="small" :type="syncStatusTag(row.syncStatus)">
              {{ syncStatusLabel(row.syncStatus) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="最后重载时间" width="155">
          <template #default="{ row }">{{ formatTime(row.lastReloadMs) }}</template>
        </el-table-column>
        <el-table-column prop="lastError" label="最近解析/同步错误" min-width="170" show-overflow-tooltip>
          <template #default="{ row }">
            <span v-if="row.lastError" style="color: #dc2626">{{ row.lastError }}</span>
            <span v-else style="color: #94a3b8">-</span>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </el-drawer>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { configCenterApi, type CfgListenerResponse } from '@/api/modules'

const props = defineProps<{
  visible: boolean
  namespace: string
  group: string
  dataId: string
}>()

defineEmits<{
  (e: 'update:visible', value: boolean): void
}>()

const loading = ref(false)
const listenerData = ref<CfgListenerResponse | null>(null)

const syncPercentage = computed(() => {
  if (!listenerData.value || listenerData.value.totalNodes === 0) return 0
  return Math.round((listenerData.value.syncedNodes / listenerData.value.totalNodes) * 100)
})

const syncProgressStatus = computed(() => {
  if (!listenerData.value || listenerData.value.totalNodes === 0) return undefined
  if (listenerData.value.nodes.some((n) => n.syncStatus === 'ERROR' || n.syncStatus === 'UNREACHABLE')) {
    return 'exception'
  }
  if (listenerData.value.syncedNodes === listenerData.value.totalNodes) return 'success'
  return 'warning'
})

function formatTime(ms: number) {
  return ms ? new Date(ms).toLocaleString('zh-CN', { hour12: false }) : '-'
}

function sourceTag(source: string) {
  switch (source) {
    case 'etcd':
      return 'success'
    case 'local':
      return 'warning'
    case 'embed':
      return 'info'
    default:
      return 'danger'
  }
}

function syncStatusTag(status: string) {
  switch (status) {
    case 'SYNCED':
      return 'success'
    case 'OVERRIDDEN':
      return 'primary'
    case 'LOCAL_FALLBACK':
    case 'OUT_OF_SYNC':
      return 'warning'
    default:
      return 'danger'
  }
}

function syncStatusLabel(status: string) {
  switch (status) {
    case 'SYNCED':
      return '已同步'
    case 'OVERRIDDEN':
      return '专属覆写'
    case 'OUT_OF_SYNC':
      return '版本滞后'
    case 'LOCAL_FALLBACK':
      return '本地兜底'
    case 'ERROR':
      return '解析失败'
    default:
      return '节点不可达'
  }
}

async function loadListeners() {
  loading.value = true
  try {
    listenerData.value = await configCenterApi.getListeners(props.namespace, props.group, props.dataId)
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

watch(
  () => props.visible,
  (open) => {
    if (open) {
      loadListeners()
    }
  }
)
</script>

<style scoped>
.listeners-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.summary-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}

.summary-chips {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.progress-card {
  padding: 12px 14px;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  background: #f8fafc;
}

.progress-header {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
  font-weight: 600;
  color: #334155;
  margin-bottom: 8px;
}
</style>
