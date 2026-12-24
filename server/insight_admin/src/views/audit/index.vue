<template>
  <div class="page-card">
    <div class="page-toolbar">
      <el-input v-model="filter.operator" placeholder="操作人" style="width: 140px" clearable />
      <el-select v-model="filter.module" placeholder="全部模块" style="width: 150px" clearable>
        <el-option value="config" label="config (配置中心)" />
        <el-option value="auth" label="auth (认证)" />
        <el-option value="etcd" label="etcd (键值浏览)" />
        <el-option value="clock" label="clock (时钟)" />
        <el-option value="kvk" label="kvk (赛程)" />
        <el-option value="alliance_routing" label="alliance_routing" />
        <el-option value="player" label="player (玩家)" />
        <el-option value="sector" label="sector (区服)" />
        <el-option value="mail" label="mail (邮件调度)" />
        <el-option value="bulletin" label="bulletin (公告管理)" />
        <el-option value="block" label="block (封禁禁言)" />
        <el-option value="whitelist" label="whitelist (白名单)" />
        <el-option value="user" label="user (GM账号)" />
      </el-select>
      <el-input v-model="filter.keyword" placeholder="搜索目标 / 摘要" style="width: 220px" clearable @keyup.enter="search(1)" />
      <el-button type="primary" icon="Search" :loading="loading" @click="search(1)">查询</el-button>
    </div>

    <el-table :data="pageData.items" v-loading="loading" border stripe size="small">
      <el-table-column prop="LogID" label="ID" width="90" />
      <el-table-column label="时间" width="170">
        <template #default="{ row }">{{ formatTime(row.CreatedAt) }}</template>
      </el-table-column>
      <el-table-column prop="Operator" label="操作人" width="100" />
      <el-table-column prop="Module" label="模块" width="120" />
      <el-table-column prop="Action" label="动作" width="150" class-name="mono-text" />
      <el-table-column prop="Target" label="目标" min-width="180" show-overflow-tooltip class-name="mono-text" />
      <el-table-column label="结果" width="80">
        <template #default="{ row }">
          <el-tag :type="row.Success ? 'success' : 'danger'" size="small">
            {{ row.Success ? '成功' : '失败' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="RequestSummary" label="请求摘要" min-width="220" show-overflow-tooltip class-name="mono-text" />
      <el-table-column prop="RemoteIP" label="来源 IP" width="125" class-name="mono-text" />
    </el-table>

    <div style="display: flex; justify-content: flex-end; margin-top: 14px">
      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="pageData.total"
        layout="total, prev, pager, next"
        @current-change="(p: number) => search(p)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { authApi, type AuditLogPage } from '@/api/modules'

const loading = ref(false)
const page = ref(1)
const pageSize = ref(20)
const filter = reactive({
  operator: '',
  module: '',
  keyword: ''
})
const pageData = ref<AuditLogPage>({
  total: 0,
  page: 1,
  pageSize: 20,
  items: []
})

function formatTime(ms: number) {
  return ms ? new Date(ms).toLocaleString('zh-CN', { hour12: false }) : '-'
}

async function search(targetPage = page.value) {
  page.value = targetPage
  loading.value = true
  try {
    pageData.value = await authApi.queryAuditLogs({
      operator: filter.operator.trim() || undefined,
      module: filter.module || undefined,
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

onMounted(() => search(1))
</script>
