import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authApi, type GmUserView } from '@/api/modules'
import { getStoredToken, setStoredToken } from '@/api/http'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string>(getStoredToken())
  const user = ref<GmUserView | null>(null)
  const loaded = ref<boolean>(false)

  const isLoggedIn = computed(() => Boolean(token.value))
  const isSuperAdmin = computed(() => user.value?.role === 'super_admin')
  const canWrite = computed(
    () => user.value?.role === 'super_admin' || user.value?.role === 'operator'
  )

  async function login(username: string, password: string): Promise<void> {
    const resp = await authApi.login(username, password)
    token.value = resp.token
    user.value = resp.user
    loaded.value = true
    setStoredToken(resp.token)
  }

  async function fetchMe(): Promise<GmUserView | null> {
    if (!token.value) {
      user.value = null
      loaded.value = true
      return null
    }
    try {
      user.value = await authApi.me()
      loaded.value = true
      return user.value
    } catch {
      clearAuth()
      return null
    }
  }

  async function logout(): Promise<void> {
    try {
      if (token.value) {
        await authApi.logout()
      }
    } finally {
      clearAuth()
    }
  }

  function clearAuth(): void {
    token.value = ''
    user.value = null
    loaded.value = false
    setStoredToken('')
  }

  return {
    token,
    user,
    loaded,
    isLoggedIn,
    isSuperAdmin,
    canWrite,
    login,
    fetchMe,
    logout,
    clearAuth
  }
})
