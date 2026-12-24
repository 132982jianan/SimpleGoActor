<template>
  <div class="page-card">
    <div class="page-toolbar">
      <el-button type="primary" icon="Refresh" :loading="loading" @click="loadNodes">刷新节点状态</el-button>
      <el-tag type="success">在线节点: {{ healthyCount }} / {{ nodes.length }}</el-tag>
      <el-tag type="info">总存活 Actor: {{ totalActors }}</el-tag>
      <el-tag type="warning">总在线玩家: {{ totalPlayers }}</el-tag>
    </div>

    <el-table :data="nodes" v-loading="loading" stripe border>
      <el-table-column prop="kind" label="节点类型" width="100">
        <template #default="{ row }">
          <el-tag :type="kindTagType(row.kind)" size="small">{{ row.kind }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="processName" label="进程名" width="130" />
      <el-table-column label="状态" width="85">
        <template #default="{ row }">
          <el-tag :type="row.healthy ? 'success' : 'danger'" size="small">
            {{ row.healthy ? '健康' : '异常' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="rpcAddr" label="RPC 地址" min-width="140" class-name="mono-text" />
      <el-table-column prop="publicAddr" label="对外入口" min-width="180" class-name="mono-text" />
      <el-table-column label="内存 (Alloc/Sys)" width="150">
        <template #default="{ row }">
          <span class="mono-text">{{ row.allocMB }} / {{ row.sysMB }} MB</span>
        </template>
      </el-table-column>
      <el-table-column prop="goroutines" label="Goroutines" width="100" />
      <el-table-column prop="totalActors" label="Actors" width="85" />
      <el-table-column prop="totalMailboxDepth" label="邮箱积压" width="90" />
      <el-table-column label="SLG 业务负载 (在线/实体/部队/战斗)" min-width="200">
        <template #default="{ row }">
          <span v-if="row.kind === 'game'" class="mono-text">
            {{ row.onlinePlayers }} / {{ row.mapObjCount }} / {{ row.activeTroops }} / {{ row.activeBattles }}
          </span>
          <span v-else style="color: #94a3b8">-</span>
        </template>
      </el-table-column>
      <el-table-column label="运行时长" width="110">
        <template #default="{ row }">{{ formatUptime(row.uptimeMs) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="110" fixed="right">
        <template #default="{ row }">
          <el-button
            link
            type="primary"
            :disabled="!row.healthy"
            @click="goActors(row)"
          >
            Actor 统计
          </el-button>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { nodeApi, type NodeRuntimeItem } from '@/api/modules'

const router = useRouter()
const loading = ref(false)
const nodes = ref<NodeRuntimeItem[]>([])

const healthyCount = computed(() => nodes.value.filter((n) => n.healthy).length)
const totalActors = computed(() => nodes.value.reduce((sum, n) => sum + n.totalActors, 0))
const totalPlayers = computed(() => nodes.value.reduce((sum, n) => sum + n.onlinePlayers, 0))

function kindTagType(kind: string) {
  switch (kind) {
    case 'game':
      return 'primary'
    case 'alliance':
      return 'success'
    case 'center':
      return 'warning'
    case 'insight':
      return 'danger'
    default:
      return 'info'
  }
}

function formatUptime(ms: number): string {
  if (!ms || ms <= 0) return '-'
  const totalSec = Math.floor(ms / 1000)
  const h = Math.floor(totalSec / 3600)
  const m = Math.floor((totalSec % 3600) / 60)
  const s = totalSec % 60
  if (h > 0) return `${h}h ${m}m`
  if (m > 0) return `${m}m ${s}s`
  return `${s}s`
}

async function loadNodes() {
  loading.value = true
  try {
    nodes.value = await nodeApi.listNodes()
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

function goActors(row: NodeRuntimeItem) {
  router.push(`/nodes/${row.kind}/${row.routingId}/actors`)
}

onMounted(loadNodes)
</script>
