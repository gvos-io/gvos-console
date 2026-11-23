// Brand + i18n configuration (PRD P2 白标/多语言).
// Brand name: default "gvos" (hard rule: never "G-VOS"); deployers
// override via localStorage "gvos_brand" or window.__GVOS_BRAND__.
export const brand = {
  name: (window as unknown as { __GVOS_BRAND__?: string }).__GVOS_BRAND__
    || localStorage.getItem('gvos_brand')
    || 'gvos',
}

export type Locale = 'zh-CN' | 'en-US'

const LOCALE_KEY = 'gvos_locale'

export function storedLocale(): Locale {
  const v = localStorage.getItem(LOCALE_KEY)
  return v === 'en-US' ? 'en-US' : 'zh-CN'
}

export function storeLocale(l: Locale) {
  localStorage.setItem(LOCALE_KEY, l)
}
