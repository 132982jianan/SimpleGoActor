<template>
  <div class="config-center-page">
    <!-- 顶部 Nacos 风格命名空间切换条 -->
    <div class="page-card namespace-bar">
      <div class="ns-tabs">
        <span class="ns-label">命名空间</span>
        <div class="ns-pills">
          <button
            v-for="ns in namespaces"
            :key="ns.id"
            class="ns-pill"
            :class="{ active: activeNamespace === ns.id }"
            @click="switchNamespace(ns.id)"
          >
            <span class="ns-name">{{ ns.name }}</span>
            <span class="ns-count">{{ ns.configCount }}</span>
          </button>
        </div>
      </div>
      <el-button size="small" icon="Setting" @click="nsDialogVisible = true">
        管理命名空间
      </el-button>
    </div>

    <!-- 筛选与操作工具栏 -->
    <div class="page-card config-table-card">
      <div class="toolbar-row">
        <div class="filter-controls">
          <el-select
            v-model="filter.group"
            placeholder="全部分组"
            clearable
            filterable
            allow-create
            style="width: 170px"
            @change="loadItems"
          >
            <el-option v-for="grp in groupOptions" :key="grp" :label="grp" :value="grp" />
          </el-select>
          <el-input
            v-model="filter.keyword"
            placeholder="搜索 DataID / 描述"
            clearable
            style="width: 210px"
            @keyup.enter="loadItems"
            @clear="loadItems"
          />
          <el-input
            v-model="filter.tag"
            placeholder="按 Tag 筛选"
            clearable
            style="width: 130px"
            @keyup.enter="loadItems"
            @clear="loadItems"
          />
          <el-switch
            v-model="filter.includeDefault"
            active-text="显示 *_default 模板"
            @change="loadItems"
          />
          <el-button type="primary" plain icon="Search" @click="loadItems">查询</el-button>
        </div>

        <div class="action-controls">
          <el-button icon="Refresh" :loading="loading" @click="refreshAll">刷新</el-button>
          <el-button
            v-if="authStore.canWrite"
            type="primary"
            icon="Plus"
            @click="openCreateDrawer"
          >
            发布新配置
          </el-button>
          <el-button
            v-if="authStore.canWrite"
            icon="Upload"
            @click="openImportDialog"
          >
            导入 (ZIP/YML)
          </el-button>
          <el-button icon="Download" @click="handleExportZip">导出 ZIP</el-button>
          <el-button
            v-if="authStore.canWrite"
            icon="CopyDocument"
            :disabled="selectedActiveItems.length === 0"
            @click="openCloneDialog"
          >
            克隆{{ selectedActiveItems.length > 0 ? ` (${selectedActiveItems.length})` : '' }}
          </el-button>
        </div>
      </div>

      <el-table
        :data="items"
        v-loading="loading"
        border
        stripe
        size="small"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="44" :selectable="(row: CfgItemSummary) => !row.isDefaultTemplate" />

        <el-table-column label="DataID" min-width="260">
          <template #default="{ row }">
            <div class="dataid-cell">
              <span class="mono-text dataid-name">{{ row.dataId }}</span>
              <el-tag v-if="row.isDefaultTemplate" size="small" type="warning" effect="light">
                默认模板
              </el-tag>
              <el-tag v-else-if="row.syncSource === 'external'" size="small" type="warning" effect="plain">
                外部同步
              </el-tag>
              <el-tag v-if="row.hotReloadable" size="small" type="success" effect="light">
                热更新
              </el-tag>
              <el-tag v-else size="small" type="info" effect="plain">
                需重启
              </el-tag>
              <el-tag v-if="row.requireSuperAdmin" size="small" type="danger" effect="plain">
                超管
              </el-tag>
            </div>
          </template>
        </el-table-column>

        <el-table-column prop="group" label="Group" width="145" class-name="mono-text">
          <template #default="{ row }">
            <el-tag
              size="small"
              :type="row.group === 'DEFAULT_GROUP' ? 'info' : 'primary'"
              effect="plain"
              class="mono-text"
            >
              {{ row.group }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="版本 / MD5" width="150" class-name="mono-text">
          <template #default="{ row }">
            <span v-if="!row.isDefaultTemplate && row.version > 0">v{{ row.version }} · </span>
            <el-tooltip :content="`MD5: ${row.contentMd5} | Rev: ${row.etcdModRevision}`" placement="top">
              <span>{{ row.contentMd5.slice(0, 8) }}</span>
            </el-tooltip>
          </template>
        </el-table-column>

        <el-table-column label="描述与标签" min-width="220">
          <template #default="{ row }">
            <div class="desc-text">{{ row.description || '-' }}</div>
            <div v-if="row.tags && row.tags.length > 0" class="tag-list">
              <el-tag v-for="t in row.tags" :key="t" size="small" type="info" effect="plain">{{ t }}</el-tag>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="最后修改" width="175">
          <template #default="{ row }">
            <div v-if="row.updatedBy" style="font-size: 12px">
              <div>{{ row.updatedBy }}</div>
              <div style="color: #94a3b8">{{ formatTime(row.updatedAt) }}</div>
            </div>
            <span v-else style="color: #94a3b8">-</span>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="260" fixed="right">
          <template #default="{ row }">
            <template v-if="row.isDefaultTemplate">
              <el-button
                v-if="authStore.canWrite"
                type="success"
                size="small"
                plain
                @click="openPromoteDrawer(row)"
              >
                {{ row.hasActiveConfig ? '再次覆盖/覆写' : '启用为生效配置' }}
              </el-button>
              <el-button link type="primary" size="small" @click="openTemplateViewDrawer(row)">
                查看
              </el-button>
              <el-button link type="primary" size="small" @click="openListenersDrawer(row)">
                监听
              </el-button>
            </template>

            <template v-else>
              <el-button link type="primary" size="small" @click="openEditDrawer(row)">
                {{ authStore.canWrite ? '编辑' : '详情' }}
              </el-button>
              <el-button link type="primary" size="small" @click="openListenersDrawer(row)">
                监听状态
              </el-button>
              <el-button link type="primary" size="small" @click="openHistoryDrawer(row)">
                历史版本
              </el-button>
              <el-button
                v-if="authStore.isSuperAdmin"
                link
                type="danger"
                size="small"
                @click="handleDeleteItem(row)"
              >
                删除
              </el-button>
            </template>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 命名空间管理弹窗 -->
    <NamespaceDialog
      v-model:visible="nsDialogVisible"
      :namespaces="namespaces"
      :loading="nsLoading"
      @changed="refreshAll"
    />

    <!-- 新建 / 编辑 / 启用默认模板抽屉 -->
    <ConfigEditorDrawer
      v-model:visible="editorState.visible"
      :mode="editorState.mode"
      :namespace="activeNamespace"
      :group="editorState.group"
      :data-id="editorState.dataId"
      :template-data-id="editorState.templateDataId"
      @published="refreshAll"
    />

    <!-- 历史版本与 Diff 回滚抽屉 -->
    <ConfigHistoryDrawer
      v-model:visible="historyState.visible"
      :namespace="activeNamespace"
      :group="historyState.group"
      :data-id="historyState.dataId"
      @rolled-back="refreshAll"
    />

    <!-- 全集群节点监听与生效态抽屉 -->
    <ConfigListenersDrawer
      v-model:visible="listenersState.visible"
      :namespace="activeNamespace"
      :group="listenersState.group"
      :data-id="listenersState.dataId"
    />

    <!-- 批量导入弹窗 -->
    <el-dialog v-model="importDialogVisible" title="批量导入配置（ZIP / 单 YAML）" width="560px" destroy-on-close>
      <el-form :model="importForm" label-width="100px" size="small">
        <el-form-item label="目标命名空间">
          <el-input :model-value="activeNamespace" disabled class="mono-text" />
        </el-form-item>
        <el-form-item label="默认分组">
          <el-input v-model="importForm.group" placeholder="单文件或无目录 ZIP 时的目标分组" class="mono-text" />
        </el-form-item>
        <el-form-item label="冲突策略">
          <el-radio-group v-model="importForm.policy">
            <el-radio value="skip">跳过已存在 (skip)</el-radio>
            <el-radio value="overwrite">覆盖并留历史 (overwrite)</el-radio>
            <el-radio value="abort">遇重中止 (abort)</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="上传文件">
          <input ref="fileInputRef" type="file" accept=".zip,.yml,.yaml" @change="onFileSelected" />
          <div style="font-size: 12px; color: #94a3b8; margin-top: 4px">
            支持标准 ZIP（内部目录结构 <code>{group}/{dataId}</code>）或单个 <code>.yml</code> 文件
          </div>
        </el-form-item>
      </el-form>

      <div v-if="importResult" style="margin-top: 12px">
        <el-alert
          :type="importResult.failed > 0 ? 'warning' : 'success'"
          :closable="false"
          :title="`导入完成：总计 ${importResult.total}，成功 ${importResult.imported}，跳过 ${importResult.skipped}，失败 ${importResult.failed}`"
          style="margin-bottom: 8px"
        />
        <el-table :data="importResult.details" border size="small" max-height="200">
          <el-table-column prop="group" label="Group" width="120" class-name="mono-text" />
          <el-table-column prop="dataId" label="DataID" width="150" class-name="mono-text" />
          <el-table-column prop="status" label="状态" width="90" />
          <el-table-column prop="message" label="说明" show-overflow-tooltip />
        </el-table>
      </div>

      <template #footer>
        <el-button @click="importDialogVisible = false">关闭</el-button>
        <el-button type="primary" :loading="importing" @click="submitImport">开始导入</el-button>
      </template>
    </el-dialog>

    <!-- 跨命名空间克隆弹窗 -->
    <el-dialog v-model="cloneDialogVisible" title="跨命名空间批量克隆配置" width="520px" destroy-on-close>
      <el-form :model="cloneForm" label-width="100px" size="small">
        <el-form-item label="来源命名空间">
          <el-input :model-value="activeNamespace" disabled class="mono-text" />
        </el-form-item>
        <el-form-item label="目标命名空间">
          <el-select v-model="cloneForm.targetNamespace" placeholder="选择目标命名空间" style="width: 100%">
            <el-option
              v-for="ns in targetNamespaceOptions"
              :key="ns.id"
              :label="`${ns.name} (${ns.id})`"
              :value="ns.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="冲突策略">
          <el-radio-group v-model="cloneForm.policy">
            <el-radio value="skip">跳过 (skip)</el-radio>
            <el-radio value="overwrite">覆盖 (overwrite)</el-radio>
            <el-radio value="abort">中止 (abort)</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="待克隆配置">
          <div class="clone-chips">
            <el-tag
              v-for="item in selectedActiveItems"
              :key="`${item.group}/${item.dataId}`"
              size="small"
              class="mono-text"
            >
              {{ item.group }}/{{ item.dataId }}
            </el-tag>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="cloneDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="cloning" @click="submitClone">确认克隆</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import NamespaceDialog from './NamespaceDialog.vue'
import ConfigEditorDrawer, { type EditorMode } from './ConfigEditorDrawer.vue'
import ConfigHistoryDrawer from './ConfigHistoryDrawer.vue'
import ConfigListenersDrawer from './ConfigListenersDrawer.vue'
import {
  configCenterApi,
  type CfgItemSummary,
  type CfgNamespaceItem,
  type ImportCfgResult
} from '@/api/modules'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()

const namespaces = ref<CfgNamespaceItem[]>([])
const nsLoading = ref(false)
const nsDialogVisible = ref(false)
const activeNamespace = ref('public')

const items = ref<CfgItemSummary[]>([])
const loading = ref(false)
const selectedItems = ref<CfgItemSummary[]>([])

const filter = reactive({
  group: '',
  keyword: '',
  tag: '',
  includeDefault: true
})

const editorState = reactive({
  visible: false,
  mode: 'edit' as EditorMode,
  group: 'DEFAULT_GROUP',
  dataId: '',
  templateDataId: ''
})

const historyState = reactive({
  visible: false,
  group: 'DEFAULT_GROUP',
  dataId: ''
})

const listenersState = reactive({
  visible: false,
  group: 'DEFAULT_GROUP',
  dataId: ''
})

const importDialogVisible = ref(false)
const importing = ref(false)
const selectedFile = ref<File | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)
const importResult = ref<ImportCfgResult | null>(null)
const importForm = reactive({
  group: 'DEFAULT_GROUP',
  policy: 'skip' as 'abort' | 'skip' | 'overwrite'
})

const cloneDialogVisible = ref(false)
const cloning = ref(false)
const cloneForm = reactive({
  targetNamespace: '',
  policy: 'skip' as 'abort' | 'skip' | 'overwrite'
})

const groupOptions = computed(() => {
  const set = new Set<string>(['DEFAULT_GROUP'])
  for (const item of items.value) {
    set.add(item.group)
  }
  return Array.from(set)
})

const selectedActiveItems = computed(() => selectedItems.value.filter((i) => !i.isDefaultTemplate))
const targetNamespaceOptions = computed(() => namespaces.value.filter((ns) => ns.id !== activeNamespace.value))

function formatTime(ms: number) {
  return ms ? new Date(ms).toLocaleString('zh-CN', { hour12: false }) : '-'
}

async function loadNamespaces() {
  nsLoading.value = true
  try {
    namespaces.value = await configCenterApi.listNamespaces()
    if (namespaces.value.length > 0 && !namespaces.value.some((n) => n.id === activeNamespace.value)) {
      activeNamespace.value = namespaces.value[0].id
    }
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    nsLoading.value = false
  }
}

async function loadItems() {
  loading.value = true
  try {
    items.value = await configCenterApi.listItems({
      namespace: activeNamespace.value,
      group: filter.group.trim() || undefined,
      keyword: filter.keyword.trim() || undefined,
      tag: filter.tag.trim() || undefined,
      includeDefault: filter.includeDefault
    })
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

async function refreshAll() {
  await Promise.all([loadNamespaces(), loadItems()])
}

function switchNamespace(nsId: string) {
  if (activeNamespace.value === nsId) return
  activeNamespace.value = nsId
  selectedItems.value = []
  loadItems()
}

function handleSelectionChange(rows: CfgItemSummary[]) {
  selectedItems.value = rows
}

function openCreateDrawer() {
  editorState.mode = 'create'
  editorState.group = filter.group.trim() || 'DEFAULT_GROUP'
  editorState.dataId = ''
  editorState.templateDataId = ''
  editorState.visible = true
}

function openEditDrawer(row: CfgItemSummary) {
  editorState.mode = 'edit'
  editorState.group = row.group
  editorState.dataId = row.dataId
  editorState.templateDataId = ''
  editorState.visible = true
}

function openPromoteDrawer(row: CfgItemSummary) {
  editorState.mode = 'promote'
  editorState.group = row.group
  editorState.dataId = row.dataId
  editorState.templateDataId = row.dataId
  editorState.visible = true
}

function openTemplateViewDrawer(row: CfgItemSummary) {
  editorState.mode = 'view-template'
  editorState.group = row.group
  editorState.dataId = row.dataId
  editorState.templateDataId = ''
  editorState.visible = true
}

function openHistoryDrawer(row: CfgItemSummary) {
  historyState.group = row.group
  historyState.dataId = row.dataId
  historyState.visible = true
}

function openListenersDrawer(row: CfgItemSummary) {
  listenersState.group = row.group
  listenersState.dataId = row.dataId
  listenersState.visible = true
}

async function handleDeleteItem(row: CfgItemSummary) {
  try {
    await ElMessageBox.confirm(
      `确定要删除配置 ${row.namespace}/${row.group}/${row.dataId} 吗？\n\n删前正文会自动留存于历史快照表，支持误删一键恢复；若是单服覆写配置，对应节点将自动回落至 DEFAULT_GROUP。`,
      '删除配置确认',
      { type: 'warning', confirmButtonText: '确认删除', cancelButtonText: '取消' }
    )
  } catch {
    return
  }

  try {
    await configCenterApi.deleteItem({
      namespace: row.namespace,
      group: row.group,
      dataId: row.dataId,
      remark: '控制台删除'
    })
    ElMessage.success('配置已删除（删前快照已留存）')
    await refreshAll()
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}

async function handleExportZip() {
  try {
    const dataIds =
      selectedActiveItems.value.length > 0
        ? selectedActiveItems.value.map((i) => `${i.group}/${i.dataId}`).join(',')
        : undefined
    const { blob, fileName } = await configCenterApi.exportZip({
      namespace: activeNamespace.value,
      group: filter.group.trim() || undefined,
      dataIds
    })
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = fileName
    document.body.appendChild(link)
    link.click()
    link.remove()
    window.URL.revokeObjectURL(url)
    ElMessage.success(`已导出 ${fileName}`)
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}

function openImportDialog() {
  selectedFile.value = null
  importResult.value = null
  importForm.group = filter.group.trim() || 'DEFAULT_GROUP'
  importForm.policy = 'skip'
  importDialogVisible.value = true
}

function onFileSelected(event: Event) {
  const input = event.target as HTMLInputElement
  selectedFile.value = input.files?.[0] || null
}

async function submitImport() {
  if (!selectedFile.value) {
    ElMessage.warning('请先选择 .zip 或 .yml 文件')
    return
  }
  importing.value = true
  try {
    const formData = new FormData()
    formData.append('namespace', activeNamespace.value)
    formData.append('group', importForm.group.trim() || 'DEFAULT_GROUP')
    formData.append('policy', importForm.policy)
    formData.append('file', selectedFile.value)
    importResult.value = await configCenterApi.importFile(formData)
    ElMessage.success(`导入完成：成功 ${importResult.value.imported} 条`)
    await refreshAll()
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    importing.value = false
  }
}

function openCloneDialog() {
  if (targetNamespaceOptions.value.length === 0) {
    ElMessage.warning('请先点击右上角「管理命名空间」创建一个目标命名空间')
    return
  }
  cloneForm.targetNamespace = targetNamespaceOptions.value[0].id
  cloneForm.policy = 'skip'
  cloneDialogVisible.value = true
}

async function submitClone() {
  if (!cloneForm.targetNamespace) {
    ElMessage.warning('请选择目标命名空间')
    return
  }
  cloning.value = true
  try {
    const res = await configCenterApi.clone({
      sourceNamespace: activeNamespace.value,
      targetNamespace: cloneForm.targetNamespace,
      policy: cloneForm.policy,
      items: selectedActiveItems.value.map((i) => ({
        group: i.group,
        dataId: i.dataId
      }))
    })
    ElMessage.success(`克隆完成：成功 ${res.imported} 条，跳过 ${res.skipped} 条，失败 ${res.failed} 条`)
    cloneDialogVisible.value = false
    await refreshAll()
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    cloning.value = false
  }
}

onMounted(() => {
  refreshAll()
})
</script>

<style scoped>
.config-center-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.namespace-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 16px;
}

.ns-tabs {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.ns-label {
  font-size: 13px;
  font-weight: 600;
  color: #475569;
}

.ns-pills {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.ns-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 12px;
  border-radius: 999px;
  border: 1px solid #cbd5e1;
  background: #f8fafc;
  color: #334155;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.ns-pill:hover {
  border-color: #38bdf8;
  color: #0284c7;
}

.ns-pill.active {
  border-color: #0284c7;
  background: #e0f2fe;
  color: #0369a1;
  font-weight: 600;
}

.ns-count {
  padding: 0 6px;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.08);
  font-size: 11px;
}

.config-table-card {
  padding: 14px 16px;
}

.toolbar-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 12px;
}

.filter-controls,
.action-controls {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.dataid-cell {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.dataid-name {
  font-weight: 600;
  color: #0f172a;
}

.desc-text {
  font-size: 12px;
  color: #475569;
  line-height: 1.4;
}

.tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 4px;
}

.clone-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
</style>
