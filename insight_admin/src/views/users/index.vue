<template>
  <div class="page-card">
    <div class="page-toolbar">
      <el-button type="primary" icon="Plus" @click="openCreate">新增 GM 账号</el-button>
      <el-button icon="Refresh" :loading="loading" @click="loadUsers">刷新</el-button>
    </div>

    <el-table :data="users" v-loading="loading" border stripe>
      <el-table-column prop="username" label="用户名" width="150" />
      <el-table-column label="角色" width="140">
        <template #default="{ row }">
          <el-tag :type="row.role === 'super_admin' ? 'danger' : row.role === 'operator' ? 'primary' : 'info'" size="small">
            {{ row.role }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="usedBy" label="使用人备注" min-width="180" />
      <el-table-column label="最近登录" width="180">
        <template #default="{ row }">{{ row.lastLoginAt ? new Date(row.lastLoginAt).toLocaleString('zh-CN', { hour12: false }) : '-' }}</template>
      </el-table-column>
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="{ row }">
          <el-button link type="warning" @click="handleResetPassword(row.username)">重置密码</el-button>
          <el-button v-if="row.username !== 'admin'" link type="danger" @click="handleDelete(row.username)">
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="createVisible" title="创建 GM 账号" width="440px" destroy-on-close>
      <el-form :model="createForm" label-width="88px">
        <el-form-item label="用户名">
          <el-input v-model="createForm.username" placeholder="2~32 字符" />
        </el-form-item>
        <el-form-item label="初始密码">
          <el-input v-model="createForm.password" type="password" show-password placeholder="不少于 6 位" />
        </el-form-item>
        <el-form-item label="分配角色">
          <el-select v-model="createForm.role" style="width: 100%">
            <el-option value="operator" label="operator · 运维操作员" />
            <el-option value="viewer" label="viewer · 只读观察员" />
            <el-option value="super_admin" label="super_admin · 超级管理员" />
          </el-select>
        </el-form-item>
        <el-form-item label="使用人">
          <el-input v-model="createForm.usedBy" placeholder="姓名或用途备注" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitCreate">确认创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { authApi, type GmUserView } from '@/api/modules'

const loading = ref(false)
const submitting = ref(false)
const users = ref<GmUserView[]>([])
const createVisible = ref(false)
const createForm = reactive({
  username: '',
  password: '',
  role: 'operator',
  usedBy: ''
})

async function loadUsers() {
  loading.value = true
  try {
    users.value = await authApi.listUsers()
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

function openCreate() {
  createForm.username = ''
  createForm.password = ''
  createForm.role = 'operator'
  createForm.usedBy = ''
  createVisible.value = true
}

async function submitCreate() {
  submitting.value = true
  try {
    await authApi.createUser({ ...createForm })
    ElMessage.success('GM 账号创建成功')
    createVisible.value = false
    await loadUsers()
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    submitting.value = false
  }
}

async function handleResetPassword(username: string) {
  try {
    const { value } = await ElMessageBox.prompt(`为账号 "${username}" 设置新密码（不少于 6 位）：`, '重置密码', {
      inputType: 'password',
      confirmButtonText: '确认重置',
      cancelButtonText: '取消'
    })
    await authApi.resetPassword(username, value)
    ElMessage.success('密码已重置且该账号旧会话已失效')
  } catch (err) {
    if (err !== 'cancel' && err !== 'close') {
      ElMessage.error((err as Error).message)
    }
  }
}

async function handleDelete(username: string) {
  try {
    await ElMessageBox.confirm(`确定要删除 GM 账号 "${username}" 吗？`, '删除确认', { type: 'warning' })
    await authApi.deleteUser(username)
    ElMessage.success('已删除')
    await loadUsers()
  } catch (err) {
    if (err !== 'cancel' && err !== 'close') {
      ElMessage.error((err as Error).message)
    }
  }
}

onMounted(loadUsers)
</script>
