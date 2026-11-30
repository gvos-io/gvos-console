<template>
  <div class="dash">
    <a-spin :loading="loading" style="width: 100%; display: block">
      <header class="hero-head">
        <div>
          <h1>{{ greeting }}</h1>
          <p>{{ t('dashboard.welcomeSoft') }}</p>
        </div>
        <div class="hero-meta">
          <span class="date">{{ todayLabel }}</span>
          <span v-if="personaLabel" class="persona">{{ personaLabel }}</span>
        </div>
      </header>

      <template v-if="errorText && !stats">
        <a-result status="warning" :title="t('dashboard.coreDown')" :subtitle="errorText">
          <template #extra>
            <a-button type="primary" @click="reload">{{ t('common.retry') }}</a-button>
          </template>
        </a-result>
      </template>

      <template v-else>
        <section class="hero-card">
          <div class="hero-main">
            <div class="kicker">{{ t('dashboard.liveCalls') }}</div>
            <div class="hero-num">{{ primaryStat }}</div>
            <div class="hero-sub">{{ t('dashboard.liveCallsHint') }}</div>
          </div>
          <div class="hero-side">
            <div class="health-pill" :class="healthTone">
              <i class="dot" />
              {{ healthLabel }}
            </div>
            <a-button size="mini" type="outline" @click="reload">{{ t('common.refresh') }}</a-button>
          </div>
        </section>

        <div class="metric-row">
          <article v-for="card in secondaryCards" :key="card.key" class="metric">
            <div class="kicker">{{ card.title }}</div>
            <div class="metric-num">{{ card.value }}</div>
            <div v-if="card.foot" class="metric-foot">{{ card.foot }}</div>
          </article>
        </div>

        <section class="panel">
          <div class="panel-h">
            <h2>{{ t('dashboard.shortcuts') }}</h2>
            <span class="muted">{{ t('dashboard.shortcutsHint') }}</span>
          </div>
          <div class="shortcut-grid">
            <button
              v-for="s in shortcuts"
              :key="s.path + s.label"
              type="button"
              class="shortcut"
              @click="go(s.path)"
            >
              <strong>{{ s.label }}</strong>
              <span>{{ s.desc }}</span>
            </button>
          </div>
        </section>
      </template>
    </a-spin>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { dashboardStats, errText } from '@/api/client'
import { useSession } from '@/store/session'
import { currentLocale } from '@/i18n'

const { t } = useI18n()
const router = useRouter()
const session = useSession()

const stats = ref<Record<string, unknown> | null>(null)
const loading = ref(false)
const errorText = ref('')

type Persona = 'finance' | 'network' | 'risk' | 'general'

const persona = computed<Persona>(() => {
  const roles = new Set((session.user?.roles ?? []).map((r) => r.toLowerCase()))
  if (roles.has('super_admin') || session.perms.has('*')) {
    if (session.can('ops.accounts.topup')) return 'finance'
    if (session.can('ops.risk.write') || session.can('ops.blocklist.write')) return 'risk'
    if (session.can('ops.gateways.write')) return 'network'
    return 'general'
  }
  if (roles.has('finance') || session.can('ops.accounts.topup')) return 'finance'
  if (roles.has('risk') || session.can('ops.risk.write') || session.can('ops.blocklist.write')) return 'risk'
  if (
    roles.has('operator') ||
    roles.has('network') ||
    session.can('ops.gateways.write') ||
    session.can('ops.registrations.read')
  ) {
    return 'network'
  }
  return 'general'
})

const personaLabel = computed(() => {
  const map: Record<Persona, string> = {
    finance: t('dashboard.personaFinance'),
    network: t('dashboard.personaNetwork'),
    risk: t('dashboard.personaRisk'),
    general: t('dashboard.personaGeneral'),
  }
  return map[persona.value]
})

const greeting = computed(() => {
  const h = new Date().getHours()
  if (h < 12) return t('dashboard.greetMorning')
  if (h < 18) return t('dashboard.greetAfternoon')
  return t('dashboard.greetEvening')
})

const todayLabel = computed(() => {
  const d = new Date()
  const loc = currentLocale() === 'en-US' ? 'en-US' : 'zh-CN'
  return d.toLocaleDateString(loc, { year: 'numeric', month: 'long', day: 'numeric', weekday: 'short' })
})

const uptime = computed(() => {
  const seconds = Number(stats.value?.uptime_s)
  if (!Number.isFinite(seconds)) return '—'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  return h > 0 ? `${h}h ${m}m` : `${m}m`
})

const healthLabel = computed(() => {
  if (loading.value && !stats.value && !errorText.value) return t('dashboard.coreUnknown')
  if (errorText.value && !stats.value) return t('dashboard.coreDown')
  if (stats.value) return t('dashboard.coreOk')
  return t('dashboard.coreUnknown')
})

const healthTone = computed(() => {
  if (errorText.value && !stats.value) return 'bad'
  if (stats.value) return 'ok'
  return 'unknown'
})

function can(permission: string): boolean {
  return session.can(permission)
}

function stat(key: string, fallback: string): string {
  const v = stats.value?.[key]
  return v === undefined || v === null ? fallback : String(v)
}

const primaryStat = computed(() => stat('live_calls', '—'))

const secondaryCards = computed(() => {
  const cards = [
    { key: 'cdrs', title: t('dashboard.cdrCount'), value: stat('cdrs', '—'), foot: t('dashboard.mode') + ' · ' + stat('mode', '—') },
    { key: 'uptime', title: t('dashboard.uptime'), value: uptime.value, foot: t('dashboard.healthTitle') },
  ]
  if (persona.value === 'finance' && stat('accounts', '')) {
    cards.push({ key: 'accounts', title: t('menu.accounts'), value: stat('accounts', '—'), foot: t('dashboard.personaFinance') })
  } else if (persona.value === 'network') {
    if (stat('gateways', '')) {
      cards.push({ key: 'gateways', title: t('menu.gateways'), value: stat('gateways', '—'), foot: t('dashboard.personaNetwork') })
    } else if (stat('registrations', '')) {
      cards.push({
        key: 'registrations',
        title: t('menu.registrations'),
        value: stat('registrations', '—'),
        foot: t('dashboard.personaNetwork'),
      })
    }
  } else if (persona.value === 'risk' && stat('alerts', '')) {
    cards.push({ key: 'alerts', title: t('menu.alerts'), value: stat('alerts', '—'), foot: t('dashboard.personaRisk') })
  } else if (stat('accounts', '')) {
    cards.push({ key: 'accounts', title: t('menu.accounts'), value: stat('accounts', '—'), foot: '' })
  } else if (stat('gateways', '')) {
    cards.push({ key: 'gateways', title: t('menu.gateways'), value: stat('gateways', '—'), foot: '' })
  }
  return cards.slice(0, 3)
})

const shortcuts = computed(() => {
  type S = { path: string; label: string; desc: string; show: boolean }
  const finance: S[] = [
    { path: '/ops/accounts', label: t('dashboard.goAccounts'), desc: t('dashboard.descAccounts'), show: can('ops.accounts.read') },
    { path: '/ops/accounts', label: t('dashboard.goTopup'), desc: t('dashboard.descTopup'), show: can('ops.accounts.topup') },
    { path: '/ops/cdrs', label: t('dashboard.goCdrs'), desc: t('dashboard.descCdrs'), show: can('ops.cdr.read') },
    { path: '/ops/reports', label: t('menu.reports'), desc: t('dashboard.descReports'), show: can('ops.reports.read') },
  ]
  const network: S[] = [
    { path: '/ops/realtime', label: t('dashboard.goRealtime'), desc: t('dashboard.descRealtime'), show: can('ops.dashboard.read') },
    { path: '/ops/gateways', label: t('dashboard.goGateways'), desc: t('dashboard.descGateways'), show: can('ops.gateways.read') },
    { path: '/ops/alerts', label: t('dashboard.goAlerts'), desc: t('dashboard.descAlerts'), show: can('ops.dashboard.read') },
    { path: '/ops/risk', label: t('menu.gRisk'), desc: t('dashboard.descRisk'), show: can('ops.risk.read') || can('ops.ipallow.read') },
  ]
  const risk: S[] = [
    { path: '/ops/alerts', label: t('dashboard.goAlerts'), desc: t('dashboard.descAlerts'), show: can('ops.dashboard.read') },
    { path: '/ops/risk', label: t('menu.gRisk'), desc: t('dashboard.descRisk'), show: can('ops.risk.read') || can('ops.blocklist.read') },
    { path: '/ops/realtime', label: t('dashboard.goRealtime'), desc: t('dashboard.descRealtime'), show: can('ops.dashboard.read') },
    { path: '/ops/cdrs', label: t('dashboard.goCdrs'), desc: t('dashboard.descCdrs'), show: can('ops.cdr.read') },
  ]
  const general: S[] = [
    { path: '/ops/accounts', label: t('dashboard.goAccounts'), desc: t('dashboard.descAccounts'), show: can('ops.accounts.read') },
    { path: '/ops/cdrs', label: t('dashboard.goCdrs'), desc: t('dashboard.descCdrs'), show: can('ops.cdr.read') },
    { path: '/ops/gateways', label: t('dashboard.goGateways'), desc: t('dashboard.descGateways'), show: can('ops.gateways.read') },
    { path: '/ops/alerts', label: t('dashboard.goAlerts'), desc: t('dashboard.descAlerts'), show: can('ops.dashboard.read') },
  ]
  return { finance, network, risk, general }[persona.value].filter((s) => s.show)
})

function go(path: string) {
  router.push(path)
}

async function reload() {
  loading.value = true
  errorText.value = ''
  try {
    stats.value = await dashboardStats()
  } catch (err) {
    errorText.value = errText(err)
    stats.value = null
  } finally {
    loading.value = false
  }
}

onMounted(reload)
</script>

<style scoped>
.dash {
  display: flex;
  flex-direction: column;
  gap: 18px;
  max-width: 1100px;
}

.hero-head {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: flex-end;
  margin-bottom: 4px;
}

.hero-head h1 {
  margin: 0;
  font-size: 28px;
  font-weight: 650;
  letter-spacing: -0.03em;
  color: var(--gvos-ink);
}

.hero-head p {
  margin: 6px 0 0;
  color: var(--gvos-muted);
  font-size: 14px;
}

.hero-meta {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 6px;
  flex: none;
}

.date {
  font-size: 13px;
  color: var(--gvos-muted);
}

.persona {
  font-size: 12px;
  padding: 3px 10px;
  border-radius: 999px;
  background: var(--gvos-brand-soft);
  color: var(--gvos-brand);
  font-weight: 500;
}

.hero-card,
.metric,
.panel {
  background: var(--gvos-surface);
  border: 1px solid var(--gvos-line);
  border-radius: var(--gvos-radius);
  box-shadow: var(--gvos-shadow);
}

.hero-card {
  display: flex;
  justify-content: space-between;
  gap: 20px;
  padding: 24px 26px;
  align-items: center;
}

.kicker {
  font-size: 13px;
  color: var(--gvos-muted);
  margin-bottom: 8px;
}

.hero-num {
  font-size: 56px;
  line-height: 1;
  font-weight: 650;
  letter-spacing: -0.04em;
  color: var(--gvos-brand);
  font-variant-numeric: tabular-nums;
}

.hero-sub {
  margin-top: 10px;
  font-size: 13px;
  color: var(--gvos-muted);
}

.hero-side {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 10px;
}

.health-pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 32px;
  padding: 0 12px;
  border-radius: 999px;
  background: var(--gvos-brand-soft);
  color: var(--gvos-brand);
  font-size: 13px;
  font-weight: 500;
}

.health-pill .dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: currentColor;
}

.health-pill.bad {
  background: #fdece8;
  color: #b42318;
}

.health-pill.unknown {
  background: #f0f0ee;
  color: var(--gvos-muted);
}

.metric-row {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
}

@media (max-width: 900px) {
  .metric-row {
    grid-template-columns: 1fr;
  }
  .hero-head {
    flex-direction: column;
    align-items: flex-start;
  }
  .hero-meta {
    align-items: flex-start;
  }
}

.metric {
  padding: 20px 22px;
}

.metric-num {
  font-size: 30px;
  font-weight: 650;
  letter-spacing: -0.03em;
  color: var(--gvos-ink);
  font-variant-numeric: tabular-nums;
}

.metric-foot {
  margin-top: 10px;
  font-size: 12px;
  color: var(--gvos-muted);
}

.panel {
  padding: 8px 8px 14px;
}

.panel-h {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px 6px;
}

.panel-h h2 {
  margin: 0;
  font-size: 15px;
  font-weight: 650;
}

.muted {
  font-size: 12px;
  color: var(--gvos-muted);
}

.shortcut-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
  padding: 6px 8px 8px;
}

@media (max-width: 700px) {
  .shortcut-grid {
    grid-template-columns: 1fr;
  }
}

.shortcut {
  text-align: left;
  border: 1px solid transparent;
  border-radius: 12px;
  background: #f7faf8;
  padding: 14px 16px;
  cursor: pointer;
}

.shortcut:hover {
  border-color: var(--gvos-sage-deep);
  background: #fff;
}

.shortcut strong {
  display: block;
  font-size: 14px;
  font-weight: 600;
  color: var(--gvos-ink);
}

.shortcut span {
  display: block;
  margin-top: 4px;
  font-size: 12px;
  color: var(--gvos-muted);
  line-height: 1.4;
}
</style>
