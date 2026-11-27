// Session store: token + user + permission helpers (FR-PLAT-003/004).
import { defineStore } from 'pinia'
import type { UserInfo } from '@/api/types'

const TOKEN_KEY = 'gvos_console_token'
const REFRESH_KEY = 'gvos_console_refresh'
const USER_KEY = 'gvos_console_user'

function loadUser(): UserInfo | null {
  try {
    const raw = localStorage.getItem(USER_KEY)
    return raw ? (JSON.parse(raw) as UserInfo) : null
  } catch {
    return null
  }
}

export const useSession = defineStore('session', {
  state: () => ({
    token: localStorage.getItem(TOKEN_KEY) ?? '',
    refreshToken: localStorage.getItem(REFRESH_KEY) ?? '',
    user: loadUser(),
  }),
  getters: {
    isLoggedIn: (s) => !!s.token && !!s.user,
    isTenant: (s) => !!s.user?.tenant_id,
    perms(): Set<string> {
      return new Set(this.user?.perms ?? [])
    },
  },
  actions: {
    set(token: string, user: UserInfo, refreshToken?: string) {
      this.token = token
      this.user = user
      localStorage.setItem(TOKEN_KEY, token)
      localStorage.setItem(USER_KEY, JSON.stringify(user))
      if (refreshToken != null) {
        this.refreshToken = refreshToken
        if (refreshToken) localStorage.setItem(REFRESH_KEY, refreshToken)
        else localStorage.removeItem(REFRESH_KEY)
      }
    },
    clear() {
      this.token = ''
      this.refreshToken = ''
      this.user = null
      localStorage.removeItem(TOKEN_KEY)
      localStorage.removeItem(REFRESH_KEY)
      localStorage.removeItem(USER_KEY)
    },
    // Wildcard "*" (super_admin) matches everything.
    can(permission: string): boolean {
      return this.perms.has('*') || this.perms.has(permission)
    },
  },
})
