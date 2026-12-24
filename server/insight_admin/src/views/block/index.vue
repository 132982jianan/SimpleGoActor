<template>
  <div class="page-card">
    <el-tabs v-model="activeTab" @tab-change="handleTabChange">
      <!-- Tab 1: 生效中封禁 -->
      <el-tab-pane label="生效中封禁" name="active">
        <div class="page-toolbar">
          <el-select v-model="blockFilter.targetType" placeholder="目标类型" style="width: 125px" clearable @change="loadBlocks(1)">
            <el-option value="account" label="账号" />
            <el-option value="role" label="角色" />
            <el-option value="ip" label="IP" />
          </el-select>
          <el-select v-model="blockFilter.blockType" placeholder="封禁动作" style="width: 125px" clearable @change="loadBlocks(1)">
            <el-option value="login" label="封号禁登" />
            <el-option value="chat" label="禁言" />
          </el-select>
          <el-input
            v-model="blockFilter.keyword"
            placeholder="搜索账号 / 角色ID / 昵称 / IP / 原因"
            style="width: 260px"
            clearable
            @keyup.enter="loadBlocks(1)"
          />
          <el-button type="primary" icon="Search" :loading="blockLoading" @click="loadBlocks(1)">查询</el-button>
          <el-button v-if="authStore.canWrite" type="danger" icon="Lock" @click="openCreateBlockDialog">新增封禁</el-button>
        </div>

        <el-table :data="activeBlocks.items" v-loading="blockLoading" border stripe size="small">
          <el-table-column prop="blockId" label="ID" width="90" />
          <el-table-column label="维度" width="80">
            <template #default="{ row }">
              <el-tag size="small" type="info">{{ targetTypeLabel(row.targetType) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="targetValue" label="封禁目标" width="150" class-name="mono-text" />
          <el-table-column label="关联账号 / 角色" min-width="160">
            <template #default="{ row }">
              <span>{{ row.account || '-' }}</span>
              <span v-if="row.nickname" class="sub-text"> ({{ row.nickname }})</span>
            </template>
          </el-table-column>
          <el-table-column label="封禁类型" width="95">
            <template #default="{ row }">
              <el-tag :type="row.blockType === 'login' ? 'danger' : 'warning'" size="small">
                {{ row.blockType === 'login' ? '封号禁登' : '禁言' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="有效期" width="170">
            <template #default="{ row }">
              <el-tag v-if="row.permanent" type="danger" size="small">永久</el-tag>
              <span v-else>{{ formatTime(row.endTime) }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="reason" label="原因" min-width="160" show-overflow-tooltip />
          <el-table-column prop="operator" label="操作人" width="90" />
          <el-table-column label="生效时间" width="165">
            <template #default="{ row }">{{ formatTime(row.startTime) }}</template>
          </el-table-column>
          <el-table-column v-if="authStore.canWrite" label="操作" width="90" fixed="right">
            <template #default="{ row }">
              <el-button link type="success" size="small" @click="handleRemoveBlock(row)">解封</el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="pager-row">
          <el-pagination
            v-model:current-page="blockPage"
            :page-size="20"
            :total="activeBlocks.total"
            layout="total, prev, pager, next"
            @current-change="(p: number) => loadBlocks(p)"
          />
        </div>
      </el-tab-pane>

      <!-- Tab 2: 封禁与解封历史日志 -->
      <el-tab-pane label="封禁历史日志" name="logs">
        <div class="page-toolbar">
          <el-select v-model="logFilter.targetType" placeholder="目标类型" style="width: 125px" clearable @change="loadBlockLogs(1)">
            <el-option value="account" label="账号" />
            <el-option value="role" label="角色" />
            <el-option value="ip" label="IP" />
          </el-select>
          <el-select v-model="logFilter.blockType" placeholder="封禁动作" style="width: 125px" clearable @change="loadBlockLogs(1)">
            <el-option value="login" label="封号禁登" />
            <el-option value="chat" label="禁言" />
          </el-select>
          <el-input
            v-model="logFilter.keyword"
            placeholder="搜索账号 / 角色ID / IP / 原因"
            style="width: 260px"
            clearable
            @keyup.enter="loadBlockLogs(1)"
          />
          <el-button type="primary" icon="Search" :loading="logLoading" @click="loadBlockLogs(1)">查询</el-button>
        </div>

        <el-table :data="blockLogs.items" v-loading="logLoading" border stripe size="small">
          <el-table-column prop="blockId" label="ID" width="90" />
          <el-table-column label="目标" width="170" class-name="mono-text">
            <template #default="{ row }">{{ targetTypeLabel(row.targetType) }}: {{ row.targetValue }}</template>
          </el-table-column>
          <el-table-column label="类型" width="90">
            <template #default="{ row }">
              <el-tag :type="row.blockType === 'login' ? 'danger' : 'warning'" size="small">
                {{ row.blockType === 'login' ? '封号' : '禁言' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="95">
            <template #default="{ row }">
              <el-tag v-if="row.active" type="danger" size="small">生效中</el-tag>
              <el-tag v-else-if="row.removed" type="success" size="small">已解除</el-tag>
              <el-tag v-else type="info" size="small">已过期</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="reason" label="封禁原因" min-width="150" show-overflow-tooltip />
          <el-table-column prop="operator" label="封禁人" width="85" />
          <el-table-column label="封禁时间" width="160">
            <template #default="{ row }">{{ formatTime(row.startTime) }}</template>
          </el-table-column>
          <el-table-column prop="removedBy" label="解封人" width="85">
            <template #default="{ row }">{{ row.removedBy || '-' }}</template>
          </el-table-column>
          <el-table-column prop="removeReason" label="解封/覆盖说明" min-width="150" show-overflow-tooltip>
            <template #default="{ row }">{{ row.removeReason || '-' }}</template>
          </el-table-column>
        </el-table>

        <div class="pager-row">
          <el-pagination
            v-model:current-page="logPage"
            :page-size="20"
            :total="blockLogs.total"
            layout="total, prev, pager, next"
            @current-change="(p: number) => loadBlockLogs(p)"
          />
        </div>
      </el-tab-pane>

      <!-- Tab 3: 维护期白名单 -->
      <el-tab-pane label="维护期白名单" name="whitelist">
        <div class="page-toolbar">
          <el-select v-model="whiteFilter.targetType" placeholder="白名单维度" style="width: 130px" clearable @change="loadWhitelist(1)">
            <el-option value="account" label="账号" />
            <el-option value="ip" label="IP" />
          </el-select>
          <el-input
            v-model="whiteFilter.keyword"
            placeholder="搜索账号 / IP / 备注"
            style="width: 240px"
            clearable
            @keyup.enter="loadWhitelist(1)"
          />
          <el-checkbox v-model="whiteFilter.onlyEffective" @change="loadWhitelist(1)">仅看当前生效</el-checkbox>
          <el-button type="primary" icon="Search" :loading="whiteLoading" @click="loadWhitelist(1)">查询</el-button>
          <el-button v-if="authStore.canWrite" type="success" icon="Plus" @click="openCreateWhiteDialog">新增白名单</el-button>
        </div>

        <el-table :data="whitelistPageData.items" v-loading="whiteLoading" border stripe size="small">
          <el-table-column prop="whitelistId" label="ID" width="90" />
          <el-table-column label="维度" width="80">
            <template #default="{ row }">
              <el-tag size="small">{{ row.targetType === 'account' ? '账号' : 'IP' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="targetValue" label="目标值" width="160" class-name="mono-text" />
          <el-table-column label="旗下角色" min-width="200">
            <template #default="{ row }">
              <span v-if="!row.roles.length" class="sub-text">-</span>
              <el-tag
                v-for="r in row.roles"
                :key="r.playerId"
                size="small"
                type="info"
                style="margin: 2px 4px 2px 0"
              >
                S{{ r.homeSectorId }} · {{ r.nickname }} (#{{ r.playerId }}, Lv.{{ r.castleLevel }})
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="remark" label="备注" min-width="140" show-overflow-tooltip />
          <el-table-column label="状态" width="95">
            <template #default="{ row }">
              <el-tag v-if="row.effective" type="success" size="small">生效中</el-tag>
              <el-tag v-else-if="!row.enabled" type="info" size="small">已停用</el-tag>
              <el-tag v-else type="warning" size="small">已过期</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="有效期" width="165">
            <template #default="{ row }">{{ row.expireAt ? formatTime(row.expireAt) : '永久有效' }}</template>
          </el-table-column>
          <el-table-column prop="operator" label="操作人" width="85" />
          <el-table-column v-if="authStore.canWrite" label="操作" width="130" fixed="right">
            <template #default="{ row }">
              <el-button link type="primary" size="small" @click="openEditWhiteDialog(row)">编辑</el-button>
              <el-button link type="danger" size="small" @click="handleDeleteWhite(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="pager-row">
          <el-pagination
            v-model:current-page="whitePage"
            :page-size="20"
            :total="whitelistPageData.total"
            layout="total, prev, pager, next"
            @current-change="(p: number) => loadWhitelist(p)"
          />
        </div>
      </el-tab-pane>
    </el-tabs>

    <!-- 新增封禁弹窗 -->
    <el-dialog v-model="blockDialogVisible" title="新增封号 / 禁言" width="520px" destroy-on-close>
      <el-form :model="blockForm" label-width="95px">
        <el-form-item label="封禁维度" required>
          <el-radio-group v-model="blockForm.targetType">
            <el-radio value="account">账号</el-radio>
            <el-radio value="role">角色 ID</el-radio>
            <el-radio value="ip">IP 地址</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="目标标识" required>
          <el-input
            v-model="blockForm.targetValue"
            :placeholder="blockForm.targetType === 'role' ? '请输入玩家数字 ID，如 10001' : blockForm.targetType === 'ip' ? '例如 192.168.1.10' : '请输入账号名，如 alice'"
          />
        </el-form-item>
        <el-form-item label="封禁类型" required>
          <el-radio-group v-model="blockForm.blockType">
            <el-radio value="login">封号禁登（在线自动踢下线）</el-radio>
            <el-radio value="chat" :disabled="blockForm.targetType === 'ip'">禁言（禁止聊天）</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="封禁时长">
          <div class="duration-row">
            <el-input-number v-model="blockForm.durationMinute" :min="0" :max="52560000" style="width: 160px" />
            <span class="sub-text">分钟（0 = 永久）</span>
          </div>
          <div class="quick-btns">
            <el-button size="small" @click="blockForm.durationMinute = 60">1小时</el-button>
            <el-button size="small" @click="blockForm.durationMinute = 1440">1天</el-button>
            <el-button size="small" @click="blockForm.durationMinute = 10080">7天</el-button>
            <el-button size="small" @click="blockForm.durationMinute = 43200">30天</el-button>
            <el-button size="small" type="danger" plain @click="blockForm.durationMinute = 0">永久</el-button>
          </div>
        </el-form-item>
        <el-form-item label="封禁原因">
          <el-input v-model="blockForm.reason" type="textarea" :rows="2" placeholder="填写封禁原因（封号时将提示给客户端）" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="blockDialogVisible = false">取消</el-button>
        <el-button type="danger" :loading="blockSubmitting" @click="submitCreateBlock">确认执行封禁</el-button>
      </template>
    </el-dialog>

    <!-- 新增/编辑白名单弹窗 -->
    <el-dialog v-model="whiteDialogVisible" :title="editingWhiteId ? `编辑白名单 #${editingWhiteId}` : '新增维护期白名单'" width="560px" destroy-on-close>
      <el-form :model="whiteForm" label-width="95px">
        <template v-if="!editingWhiteId">
          <el-form-item label="白名单维度" required>
            <el-radio-group v-model="whiteForm.targetType">
              <el-radio value="account">账号</el-radio>
              <el-radio value="ip">IP 地址</el-radio>
            </el-radio-group>
          </el-form-item>
          <el-form-item v-if="whiteForm.targetType === 'account'" label="账号反查">
            <div class="resolve-row">
              <el-select v-model="resolveMode" style="width: 105px">
                <el-option value="account" label="按账号名" />
                <el-option value="role" label="按角色ID" />
              </el-select>
              <el-input v-model="resolveInput" placeholder="输入账号名或角色 ID 反查真实账号" style="flex: 1" />
              <el-button type="primary" plain :loading="resolving" @click="handleResolveAccount">校验反查</el-button>
            </div>
            <div v-if="resolvedInfo" class="resolve-preview">
              已命中账号 <strong>{{ resolvedInfo.account }}</strong>，角色数：{{ resolvedInfo.roles.length }}
            </div>
          </el-form-item>
          <el-form-item label="目标值" required>
            <el-input
              v-model="whiteForm.targetValue"
              :placeholder="whiteForm.targetType === 'account' ? '请输入真实账号名（可用上方反查回填）' : '请输入放行 IP 地址'"
            />
          </el-form-item>
        </template>
        <el-form-item label="是否启用">
          <el-switch v-model="whiteForm.enabled" active-text="启用" inactive-text="停用" />
        </el-form-item>
        <el-form-item label="过期时间">
          <el-date-picker
            v-model="whiteForm.expireAtDate"
            type="datetime"
            clearable
            placeholder="留空表示永久有效"
            style="width: 240px"
          />
        </el-form-item>
        <el-form-item label="备注说明">
          <el-input v-model="whiteForm.remark" placeholder="例如：测试同学/QA 验收账号" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="whiteDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="whiteSubmitting" @click="submitWhitelist">确认保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  blockApi,
  whitelistApi,
  type BlockItem,
  type BlockPage,
  type WhitelistItem,
  type WhitelistPage,
  type WhitelistResolveResult
} from '@/api/modules'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const activeTab = ref('active')

// 生效中封禁
const blockLoading = ref(false)
const blockPage = ref(1)
const blockFilter = reactive({ targetType: '', blockType: '', keyword: '' })
const activeBlocks = ref<BlockPage>({ total: 0, page: 1, pageSize: 20, items: [] })

// 历史封禁日志
const logLoading = ref(false)
const logPage = ref(1)
const logFilter = reactive({ targetType: '', blockType: '', keyword: '' })
const blockLogs = ref<BlockPage>({ total: 0, page: 1, pageSize: 20, items: [] })

// 白名单
const whiteLoading = ref(false)
const whitePage = ref(1)
const whiteFilter = reactive({ targetType: '', keyword: '', onlyEffective: false })
const whitelistPageData = ref<WhitelistPage>({ total: 0, page: 1, pageSize: 20, items: [] })

// 新增封禁弹窗
const blockDialogVisible = ref(false)
const blockSubmitting = ref(false)
const blockForm = reactive({
  targetType: 'account' as 'account' | 'role' | 'ip',
  targetValue: '',
  blockType: 'login' as 'login' | 'chat',
  durationMinute: 1440,
  reason: ''
})

watch(
  () => blockForm.targetType,
  (val) => {
    if (val === 'ip') {
      blockForm.blockType = 'login'
    }
  }
)

// 白名单弹窗
const whiteDialogVisible = ref(false)
const editingWhiteId = ref<number | null>(null)
const whiteSubmitting = ref(false)
const resolveMode = ref<'account' | 'role'>('account')
const resolveInput = ref('')
const resolving = ref(false)
const resolvedInfo = ref<WhitelistResolveResult | null>(null)
const whiteForm = reactive({
  targetType: 'account' as 'account' | 'ip',
  targetValue: '',
  remark: '',
  enabled: true,
  expireAtDate: null as Date | null
})

function formatTime(ms: number) {
  return ms ? new Date(ms).toLocaleString('zh-CN', { hour12: false }) : '-'
}

function targetTypeLabel(targetType: string) {
  if (targetType === 'role') return '角色'
  if (targetType === 'ip') return 'IP'
  return '账号'
}

function handleTabChange() {
  if (activeTab.value === 'active') loadBlocks(1)
  else if (activeTab.value === 'logs') loadBlockLogs(1)
  else loadWhitelist(1)
}

async function loadBlocks(targetPage = blockPage.value) {
  blockPage.value = targetPage
  blockLoading.value = true
  try {
    activeBlocks.value = await blockApi.listActive({
      targetType: blockFilter.targetType || undefined,
      blockType: blockFilter.blockType || undefined,
      keyword: blockFilter.keyword.trim() || undefined,
      page: blockPage.value,
      pageSize: 20
    })
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    blockLoading.value = false
  }
}

async function loadBlockLogs(targetPage = logPage.value) {
  logPage.value = targetPage
  logLoading.value = true
  try {
    blockLogs.value = await blockApi.listLogs({
      targetType: logFilter.targetType || undefined,
      blockType: logFilter.blockType || undefined,
      keyword: logFilter.keyword.trim() || undefined,
      page: logPage.value,
      pageSize: 20
    })
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    logLoading.value = false
  }
}

async function loadWhitelist(targetPage = whitePage.value) {
  whitePage.value = targetPage
  whiteLoading.value = true
  try {
    whitelistPageData.value = await whitelistApi.list({
      targetType: whiteFilter.targetType || undefined,
      keyword: whiteFilter.keyword.trim() || undefined,
      onlyEffective: whiteFilter.onlyEffective || undefined,
      page: whitePage.value,
      pageSize: 20
    })
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    whiteLoading.value = false
  }
}

function openCreateBlockDialog() {
  blockForm.targetType = 'account'
  blockForm.targetValue = ''
  blockForm.blockType = 'login'
  blockForm.durationMinute = 1440
  blockForm.reason = ''
  blockDialogVisible.value = true
}

async function submitCreateBlock() {
  if (!blockForm.targetValue.trim()) {
    ElMessage.warning('请填写封禁目标标识')
    return
  }
  blockSubmitting.value = true
  try {
    await blockApi.create({
      targetType: blockForm.targetType,
      targetValue: blockForm.targetValue.trim(),
      blockType: blockForm.blockType,
      durationMinute: blockForm.durationMinute,
      reason: blockForm.reason.trim()
    })
    ElMessage.success('封禁已生效')
    blockDialogVisible.value = false
    await loadBlocks(1)
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    blockSubmitting.value = false
  }
}

async function handleRemoveBlock(row: BlockItem) {
  try {
    const { value } = await ElMessageBox.prompt(`解除对 ${row.targetValue} 的封禁，可填写解封原因：`, '解封确认', {
      inputPlaceholder: '例如：误封解除',
      confirmButtonText: '确认解封',
      cancelButtonText: '取消'
    })
    await blockApi.remove(row.blockId, value || '')
    ElMessage.success('已解除封禁')
    await loadBlocks()
  } catch (err) {
    if (err !== 'cancel') {
      ElMessage.error((err as Error).message)
    }
  }
}

function openCreateWhiteDialog() {
  editingWhiteId.value = null
  whiteForm.targetType = 'account'
  whiteForm.targetValue = ''
  whiteForm.remark = ''
  whiteForm.enabled = true
  whiteForm.expireAtDate = null
  resolveMode.value = 'account'
  resolveInput.value = ''
  resolvedInfo.value = null
  whiteDialogVisible.value = true
}

function openEditWhiteDialog(row: WhitelistItem) {
  editingWhiteId.value = row.whitelistId
  whiteForm.targetType = row.targetType
  whiteForm.targetValue = row.targetValue
  whiteForm.remark = row.remark
  whiteForm.enabled = row.enabled
  whiteForm.expireAtDate = row.expireAt ? new Date(row.expireAt) : null
  whiteDialogVisible.value = true
}

async function handleResolveAccount() {
  if (!resolveInput.value.trim()) {
    ElMessage.warning('请输入要查询的账号名或角色 ID')
    return
  }
  resolving.value = true
  try {
    const result = await whitelistApi.resolve(resolveMode.value, resolveInput.value.trim())
    resolvedInfo.value = result
    whiteForm.targetValue = result.account
    ElMessage.success(`已定位账号：${result.account}`)
  } catch (err) {
    resolvedInfo.value = null
    ElMessage.error((err as Error).message)
  } finally {
    resolving.value = false
  }
}

async function submitWhitelist() {
  whiteSubmitting.value = true
  try {
    const expireAt = whiteForm.expireAtDate ? whiteForm.expireAtDate.getTime() : 0
    if (editingWhiteId.value) {
      await whitelistApi.update(editingWhiteId.value, {
        remark: whiteForm.remark.trim(),
        enabled: whiteForm.enabled,
        expireAt
      })
      ElMessage.success('白名单已更新')
    } else {
      if (!whiteForm.targetValue.trim()) {
        ElMessage.warning('请填写白名单目标值')
        whiteSubmitting.value = false
        return
      }
      await whitelistApi.create({
        targetType: whiteForm.targetType,
        targetValue: whiteForm.targetValue.trim(),
        remark: whiteForm.remark.trim(),
        enabled: whiteForm.enabled,
        expireAt
      })
      ElMessage.success('白名单已添加')
    }
    whiteDialogVisible.value = false
    await loadWhitelist(1)
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    whiteSubmitting.value = false
  }
}

async function handleDeleteWhite(row: WhitelistItem) {
  try {
    await ElMessageBox.confirm(`确认删除白名单 ${row.targetType}:${row.targetValue}？`, '删除确认', { type: 'warning' })
    await whitelistApi.remove(row.whitelistId)
    ElMessage.success('白名单已删除')
    await loadWhitelist()
  } catch (err) {
    if (err !== 'cancel') {
      ElMessage.error((err as Error).message)
    }
  }
}

onMounted(() => loadBlocks(1))
</script>

<style scoped>
.sub-text {
  font-size: 12px;
  color: #64748b;
}

.duration-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.quick-btns {
  margin-top: 8px;
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.resolve-row {
  width: 100%;
  display: flex;
  gap: 8px;
}

.resolve-preview {
  margin-top: 6px;
  font-size: 12px;
  color: #059669;
}

.pager-row {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}
</style>
