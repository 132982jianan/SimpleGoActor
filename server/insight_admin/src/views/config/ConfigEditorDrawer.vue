<template>
  <el-drawer
    :model-value="visible"
    :title="drawerTitle"
    size="780px"
    destroy-on-close
    @update:model-value="$emit('update:visible', $event)"
  >
    <div class="editor-drawer-body" v-loading="loading">
      <el-alert
        v-if="mode === 'promote'"
        type="success"
        :closable="false"
        show-icon
        style="margin-bottom: 12px"
      >
        正在基于节点自动上报的默认模板 <code class="mono-text">{{ templateDataId }}</code> 启用为正式生效配置，
        你可以在下方微调 YAML 内容或切换目标分组（如 <code class="mono-text">game-1001</code> 单服覆写）。
      </el-alert>

      <el-alert
        v-else-if="detail?.syncSource === 'external'"
        type="warning"
        :closable="false"
        show-icon
        style="margin-bottom: 12px"
      >
        检测到该配置在 etcd 中曾被外部工具（etcdctl / Etcd 键值浏览）修改，点击保存发布一次即可补齐元数据并纳入历史版本追踪。
      </el-alert>

      <el-alert
        v-if="conflictMessage"
        type="error"
        show-icon
        :closable="false"
        style="margin-bottom: 12px"
      >
        <template #title>{{ conflictMessage }}</template>
        <el-button type="primary" link size="small" @click="reloadLatest">立即拉取最新配置重新对比</el-button>
      </el-alert>

      <el-form :model="form" label-width="88px" size="small">
        <div class="meta-grid">
          <el-form-item label="命名空间">
            <el-input :model-value="form.namespace" disabled class="mono-text" />
          </el-form-item>
          <el-form-item label="配置分组">
            <el-autocomplete
              v-model="form.group"
              :disabled="mode === 'edit' || mode === 'view-template'"
              :fetch-suggestions="queryGroupSuggestions"
              placeholder="DEFAULT_GROUP 或 game-1001"
              class="mono-text"
              style="width: 100%"
            />
          </el-form-item>
          <el-form-item label="DataID">
            <el-input
              v-model="form.dataId"
              :disabled="mode !== 'create'"
              placeholder="如 debug.yml / log.yml"
              class="mono-text"
            />
          </el-form-item>
          <el-form-item label="配置标签">
            <el-input
              v-model="tagsText"
              :disabled="isReadOnly"
              placeholder="逗号分隔，如 hot-reload,core"
            />
          </el-form-item>
        </div>

        <el-form-item label="配置描述">
          <el-input
            v-model="form.description"
            :disabled="isReadOnly"
            placeholder="简要说明该配置的用途与影响范围"
          />
        </el-form-item>
      </el-form>

      <div class="editor-toolbar">
        <div class="toolbar-left">
          <el-tag v-if="isHotReloadable" type="success" size="small">Watch 秒级热更新</el-tag>
          <el-tag v-else type="info" size="small">冷加载（修改需重启）</el-tag>
          <el-tag v-if="requiresSuperAdmin" type="danger" size="small">仅超管可改</el-tag>
          <el-tag v-if="detail && detail.version > 0" type="primary" effect="plain" size="small">
            v{{ detail.version }} · {{ detail.contentMd5.slice(0, 8) }}
          </el-tag>
        </div>
        <div class="toolbar-right">
          <el-checkbox v-if="!isReadOnly" v-model="validateSchema" size="small">
            启用内置 Schema 强校验
          </el-checkbox>
          <el-button
            v-if="!isReadOnly"
            size="small"
            :loading="validating"
            @click="handleValidate"
          >
            语法与 Schema 校验
          </el-button>
        </div>
      </div>

      <el-alert
        v-if="validationBanner"
        :type="validationBanner.ok ? 'success' : 'error'"
        :title="validationBanner.message"
        show-icon
        closable
        style="margin-bottom: 10px"
        @close="validationBanner = null"
      />

      <div class="yaml-editor-box">
        <CodeEditor v-model="form.content" language="yaml" :readonly="isReadOnly" />
      </div>

      <div class="drawer-footer">
        <el-button @click="$emit('update:visible', false)">关闭</el-button>
        <el-button
          v-if="!isReadOnly"
          type="primary"
          :disabled="requiresSuperAdmin && !authStore.isSuperAdmin"
          @click="openDiffConfirm"
        >
          {{ mode === 'promote' ? '预检并启用生效配置' : '对比差异并发布' }}
        </el-button>
      </div>
    </div>

    <el-dialog
      v-model="diffDialogVisible"
      title="发布前变更确认（Diff）"
      width="860px"
      append-to-body
      destroy-on-close
    >
      <el-alert
        :type="isHotReloadable ? 'success' : 'warning'"
        :closable="false"
        show-icon
        style="margin-bottom: 12px"
      >
        <template #title>
          目标配置：<span class="mono-text">{{ form.namespace }} / {{ form.group }} / {{ form.dataId }}</span>
          （{{ isHotReloadable ? '发布后全集群订阅节点将秒级自动热生效' : '属于基础设施冷配置，发布后需重启相关节点生效' }}）
        </template>
      </el-alert>

      <ConfigDiffView
        :old-text="originalContent"
        :new-text="form.content"
        :left-title="originalContent ? '当前生效版本' : '（新建配置）'"
        right-title="本次待发布内容"
      />

      <el-form label-width="80px" style="margin-top: 14px">
        <el-form-item label="变更备注">
          <el-input
            v-model="publishRemark"
            placeholder="建议填写本次变更目的（将永久记录在历史版本与审计日志中）"
          />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="diffDialogVisible = false">返回修改</el-button>
        <el-button type="primary" :loading="publishing" @click="confirmPublish">
          确认发布生效
        </el-button>
      </template>
    </el-dialog>
  </el-drawer>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import CodeEditor from '@/components/CodeEditor.vue'
import ConfigDiffView from './ConfigDiffView.vue'
import { AdminApiError, CODE_CONFLICT } from '@/api/http'
import { configCenterApi, type CfgItemDetail } from '@/api/modules'
import { useAuthStore } from '@/stores/auth'

export type EditorMode = 'create' | 'edit' | 'promote' | 'view-template'

const props = defineProps<{
  visible: boolean
  mode: EditorMode
  namespace: string
  group: string
  dataId: string
  templateDataId?: string
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'published'): void
}>()

const authStore = useAuthStore()

const loading = ref(false)
const validating = ref(false)
const publishing = ref(false)
const detail = ref<CfgItemDetail | null>(null)
const originalContent = ref('')
const validateSchema = ref(true)
const validationBanner = ref<{ ok: boolean; message: string } | null>(null)
const conflictMessage = ref('')
const diffDialogVisible = ref(false)
const publishRemark = ref('')
const tagsText = ref('')

const form = reactive({
  namespace: 'public',
  group: 'DEFAULT_GROUP',
  dataId: '',
  description: '',
  content: ''
})

const hotReloadSet = new Set(['log.yml', 'debug.yml', 'deploy.yml'])
const superAdminSet = new Set(['mongo.yml', 'insight.yml'])

const isHotReloadable = computed(() => {
  if (detail.value) return detail.value.hotReloadable
  return hotReloadSet.has(form.dataId.trim().toLowerCase())
})

const requiresSuperAdmin = computed(() => {
  if (detail.value) return detail.value.requireSuperAdmin
  return superAdminSet.has(form.dataId.trim().toLowerCase())
})

const isReadOnly = computed(() => {
  if (props.mode === 'view-template') return true
  if (!authStore.canWrite) return true
  return false
})

const drawerTitle = computed(() => {
  switch (props.mode) {
    case 'create':
      return '发布新配置'
    case 'promote':
      return `启用默认模板 → ${form.dataId}`
    case 'view-template':
      return `查看默认模板：${props.dataId}`
    default:
      return `编辑配置：${props.group} / ${props.dataId}`
  }
})

const groupPresets = [
  { value: 'DEFAULT_GROUP' },
  { value: 'game-1001' },
  { value: 'game-1' },
  { value: 'game-2' },
  { value: 'portal-1' },
  { value: 'center-1' },
  { value: 'insight-1' }
]

function queryGroupSuggestions(queryString: string, cb: (res: Array<{ value: string }>) => void) {
  const q = queryString.trim().toLowerCase()
  cb(q ? groupPresets.filter((item) => item.value.toLowerCase().includes(q)) : groupPresets)
}

function stripDefaultSuffix(tplName: string): string {
  if (tplName.toLowerCase().endsWith('_default.yml')) {
    return tplName.slice(0, -'_default.yml'.length) + '.yml'
  }
  if (tplName.toLowerCase().endsWith('_default.yaml')) {
    return tplName.slice(0, -'_default.yaml'.length) + '.yaml'
  }
  return tplName
}

async function initDrawer() {
  validationBanner.value = null
  conflictMessage.value = ''
  publishRemark.value = ''
  detail.value = null
  originalContent.value = ''
  validateSchema.value = true

  form.namespace = props.namespace || 'public'
  form.group = props.group || 'DEFAULT_GROUP'

  if (props.mode === 'create') {
    form.dataId = ''
    form.description = ''
    form.content = '# YAML 配置示例\n'
    tagsText.value = ''
    return
  }

  loading.value = true
  try {
    const targetDataId = props.mode === 'promote' ? props.templateDataId || props.dataId : props.dataId
    const loaded = await configCenterApi.getItem(form.namespace, form.group, targetDataId)
    detail.value = loaded
    form.content = loaded.content
    tagsText.value = (loaded.tags || []).join(', ')

    if (props.mode === 'promote') {
      form.dataId = stripDefaultSuffix(targetDataId)
      form.description = loaded.schemaDescription || ''
      originalContent.value = ''
      publishRemark.value = `基于默认模板 ${targetDataId} 一键启用`
    } else {
      form.dataId = loaded.dataId
      form.description = loaded.description || ''
      originalContent.value = loaded.content
    }
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

async function reloadLatest() {
  conflictMessage.value = ''
  await initDrawer()
}

async function handleValidate(): Promise<boolean> {
  const dataId = form.dataId.trim()
  if (!dataId) {
    ElMessage.warning('请先填写 DataID（需以 .yml 或 .yaml 结尾）')
    return false
  }
  validating.value = true
  try {
    const res = await configCenterApi.validate({
      dataId,
      content: form.content,
      validateSchema: validateSchema.value
    })
    if (res.valid) {
      validationBanner.value = {
        ok: true,
        message: res.schemaKnown
          ? `校验通过（已命中内置 Schema：${res.schemaDescription}）`
          : 'YAML 语法校验通过（自定义配置）'
      }
      return true
    }
    validationBanner.value = {
      ok: false,
      message: res.errorMessage || '校验失败'
    }
    return false
  } catch (err) {
    validationBanner.value = {
      ok: false,
      message: (err as Error).message
    }
    return false
  } finally {
    validating.value = false
  }
}

async function openDiffConfirm() {
  const dataId = form.dataId.trim()
  if (!dataId || (!dataId.toLowerCase().endsWith('.yml') && !dataId.toLowerCase().endsWith('.yaml'))) {
    ElMessage.warning('DataID 必须以 .yml 或 .yaml 结尾')
    return
  }
  if (!form.group.trim()) {
    ElMessage.warning('请填写配置分组（如 DEFAULT_GROUP）')
    return
  }
  const ok = await handleValidate()
  if (!ok) {
    ElMessage.error('配置校验未通过，请先修复错误后再发布')
    return
  }
  diffDialogVisible.value = true
}

function parseTags(): string[] {
  return tagsText.value
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
}

async function confirmPublish() {
  publishing.value = true
  conflictMessage.value = ''
  try {
    if (props.mode === 'promote') {
      await configCenterApi.promoteDefault({
        namespace: form.namespace,
        group: props.group || 'DEFAULT_GROUP',
        templateDataId: props.templateDataId || props.dataId,
        targetGroup: form.group.trim(),
        content: form.content,
        description: form.description.trim(),
        tags: parseTags(),
        remark: publishRemark.value.trim()
      })
    } else {
      await configCenterApi.publish({
        namespace: form.namespace,
        group: form.group.trim(),
        dataId: form.dataId.trim(),
        format: 'yaml',
        content: form.content,
        description: form.description.trim(),
        tags: parseTags(),
        remark: publishRemark.value.trim(),
        expectedVersion: props.mode === 'edit' && detail.value ? detail.value.version : undefined,
        expectedMd5: props.mode === 'edit' && detail.value ? detail.value.contentMd5 : undefined,
        validateSchema: validateSchema.value
      })
    }
    diffDialogVisible.value = false
    ElMessage.success('配置发布成功并已写入历史快照')
    emit('published')
    emit('update:visible', false)
  } catch (err) {
    if (err instanceof AdminApiError && err.code === CODE_CONFLICT) {
      diffDialogVisible.value = false
      conflictMessage.value = err.message
    }
    ElMessage.error((err as Error).message)
  } finally {
    publishing.value = false
  }
}

watch(
  () => props.visible,
  (open) => {
    if (open) {
      initDrawer()
    }
  }
)
</script>

<style scoped>
.editor-drawer-body {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.meta-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 12px;
}

.editor-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
}

.toolbar-left,
.toolbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.yaml-editor-box {
  flex: 1;
  min-height: 300px;
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid #ebeef5;
}
</style>
