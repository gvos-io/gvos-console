<template>
  <a-layout class="ops-layout">
    <a-layout-sider :width="232" :collapsible="true" breakpoint="lg">
      <div class="brand">{{ brandName }} <span class="tag">{{ t('menu.ops') }}</span></div>
      <a-menu
        :selected-keys="selected"
        :open-keys="openKeys"
        @menu-item-click="onMenu"
        @sub-menu-click="onSubMenu"
      >
        <a-sub-menu v-if="showOverview" key="g-overview">
          <template #title>{{ t('menu.gOverview') }}</template>
          <a-menu-item key="/ops/dashboard">{{ t('menu.dashboard') }}</a-menu-item>
          <a-menu-item v-if="can('ops.dashboard.read')" key="/ops/realtime">{{ t('menu.realtime') }}</a-menu-item>
          <a-menu-item v-if="can('ops.dashboard.read')" key="/ops/alerts">{{ t('menu.alerts') }}</a-menu-item>
        </a-sub-menu>

        <a-sub-menu v-if="can('ops.accounts.read')" key="g-accounts">
          <template #title>{{ t('menu.gAccounts') }}</template>
          <a-menu-item key="/ops/accounts">{{ t('menu.accounts') }}</a-menu-item>
        </a-sub-menu>

        <a-sub-menu v-if="showRouting" key="g-routing">
          <template #title>{{ t('menu.gRouting') }}</template>
          <a-menu-item v-if="can('ops.rates.read')" key="/ops/rates">{{ t('menu.rates') }}</a-menu-item>
          <a-menu-item v-if="can('ops.gateways.read')" key="/ops/gateways">{{ t('menu.gateways') }}</a-menu-item>
          <a-menu-item v-if="can('ops.dids.read')" key="/ops/dids">{{ t('menu.dids') }}</a-menu-item>
        </a-sub-menu>

        <a-sub-menu v-if="showMedia" key="g-media">
          <template #title>{{ t('menu.gMedia') }}</template>
          <a-menu-item v-if="can('ops.cdr.read')" key="/ops/cdrs">{{ t('menu.cdrs') }}</a-menu-item>
          <a-menu-item v-if="can('ops.recording.read')" key="/ops/recording">{{ t('menu.recording') }}</a-menu-item>
          <a-menu-item v-if="can('ops.cdr.read')" key="/ops/tasks">{{ t('menu.tasks') }}</a-menu-item>
        </a-sub-menu>

        <a-sub-menu v-if="showRisk" key="g-risk">
          <template #title>{{ t('menu.gRisk') }}</template>
          <a-menu-item key="/ops/risk">{{ t('menu.gRisk') }}</a-menu-item>
        </a-sub-menu>

        <a-sub-menu v-if="showTools" key="g-tools">
          <template #title>{{ t('menu.gTools') }}</template>
          <a-menu-item v-if="can('ops.registrations.read')" key="/ops/registrations">{{ t('menu.registrations') }}</a-menu-item>
          <a-menu-item v-if="can('ops.teardown.write')" key="/ops/teardown">{{ t('menu.teardown') }}</a-menu-item>
          <a-menu-item v-if="can('ops.reports.read')" key="/ops/reports">{{ t('menu.reports') }}</a-menu-item>
          <a-menu-item v-if="can('ops.webhooks.read')" key="/ops/webhooks">{{ t('menu.webhooks') }}</a-menu-item>
          <a-menu-item v-if="can('ops.axb.read')" key="/ops/axb">{{ t('menu.axb') }}</a-menu-item>
        </a-sub-menu>

        <a-sub-menu v-if="showSystem" key="g-system">
          <template #title>{{ t('menu.gSystem') }}</template>
          <a-menu-item v-if="can('ops.system.read')" key="/ops/keys">{{ t('menu.keys') }}</a-menu-item>
          <a-menu-item v-if="can('ops.users.admin')" key="/ops/users">{{ t('menu.users') }}</a-menu-item>
          <a-menu-item v-if="can('ops.system.read')" key="/ops/system">{{ t('menu.system') }}</a-menu-item>
          <a-menu-item v-if="can('ops.accounts.topup')" key="/ops/approvals">{{ t('menu.approvals') }}</a-menu-item>
          <a-menu-item v-if="can('ops.audit.read')" key="/ops/audit">{{ t('menu.audit') }}</a-menu-item>
        </a-sub-menu>
      </a-menu>
    </a-layout-sider>
    <a-layout>
      <a-layout-header class="ops-header">
        <div class="title">{{ pageTitle }}</div>
        <a-space>
          <a-button size="mini" type="text" @click="toggleLocale()">
            {{ locale === 'zh-CN' ? 'English' : '中文' }}
          </a-button>
          <a-dropdown @select="onUserMenu">
            <a-avatar :size="28">{{ initials }}</a-avatar>
            <template #content>
              <a-doption value="logout">{{ t('common.logout') }}</a-doption>
            </template>
          </a-dropdown>
        </a-space>
      </a-layout-header>
      <a-alert
        v-if="coreDown"
        type="warning"
        banner
        closable
        :title="t('layout.coreBannerTitle')"
        class="core-banner"
        @close="dismissBanner"
      >
        {{ t('layout.coreBannerBody') }}
        <template #action>
          <a-button size="mini" type="text" @click="checkCore">{{ t('common.retry') }}</a-button>
        </template>
      </a-alert>
      <a-layout-content class="ops-content">
        <router-view />
      </a-layout-content>
    </a-layout>
  </a-layout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useSession } from '@/store/session'
import { dashboardStats, logout } from '@/api/client'
import { api } from '@/api/ops'
import { currentLocale, toggleLocale } from '@/i18n'
import { brand } from '@/config/brand'

const { t } = useI18n()
const locale = computed(() => currentLocale())
const brandName = brand.name

const route = useRoute()
const router = useRouter()
const session = useSession()

const GROUP_BY_PATH: Record<string, string> = {
  '/ops/dashboard': 'g-overview',
  '/ops/realtime': 'g-overview',
  '/ops/alerts': 'g-overview',
  '/ops/accounts': 'g-accounts',
  '/ops/rates': 'g-routing',
  '/ops/rates-editor': 'g-routing',
  '/ops/gateways': 'g-routing',
  '/ops/gateways-editor': 'g-routing',
  '/ops/dids': 'g-routing',
  '/ops/teardown': 'g-tools',
  '/ops/cdrs': 'g-media',
  '/ops/recording': 'g-media',
  '/ops/tasks': 'g-media',
  '/ops/risk': 'g-risk',
  '/ops/risk/rules': 'g-risk',
  '/ops/risk/blocklist': 'g-risk',
  '/ops/risk/ipallow': 'g-risk',
  '/ops/registrations': 'g-tools',
  '/ops/reports': 'g-tools',
  '/ops/webhooks': 'g-tools',
  '/ops/axb': 'g-tools',
  '/ops/keys': 'g-system',
  '/ops/users': 'g-system',
  '/ops/system': 'g-system',
  '/ops/audit': 'g-system',
}

function menuKeyForPath(path: string): string {
  if (path.startsWith('/ops/accounts')) return '/ops/accounts'
  if (path.startsWith('/ops/rates')) return '/ops/rates'
  if (path.startsWith('/ops/gateways')) return '/ops/gateways'
  if (path.startsWith('/ops/risk')) return '/ops/risk'
  return path
}

const selected = computed(() => [menuKeyForPath(route.path)])
const openKeys = ref<string[]>([])

watch(
  () => route.path,
  (path) => {
    const key = menuKeyForPath(path)
    const group = GROUP_BY_PATH[key]
    if (group && !openKeys.value.includes(group)) {
      openKeys.value = [...openKeys.value, group]
    }
  },
  { immediate: true },
)

const pageTitle = computed(() => (route.meta.title as string) || '')
const initials = computed(() => (session.user?.username ?? '?').slice(0, 2).toUpperCase())

function can(permission: string): boolean {
  return session.can(permission)
}

const showOverview = computed(() => can('ops.dashboard.read'))
const showRouting = computed(
  () => can('ops.rates.read') || can('ops.gateways.read') || can('ops.dids.read'),
)
const showMedia = computed(
  () => can('ops.cdr.read') || can('ops.recording.read'),
)
const showRisk = computed(
  () => can('ops.risk.read') || can('ops.blocklist.read') || can('ops.ipallow.read'),
)
const showTools = computed(
  () =>
    can('ops.registrations.read') ||
    can('ops.teardown.write') ||
    can('ops.reports.read') ||
    can('ops.webhooks.read') ||
    can('ops.axb.read'),
)
const showSystem = computed(
  () => can('ops.system.read') || can('ops.users.admin') || can('ops.audit.read'),
)

function onMenu(key: string) {
  router.push(key)
}

function onSubMenu(key: string) {
  const i = openKeys.value.indexOf(key)
  if (i >= 0) openKeys.value = openKeys.value.filter((k) => k !== key)
  else openKeys.value = [...openKeys.value, key]
}

function onUserMenu(value: string | number | Record<string, unknown> | undefined) {
  if (value === 'logout') doLogout()
}

async function doLogout() {
  await logout()
  session.clear()
  router.push('/login')
}

const coreDown = ref(false)
const bannerDismissed = ref(false)
let pollTimer: ReturnType<typeof setInterval> | undefined

async function checkCore() {
  try {
    let ok = false
    if (can('ops.system.read')) {
      const info = await api.systemInfo()
      ok = info.core_health === 'ok'
    } else if (can('ops.dashboard.read')) {
      await dashboardStats()
      ok = true
    } else {
      return
    }
    if (ok) {
      coreDown.value = false
      bannerDismissed.value = false
    } else if (!bannerDismissed.value) {
      coreDown.value = true
    }
  } catch {
    if (!bannerDismissed.value) coreDown.value = true
  }
}

function dismissBanner() {
  bannerDismissed.value = true
  coreDown.value = false
}

onMounted(() => {
  if (can('ops.system.read') || can('ops.dashboard.read')) {
    checkCore()
    pollTimer = setInterval(checkCore, 60_000)
  }
})

onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})
</script>

<style scoped>
.ops-layout {
  height: 100%;
}
.brand {
  height: 56px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: var(--color-text-1);
  font-weight: 600;
  font-size: 18px;
}
.brand .tag {
  font-size: 12px;
  font-weight: 400;
  padding: 2px 6px;
  border-radius: 4px;
  background: rgba(var(--primary-1), 1);
}
.ops-header {
  height: 56px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  background: var(--color-bg-2);
  border-bottom: 1px solid var(--color-border-2);
}
.ops-header .title {
  font-size: 16px;
  font-weight: 500;
}
.core-banner {
  flex-shrink: 0;
}
.ops-content {
  padding: 16px;
  overflow: auto;
  background: var(--color-fill-2);
}
</style>
