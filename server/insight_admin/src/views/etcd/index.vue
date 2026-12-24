<template>
  <div class="etcd-workbench">
    <div class="page-card etcd-topbar">
      <div class="topbar-row">
        <div class="endpoint-box">
          <span class="label">Etcd 端点</span>
          <el-input
            v-model="endpointInput"
            placeholder="留空默认直连集群 etcd"
            style="width: 240px"
            clearable
            @keyup.enter="switchEndpoint"
          >
            <template #prefix>
              <el-icon><Connection /></el-icon>
            </template>
          </el-input>
          <el-button type="primary" plain @click="switchEndpoint">连接</el-button>
          <el-button v-if="activeEndpoint && !status?.usingDefault" @click="resetDefaultEndpoint">
            切回集群默认
          </el-button>
        </div>

        <div class="status-chips">
          <el-tag v-if="status" :type="status.usingDefault ? 'success' : 'warning'" effect="light">
            {{ status.usingDefault ? '集群内置' : '外部端点' }} · {{ status.endpoint }}
          </el-tag>
          <el-tag v-if="status" type="info">v{{ status.version }}</el-tag>
          <el-tag v-if="status" type="info">成员: {{ status.memberName || '-' }}</el-tag>
          <el-tag v-if="status" type="info">存储: {{ status.dbSizeHuman }}</el-tag>
          <el-tag v-if="status" type="primary" effect="plain">Keys: {{ status.keyCount }}</el-tag>
        </div>
      </div>

      <div class="topbar-row filter-row">
        <div class="prefix-group">
          <el-input
            v-model="prefixInput"
            placeholder="前缀，如 /simplegoactor"
            style="width: 220px"
            @keyup.enter="loadTree"
          />
          <el-button-group>
            <el-button size="small" @click="applyPrefix('/')">全部 /</el-button>
            <el-button size="small" @click="applyPrefix('/simplegoactor/config/')">配置中心</el-button>
            <el-button size="small" @click="applyPrefix('/simplegoactor/nodes/')">节点</el-button>
            <el-button size="small" @click="applyPrefix('/simplegoactor/routing/')">路由</el-button>
          </el-button-group>
          <el-input
            v-model="keywordInput"
            placeholder="关键字过滤 Key"
            style="width: 200px"
            clearable
            @keyup.enter="loadTree"
          />
          <el-radio-group v-model="viewMode" size="small" @change="loadTree">
            <el-radio-button value="tree">目录树</el-radio-button>
            <el-radio-button value="list">平铺列表</el-radio-button>
          </el-radio-group>
        </div>

        <div class="action-group">
          <el-button icon="Refresh" :loading="treeLoading" @click="refreshAll">刷新</el-button>
          <el-button
            v-if="authStore.canWrite"
            type="primary"
            icon="Plus"
            @click="openCreateDialog(selectedKey || '/simplegoactor/')"
          >
            新建 Key
          </el-button>
        </div>
      </div>
    </div>

    <div class="etcd-split">
      <div class="page-card etcd-left" v-loading="treeLoading">
        <div class="pane-header">
          <span>节点列表（{{ totalKeys }}）</span>
          <el-button
            v-if="authStore.canWrite && selectedDirPath && selectedDirPath !== '/'"
            link
            type="danger"
            size="small"
            @click="confirmDeleteNode(selectedDirPath, true)"
          >
            删除选中目录
          </el-button>
        </div>

        <div class="tree-scroll">
          <el-tree
            v-if="viewMode === 'tree'"
            :data="treeData"
            node-key="key"
            default-expand-all
            highlight-current
            :expand-on-click-node="false"
            :props="{ label: 'label', children: 'children' }"
            @node-click="handleTreeNodeClick"
          >
            <template #default="{ data }">
              <div class="tree-node-row">
                <span class="node-title">
                  <el-icon v-if="data.isDir" color="#eab308"><Folder /></el-icon>
                  <el-icon v-else color="#3b82f6"><Document /></el-icon>
                  <span class="mono-text">{{ data.label }}</span>
                </span>
                <span class="node-actions" @click.stop>
                  <el-button
                    v-if="authStore.canWrite && data.isDir"
                    link
                    type="primary"
                    size="small"
                    @click="openCreateDialog(data.key === '/' ? '/' : data.key + '/')"
                  >
                    +
                  </el-button>
                  <el-button
                    v-if="authStore.canWrite && data.key !== '/'"
                    link
                    type="danger"
                    size="small"
                    @click="confirmDeleteNode(data.key, data.isDir)"
                  >
                    删
                  </el-button>
                </span>
              </div>
            </template>
          </el-tree>

          <el-table
            v-else
            :data="flatItems"
            size="small"
            highlight-current-row
            height="100%"
            @row-click="handleListRowClick"
          >
            <el-table-column prop="key" label="Key 路径" show-overflow-tooltip>
              <template #default="{ row }">
                <span class="mono-text">{{ row.key }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="modRevision" label="Rev" width="70" />
          </el-table>
        </div>
      </div>

      <div class="page-card etcd-right" v-loading="detailLoading">
        <div class="pane-header editor-header">
          <div class="selected-key-bar">
            <span class="mono-text key-path">{{ selectedKey || '请在左侧选择一个 Key 节点' }}</span>
            <el-tag v-if="keyDetail?.isDangerPath" type="danger" size="small">集群核心路径</el-tag>
          </div>
          <div class="editor-tools">
            <el-radio-group v-model="editorMode" size="small">
              <el-radio-button value="json">JSON</el-radio-button>
              <el-radio-button value="yaml">YAML</el-radio-button>
              <el-radio-button value="text">文本</el-radio-button>
            </el-radio-group>
            <el-button size="small" :disabled="!selectedKey" @click="formatJsonValue">格式化 JSON</el-button>
            <el-button size="small" :disabled="!selectedKey" @click="copyKeyPath">复制路径</el-button>
            <el-button
              v-if="authStore.canWrite"
              type="primary"
              size="small"
              :disabled="!selectedKey"
              :loading="saving"
              @click="handleSaveCurrent"
            >
              保存
            </el-button>
            <el-button
              v-if="authStore.canWrite"
              type="danger"
              plain
              size="small"
              :disabled="!selectedKey"
              @click="confirmDeleteNode(selectedKey, false)"
            >
              删除
            </el-button>
          </div>
        </div>

        <div class="editor-body">
          <CodeEditor
            v-model="editorValue"
            :language="editorMode"
            :readonly="!authStore.canWrite || !selectedKey"
          />
        </div>

        <div class="editor-footer">
          <div v-if="keyDetail" class="meta-items mono-text">
            <span>CreateRev: {{ keyDetail.createRevision }}</span>
            <span>ModRev: {{ keyDetail.modRevision }}</span>
            <span>Version: {{ keyDetail.version }}</span>
            <span>Lease: {{ keyDetail.lease || 0 }}</span>
            <span>
              TTL:
              <el-tag v-if="liveTtl > 0" type="warning" size="small">{{ liveTtl }}s</el-tag>
              <el-tag v-else type="success" size="small">永久</el-tag>
            </span>
          </div>
          <div v-else class="meta-placeholder">未选中 Key</div>
        </div>
      </div>
    </div>

    <el-dialog v-model="createDialogVisible" title="新建 Etcd Key" width="640px" destroy-on-close>
      <el-form :model="createForm" label-width="88px">
        <el-form-item label="Key 路径">
          <el-input v-model="createForm.key" class="mono-text" placeholder="/simplegoactor/custom/example" />
        </el-form-item>
        <el-form-item label="TTL (秒)">
          <el-input-number v-model="createForm.ttl" :min="0" :max="864000" />
          <span style="margin-left: 10px; color: #909399; font-size: 12px">0 表示永久存储不绑定租约</span>
        </el-form-item>
        <el-form-item label="键值内容">
          <div style="width: 100%; height: 240px">
            <CodeEditor v-model="createForm.value" language="json" />
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="creating" @click="submitCreateKey">确认写入</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import CodeEditor from '@/components/CodeEditor.vue'
import { AdminApiError, CODE_DANGER_CONFIRM } from '@/api/http'
import {
  etcdApi,
  type EtcdKeyDetail,
  type EtcdNodeItem,
  type EtcdStatus,
  type EtcdTreeNode
} from '@/api/modules'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()

const endpointInput = ref('')
const activeEndpoint = ref('')
const prefixInput = ref('/')
const keywordInput = ref('')
const viewMode = ref<'tree' | 'list'>('tree')

const status = ref<EtcdStatus | null>(null)
const treeData = ref<EtcdTreeNode[]>([])
const flatItems = ref<EtcdNodeItem[]>([])
const totalKeys = ref(0)
const treeLoading = ref(false)

const selectedKey = ref('')
const selectedDirPath = ref('')
const keyDetail = ref<EtcdKeyDetail | null>(null)
const detailLoading = ref(false)
const editorValue = ref('')
const editorMode = ref<'json' | 'yaml' | 'text'>('json')
const saving = ref(false)
const liveTtl = ref(0)

let ttlTimer: number | null = null

const createDialogVisible = ref(false)
const creating = ref(false)
const createForm = reactive({
  key: '',
  ttl: 0,
  value: '{}'
})

function startTtlCountdown(seconds: number) {
  if (ttlTimer !== null) {
    window.clearInterval(ttlTimer)
    ttlTimer = null
  }
  liveTtl.value = seconds
  if (seconds > 0) {
    ttlTimer = window.setInterval(() => {
      if (liveTtl.value > 0) {
        liveTtl.value -= 1
      } else if (ttlTimer !== null) {
        window.clearInterval(ttlTimer)
        ttlTimer = null
      }
    }, 1000)
  }
}

async function loadStatus() {
  status.value = await etcdApi.getStatus(activeEndpoint.value || undefined)
  if (!endpointInput.value && status.value.defaultEndpoint) {
    endpointInput.value = status.value.endpoint
  }
}

async function loadTree() {
  treeLoading.value = true
  try {
    const resp = await etcdApi.getTree({
      endpoint: activeEndpoint.value || undefined,
      prefix: prefixInput.value.trim() || '/',
      mode: viewMode.value,
      keyword: keywordInput.value.trim() || undefined
    })
    treeData.value = resp.tree || []
    flatItems.value = resp.items || []
    totalKeys.value = resp.total
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    treeLoading.value = false
  }
}

async function refreshAll() {
  try {
    await loadStatus()
    await loadTree()
    if (selectedKey.value) {
      await loadKeyDetail(selectedKey.value)
    }
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}

async function switchEndpoint() {
  activeEndpoint.value = endpointInput.value.trim()
  selectedKey.value = ''
  keyDetail.value = null
  editorValue.value = ''
  startTtlCountdown(0)
  await refreshAll()
}

async function resetDefaultEndpoint() {
  endpointInput.value = ''
  activeEndpoint.value = ''
  await refreshAll()
}

function applyPrefix(prefix: string) {
  prefixInput.value = prefix
  loadTree()
}

async function loadKeyDetail(key: string) {
  detailLoading.value = true
  selectedKey.value = key
  try {
    const detail = await etcdApi.getKey(key, activeEndpoint.value || undefined)
    keyDetail.value = detail
    try {
      const parsed = JSON.parse(detail.value)
      editorValue.value = JSON.stringify(parsed, null, 2)
      editorMode.value = 'json'
    } catch {
      editorValue.value = detail.value
      editorMode.value = detail.key.endsWith('.yml') || detail.key.endsWith('.yaml') ? 'yaml' : 'text'
    }
    startTtlCountdown(detail.ttl)
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    detailLoading.value = false
  }
}

function handleTreeNodeClick(node: EtcdTreeNode) {
  if (node.isDir && !node.hasValue) {
    selectedDirPath.value = node.key
    return
  }
  selectedDirPath.value = node.isDir ? node.key : ''
  loadKeyDetail(node.key)
}

function handleListRowClick(row: EtcdNodeItem) {
  selectedDirPath.value = ''
  loadKeyDetail(row.key)
}

function formatJsonValue() {
  try {
    const parsed = JSON.parse(editorValue.value)
    editorValue.value = JSON.stringify(parsed, null, 2)
    editorMode.value = 'json'
    ElMessage.success('JSON 格式化成功')
  } catch (err) {
    ElMessage.error(`JSON 语法错误: ${(err as Error).message}`)
  }
}

async function copyKeyPath() {
  if (!selectedKey.value) return
  try {
    await navigator.clipboard.writeText(selectedKey.value)
    ElMessage.success('已复制 Key 路径')
  } catch {
    ElMessage.warning('剪贴板复制失败')
  }
}

async function putKeyWithDangerGuard(payload: {
  key: string
  value: string
  ttl?: number
  confirmDanger?: boolean
}): Promise<EtcdKeyDetail | null> {
  try {
    return await etcdApi.putKey({
      endpoint: activeEndpoint.value || undefined,
      ...payload
    })
  } catch (err) {
    if (err instanceof AdminApiError && err.code === CODE_DANGER_CONFIRM && !payload.confirmDanger) {
      try {
        await ElMessageBox.confirm(
          `${err.message}\n\n目标路径：${payload.key}\n修改节点或路由配置会立即触发全集群 etcd Watch 热更新，确定继续？`,
          '高危路径二次确认',
          { type: 'warning', confirmButtonText: '确认写入', cancelButtonText: '取消' }
        )
      } catch {
        return null
      }
      return await etcdApi.putKey({
        endpoint: activeEndpoint.value || undefined,
        ...payload,
        confirmDanger: true
      })
    }
    throw err
  }
}

async function handleSaveCurrent() {
  if (!selectedKey.value) return
  saving.value = true
  try {
    const updated = await putKeyWithDangerGuard({
      key: selectedKey.value,
      value: editorValue.value
    })
    if (updated) {
      keyDetail.value = updated
      startTtlCountdown(updated.ttl)
      ElMessage.success('保存成功并已记入审计日志')
      await loadTree()
    }
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    saving.value = false
  }
}

function openCreateDialog(initialPrefix: string) {
  createForm.key = initialPrefix.endsWith('/') ? initialPrefix : `${initialPrefix}/`
  createForm.ttl = 0
  createForm.value = '{\n  \n}'
  createDialogVisible.value = true
}

async function submitCreateKey() {
  const key = createForm.key.trim()
  if (!key || key === '/') {
    ElMessage.warning('请输入有效的 Key 路径')
    return
  }
  creating.value = true
  try {
    const created = await putKeyWithDangerGuard({
      key,
      value: createForm.value,
      ttl: createForm.ttl > 0 ? createForm.ttl : undefined
    })
    if (created) {
      createDialogVisible.value = false
      ElMessage.success('Key 创建成功')
      await refreshAll()
      await loadKeyDetail(key)
    }
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    creating.value = false
  }
}

async function confirmDeleteNode(key: string, isPrefix: boolean) {
  if (!key || key === '/') return
  try {
    await ElMessageBox.confirm(
      isPrefix
        ? `确定要递归删除目录 "${key}" 及其下全部子 Key 吗？此操作不可恢复！`
        : `确定要删除 Key "${key}" 吗？`,
      isPrefix ? '危险：递归删除确认' : '删除确认',
      { type: 'warning', confirmButtonText: '确认删除', cancelButtonText: '取消' }
    )
  } catch {
    return
  }

  try {
    const res = await etcdApi.deleteKey({
      endpoint: activeEndpoint.value || undefined,
      key,
      isPrefix,
      confirmDanger: true
    })
    ElMessage.success(`已删除 ${res.deleted} 个 Key`)
    if (selectedKey.value === key || (isPrefix && selectedKey.value.startsWith(key))) {
      selectedKey.value = ''
      keyDetail.value = null
      editorValue.value = ''
      startTtlCountdown(0)
    }
    await refreshAll()
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}

onMounted(() => {
  refreshAll()
})

onBeforeUnmount(() => {
  if (ttlTimer !== null) {
    window.clearInterval(ttlTimer)
  }
})
</script>

<style scoped>
.etcd-workbench {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - 88px);
}

.etcd-topbar {
  padding: 12px 16px;
}

.topbar-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.filter-row {
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid #f0f2f5;
}

.endpoint-box,
.status-chips,
.prefix-group,
.action-group {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.label {
  font-size: 13px;
  font-weight: 600;
  color: #475569;
}

.etcd-split {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: 340px 1fr;
  gap: 12px;
}

.etcd-left,
.etcd-right {
  display: flex;
  flex-direction: column;
  min-height: 0;
  padding: 12px;
}

.pane-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-bottom: 10px;
  margin-bottom: 10px;
  border-bottom: 1px solid #ebeef5;
  font-size: 13px;
  font-weight: 600;
}

.tree-scroll {
  flex: 1;
  min-height: 0;
  overflow: auto;
}

.tree-node-row {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-right: 8px;
  min-width: 0;
}

.node-title {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  overflow: hidden;
  text-overflow: ellipsis;
}

.node-actions {
  display: none;
  gap: 4px;
}

.tree-node-row:hover .node-actions {
  display: inline-flex;
}

.selected-key-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  overflow: hidden;
}

.key-path {
  color: #0f172a;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.editor-tools {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.editor-body {
  flex: 1;
  min-height: 0;
}

.editor-footer {
  margin-top: 10px;
  padding-top: 8px;
  border-top: 1px solid #f0f2f5;
  font-size: 12px;
  color: #64748b;
}

.meta-items {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 16px;
}

.meta-placeholder {
  color: #94a3b8;
}
</style>
