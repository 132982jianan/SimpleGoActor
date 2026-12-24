<template>
  <el-container class="insight-layout">
    <el-aside width="220px" class="insight-aside">
      <div class="brand-header">
        <el-icon :size="22" color="#38bdf8"><Cpu /></el-icon>
        <div class="brand-text">
          <div class="brand-title">Insight 运维后台</div>
          <div class="brand-sub">SimpleGoActor SLG</div>
        </div>
      </div>

      <el-menu
        :default-active="activeMenuPath"
        router
        background-color="#0f172a"
        text-color="#cbd5e1"
        active-text-color="#38bdf8"
        class="insight-menu"
      >
        <el-menu-item index="/config">
          <el-icon><Files /></el-icon>
          <span>配置中心</span>
        </el-menu-item>
        <el-menu-item index="/etcd">
          <el-icon><Connection /></el-icon>
          <span>Etcd 键值浏览</span>
        </el-menu-item>
        <el-menu-item index="/nodes">
          <el-icon><Monitor /></el-icon>
          <span>集群节点监控</span>
        </el-menu-item>

        <el-sub-menu index="ops-group">
          <template #title>
            <el-icon><Operation /></el-icon>
            <span>集群运维控制</span>
          </template>
          <el-menu-item index="/ops/clock">
            <el-icon><Clock /></el-icon>
            <span>逻辑时钟控制</span>
          </el-menu-item>
          <el-menu-item index="/ops/kvk">
            <el-icon><Trophy /></el-icon>
            <span>KvK 赛程控制</span>
          </el-menu-item>
          <el-menu-item index="/ops/alliance">
            <el-icon><Share /></el-icon>
            <span>联盟热备路由</span>
          </el-menu-item>
        </el-sub-menu>

        <el-menu-item index="/players">
          <el-icon><User /></el-icon>
          <span>玩家查询与发奖</span>
        </el-menu-item>
        <el-menu-item index="/sectors">
          <el-icon><Platform /></el-icon>
          <span>区服状态管理</span>
        </el-menu-item>

        <el-sub-menu index="liveops-group">
          <template #title>
            <el-icon><Notification /></el-icon>
            <span>运营与风控管理</span>
          </template>
          <el-menu-item index="/mail">
            <el-icon><Message /></el-icon>
            <span>邮件调度</span>
          </el-menu-item>
          <el-menu-item index="/bulletin">
            <el-icon><Bell /></el-icon>
            <span>公告管理</span>
          </el-menu-item>
          <el-menu-item index="/block">
            <el-icon><Lock /></el-icon>
            <span>封禁与白名单</span>
          </el-menu-item>
        </el-sub-menu>

        <el-menu-item index="/audit">
          <el-icon><Document /></el-icon>
          <span>操作审计日志</span>
        </el-menu-item>
        <el-menu-item v-if="authStore.isSuperAdmin" index="/users">
          <el-icon><Setting /></el-icon>
          <span>GM 用户管理</span>
        </el-menu-item>
      </el-menu>
    </el-aside>

    <el-container class="insight-right">
      <el-header class="insight-header">
        <div class="header-left">
          <span class="current-title">{{ currentTitle }}</span>
          <el-tag
            v-if="authStore.user?.mustChangePassword"
            type="warning"
            size="small"
            class="pwd-tip"
            @click="pwdDialogVisible = true"
          >
            初始密码待修改
          </el-tag>
        </div>
        <div class="header-right">
          <el-tag :type="roleTagType" size="small">{{ roleLabel }}</el-tag>
          <el-dropdown @command="handleUserCommand">
            <span class="user-dropdown">
              <el-icon><UserFilled /></el-icon>
              <span>{{ authStore.user?.username || 'admin' }}</span>
              <el-icon><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="password">修改密码</el-dropdown-item>
                <el-dropdown-item divided command="logout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <el-main class="insight-main">
        <router-view />
      </el-main>
    </el-container>

    <el-dialog v-model="pwdDialogVisible" title="修改个人密码" width="420px" destroy-on-close>
      <el-form :model="pwdForm" label-width="88px">
        <el-form-item label="当前密码">
          <el-input v-model="pwdForm.oldPassword" type="password" show-password />
        </el-form-item>
        <el-form-item label="新密码">
          <el-input v-model="pwdForm.newPassword" type="password" show-password placeholder="不少于 6 位" />
        </el-form-item>
        <el-form-item label="确认新密码">
          <el-input v-model="pwdForm.confirmPassword" type="password" show-password />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="pwdDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="pwdSubmitting" @click="submitChangePassword">确认修改</el-button>
      </template>
    </el-dialog>
  </el-container>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/stores/auth'
import { authApi } from '@/api/modules'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const activeMenuPath = computed(() => (route.meta.activeMenu as string) || route.path)
const currentTitle = computed(() => (route.meta.title as string) || 'Insight 运维后台')

const roleLabel = computed(() => {
  switch (authStore.user?.role) {
    case 'super_admin':
      return '超级管理员'
    case 'operator':
      return '运维操作员'
    default:
      return '只读观察员'
  }
})

const roleTagType = computed(() => {
  switch (authStore.user?.role) {
    case 'super_admin':
      return 'danger'
    case 'operator':
      return 'primary'
    default:
      return 'info'
  }
})

const pwdDialogVisible = ref(false)
const pwdSubmitting = ref(false)
const pwdForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: ''
})

async function handleUserCommand(command: string) {
  if (command === 'password') {
    pwdForm.oldPassword = ''
    pwdForm.newPassword = ''
    pwdForm.confirmPassword = ''
    pwdDialogVisible.value = true
    return
  }
  if (command === 'logout') {
    await authStore.logout()
    router.replace('/login')
  }
}

async function submitChangePassword() {
  if (!pwdForm.oldPassword || pwdForm.newPassword.length < 6) {
    ElMessage.warning('请输入旧密码且新密码不少于 6 位')
    return
  }
  if (pwdForm.newPassword !== pwdForm.confirmPassword) {
    ElMessage.warning('两次输入的新密码不一致')
    return
  }
  pwdSubmitting.value = true
  try {
    await authApi.changePassword(pwdForm.oldPassword, pwdForm.newPassword)
    ElMessage.success('密码修改成功，请使用新密码重新登录')
    pwdDialogVisible.value = false
    authStore.clearAuth()
    router.replace('/login')
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    pwdSubmitting.value = false
  }
}
</script>

<style scoped>
.insight-layout {
  width: 100%;
  height: 100%;
}

.insight-aside {
  background: #0f172a;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
}

.brand-header {
  height: 60px;
  padding: 0 16px;
  display: flex;
  align-items: center;
  gap: 10px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
  color: #f8fafc;
}

.brand-title {
  font-size: 15px;
  font-weight: 600;
  line-height: 1.2;
}

.brand-sub {
  font-size: 11px;
  color: #94a3b8;
}

.insight-menu {
  border-right: none;
  flex: 1;
}

.insight-right {
  min-width: 0;
  height: 100%;
}

.insight-header {
  height: 56px;
  background: #ffffff;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.current-title {
  font-size: 16px;
  font-weight: 600;
  color: #1e293b;
}

.pwd-tip {
  cursor: pointer;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 14px;
}

.user-dropdown {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  font-size: 14px;
  color: #334155;
}

.insight-main {
  padding: 16px;
  overflow-y: auto;
}
</style>
