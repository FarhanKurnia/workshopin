export const BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1'
const STORAGE_URL = import.meta.env.VITE_STORAGE_URL || 'http://localhost:8080'

const ACCESS_TOKEN_KEY = 'workshopin_access_token'
const REFRESH_TOKEN_KEY = 'workshopin_refresh_token'

// Resolve relative URLs (e.g. /uploads/banners/x.jpg) against the storage backend
export function resolveStorageUrl(path: string | null | undefined): string {
  if (!path) return ''
  if (path.startsWith('http://') || path.startsWith('https://')) return path
  return `${STORAGE_URL}${path.startsWith('/') ? '' : '/'}${path}`
}

// Token helpers

export function getAccessToken(): string | null {
  return localStorage.getItem(ACCESS_TOKEN_KEY)
}

export function getRefreshToken(): string | null {
  return localStorage.getItem(REFRESH_TOKEN_KEY)
}

export function setTokens(access: string, refresh: string): void {
  localStorage.setItem(ACCESS_TOKEN_KEY, access)
  localStorage.setItem(REFRESH_TOKEN_KEY, refresh)
}

export function clearTokens(): void {
  localStorage.removeItem(ACCESS_TOKEN_KEY)
  localStorage.removeItem(REFRESH_TOKEN_KEY)
}

// Error class

export class ApiError extends Error {
  status: number
  errors?: Record<string, string>

  constructor(status: number, message: string, errors?: Record<string, string>) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.errors = errors
  }
}

// Internal fetch with token refresh

let isRefreshing = false
let refreshPromise: Promise<void> | null = null

async function refreshAccessToken(): Promise<void> {
  const refresh = getRefreshToken()
  if (!refresh) throw new ApiError(401, 'No refresh token')

  const res = await fetch(`${BASE_URL}/auth/refresh`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ refresh_token: refresh }),
  })

  if (!res.ok) {
    clearTokens()
    throw new ApiError(401, 'Token refresh failed')
  }

  const json = await res.json()
  if (!json.success) {
    clearTokens()
    throw new ApiError(401, json.message || 'Token refresh failed')
  }

  setTokens(json.data.access_token, json.data.refresh_token)
}

// Main request function

interface RequestOptions {
  body?: unknown
  params?: Record<string, string | number | boolean | undefined>
  auth?: boolean
}

export async function apiRequest<T>(
  method: string,
  path: string,
  options: RequestOptions = {},
): Promise<T> {
  const { body, params, auth = false } = options

  let url = `${BASE_URL}${path}`
  if (params) {
    const searchParams = new URLSearchParams()
    Object.entries(params).forEach(([key, value]) => {
      if (value !== undefined && value !== '') {
        searchParams.set(key, String(value))
      }
    })
    const qs = searchParams.toString()
    if (qs) url += `?${qs}`
  }

  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (auth) {
    const token = getAccessToken()
    if (token) headers['Authorization'] = `Bearer ${token}`
  }

  const res = await fetch(url, {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
  })

  // Handle 401 — attempt token refresh once
  if (res.status === 401 && auth) {
    if (!isRefreshing) {
      isRefreshing = true
      refreshPromise = refreshAccessToken().finally(() => {
        isRefreshing = false
        refreshPromise = null
      })
    }
    try {
      await refreshPromise
      // Retry with new token
      const newToken = getAccessToken()
      if (newToken) headers['Authorization'] = `Bearer ${newToken}`
      const retryRes = await fetch(url, {
        method,
        headers,
        body: body ? JSON.stringify(body) : undefined,
      })
      return parseResponse<T>(retryRes)
    } catch {
      clearTokens()
      throw new ApiError(401, 'Session expired. Please login again.')
    }
  }

  return parseResponse<T>(res)
}

async function parseResponse<T>(res: Response): Promise<T> {
  const json = await res.json()

  if (!res.ok) {
    throw new ApiError(res.status, json.message || 'Request failed', json.errors)
  }

  if (json.success === false) {
    throw new ApiError(res.status, json.message || 'Request failed', json.errors)
  }

  return json.data as T
}

// Convenience methods

export function apiGet<T>(path: string, params?: Record<string, string | number | boolean | undefined>, auth = false): Promise<T> {
  return apiRequest<T>('GET', path, { params, auth })
}

export function apiPost<T>(path: string, body?: unknown, auth = false): Promise<T> {
  return apiRequest<T>('POST', path, { body, auth })
}

export function apiPut<T>(path: string, body?: unknown, auth = true): Promise<T> {
  return apiRequest<T>('PUT', path, { body, auth })
}

export function apiDelete<T>(path: string, auth = true): Promise<T> {
  return apiRequest<T>('DELETE', path, { auth })
}

// Multipart file upload

export async function uploadFile<T>(path: string, file: File, fieldName = 'file', auth = true): Promise<T> {
  const formData = new FormData()
  formData.append(fieldName, file)

  const headers: Record<string, string> = {}
  if (auth) {
    const token = getAccessToken()
    if (token) headers['Authorization'] = `Bearer ${token}`
  }

  const res = await fetch(`${BASE_URL}${path}`, {
    method: 'POST',
    headers,
    body: formData,
  })

  return parseResponse<T>(res)
}

// Paginated request — backend returns { data: [...], meta: { page, page_size, total, total_pages } }

export interface PaginatedResult<T> {
  items: T[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

async function parsePaginatedResponse<T>(res: Response): Promise<PaginatedResult<T>> {
  const json = await res.json()

  if (!res.ok) {
    throw new ApiError(res.status, json.message || 'Request failed', json.errors)
  }

  const items: T[] = Array.isArray(json.data) ? json.data : []
  const meta = json.meta || { total: items.length, page: 1, page_size: items.length, total_pages: 1 }

  return {
    items,
    total: meta.total,
    page: meta.page,
    page_size: meta.page_size,
    total_pages: meta.total_pages,
  }
}

export async function apiGetPaginated<T>(
  path: string,
  params?: Record<string, string | number | boolean | undefined>,
  auth = false,
): Promise<PaginatedResult<T>> {
  const finalParams = { ...params, page: params?.page || 1, page_size: params?.page_size || 20 }

  let url = `${BASE_URL}${path}`
  const searchParams = new URLSearchParams()
  Object.entries(finalParams).forEach(([key, value]) => {
    if (value !== undefined && value !== '') {
      searchParams.set(key, String(value))
    }
  })
  const qs = searchParams.toString()
  if (qs) url += `?${qs}`

  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (auth) {
    const token = getAccessToken()
    if (token) headers['Authorization'] = `Bearer ${token}`
  }

  const res = await fetch(url, { method: 'GET', headers })

  if (res.status === 401 && auth) {
    if (!isRefreshing) {
      isRefreshing = true
      refreshPromise = refreshAccessToken().finally(() => {
        isRefreshing = false
        refreshPromise = null
      })
    }
    try {
      await refreshPromise
      const newToken = getAccessToken()
      if (newToken) headers['Authorization'] = `Bearer ${newToken}`
      const retryRes = await fetch(url, { method: 'GET', headers })
      return parsePaginatedResponse<T>(retryRes)
    } catch {
      clearTokens()
      throw new ApiError(401, 'Session expired. Please login again.')
    }
  }

  return parsePaginatedResponse<T>(res)
}
