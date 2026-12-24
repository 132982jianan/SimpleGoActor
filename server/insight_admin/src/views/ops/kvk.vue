<template>
  <div class="page-card">
    <div class="page-toolbar">
      <el-button type="primary" icon="Refresh" :loading="loading" @click="loadKvk">刷新状态</el-button>
      <el-button v-if="authStore.canWrite" type="warning" :loading="submitting" @click="advancePhase()">
        顺推下一阶段
      </el-button>
    </div>

    <el-steps v-if="kvk" :active="kvk.phase" finish-status="success" align-center style="margin: 20px 0 28px">
      <el-step v-for="(name, idx) in phaseNames" :key="idx" :title="name" :description="`Phase ${idx}`" />
    </el-steps>

    <el-descriptions v-if="kvk" :column="3" border style="margin-bottom: 20px">
      <el-descriptions-item label="赛季编号">{{ kvk.seasonId }}</el-descriptions-item>
      <el-descriptions-item label="赛季名称">{{ kvk.seasonName || '-' }}</el-descriptions-item>
      <el-descriptions-item label="战场服号">game{{ kvk.kvkServerId }}</el-descriptions-item>
      <el-descriptions-item label="当前阶段">
        <el-tag type="primary">{{ phaseNames[kvk.phase] || `Phase ${kvk.phase}` }}</el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="阶段截止时间" :span="2">
        <span class="mono-text">{{ formatTime(kvk.phaseEndTimeMs) }}</span>
      </el-descriptions-item>
    </el-descriptions>

    <div v-if="authStore.canWrite" class="page-toolbar">
      <span>定向切换阶段：</span>
      <el-button
        v-for="(name, idx) in phaseNames"
        :key="idx"
        size="small"
        :type="kvk?.phase === idx ? 'primary' : 'default'"
        :loading="submitting"
        @click="advancePhase(idx)"
      >
        {{ idx }} · {{ name }}
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { opsApi, type KvkStatus } from '@/api/modules'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const loading = ref(false)
const submitting = ref(false)
const kvk = ref<KvkStatus | null>(null)

const phaseNames = ['休赛期', '匹配备战', '前哨开战', '王座决战', '结算返乡']

function formatTime(ms: number) {
  return ms ? new Date(ms).toLocaleString('zh-CN', { hour12: false }) : '-'
}

async function loadKvk() {
  loading.value = true
  try {
    kvk.value = await opsApi.getKvk()
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

async function advancePhase(targetPhase?: number) {
  submitting.value = true
  try {
    kvk.value = await opsApi.advanceKvk(targetPhase)
    ElMessage.success(kvk.value.message || 'KvK 阶段切换成功')
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    submitting.value = false
  }
}

onMounted(loadKvk)
</script>
