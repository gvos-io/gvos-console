// Brand + i18n configuration (PRD P2 白标/多语言).
// Brand name: default "gvos" (hard rule: never "G-VOS"); deployers
// override via localStorage "gvos_brand" or window.__GVOS_BRAND__.
const win = window as unknown as {
  __GVOS_BRAND__?: string
  __GVOS_BRAND_COLOR__?: string
}

export const brand = {
  name: win.__GVOS_BRAND__ || localStorage.getItem('gvos_brand') || 'gvos',
  color: win.__GVOS_BRAND_COLOR__ || localStorage.getItem('gvos_brand_color') || '',
}

// Apply optional brand accent into CSS variables early.
if (brand.color) {
  document.documentElement.style.setProperty('--gvos-brand', brand.color)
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
