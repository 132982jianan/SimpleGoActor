const TOKEN_STORAGE_KEY = 'insight_admin_token'

export const CODE_DANGER_CONFIRM = 42800

export interface AdminEnvelope<T> {
  code: number
  message: string
  data: T
}

export class AdminApiError extends Error {
  code: number
  httpStatus: number

  constructor(code: number, message: string, httpStatus: number) {
    super(message)
    this.code = code
    this.httpStatus = httpStatus
  }
}

export function getStoredToken(): string {
  return localStorage.getItem(TOKEN_STORAGE_KEY) || ''
}

export function setStoredToken(token: string): void {
  if (token) {
    localStorage.setItem(TOKEN_STORAGE_KEY, token)
  } else {
    localStorage.removeItem(TOKEN_STORAGE_KEY)
  }
}

export async function requestApi<T>(
  path: string,
  options: {
    method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
    query?: Record<string, string | number | boolean | undefined>
    body?: unknown
    skipAuthRedirect?: boolean
  } = {}
): Promise<T> {
  let fullUrl = path
  if (options.query) {
    const searchParams = new URLSearchParams()
    for (const [key, value] of Object.entries(options.query)) {
      if (value !== undefined && value !== '') {
        searchParams.set(key, String(value))
      }
    }
    const qs = searchParams.toString()
    if (qs) {
      fullUrl += (fullUrl.includes('?') ? '&' : '?') + qs
    }
  }

  const headers: Record<string, string> = {
    Accept: 'application/json'
  }
  const token = getStoredToken()
  if (token) {
    headers.Authorization = `Bearer ${token}`
  }
  let payload: string | undefined
  if (options.body !== undefined) {
    headers['Content-Type'] = 'application/json'
    payload = JSON.stringify(options.body)
  }

  const response = await fetch(fullUrl, {
    method: options.method || 'GET',
    headers,
    body: payload
  })

  let envelope: AdminEnvelope<T> | null = null
  try {
    envelope = (await response.json()) as AdminEnvelope<T>
  } catch {
    throw new AdminApiError(response.status, `HTTP ${response.status}`, response.status)
  }

  if (response.status === 401 && !options.skipAuthRedirect) {
    setStoredToken('')
    if (window.location.pathname !== '/login') {
      window.location.href = `/login?redirect=${encodeURIComponent(window.location.pathname + window.location.search)}`
    }
  }

  if (!response.ok || !envelope || envelope.code !== 0) {
    throw new AdminApiError(
      envelope?.code ?? response.status,
      envelope?.message || `请求失败 (${response.status})`,
      response.status
    )
  }
  return envelope.data
}
