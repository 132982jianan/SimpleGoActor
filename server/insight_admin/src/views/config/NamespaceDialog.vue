<template>
  <el-dialog
    :model-value="visible"
    title="命名空间管理"
    width="760px"
    destroy-on-close
    @update:model-value="$emit('update:visible', $event)"
  >
    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px">
      <span style="font-size: 13px; color: #64748b">
        命名空间用于隔离不同环境或业务域的配置（内置 <code class="mono-text">public</code> 不可删除）
      </span>
      <el-button v-if="authStore.isSuperAdmin" type="primary" size="small" icon="Plus" @click="openForm()">
        新建命名空间
      </el-button>
    </div>

    <el-table :data="namespaces" border stripe size="small" v-loading="loading">
      <el-table-column prop="id" label="命名空间 ID" width="130" class-name="mono-text">
        <template #default="{ row }">
          <span>{{ row.id }}</span>
          <el-tag v-if="row.builtIn" size="small" type="info" style="margin-left: 6px">内置</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="name" label="展示名称" width="160" />
      <el-table-column prop="description" label="用途说明" min-width="180" show-overflow-tooltip />
      <el-table-column label="配置 / 模板" width="110" align="center">
        <template #default="{ row }">
          <el-tag size="small" type="primary" effect="plain">{{ row.configCount }}</el-tag>
          <span style="margin: 0 3px; color: #94a3b8">/</span>
          <el-tag size="small" type="warning" effect="plain">{{ row.templateCount }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column v-if="authStore.isSuperAdmin" label="操作" width="120" align="center">
        <template #default="{ row }">
          <el-button link type="primary" size="small" @click="openForm(row)">编辑</el-button>
          <el-button
            v-if="!row.builtIn"
            link
            type="danger"
            size="small"
            :disabled="row.configCount > 0 || row.templateCount > 0"
            @click="handleDelete(row)"
          >
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog
      v-model="formVisible"
      :title="editingId ? '编辑命名空间' : '新建命名空间'"
      width="460px"
      append-to-body
      destroy-on-close
    >
      <el-form :model="form" label-width="96px">
        <el-form-item label="命名空间 ID">
          <el-input
            v-model="form.id"
            :disabled="Boolean(editingId)"
            placeholder="如 dev / staging / prod（小写字母/数字/短横线）"
            class="mono-text"
          />
        </el-form-item>
        <el-form-item label="展示名称">
          <el-input v-model="form.name" placeholder="如 预发布环境 (staging)" />
        </el-form-item>
        <el-form-item label="用途说明">
          <el-input v-model="form.description" type="textarea" :rows="3" placeholder="可选用途说明" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="formVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitForm">保存</el-button>
      </template>
    </el-dialog>
  </el-dialog>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { configCenterApi, type CfgNamespaceItem } from '@/api/modules'
import { useAuthStore } from '@/stores/auth'

defineProps<{
  visible: boolean
  namespaces: CfgNamespaceItem[]
  loading?: boolean
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'changed'): void
}>()

const authStore = useAuthStore()

const formVisible = ref(false)
const submitting = ref(false)
const editingId = ref('')
const form = reactive({
  id: '',
  name: '',
  description: ''
})

function openForm(item?: CfgNamespaceItem) {
  if (item) {
    editingId.value = item.id
    form.id = item.id
    form.name = item.name
    form.description = item.description
  } else {
    editingId.value = ''
    form.id = ''
    form.name = ''
    form.description = ''
  }
  formVisible.value = true
}

async function submitForm() {
  if (!editingId.value && !form.id.trim()) {
    ElMessage.warning('请输入命名空间 ID')
    return
  }
  if (!form.name.trim()) {
    ElMessage.warning('请输入展示名称')
    return
  }
  submitting.value = true
  try {
    if (editingId.value) {
      await configCenterApi.updateNamespace(editingId.value, {
        name: form.name.trim(),
        description: form.description.trim()
      })
      ElMessage.success('命名空间已更新')
    } else {
      await configCenterApi.createNamespace({
        id: form.id.trim(),
        name: form.name.trim(),
        description: form.description.trim()
      })
      ElMessage.success('命名空间已创建')
    }
    formVisible.value = false
    emit('changed')
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    submitting.value = false
  }
}

async function handleDelete(item: CfgNamespaceItem) {
  try {
    await ElMessageBox.confirm(`确定要删除空命名空间 "${item.id}" 吗？`, '删除命名空间', {
      type: 'warning',
      confirmButtonText: '确认删除',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  try {
    await configCenterApi.deleteNamespace(item.id)
    ElMessage.success(`命名空间 ${item.id} 已删除`)
    emit('changed')
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}
</script>
