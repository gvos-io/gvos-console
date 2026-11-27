// Brand + i18n configuration (PRD P2 白标/多语言 + 深白标).
// Defaults: name "gvos" (never "G-VOS"). Override via window.__GVOS_*__
// or localStorage keys; System 页可即时写入 localStorage。
const win = window as unknown as {
  __GVOS_BRAND__?: string
  __GVOS_BRAND_COLOR__?: string
  __GVOS_BRAND_LOGO__?: string
  __GVOS_BRAND_DOMAIN__?: string
}

function read(key: string, winVal?: string): string {
  return (winVal || localStorage.getItem(key) || '').trim()
}

export const brand = {
  name: read('gvos_brand', win.__GVOS_BRAND__) || 'gvos',
  color: read('gvos_brand_color', win.__GVOS_BRAND_COLOR__),
  logo: read('gvos_brand_logo', win.__GVOS_BRAND_LOGO__),
  domain: read('gvos_brand_domain', win.__GVOS_BRAND_DOMAIN__),
}

applyBrand()

export function applyBrand(next?: Partial<typeof brand>) {
  if (next?.name != null) brand.name = next.name || 'gvos'
  if (next?.color != null) brand.color = next.color
  if (next?.logo != null) brand.logo = next.logo
  if (next?.domain != null) brand.domain = next.domain

  if (brand.color) {
    document.documentElement.style.setProperty('--gvos-brand', brand.color)
  }
  if (brand.logo) {
    document.documentElement.style.setProperty('--gvos-brand-logo', `url(${JSON.stringify(brand.logo)})`)
  } else {
    document.documentElement.style.removeProperty('--gvos-brand-logo')
  }
}

export function persistBrand(next: Partial<typeof brand>) {
  if (next.name != null) localStorage.setItem('gvos_brand', next.name)
  if (next.color != null) {
    if (next.color) localStorage.setItem('gvos_brand_color', next.color)
    else localStorage.removeItem('gvos_brand_color')
  }
  if (next.logo != null) {
    if (next.logo) localStorage.setItem('gvos_brand_logo', next.logo)
    else localStorage.removeItem('gvos_brand_logo')
  }
  if (next.domain != null) {
    if (next.domain) localStorage.setItem('gvos_brand_domain', next.domain)
    else localStorage.removeItem('gvos_brand_domain')
  }
  applyBrand(next)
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
