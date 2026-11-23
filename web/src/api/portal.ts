// Portal-plane API (FR-PORTAL-002).
import http, { errText } from './client'
import type { CursorPage } from './types'

async function portalGet<T>(path: string, params?: Record<string, unknown>): Promise<T> {
  const { data } = await http.get<T>(`/portal${path}`, { params })
  return data
}

export const portal = {
  me: () => portalGet<{ tenant_id: string; name: string; credit: number }>('/me'),
  stats: () => portalGet<{ calls: number; cost: number }>('/dashboard/stats'),
  accounts: () => portalGet<CursorPage<Record<string, unknown>>>('/accounts'),
  cdrs: (params: { cursor?: string; limit?: number }) =>
    portalGet<CursorPage<Record<string, unknown>>>('/cdrs', params),
  packageUsage: () => portalGet<{ items: unknown[] }>('/packages/usage'),
  webhooks: () => portalGet<CursorPage<{ id: string; url: string; events?: string[] }>>('/webhooks'),
  createWebhook: (wh: { url: string; events: string[] }) =>
    http.post('/portal/webhooks', wh).then((r) => r.data),
  deleteWebhook: (id: string) =>
    http.delete(`/portal/webhooks/${encodeURIComponent(id)}`).then((r) => r.data),
}

export { errText }
