<template>
  <div class="dash">
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-card class="health" :title="t('dashboard.healthTitle')" :bordered="true">
        <a-space>
          <a-tag :color="healthColor">{{ healthLabel }}</a-tag>
          <a-tag v-if="personaLabel" color="arcoblue">{{ personaLabel }}</a-tag>
          <span v-if="errorText" class="muted">{{ errorText }}</span>
          <a-button size="mini" @click="reload">{{ t('common.retry') }}</a-button>
        </a-space>
      </a-card>

      <template v-if="errorText && !stats">
        <a-result status="warning" :title="t('dashboard.coreDown')" :subtitle="errorText">
          <template #extra>
            <a-button type="primary" @click="reload">{{ t('common.retry') }}</a-button>
          </template>
        </a-result>
      </template>

      <template v-else>
        <a-grid :cols="{ xs: 1, sm: 2, md: 3, lg: 6 }" :col-gap="16" :row-gap="16" class="stats">
          <a-grid-item v-for="card in statCards" :key="card.key">
            <a-card :title="card.title">
              <div class="stat">{{ card.value }}</div>
            </a-card>
          </a-grid-item>
        </a-grid>

        <a-card :title="t('dashboard.shortcuts')" class="shortcuts">
          <a-space wrap>
            <a-button
              v-for="s in shortcuts"
              :key="s.path + s.label"
              type="outline"
              @click="go(s.path)"
            >
              {{ s.label }}
            </a-button>
          </a-space>
        </a-card>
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
    // Prefer finance if they also hold money perms; else general ops.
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

const uptime = computed(() => {
  const seconds = Number(stats.value?.uptime_s)
  if (!Number.isFinite(seconds)) return '—'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  return h > 0 ? `${h} 时 ${m} 分` : `${m} 分`
})

const healthLabel = computed(() => {
  if (loading.value && !stats.value && !errorText.value) return t('dashboard.coreUnknown')
  if (errorText.value && !stats.value) return t('dashboard.coreDown')
  if (stats.value) return t('dashboard.coreOk')
  return t('dashboard.coreUnknown')
})

const healthColor = computed(() => {
  if (errorText.value && !stats.value) return 'red'
  if (stats.value) return 'green'
  return 'gray'
})

function can(permission: string): boolean {
  return session.can(permission)
}

function stat(key: string, fallback: string): string {
  const v = stats.value?.[key]
  return v === undefined || v === null ? fallback : String(v)
}

const statCards = computed(() => {
  const base = [
    { key: 'live_calls', title: t('dashboard.liveCalls'), value: stat('live_calls', '—') },
    { key: 'cdrs', title: t('dashboard.cdrCount'), value: stat('cdrs', '—') },
    { key: 'uptime', title: t('dashboard.uptime'), value: uptime.value },
    { key: 'mode', title: t('dashboard.mode'), value: stat('mode', '—') },
  ]
  const extra: { key: string; title: string; value: string }[] = []
  if (persona.value === 'finance') {
    if (stat('accounts', '')) extra.push({ key: 'accounts', title: t('menu.accounts'), value: stat('accounts', '—') })
  } else if (persona.value === 'network') {
    if (stat('gateways', '')) extra.push({ key: 'gateways', title: t('menu.gateways'), value: stat('gateways', '—') })
    if (stat('registrations', '')) {
      extra.push({ key: 'registrations', title: t('menu.registrations'), value: stat('registrations', '—') })
    }
  } else if (persona.value === 'risk') {
    if (stat('alerts', '')) extra.push({ key: 'alerts', title: t('menu.alerts'), value: stat('alerts', '—') })
  } else {
    if (stat('accounts', '')) extra.push({ key: 'accounts', title: t('menu.accounts'), value: stat('accounts', '—') })
    if (stat('gateways', '')) extra.push({ key: 'gateways', title: t('menu.gateways'), value: stat('gateways', '—') })
  }
  return [...base, ...extra].slice(0, 6)
})

const shortcuts = computed(() => {
  type S = { path: string; label: string; show: boolean }
  const finance: S[] = [
    { path: '/ops/accounts', label: t('dashboard.goAccounts'), show: can('ops.accounts.read') },
    { path: '/ops/accounts', label: t('dashboard.goTopup'), show: can('ops.accounts.topup') },
    { path: '/ops/cdrs', label: t('dashboard.goCdrs'), show: can('ops.cdr.read') },
    { path: '/ops/reports', label: t('menu.reports'), show: can('ops.reports.read') },
    { path: '/ops/rates', label: t('menu.rates'), show: can('ops.rates.read') },
  ]
  const network: S[] = [
    { path: '/ops/realtime', label: t('dashboard.goRealtime'), show: can('ops.dashboard.read') },
    { path: '/ops/gateways', label: t('dashboard.goGateways'), show: can('ops.gateways.read') },
    { path: '/ops/registrations', label: t('menu.registrations'), show: can('ops.registrations.read') },
    { path: '/ops/risk', label: t('menu.gRisk'), show: can('ops.risk.read') || can('ops.ipallow.read') },
    { path: '/ops/alerts', label: t('dashboard.goAlerts'), show: can('ops.dashboard.read') },
  ]
  const risk: S[] = [
    { path: '/ops/alerts', label: t('dashboard.goAlerts'), show: can('ops.dashboard.read') },
    { path: '/ops/risk', label: t('menu.gRisk'), show: can('ops.risk.read') || can('ops.blocklist.read') },
    { path: '/ops/realtime', label: t('dashboard.goRealtime'), show: can('ops.dashboard.read') },
    { path: '/ops/cdrs', label: t('dashboard.goCdrs'), show: can('ops.cdr.read') },
  ]
  const general: S[] = [
    { path: '/ops/accounts', label: t('dashboard.goAccounts'), show: can('ops.accounts.read') },
    { path: '/ops/cdrs', label: t('dashboard.goCdrs'), show: can('ops.cdr.read') },
    { path: '/ops/gateways', label: t('dashboard.goGateways'), show: can('ops.gateways.read') },
    { path: '/ops/alerts', label: t('dashboard.goAlerts'), show: can('ops.dashboard.read') },
    { path: '/ops/realtime', label: t('dashboard.goRealtime'), show: can('ops.dashboard.read') },
  ]
  const map = { finance, network, risk, general }
  return map[persona.value].filter((s) => s.show)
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
  gap: 16px;
}
.health .muted {
  color: var(--color-text-3);
  font-size: 13px;
}
.stat {
  font-size: 28px;
  font-weight: 600;
  color: var(--color-text-1);
}
</style>
