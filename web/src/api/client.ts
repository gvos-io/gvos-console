// The only HTTP layer: talks exclusively to the console BFF
// (hard constraint #3/#4 — never gvos-core directly).
import axios from 'axios'
import type { ApiError, CursorPage, LoginResult, UserInfo } from './types'
import { useSession } from '@/store/session'
import router from '@/router'

const http = axios.create({ baseURL: '/api/v1', timeout: 15000 })
export default http

http.interceptors.request.use((config) => {
  const token = useSession().token
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

// Single-flight token refresh. The server ROTATES refresh tokens
// (one-time use), so concurrent 401s must share ONE refresh call —
// a second parallel use of the same token would fail and log the
// user out mid-work. Without this flow the stored refresh token was
// dead weight: the 8h access-token expiry threw users to the login
// page despite a valid 7-day refresh credential.
let refreshInFlight: Promise<string> | null = null

async function doRefresh(): Promise<string> {
  if (!refreshInFlight) {
    refreshInFlight = (async () => {
      const session = useSession()
      // Bare axios on purpose: going through `http` would re-enter the
      // 401 interceptor below on failure.
      const { data } = await axios.post<{ access_token: string; refresh_token?: string }>(
        '/api/v1/auth/refresh',
        { refresh_token: session.refreshToken },
        { timeout: 15000 },
      )
      const nextRefresh = data.refresh_token ?? ''
      session.set(data.access_token, session.user as UserInfo, nextRefresh)
      try {
        // The server re-validates the user on refresh, so roles/perms
        // may have changed since login — resync the cached identity.
        const me = await fetchMe()
        session.set(data.access_token, me, nextRefresh)
      } catch {
        // Identity resync is best-effort; the fresh token pair stands.
      }
      return data.access_token
    })().finally(() => {
      refreshInFlight = null
    })
  }
  return refreshInFlight
}

http.interceptors.response.use(
  (resp) => resp,
  async (err) => {
    const status = err.response?.status
    const original = err.config as (typeof err.config & { _retried?: boolean }) | undefined
    const url: string = original?.url ?? ''
    // Auth endpoints handle their own 401s (bad credentials must not
    // trigger a refresh or wipe the session behind Login.vue's back).
    const isAuthCall = url.startsWith('/auth/login') || url.startsWith('/auth/refresh')
    if (status === 401 && original && !original._retried && !isAuthCall) {
      const session = useSession()
      if (session.refreshToken) {
        original._retried = true
        try {
          const token = await doRefresh()
          original.headers.Authorization = `Bearer ${token}`
          return http(original)
        } catch {
          // refresh rejected/expired: fall through to the logout below
        }
      }
      session.clear()
      if (router.currentRoute.value.path !== '/login') router.push('/login')
    }
    return Promise.reject(err)
  },
)

// Known core codes map to readable text (FR-PLAT-006).
const CODE_MESSAGES: Record<string, string> = {
  UNAUTHORIZED: '未登录或凭证已过期',
  FORBIDDEN: '没有操作权限',
  BAD_REQUEST: '请求参数错误',
  NOT_FOUND: '资源不存在',
  CONFLICT: '请求冲突',
  CORE_UNAVAILABLE: 'gvos-core 暂不可用，请稍后重试',
  TEARDOWN_UNAVAILABLE: '拆线通道不可用（core API 与 NATS 均不可达）',
  IDEMPOTENCY_CONFLICT: '重复提交与首次请求不一致',
  INSUFFICIENT_CREDIT: '账户余额不足',
  CONFIRM_REQUIRED: '该操作需要二次确认',
  RATE_LIMITED: '请求过于频繁',
}

export function errText(err: unknown): string {
  if (axios.isAxiosError(err)) {
    const body = err.response?.data as ApiError | undefined
    if (body?.error?.code) {
      const detail = (body.error.message || '').trim()
      // Prefer core's concrete message when present (e.g. SSRF URL reject).
      if (detail && detail !== body.error.code) {
        const label = CODE_MESSAGES[body.error.code]
        return label ? `${label}：${detail}` : `${body.error.code}: ${detail}`
      }
      return CODE_MESSAGES[body.error.code] ?? body.error.code
    }
    if (!err.response) return '网络错误，无法连接控制台服务'
    return `服务错误 (${err.response.status})`
  }
  return String(err)
}

export async function login(username: string, password: string): Promise<LoginResult> {
  const { data } = await http.post<LoginResult>('/auth/login', { username, password })
  return data
}

export async function logout(): Promise<void> {
  try {
    await http.post('/auth/logout')
  } finally {
    // stateless JWT: local clear regardless of server outcome
  }
}

export async function fetchMe(): Promise<UserInfo> {
  const { data } = await http.get<{ user: UserInfo }>('/auth/me')
  return data.user
}

export async function dashboardStats(): Promise<Record<string, unknown>> {
  const { data } = await http.get<Record<string, unknown>>('/ops/dashboard/stats')
  return data
}

export interface AuditItem {
  id: string
  actor_username: string
  action: string
  resource_type: string
  resource_id: string
  request_id: string
  ip: string
  success: boolean
  error_code: string
  created_at: string
}

export async function listAudit(params: {
  cursor?: string
  limit?: number
  actor?: string
  action?: string
}): Promise<CursorPage<AuditItem>> {
  const { data } = await http.get<CursorPage<AuditItem>>('/audit', { params })
  return data
}
