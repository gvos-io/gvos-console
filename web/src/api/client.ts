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

http.interceptors.response.use(
  (resp) => resp,
  (err) => {
    if (err.response?.status === 401) {
      useSession().clear()
      router.push('/login')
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
