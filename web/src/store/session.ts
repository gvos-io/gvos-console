// Session store: token + user + permission helpers (FR-PLAT-003/004).
import { defineStore } from 'pinia'
import type { UserInfo } from '@/api/types'

const TOKEN_KEY = 'gvos_console_token'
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
    set(token: string, user: UserInfo) {
      this.token = token
      this.user = user
      localStorage.setItem(TOKEN_KEY, token)
      localStorage.setItem(USER_KEY, JSON.stringify(user))
    },
    clear() {
      this.token = ''
      this.user = null
      localStorage.removeItem(TOKEN_KEY)
      localStorage.removeItem(USER_KEY)
    },
    // Wildcard "*" (super_admin) matches everything.
    can(permission: string): boolean {
      return this.perms.has('*') || this.perms.has(permission)
    },
  },
})
