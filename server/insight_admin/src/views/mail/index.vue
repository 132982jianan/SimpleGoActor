<template>
  <div class="page-card">
    <div class="page-toolbar">
      <el-select v-model="filter.status" placeholder="任务状态" style="width: 140px" clearable @change="loadTasks(1)">
        <el-option value="pending" label="待发送" />
        <el-option value="sending" label="发送中" />
        <el-option value="sent" label="已发送" />
        <el-option value="failed" label="失败" />
        <el-option value="deleted" label="已删除" />
      </el-select>
      <el-input
        v-model="filter.keyword"
        placeholder="搜索标题 / 正文 / 原因 / 操作人"
        style="width: 240px"
        clearable
        @keyup.enter="loadTasks(1)"
      />
      <el-button type="primary" icon="Search" :loading="loading" @click="loadTasks(1)">查询</el-button>
      <el-button v-if="authStore.canWrite" type="success" icon="Plus" @click="openCreateDialog">新建邮件任务</el-button>
    </div>

    <el-table :data="pageData.items" v-loading="loading" border stripe size="small">
      <el-table-column prop="taskId" label="任务ID" width="95" />
      <el-table-column prop="title" label="邮件标题" min-width="160" show-overflow-tooltip />
      <el-table-column label="发送范围" width="160">
        <template #default="{ row }">
          <div>
            <el-tag size="small" type="info">{{ scopeLabel(row.scope) }}</el-tag>
            <el-tag v-if="row.onlyOnline" size="small" type="warning" style="margin-left: 4px">仅在线</el-tag>
          </div>
          <div class="sub-text" v-if="row.scope === 'sectors'">区服: {{ row.sectorIds.join(', ') }}</div>
          <div class="sub-text" v-else-if="row.scope === 'roles'">角色数: {{ row.playerIds.length }}</div>
        </template>
      </el-table-column>
      <el-table-column label="附件道具" min-width="180">
        <template #default="{ row }">
          <span v-if="!row.attachments.length" class="sub-text">无附件</span>
          <el-tag
            v-for="att in row.attachments"
            :key="att.itemId"
            size="small"
            style="margin: 2px 4px 2px 0"
          >
            {{ itemName(att.itemId) }} × {{ att.count }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="计划发送时间" width="165">
        <template #default="{ row }">{{ formatTime(row.plannedAt) }}</template>
      </el-table-column>
      <el-table-column label="投递统计" width="120">
        <template #default="{ row }">
          <span v-if="row.status === 'sent' || row.status === 'failed'">
            {{ row.successCount }} / {{ row.targetCount }}
            <span v-if="row.failCount > 0" style="color: #ef4444"> (败{{ row.failCount }})</span>
          </span>
          <span v-else class="sub-text">-</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="operator" label="操作人" width="90" />
      <el-table-column label="操作" width="210" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" size="small" @click="openDetailDialog(row)">详情</el-button>
          <el-button
            v-if="authStore.canWrite && row.status === 'pending'"
            link
            type="primary"
            size="small"
            @click="openEditDialog(row)"
          >
            编辑
          </el-button>
          <el-button
            v-if="authStore.canWrite && row.status === 'pending'"
            link
            type="success"
            size="small"
            @click="handleDispatchNow(row)"
          >
            立即发送
          </el-button>
          <el-button
            v-if="authStore.canWrite && row.status === 'pending'"
            link
            type="danger"
            size="small"
            @click="handleDelete(row)"
          >
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pager-row">
      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="pageData.total"
        layout="total, prev, pager, next"
        @current-change="(p: number) => loadTasks(p)"
      />
    </div>

    <el-dialog v-model="dialogVisible" :title="editingTaskId ? `编辑邮件任务 #${editingTaskId}` : '新建系统邮件任务'" width="680px" destroy-on-close>
      <el-form :model="form" label-width="105px">
        <el-form-item label="邮件标题" required>
          <el-input v-model="form.title" maxlength="80" placeholder="请输入系统邮件标题" />
        </el-form-item>
        <el-form-item label="邮件正文" required>
          <el-input v-model="form.content" type="textarea" :rows="4" placeholder="请输入邮件正文内容" />
        </el-form-item>
        <el-form-item label="发送原因">
          <el-input v-model="form.sendReason" placeholder="运营备注（例如：维护补偿、活动奖励）" />
        </el-form-item>
        <el-form-item label="发送范围" required>
          <el-radio-group v-model="form.scope">
            <el-radio value="all">全服玩家</el-radio>
            <el-radio value="sectors">指定区服</el-radio>
            <el-radio value="roles">指定角色 ID</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="form.scope === 'sectors'" label="目标区服" required>
          <el-select v-model="form.sectorIds" multiple placeholder="选择要发送的区服" style="width: 100%">
            <el-option v-for="s in sectors" :key="s.sectorId" :value="s.sectorId" :label="`S${s.sectorId} · ${s.name}`" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="form.scope === 'roles'" label="玩家 ID 列表" required>
          <el-input
            v-model="form.playerIdsText"
            type="textarea"
            :rows="2"
            placeholder="多个玩家 ID 用英文逗号、空格或换行分隔，例如：10001, 10002"
          />
        </el-form-item>
        <el-form-item label="附加筛选">
          <div class="inline-row">
            <el-checkbox v-model="form.onlyOnline">仅发送给当前在线玩家</el-checkbox>
            <span class="sub-text">主城等级：</span>
            <el-input-number v-model="form.minCastleLevel" :min="0" :max="100" size="small" style="width: 95px" />
            <span>~</span>
            <el-input-number v-model="form.maxCastleLevel" :min="0" :max="100" size="small" style="width: 95px" />
            <span class="sub-text">(0 表示不限)</span>
          </div>
        </el-form-item>
        <el-form-item label="奖励附件">
          <div class="attachments-box">
            <div v-for="(att, idx) in form.attachments" :key="idx" class="attachment-row">
              <el-select v-model="att.itemId" filterable placeholder="选择道具" style="width: 260px" size="small">
                <el-option
                  v-for="opt in itemOptions"
                  :key="opt.itemId"
                  :value="opt.itemId"
                  :label="`${opt.itemId} · ${opt.name}`"
                />
              </el-select>
              <el-input-number v-model="att.count" :min="1" :max="999999999" size="small" style="width: 140px" />
              <el-button type="danger" link size="small" @click="form.attachments.splice(idx, 1)">移除</el-button>
            </div>
            <el-button size="small" icon="Plus" @click="addAttachment">添加附件道具</el-button>
          </div>
        </el-form-item>
        <el-form-item label="有效期（天）">
          <el-input-number v-model="form.validityDays" :min="1" :max="365" />
        </el-form-item>
        <el-form-item label="发送方式">
          <div class="inline-row">
            <el-switch v-model="form.sendNow" active-text="立即发送" inactive-text="定时发送" />
            <el-date-picker
              v-if="!form.sendNow"
              v-model="form.plannedAtDate"
              type="datetime"
              placeholder="选择计划发送时间"
              style="width: 220px"
            />
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitForm">
          {{ form.sendNow ? '保存并立即发送' : '保存调度任务' }}
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="detailVisible" title="邮件任务详情" width="560px">
      <el-descriptions v-if="detailTask" :column="2" border size="small">
        <el-descriptions-item label="任务ID">{{ detailTask.taskId }}</el-descriptions-item>
        <el-descriptions-item label="状态">{{ statusLabel(detailTask.status) }}</el-descriptions-item>
        <el-descriptions-item label="标题" :span="2">{{ detailTask.title }}</el-descriptions-item>
        <el-descriptions-item label="正文" :span="2">
          <div style="white-space: pre-wrap">{{ detailTask.content }}</div>
        </el-descriptions-item>
        <el-descriptions-item label="发送范围">{{ scopeLabel(detailTask.scope) }}</el-descriptions-item>
        <el-descriptions-item label="仅在线">{{ detailTask.onlyOnline ? '是' : '否' }}</el-descriptions-item>
        <el-descriptions-item label="目标区服">{{ detailTask.sectorIds.join(', ') || '-' }}</el-descriptions-item>
        <el-descriptions-item label="目标角色">{{ detailTask.playerIds.join(', ') || '-' }}</el-descriptions-item>
        <el-descriptions-item label="计划时间">{{ formatTime(detailTask.plannedAt) }}</el-descriptions-item>
        <el-descriptions-item label="完成时间">{{ formatTime(detailTask.sentAt) }}</el-descriptions-item>
        <el-descriptions-item label="投递统计">
          成功 {{ detailTask.successCount }} / 总数 {{ detailTask.targetCount }} / 失败 {{ detailTask.failCount }}
        </el-descriptions-item>
        <el-descriptions-item label="操作人">{{ detailTask.operator }}</el-descriptions-item>
        <el-descriptions-item v-if="detailTask.errorMessage" label="错误信息" :span="2">
          <span style="color: #ef4444">{{ detailTask.errorMessage }}</span>
        </el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  mailApi,
  sectorApi,
  type MailAttachmentItem,
  type MailItemOption,
  type MailTaskItem,
  type MailTaskPage,
  type SectorAdminItem
} from '@/api/modules'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const loading = ref(false)
const submitting = ref(false)
const page = ref(1)
const pageSize = ref(20)
const filter = reactive({ status: '', keyword: '' })
const pageData = ref<MailTaskPage>({ total: 0, page: 1, pageSize: 20, items: [] })
const itemOptions = ref<MailItemOption[]>([])
const sectors = ref<SectorAdminItem[]>([])

const dialogVisible = ref(false)
const editingTaskId = ref<number | null>(null)
const form = reactive({
  title: '',
  content: '',
  sendReason: '',
  scope: 'all' as 'roles' | 'sectors' | 'all',
  sectorIds: [] as number[],
  playerIdsText: '',
  onlyOnline: false,
  minCastleLevel: 0,
  maxCastleLevel: 0,
  attachments: [] as MailAttachmentItem[],
  validityDays: 30,
  sendNow: true,
  plannedAtDate: null as Date | null
})

const detailVisible = ref(false)
const detailTask = ref<MailTaskItem | null>(null)

function formatTime(ms: number) {
  return ms ? new Date(ms).toLocaleString('zh-CN', { hour12: false }) : '-'
}

function scopeLabel(scope: string) {
  if (scope === 'roles') return '指定角色'
  if (scope === 'sectors') return '指定区服'
  return '全服玩家'
}

function statusLabel(status: string) {
  switch (status) {
    case 'pending': return '待发送'
    case 'sending': return '发送中'
    case 'sent': return '已发送'
    case 'failed': return '失败'
    case 'deleted': return '已删除'
    default: return status
  }
}

function statusTagType(status: string) {
  switch (status) {
    case 'pending': return 'warning'
    case 'sending': return 'primary'
    case 'sent': return 'success'
    case 'failed': return 'danger'
    default: return 'info'
  }
}

function itemName(itemId: number) {
  const found = itemOptions.value.find((i) => i.itemId === itemId)
  return found ? `${found.name}(${itemId})` : `#${itemId}`
}

async function loadMeta() {
  try {
    const [items, sectorList] = await Promise.all([mailApi.listItems(), sectorApi.list()])
    itemOptions.value = items
    sectors.value = sectorList
  } catch {
    // 忽略元数据加载异常，仍允许手动查看列表
  }
}

async function loadTasks(targetPage = page.value) {
  page.value = targetPage
  loading.value = true
  try {
    pageData.value = await mailApi.listTasks({
      status: filter.status || undefined,
      keyword: filter.keyword.trim() || undefined,
      page: page.value,
      pageSize: pageSize.value
    })
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

function openCreateDialog() {
  editingTaskId.value = null
  form.title = ''
  form.content = ''
  form.sendReason = ''
  form.scope = 'all'
  form.sectorIds = []
  form.playerIdsText = ''
  form.onlyOnline = false
  form.minCastleLevel = 0
  form.maxCastleLevel = 0
  form.attachments = []
  form.validityDays = 30
  form.sendNow = true
  form.plannedAtDate = new Date(Date.now() + 10 * 60 * 1000)
  dialogVisible.value = true
}

function openEditDialog(row: MailTaskItem) {
  editingTaskId.value = row.taskId
  form.title = row.title
  form.content = row.content
  form.sendReason = row.sendReason
  form.scope = row.scope
  form.sectorIds = [...row.sectorIds]
  form.playerIdsText = row.playerIds.join(', ')
  form.onlyOnline = row.onlyOnline
  form.minCastleLevel = row.minCastleLevel
  form.maxCastleLevel = row.maxCastleLevel
  form.attachments = row.attachments.map((a) => ({ itemId: a.itemId, count: a.count }))
  form.validityDays = row.validityDays
  form.sendNow = false
  form.plannedAtDate = row.plannedAt ? new Date(row.plannedAt) : new Date()
  dialogVisible.value = true
}

function openDetailDialog(row: MailTaskItem) {
  detailTask.value = row
  detailVisible.value = true
}

function addAttachment() {
  const defaultItemId = itemOptions.value.length > 0 ? itemOptions.value[0].itemId : 1001
  form.attachments.push({ itemId: defaultItemId, count: 100 })
}

function parsePlayerIds(raw: string): number[] {
  return raw
    .split(/[\s,，;；]+/)
    .map((s) => Number(s.trim()))
    .filter((n) => Number.isInteger(n) && n > 0)
}

async function submitForm() {
  if (!form.title.trim() || !form.content.trim()) {
    ElMessage.warning('请填写邮件标题和正文')
    return
  }
  const playerIds = form.scope === 'roles' ? parsePlayerIds(form.playerIdsText) : []
  if (form.scope === 'roles' && playerIds.length === 0) {
    ElMessage.warning('请至少填写一个合法玩家 ID')
    return
  }
  if (form.scope === 'sectors' && form.sectorIds.length === 0) {
    ElMessage.warning('请至少选择一个目标区服')
    return
  }
  const plannedAt = form.sendNow ? 0 : form.plannedAtDate ? form.plannedAtDate.getTime() : Date.now()
  submitting.value = true
  try {
    const payload = {
      title: form.title.trim(),
      content: form.content.trim(),
      sendReason: form.sendReason.trim(),
      scope: form.scope,
      sectorIds: form.scope === 'sectors' ? form.sectorIds : [],
      playerIds,
      onlyOnline: form.onlyOnline,
      minCastleLevel: form.minCastleLevel,
      maxCastleLevel: form.maxCastleLevel,
      attachments: form.attachments,
      validityDays: form.validityDays,
      plannedAt,
      sendNow: form.sendNow
    }
    if (editingTaskId.value) {
      await mailApi.updateTask(editingTaskId.value, payload)
      ElMessage.success('邮件任务已更新')
    } else {
      await mailApi.createTask(payload)
      ElMessage.success(form.sendNow ? '邮件任务已创建并完成投递' : '定时邮件任务已创建')
    }
    dialogVisible.value = false
    await loadTasks(1)
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    submitting.value = false
  }
}

async function handleDispatchNow(row: MailTaskItem) {
  try {
    await ElMessageBox.confirm(`确认立即向目标玩家发送邮件「${row.title}」吗？`, '立即投递确认', { type: 'warning' })
    const res = await mailApi.dispatchNow(row.taskId)
    ElMessage.success(`投递完成：成功 ${res.successCount}/${res.targetCount}`)
    await loadTasks()
  } catch (err) {
    if (err !== 'cancel') {
      ElMessage.error((err as Error).message)
    }
  }
}

async function handleDelete(row: MailTaskItem) {
  try {
    await ElMessageBox.confirm(`确认删除待发送任务 #${row.taskId}「${row.title}」？`, '删除确认', { type: 'warning' })
    await mailApi.deleteTask(row.taskId)
    ElMessage.success('邮件任务已删除')
    await loadTasks()
  } catch (err) {
    if (err !== 'cancel') {
      ElMessage.error((err as Error).message)
    }
  }
}

onMounted(async () => {
  await loadMeta()
  await loadTasks(1)
})
</script>

<style scoped>
.sub-text {
  font-size: 12px;
  color: #64748b;
}

.inline-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.attachments-box {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.attachment-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.pager-row {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}
</style>
