<template>
  <el-drawer
    :model-value="visible"
    :title="`历史版本：${namespace} / ${group} / ${dataId}`"
    size="920px"
    destroy-on-close
    @update:model-value="$emit('update:visible', $event)"
  >
    <div class="history-body" v-loading="loading">
      <div class="history-table-box">
        <el-table
          :data="pageData.items"
          border
          stripe
          size="small"
          highlight-current-row
          max-height="260"
          @current-change="handleSelectHistory"
        >
          <el-table-column prop="version" label="版本" width="70" align="center">
            <template #default="{ row }">
              <el-tag size="small" type="primary" effect="plain">v{{ row.version }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="opType" label="操作类型" width="128">
            <template #default="{ row }">
              <el-tag size="small" :type="opTypeTag(row.opType)">{{ row.opType }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="remark" label="变更备注" min-width="180" show-overflow-tooltip />
          <el-table-column prop="operator" label="操作人" width="96" />
          <el-table-column label="MD5" width="96" class-name="mono-text">
            <template #default="{ row }">{{ row.contentMd5.slice(0, 8) }}</template>
          </el-table-column>
          <el-table-column label="时间" width="160">
            <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
          </el-table-column>
          <el-table-column label="操作" width="140" align="center" fixed="right">
            <template #default="{ row }">
              <el-button link type="primary" size="small" @click.stop="handleSelectHistory(row)">
                对比
              </el-button>
              <el-button
                v-if="authStore.canWrite"
                link
                type="warning"
                size="small"
                @click.stop="handleRollback(row)"
              >
                {{ row.opType === 'DELETE' ? '恢复' : '回滚' }}
              </el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="pagination-row">
          <el-pagination
            v-model:current-page="page"
            v-model:page-size="pageSize"
            :total="pageData.total"
            small
            layout="total, prev, pager, next"
            @current-change="(p: number) => loadHistory(p)"
          />
        </div>
      </div>

      <div v-if="selectedItem" class="diff-section">
        <div class="diff-mode-bar">
          <span class="mono-text" style="font-size: 13px; font-weight: 600">
            快照 #{{ selectedItem.id }}（v{{ selectedItem.version }} · {{ selectedItem.opType }}）
          </span>
          <el-radio-group v-model="compareTarget" size="small">
            <el-radio-button value="prev">对比本次变更前后</el-radio-button>
            <el-radio-button value="current">对比当前 etcd 生效态</el-radio-button>
          </el-radio-group>
        </div>

        <ConfigDiffView
          v-if="compareTarget === 'prev'"
          :old-text="selectedItem.prevContent || ''"
          :new-text="selectedItem.content || ''"
          left-title="变更前内容"
          :right-title="`版本 v${selectedItem.version} 内容`"
        />
        <ConfigDiffView
          v-else
          :old-text="selectedItem.content || ''"
          :new-text="currentLiveContent"
          :left-title="`历史版本 v${selectedItem.version}`"
          right-title="当前 etcd 生效内容"
        />
      </div>
      <el-empty v-else description="暂无历史发布记录或点击上方任一版本查看 Diff" :image-size="64" />
    </div>
  </el-drawer>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import ConfigDiffView from './ConfigDiffView.vue'
import { configCenterApi, type CfgHistoryItem, type CfgHistoryPage } from '@/api/modules'
import { useAuthStore } from '@/stores/auth'

const props = defineProps<{
  visible: boolean
  namespace: string
  group: string
  dataId: string
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'rolled-back'): void
}>()

const authStore = useAuthStore()

const loading = ref(false)
const page = ref(1)
const pageSize = ref(15)
const pageData = ref<CfgHistoryPage>({ total: 0, page: 1, pageSize: 15, items: [] })
const selectedItem = ref<CfgHistoryItem | null>(null)
const currentLiveContent = ref('')
const compareTarget = ref<'prev' | 'current'>('prev')

function formatTime(ms: number) {
  return ms ? new Date(ms).toLocaleString('zh-CN', { hour12: false }) : '-'
}

function opTypeTag(opType: string) {
  switch (opType) {
    case 'CREATE':
    case 'PROMOTE_DEFAULT':
      return 'success'
    case 'ROLLBACK':
      return 'warning'
    case 'DELETE':
      return 'danger'
    case 'IMPORT':
      return 'info'
    default:
      return 'primary'
  }
}

async function loadHistory(targetPage = 1) {
  page.value = targetPage
  loading.value = true
  try {
    const [histResp, liveItem] = await Promise.all([
      configCenterApi.listHistory({
        namespace: props.namespace,
        group: props.group,
        dataId: props.dataId,
        page: page.value,
        pageSize: pageSize.value
      }),
      configCenterApi.getItem(props.namespace, props.group, props.dataId).catch(() => null)
    ])
    pageData.value = histResp
    currentLiveContent.value = liveItem?.content || ''
    selectedItem.value = histResp.items[0] || null
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

function handleSelectHistory(item: CfgHistoryItem | null) {
  if (item) {
    selectedItem.value = item
  }
}

async function handleRollback(item: CfgHistoryItem) {
  const actionText = item.opType === 'DELETE' ? '恢复删前快照' : `回滚至版本 v${item.version}`
  try {
    await ElMessageBox.confirm(
      `确定要将 ${item.namespace}/${item.group}/${item.dataId} ${actionText}吗？\n\n回滚会立即写入 etcd 并生成一条新的 ROLLBACK 历史记录。`,
      '确认回滚配置',
      { type: 'warning', confirmButtonText: '确认执行', cancelButtonText: '取消' }
    )
  } catch {
    return
  }

  try {
    await configCenterApi.rollback({
      historyId: item.id,
      remark: `从历史面板一键${actionText} (#${item.id})`
    })
    ElMessage.success(`已成功${actionText}`)
    await loadHistory(1)
    emit('rolled-back')
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}

watch(
  () => props.visible,
  (open) => {
    if (open) {
      compareTarget.value = 'prev'
      loadHistory(1)
    }
  }
)
</script>

<style scoped>
.history-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.pagination-row {
  display: flex;
  justify-content: flex-end;
  margin-top: 10px;
}

.diff-mode-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}
</style>
