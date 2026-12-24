import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录', public: true }
  },
  {
    path: '/',
    component: () => import('@/layout/MainLayout.vue'),
    redirect: '/config',
    children: [
      {
        path: 'config',
        name: 'ConfigCenter',
        component: () => import('@/views/config/index.vue'),
        meta: { title: '配置中心', icon: 'Files' }
      },
      {
        path: 'etcd',
        name: 'EtcdAdmin',
        component: () => import('@/views/etcd/index.vue'),
        meta: { title: 'Etcd 键值浏览', icon: 'Connection' }
      },
      {
        path: 'nodes',
        name: 'NodeMonitor',
        component: () => import('@/views/nodes/index.vue'),
        meta: { title: '集群节点监控', icon: 'Monitor' }
      },
      {
        path: 'nodes/:kind/:routingId/actors',
        name: 'NodeActors',
        component: () => import('@/views/nodes/actors.vue'),
        meta: { title: 'Actor 统计明细', hidden: true, activeMenu: '/nodes' }
      },
      {
        path: 'ops/clock',
        name: 'OpsClock',
        component: () => import('@/views/ops/clock.vue'),
        meta: { title: '逻辑时钟控制', icon: 'Clock' }
      },
      {
        path: 'ops/kvk',
        name: 'OpsKvk',
        component: () => import('@/views/ops/kvk.vue'),
        meta: { title: 'KvK 赛程控制', icon: 'Trophy' }
      },
      {
        path: 'ops/alliance',
        name: 'OpsAlliance',
        component: () => import('@/views/ops/alliance.vue'),
        meta: { title: '联盟热备路由', icon: 'Share' }
      },
      {
        path: 'players',
        name: 'PlayerAdmin',
        component: () => import('@/views/player/index.vue'),
        meta: { title: '玩家查询与发奖', icon: 'User' }
      },
      {
        path: 'sectors',
        name: 'SectorAdmin',
        component: () => import('@/views/sector/index.vue'),
        meta: { title: '区服状态管理', icon: 'Platform' }
      },
      {
        path: 'audit',
        name: 'AuditLogs',
        component: () => import('@/views/audit/index.vue'),
        meta: { title: '操作审计日志', icon: 'Document' }
      },
      {
        path: 'users',
        name: 'GmUsers',
        component: () => import('@/views/users/index.vue'),
        meta: { title: 'GM 用户管理', icon: 'Setting', requiresSuperAdmin: true }
      },
      {
        path: 'mail',
        name: 'MailScheduler',
        component: () => import('@/views/mail/index.vue'),
        meta: { title: '邮件调度', icon: 'Message' }
      },
      {
        path: 'bulletin',
        name: 'BulletinAdmin',
        component: () => import('@/views/bulletin/index.vue'),
        meta: { title: '公告管理', icon: 'Bell' }
      },
      {
        path: 'block',
        name: 'BlockAndWhitelist',
        component: () => import('@/views/block/index.vue'),
        meta: { title: '封禁与白名单', icon: 'Lock' }
      }
    ]
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/config'
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach(async (to) => {
  const authStore = useAuthStore()
  if (to.meta.public) {
    if (authStore.isLoggedIn) {
      return '/config'
    }
    return true
  }
  if (!authStore.isLoggedIn) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  if (!authStore.loaded) {
    const me = await authStore.fetchMe()
    if (!me) {
      return { path: '/login', query: { redirect: to.fullPath } }
    }
  }
  if (to.meta.requiresSuperAdmin && !authStore.isSuperAdmin) {
    return '/config'
  }
  return true
})

export default router
