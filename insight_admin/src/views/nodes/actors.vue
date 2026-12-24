<template>
  <div class="page-card">
    <div class="page-toolbar">
      <el-button icon="ArrowLeft" @click="router.push('/nodes')">返回节点列表</el-button>
      <el-button type="primary" icon="Refresh" :loading="loading" @click="loadDetail">刷新</el-button>
      <el-tag type="primary" v-if="detail">{{ detail.kind }}-{{ detail.routingId }}</el-tag>
      <el-tag type="info" v-if="detail">Alloc: {{ detail.allocMB }} MB</el-tag>
      <el-tag type="info" v-if="detail">Goroutines: {{ detail.goroutines }}</el-tag>
      <el-tag type="success" v-if="detail">总 Actor: {{ detail.totalActors }}</el-tag>
      <el-tag type="warning" v-if="detail">总邮箱积压: {{ detail.totalMailboxDepth }}</el-tag>
    </div>

    <el-table :data="detail?.actorGroups || []" v-loading="loading" stripe border>
      <el-table-column prop="actorType" label="Actor 类型" min-width="220" class-name="mono-text" />
      <el-table-column prop="activeCount" label="存活实例数" width="120" />
      <el-table-column prop="mailboxDepth" label="当前邮箱积压" width="130" />
      <el-table-column prop="processedCount" label="累计处理消息数" width="150" />
      <el-table-column prop="avgCostMs" label="平均耗时 (ms)" width="130" />
      <el-table-column prop="maxCostMs" label="最大耗时 (ms)" width="130" />
    </el-table>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { nodeApi, type NodeActorsResponse } from '@/api/modules'

const route = useRoute()
const router = useRouter()
const loading = ref(false)
const detail = ref<NodeActorsResponse | null>(null)

async function loadDetail() {
  loading.value = true
  try {
    const kind = String(route.params.kind)
    const routingId = Number(route.params.routingId)
    detail.value = await nodeApi.getNodeActors(kind, routingId)
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

onMounted(loadDetail)
</script>
