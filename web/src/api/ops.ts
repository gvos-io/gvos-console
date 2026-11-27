// M1 ops-plane API surface: typed wrappers over the BFF proxies.
import http, { errText } from './client'
import type { CursorPage } from './types'

export interface Account {
  id: string
  name: string
  username?: string
  parent_id?: string | null
  rate_group?: string
  postpaid?: boolean
  credit?: number
  status?: string
  [k: string]: unknown
}

export interface Rate {
  prefix: string
  price: number
  init_dur?: number
  step_dur?: number
  [k: string]: unknown
}

export interface Gateway {
  id: string
  addr?: string
  priority?: number
  enabled?: boolean
  [k: string]: unknown
}

export interface CdrRow {
  call_id?: string
  account_id?: string
  dest?: string
  duration?: number
  billed_secs?: number
  cost?: number
  [k: string]: unknown
}

export interface BlocklistEntry {
  id: string
  kind?: string
  scope?: string
  pattern?: string
  [k: string]: unknown
}

export interface IpRule {
  id: string
  cidr?: string
  action?: string
  [k: string]: unknown
}

// Generic passthrough GET returning parsed JSON (envelope handled).
// Note: system/info lives under /api/v1/system, NOT /ops — see the
// dedicated call at the bottom.
async function opsGet<T>(path: string, params?: Record<string, unknown>): Promise<T> {
  const { data } = await http.get<T>(`/ops${path}`, { params })
  return data
}

async function sysGet<T>(path: string): Promise<T> {
  const { data } = await http.get<T>(`/system${path}`)
  return data
}

async function opsWrite<T>(method: 'post' | 'put' | 'delete', path: string, body?: unknown, extra?: Record<string, string>): Promise<T> {
  const { data } = await http.request<T>({ method, url: `/ops${path}`, data: body, headers: extra })
  return data
}

async function listPage<T>(path: string, keys: string[], params?: Record<string, unknown>): Promise<CursorPage<T>> {
  const data = await opsGet<Record<string, unknown>>(path, params)
  let items: T[] = []
  for (const k of keys) {
    const v = data[k]
    if (Array.isArray(v)) {
      items = v as T[]
      break
    }
  }
  return { items, next_cursor: String(data.next_cursor ?? '') }
}

export const api = {
  // Accounts (FR-ACCT-*). Core may return accounts|items.
  accounts: (params?: Record<string, unknown>) =>
    listPage<Account>('/accounts', ['items', 'accounts'], params),
  createAccount: (a: Partial<Account>) => opsWrite<{ id?: string }>('post', '/accounts', a),
  topup: (id: string, delta: number, reason: string, idemKey: string) =>
    opsWrite<Record<string, unknown>>('post', `/accounts/${id}/topup`, { delta, reason }, { 'Idempotency-Key': idemKey }),

  // Rates (FR-RATE-*).
  rates: () => listPage<Rate>('/rates', ['items', 'rates']),
  putRates: (rates: Rate[]) => opsWrite<Record<string, unknown>>('put', '/rates', rates),

  // Gateways (FR-GW-*).
  gateways: () => listPage<Gateway>('/gateways', ['items', 'gateways']),
  putGateways: (gws: Gateway[]) => opsWrite<Record<string, unknown>>('put', '/gateways', gws),
  deleteGateway: (id: string) => opsWrite<Record<string, unknown>>('delete', `/gateways/${encodeURIComponent(id)}`),

  // CDRs (FR-CDR-*). Filters are forwarded to core via BFF proxy query.
  cdrs: (params: {
    cursor?: string
    limit?: number
    account_id?: string
    dest?: string
    call_id?: string
  }) => listPage<CdrRow>('/cdrs', ['items', 'cdrs'], params),

  // Recording (FR-REC-*).
  recordingInfo: () => opsGet<{ enabled: boolean }>('/recording'),
  setRecording: (enabled: boolean) => opsWrite<{ enabled: boolean }>('post', '/recording', { enabled }),
  recordingTracks: (callId: string) => opsGet<{ call_id: string; tracks: string[] }>(`/recording/${encodeURIComponent(callId)}`),

  // Risk (FR-RISK-*).
  riskRules: () => opsGet<{ items: unknown[] }>('/risk-rules'),
  putRiskRules: (rules: unknown[]) => opsWrite<Record<string, unknown>>('put', '/risk-rules', rules),

  // Blocklist (FR-BL-*).
  blocklist: () => opsGet<CursorPage<BlocklistEntry>>('/blocklist-entries'),
  addBlocklist: (e: { kind: string; scope: string; pattern: string }) =>
    opsWrite<Record<string, unknown>>('post', '/blocklist-entries', e),
  deleteBlocklist: (id: string) => opsWrite<Record<string, unknown>>('delete', `/blocklist-entries/${encodeURIComponent(id)}`),

  // IP allowlist (FR-IP-*). Core GET shape is {rules,count}.
  ipRules: async () => {
    const data = await opsGet<{ rules?: IpRule[]; items?: IpRule[]; count?: number }>('/ipallow/rules')
    return { items: data.items ?? data.rules ?? [], next_cursor: undefined as string | undefined }
  },
  putIpRules: (rules: IpRule[]) => opsWrite<Record<string, unknown>>('post', '/ipallow/rules', { rules }),
  putIpRulesEmpty: (rules: IpRule[]) => opsWrite<Record<string, unknown>>('post', '/ipallow/rules', { rules, confirm_empty: true }),
  deleteIpRule: (id: string) => opsWrite<Record<string, unknown>>('delete', `/ipallow/rules/${encodeURIComponent(id)}`),

  // Registrations (FR-REG-*).
  registrations: () => opsGet<CursorPage<Record<string, unknown>>>('/registrations'),

  // Keys (FR-KEY-*).
  keys: () => opsGet<CursorPage<{ prefix: string; role: string; tenant_id?: string }>>('/keys'),
  createKey: (role: string, tenantId?: string) => opsWrite<{ key: string; prefix: string }>('post', '/keys', { role, tenant_id: tenantId }),
  revokeKey: (prefix: string) => opsWrite<Record<string, unknown>>('delete', `/keys/${encodeURIComponent(prefix)}`),

  // System (FR-SYS-*): console-domain route (/system/info), not the
  // core proxy prefix.
  systemInfo: () => sysGet<Record<string, string>>('/info'),
}

// Recording playback URL (goes through the BFF proxy, browser JWT auth).
export function recordingUrl(callId: string, track: string): string {
  return `/api/v1/ops/recording/${encodeURIComponent(callId)}/${encodeURIComponent(track)}`
}

export { errText }
