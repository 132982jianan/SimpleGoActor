const TOKEN_STORAGE_KEY = 'insight_admin_token'

export const CODE_CONFLICT = 40900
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

function buildUrlWithQuery(
  path: string,
  query?: Record<string, string | number | boolean | undefined>
): string {
  if (!query) return path
  const searchParams = new URLSearchParams()
  for (const [key, value] of Object.entries(query)) {
    if (value !== undefined && value !== '') {
      searchParams.set(key, String(value))
    }
  }
  const qs = searchParams.toString()
  if (!qs) return path
  return path + (path.includes('?') ? '&' : '?') + qs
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
  const fullUrl = buildUrlWithQuery(path, options.query)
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

export async function uploadFormData<T>(path: string, formData: FormData): Promise<T> {
  const headers: Record<string, string> = {
    Accept: 'application/json'
  }
  const token = getStoredToken()
  if (token) {
    headers.Authorization = `Bearer ${token}`
  }

  const response = await fetch(path, {
    method: 'POST',
    headers,
    body: formData
  })

  let envelope: AdminEnvelope<T> | null = null
  try {
    envelope = (await response.json()) as AdminEnvelope<T>
  } catch {
    throw new AdminApiError(response.status, `HTTP ${response.status}`, response.status)
  }

  if (response.status === 401) {
    setStoredToken('')
    if (window.location.pathname !== '/login') {
      window.location.href = `/login?redirect=${encodeURIComponent(window.location.pathname + window.location.search)}`
    }
  }

  if (!response.ok || !envelope || envelope.code !== 0) {
    throw new AdminApiError(
      envelope?.code ?? response.status,
      envelope?.message || `上传失败 (${response.status})`,
      response.status
    )
  }
  return envelope.data
}

export async function downloadBlob(
  path: string,
  query?: Record<string, string | number | boolean | undefined>,
  fallbackFileName = 'export.zip'
): Promise<{ blob: Blob; fileName: string }> {
  const fullUrl = buildUrlWithQuery(path, query)
  const headers: Record<string, string> = {}
  const token = getStoredToken()
  if (token) {
    headers.Authorization = `Bearer ${token}`
  }

  const response = await fetch(fullUrl, { method: 'GET', headers })
  if (!response.ok) {
    let message = `下载失败 (${response.status})`
    let code = response.status
    try {
      const errBody = (await response.json()) as AdminEnvelope<unknown>
      if (errBody?.message) message = errBody.message
      if (errBody?.code) code = errBody.code
    } catch {
      // ignore non-json error body
    }
    throw new AdminApiError(code, message, response.status)
  }

  const disposition = response.headers.get('Content-Disposition') || ''
  const match = disposition.match(/filename="?([^";]+)"?/i)
  const fileName = match?.[1] || fallbackFileName
  const blob = await response.blob()
  return { blob, fileName }
}
