<template>
  <div class="page-card placeholder-box">
    <el-empty :description="`${title} · 二期规划模块，敬请期待`" />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const title = computed(() => (route.meta.title as string) || '二期功能')
</script>

<style scoped>
.placeholder-box {
  min-height: 360px;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
