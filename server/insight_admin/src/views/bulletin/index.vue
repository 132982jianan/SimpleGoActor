<template>
  <div class="page-card">
    <el-tabs v-model="activeTypeTab" @tab-change="loadBulletins(1)">
      <el-tab-pane label="登录公告" name="1" />
      <el-tab-pane label="滚屏公告" name="2" />
      <el-tab-pane label="全部公告" name="0" />
    </el-tabs>

    <div class="page-toolbar">
      <el-select v-model="filter.status" placeholder="公告状态" style="width: 130px" clearable @change="loadBulletins(1)">
        <el-option value="pending" label="待生效" />
        <el-option value="active" label="生效中" />
        <el-option value="offline" label="已下线" />
      </el-select>
      <el-input
        v-model="filter.keyword"
        placeholder="搜索标题或正文内容"
        style="width: 240px"
        clearable
        @keyup.enter="loadBulletins(1)"
      />
      <el-button type="primary" icon="Search" :loading="loading" @click="loadBulletins(1)">查询</el-button>
      <el-button v-if="authStore.canWrite" type="success" icon="Plus" @click="openCreateDialog">发布公告</el-button>
    </div>

    <el-table :data="pageData.items" v-loading="loading" border stripe size="small">
      <el-table-column prop="bulletinId" label="ID" width="90" />
      <el-table-column label="类型" width="95">
        <template #default="{ row }">
          <el-tag :type="row.type === 1 ? 'primary' : 'warning'" size="small">
            {{ row.type === 1 ? '登录公告' : '滚屏公告' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="weight" label="权重" width="70" />
      <el-table-column prop="title" label="标题" width="160" show-overflow-tooltip>
        <template #default="{ row }">{{ row.title || '-' }}</template>
      </el-table-column>
      <el-table-column prop="content" label="正文内容" min-width="220" show-overflow-tooltip />
      <el-table-column label="目标区服" width="120">
        <template #default="{ row }">
          <span v-if="!row.sectorIds.length">全服</span>
          <span v-else>{{ row.sectorIds.map((id: number) => `S${id}`).join(', ') }}</span>
        </template>
      </el-table-column>
      <el-table-column label="生效时间窗" width="170">
        <template #default="{ row }">
          <div class="time-line">起: {{ formatTime(row.beginTime) }}</div>
          <div class="time-line">止: {{ formatTime(row.endTime) }}</div>
        </template>
      </el-table-column>
      <el-table-column label="滚屏配置" width="140">
        <template #default="{ row }">
          <template v-if="row.type === 2">
            <div class="time-line">每 {{ row.duration }} 分钟</div>
            <div class="time-line">{{ formatPosition(row.position) }}</div>
          </template>
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="85">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="lastOperator" label="操作人" width="85" />
      <el-table-column v-if="authStore.canWrite" label="操作" width="210" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" size="small" @click="openEditDialog(row)">编辑</el-button>
          <el-button
            v-if="row.type === 2"
            link
            type="success"
            size="small"
            @click="handleBroadcast(row)"
          >
            立即播报
          </el-button>
          <el-button
            v-if="row.status !== 'offline'"
            link
            type="warning"
            size="small"
            @click="handleOffline(row)"
          >
            下线
          </el-button>
          <el-button link type="danger" size="small" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pager-row">
      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="pageData.total"
        layout="total, prev, pager, next"
        @current-change="(p: number) => loadBulletins(p)"
      />
    </div>

    <el-dialog v-model="dialogVisible" :title="editingId ? `编辑公告 #${editingId}` : '发布新公告'" width="620px" destroy-on-close>
      <el-form :model="form" label-width="105px">
        <el-form-item label="公告类型" required>
          <el-radio-group v-model="form.type">
            <el-radio :value="1">登录公告（Portal 登录弹窗）</el-radio>
            <el-radio :value="2">滚屏公告（游戏内定时播报）</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="form.type === 1 ? '公告标题' : '标题(可选)'" :required="form.type === 1">
          <el-input v-model="form.title" maxlength="80" placeholder="请输入公告标题" />
        </el-form-item>
        <el-form-item label="公告正文" required>
          <el-input v-model="form.content" type="textarea" :rows="4" placeholder="请输入公告正文内容" />
        </el-form-item>
        <el-form-item label="排序权重">
          <el-input-number v-model="form.weight" :min="0" :max="9999" />
        </el-form-item>
        <el-form-item label="目标区服">
          <el-select v-model="form.sectorIds" multiple placeholder="留空表示全服生效" style="width: 100%">
            <el-option v-for="s in sectors" :key="s.sectorId" :value="s.sectorId" :label="`S${s.sectorId} · ${s.name}`" />
          </el-select>
        </el-form-item>
        <el-form-item label="生效时间窗" required>
          <el-date-picker
            v-model="form.timeRange"
            type="datetimerange"
            range-separator="至"
            start-placeholder="上线时间"
            end-placeholder="下线时间"
            style="width: 100%"
          />
        </el-form-item>
        <template v-if="form.type === 2">
          <el-form-item label="播报间隔(分)" required>
            <el-input-number v-model="form.duration" :min="1" :max="1440" />
          </el-form-item>
          <el-form-item label="显示区域" required>
            <el-checkbox-group v-model="form.position">
              <el-checkbox :value="1">跑马灯</el-checkbox>
              <el-checkbox :value="2">聊天框</el-checkbox>
            </el-checkbox-group>
          </el-form-item>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitForm">确认提交</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { bulletinApi, sectorApi, type BulletinItem, type BulletinPage, type SectorAdminItem } from '@/api/modules'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const activeTypeTab = ref('1')
const loading = ref(false)
const submitting = ref(false)
const page = ref(1)
const pageSize = ref(20)
const filter = reactive({ status: '', keyword: '' })
const pageData = ref<BulletinPage>({ total: 0, page: 1, pageSize: 20, items: [] })
const sectors = ref<SectorAdminItem[]>([])

const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const form = reactive({
  type: 1 as 1 | 2,
  title: '',
  content: '',
  weight: 10,
  sectorIds: [] as number[],
  timeRange: [new Date(), new Date(Date.now() + 24 * 3600 * 1000)] as [Date, Date],
  duration: 10,
  position: [1, 2] as number[]
})

function formatTime(ms: number) {
  return ms ? new Date(ms).toLocaleString('zh-CN', { hour12: false }) : '-'
}

function formatPosition(pos: number[]) {
  if (!pos?.length) return '-'
  return pos.map((p) => (p === 1 ? '跑马灯' : '聊天框')).join(' + ')
}

function statusLabel(status: string) {
  if (status === 'pending') return '待生效'
  if (status === 'active') return '生效中'
  return '已下线'
}

function statusTagType(status: string) {
  if (status === 'pending') return 'warning'
  if (status === 'active') return 'success'
  return 'info'
}

async function loadBulletins(targetPage = page.value) {
  page.value = targetPage
  loading.value = true
  try {
    pageData.value = await bulletinApi.list({
      type: Number(activeTypeTab.value) || undefined,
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
  editingId.value = null
  const defaultType = Number(activeTypeTab.value) === 2 ? 2 : 1
  form.type = defaultType
  form.title = ''
  form.content = ''
  form.weight = 10
  form.sectorIds = []
  form.timeRange = [new Date(), new Date(Date.now() + 24 * 3600 * 1000)]
  form.duration = 10
  form.position = [1, 2]
  dialogVisible.value = true
}

function openEditDialog(row: BulletinItem) {
  editingId.value = row.bulletinId
  form.type = row.type
  form.title = row.title
  form.content = row.content
  form.weight = row.weight
  form.sectorIds = [...row.sectorIds]
  form.timeRange = [new Date(row.beginTime), new Date(row.endTime)]
  form.duration = row.duration || 10
  form.position = row.position?.length ? [...row.position] : [1, 2]
  dialogVisible.value = true
}

async function submitForm() {
  if (!form.timeRange || form.timeRange.length !== 2) {
    ElMessage.warning('请选择完整的上线和下线时间')
    return
  }
  submitting.value = true
  try {
    const payload = {
      type: form.type,
      title: form.title.trim(),
      content: form.content.trim(),
      weight: form.weight,
      sectorIds: form.sectorIds,
      beginTime: form.timeRange[0].getTime(),
      endTime: form.timeRange[1].getTime(),
      duration: form.type === 2 ? form.duration : 0,
      position: form.type === 2 ? form.position : []
    }
    if (editingId.value) {
      await bulletinApi.update(editingId.value, payload)
      ElMessage.success('公告已更新')
    } else {
      await bulletinApi.create(payload)
      ElMessage.success('公告已发布')
    }
    dialogVisible.value = false
    await loadBulletins(1)
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    submitting.value = false
  }
}

async function handleBroadcast(row: BulletinItem) {
  try {
    const res = await bulletinApi.broadcast(row.bulletinId)
    ElMessage.success(`已向 ${res.targetServers} 个在线游戏服推送播报`)
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}

async function handleOffline(row: BulletinItem) {
  try {
    await ElMessageBox.confirm(`确认立即下线公告 #${row.bulletinId}？`, '下线确认', { type: 'warning' })
    await bulletinApi.offline(row.bulletinId)
    ElMessage.success('公告已下线')
    await loadBulletins()
  } catch (err) {
    if (err !== 'cancel') {
      ElMessage.error((err as Error).message)
    }
  }
}

async function handleDelete(row: BulletinItem) {
  try {
    await ElMessageBox.confirm(`确认永久删除公告 #${row.bulletinId}？`, '删除确认', { type: 'warning' })
    await bulletinApi.remove(row.bulletinId)
    ElMessage.success('公告已删除')
    await loadBulletins()
  } catch (err) {
    if (err !== 'cancel') {
      ElMessage.error((err as Error).message)
    }
  }
}

onMounted(async () => {
  try {
    sectors.value = await sectorApi.list()
  } catch {
    // 忽略区服下拉加载失败
  }
  await loadBulletins(1)
})
</script>

<style scoped>
.time-line {
  font-size: 12px;
  line-height: 1.4;
}

.pager-row {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}
</style>
