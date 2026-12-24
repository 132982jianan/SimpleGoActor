<template>
  <div class="page-card">
    <div class="page-toolbar">
      <el-button type="primary" icon="Refresh" :loading="loading" @click="loadRouting">刷新路由表</el-button>
      <el-tag type="info" v-if="data">固定分片槽位数: {{ data.routing.shardCount }}</el-tag>
      <el-tag :type="data?.routing.replaceSpec ? 'warning' : 'success'" v-if="data">
        当前覆写规则: {{ data.routing.replaceSpec || '默认（无覆写）' }}
      </el-tag>
    </div>

    <el-table :data="slotRows" border stripe style="margin-bottom: 18px">
      <el-table-column prop="slot" label="槽位 Slot" width="120" />
      <el-table-column prop="sectors" label="对应区服示例" min-width="200" />
      <el-table-column prop="defaultNode" label="默认联盟服" width="140" />
      <el-table-column label="当前生效联盟服" width="180">
        <template #default="{ row }">
          <el-tag :type="row.replaced ? 'warning' : 'success'">
            alliance-{{ row.targetNode }} {{ row.replaced ? '(热备接管)' : '(默认)' }}
          </el-tag>
        </template>
      </el-table-column>
    </el-table>

    <el-form v-if="authStore.canWrite" inline style="margin-bottom: 16px">
      <el-form-item label="replace_server 覆写表达式">
        <el-input
          v-model="replaceInput"
          class="mono-text"
          style="width: 300px"
          placeholder='如 "0;99|1;3"，留空表示清空恢复默认'
          clearable
        />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :loading="submitting" @click="submitReplace">下发至 etcd</el-button>
        <el-button type="danger" plain :loading="submitting" @click="clearReplace">恢复默认槽位</el-button>
      </el-form-item>
    </el-form>

    <h4 style="margin: 12px 0 8px">在线联盟服节点</h4>
    <el-table :data="data?.onlineNodes || []" border size="small">
      <el-table-column prop="nodeId" label="节点 ID" width="100" />
      <el-table-column prop="processName" label="进程名" width="160" />
      <el-table-column label="RPC 地址">
        <template #default="{ row }">
          <span class="mono-text">{{ row.privateIp }}:{{ row.privateRpcPort }}</span>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { opsApi, type AllianceRoutingResponse } from '@/api/modules'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const loading = ref(false)
const submitting = ref(false)
const data = ref<AllianceRoutingResponse | null>(null)
const replaceInput = ref('')

const slotRows = computed(() => {
  if (!data.value) return []
  const count = data.value.routing.shardCount || 4
  const map = data.value.routing.slot2Node || {}
  const rows = []
  for (let slot = 0; slot < count; slot += 1) {
    const defaultNode = slot + 1
    const targetNode = map[String(slot)] ?? defaultNode
    const sectors = [slot + 1, slot + 1 + count, slot + 1 + count * 2].map((s) => `${s}服`).join(' / ')
    rows.push({
      slot,
      sectors,
      defaultNode: `alliance-${defaultNode}`,
      targetNode,
      replaced: targetNode !== defaultNode
    })
  }
  return rows
})

async function loadRouting() {
  loading.value = true
  try {
    data.value = await opsApi.getAllianceRouting()
    replaceInput.value = data.value.routing.replaceSpec || ''
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

async function submitReplace() {
  submitting.value = true
  try {
    data.value = await opsApi.updateAllianceReplace(replaceInput.value.trim())
    ElMessage.success('联盟服热备路由已同步至全集群')
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    submitting.value = false
  }
}

async function clearReplace() {
  replaceInput.value = ''
  await submitReplace()
}

onMounted(loadRouting)
</script>
