// Types mirroring data-structures.md §2 / §10. Field names follow
// the BFF JSON (snake_case).
export interface UserInfo {
  id: string
  username: string
  display_name: string
  tenant_id?: string
  roles: string[]
  perms: string[]
  status: string
}

export interface LoginResult {
  access_token: string
  refresh_token?: string
  token_type: 'Bearer'
  expires_in: number
  user: UserInfo
}

export interface CursorPage<T> {
  items: T[]
  next_cursor: string
}

export interface ApiError {
  error: {
    code: string
    message: string
    details?: Record<string, unknown>
  }
}

export type PermissionCode =
  | 'ops.dashboard.read'
  | 'ops.accounts.read'
  | 'ops.accounts.write'
  | 'ops.accounts.topup'
  | 'ops.rates.read'
  | 'ops.rates.write'
  | 'ops.gateways.read'
  | 'ops.gateways.write'
  | 'ops.dids.read'
  | 'ops.dids.write'
  | 'ops.cdr.read'
  | 'ops.recording.read'
  | 'ops.recording.write'
  | 'ops.risk.read'
  | 'ops.risk.write'
  | 'ops.blocklist.read'
  | 'ops.blocklist.write'
  | 'ops.ipallow.read'
  | 'ops.ipallow.write'
  | 'ops.packages.read'
  | 'ops.packages.write'
  | 'ops.registrations.read'
  | 'ops.reports.read'
  | 'ops.reports.write'
  | 'ops.webhooks.read'
  | 'ops.webhooks.write'
  | 'ops.axb.read'
  | 'ops.axb.write'
  | 'ops.teardown.write'
  | 'ops.keys.write'
  | 'ops.system.read'
  | 'ops.system.write'
  | 'ops.audit.read'
  | 'ops.users.admin'
  | 'portal.dashboard.read'
  | 'portal.accounts.read'
  | 'portal.cdr.read'
  | 'portal.packages.read'
  | 'portal.webhooks.read'
  | 'portal.webhooks.write'
