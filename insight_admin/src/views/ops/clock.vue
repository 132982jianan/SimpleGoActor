<template>
  <div class="page-card">
    <div class="page-toolbar">
      <el-button type="primary" icon="Refresh" :loading="loading" @click="loadClock">刷新时钟</el-button>
    </div>

    <el-descriptions v-if="clock" :column="3" border style="margin-bottom: 20px">
      <el-descriptions-item label="权威逻辑时间">
        <span class="mono-text">{{ formatTime(clock.serverTimeMs) }}</span>
      </el-descriptions-item>
      <el-descriptions-item label="物理系统时间">
        <span class="mono-text">{{ formatTime(clock.physicalTimeMs) }}</span>
      </el-descriptions-item>
      <el-descriptions-item label="累计偏移量">
        <el-tag :type="clock.offsetMs === 0 ? 'success' : 'warning'">
          {{ Math.round(clock.offsetMs / 1000) }} 秒（{{ clock.offsetMs }} ms）
        </el-tag>
      </el-descriptions-item>
    </el-descriptions>

    <el-form v-if="authStore.canWrite" inline>
      <el-form-item label="快捷快进">
        <el-button-group>
          <el-button @click="advance(60)">+1 分钟</el-button>
          <el-button @click="advance(3600)">+1 小时</el-button>
          <el-button @click="advance(86400)">+1 天</el-button>
        </el-button-group>
      </el-form-item>
      <el-form-item label="自定义秒数">
        <el-input-number v-model="customSec" :min="-8640000" :max="8640000" />
        <el-button type="primary" style="margin-left: 8px" :loading="submitting" @click="advance(customSec)">
          应用偏移
        </el-button>
      </el-form-item>
      <el-form-item>
        <el-button type="danger" plain :loading="submitting" @click="resetClock">归零重置</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { opsApi, type ClockStatus } from '@/api/modules'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const loading = ref(false)
const submitting = ref(false)
const clock = ref<ClockStatus | null>(null)
const customSec = ref(300)

function formatTime(ms: number) {
  return ms ? new Date(ms).toLocaleString('zh-CN', { hour12: false }) : '-'
}

async function loadClock() {
  loading.value = true
  try {
    clock.value = await opsApi.getClock()
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

async function advance(deltaSec: number) {
  submitting.value = true
  try {
    clock.value = await opsApi.advanceClock({ deltaSec })
    ElMessage.success(`全集群逻辑时钟已推进 ${deltaSec} 秒`)
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    submitting.value = false
  }
}

async function resetClock() {
  submitting.value = true
  try {
    clock.value = await opsApi.advanceClock({ reset: true })
    ElMessage.success('全集群逻辑时钟已归零重置')
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    submitting.value = false
  }
}

onMounted(loadClock)
</script>
