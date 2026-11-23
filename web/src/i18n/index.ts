// i18n assembly: vue-i18n with zh-CN default, en-US alternate,
// persisted per browser. Re-export a typed `t`-friendly instance.
import { createI18n } from 'vue-i18n'
import zhCN from './zh-CN'
import enUS from './en-US'
import { storedLocale, storeLocale, type Locale } from '@/config/brand'

export const i18n = createI18n({
  legacy: false,
  locale: storedLocale(),
  fallbackLocale: 'zh-CN',
  messages: {
    'zh-CN': zhCN,
    'en-US': enUS,
  },
})

export function setLocale(l: Locale) {
  i18n.global.locale.value = l
  storeLocale(l)
}

export function currentLocale(): Locale {
  return i18n.global.locale.value === 'en-US' ? 'en-US' : 'zh-CN'
}

export function toggleLocale() {
  setLocale(i18n.global.locale.value === 'zh-CN' ? 'en-US' : 'zh-CN')
}

// Error text helper shared with the axios layer (uses i18n keys
// under error.*; unknown codes fall back to code: message).
import axios from 'axios'
import type { ApiError } from '@/api/types'
export function errTextI18n(err: unknown): string {
  const t = i18n.global.t
  if (axios.isAxiosError(err)) {
    const body = err.response?.data as ApiError | undefined
    if (body?.error?.code) {
      const key = `error.${body.error.code}`
      const known = t(key)
      if (known !== key) return known
      return t('error.fallback', { code: body.error.code, message: body.error.message })
    }
    if (!err.response) return t('error.network')
    return t('error.server', { status: String(err.response.status) })
  }
  return String(err)
}
