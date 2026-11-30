<template>
  <a-layout class="ops-layout">
    <a-layout-sider
      class="ops-sider"
      :width="sidebarW"
      :collapsed-width="72"
      :collapsible="true"
      breakpoint="lg"
      hide-trigger
      v-model:collapsed="collapsed"
    >
      <div class="brand">
        <span class="mark" aria-hidden="true">
          <svg viewBox="0 0 16 16" width="18" height="18">
            <rect width="16" height="16" rx="4" fill="currentColor" />
            <path
              d="M3.5 11.5V8.5M8 11.5V5M12.5 11.5V3.5"
              stroke="#fff"
              stroke-width="1.6"
              stroke-linecap="round"
            />
          </svg>
        </span>
        <div v-if="!collapsed" class="brand-text">
          <span class="name">{{ brandName }}</span>
          <span class="tag">{{ t('menu.ops') }}</span>
        </div>
      </div>

      <nav class="nav">
        <template v-if="showOverview">
          <div v-if="!collapsed" class="glabel">{{ t('menu.gOverview') }}</div>
          <button
            type="button"
            class="item"
            :class="{ on: isOn('/ops/dashboard') }"
            @click="go('/ops/dashboard')"
          >
            {{ collapsed ? short(t('menu.dashboard')) : t('menu.dashboard') }}
          </button>
          <button
            v-if="can('ops.dashboard.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/realtime') }"
            @click="go('/ops/realtime')"
          >
            {{ collapsed ? short(t('menu.realtime')) : t('menu.realtime') }}
          </button>
          <button
            v-if="can('ops.dashboard.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/alerts') }"
            @click="go('/ops/alerts')"
          >
            <span>{{ collapsed ? short(t('menu.alerts')) : t('menu.alerts') }}</span>
          </button>
        </template>

        <template v-if="can('ops.accounts.read')">
          <div v-if="!collapsed" class="glabel">{{ t('menu.gAccounts') }}</div>
          <button
            type="button"
            class="item"
            :class="{ on: isOn('/ops/accounts') }"
            @click="go('/ops/accounts')"
          >
            {{ collapsed ? short(t('menu.accounts')) : t('menu.accounts') }}
          </button>
        </template>

        <template v-if="showRouting">
          <div v-if="!collapsed" class="glabel">{{ t('menu.gRouting') }}</div>
          <button
            v-if="can('ops.rates.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/rates') }"
            @click="go('/ops/rates')"
          >
            {{ collapsed ? short(t('menu.rates')) : t('menu.rates') }}
          </button>
          <button
            v-if="can('ops.gateways.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/gateways') }"
            @click="go('/ops/gateways')"
          >
            {{ collapsed ? short(t('menu.gateways')) : t('menu.gateways') }}
          </button>
          <button
            v-if="can('ops.dids.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/dids') }"
            @click="go('/ops/dids')"
          >
            {{ collapsed ? short(t('menu.dids')) : t('menu.dids') }}
          </button>
        </template>

        <template v-if="showMedia">
          <div v-if="!collapsed" class="glabel">{{ t('menu.gMedia') }}</div>
          <button
            v-if="can('ops.cdr.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/cdrs') }"
            @click="go('/ops/cdrs')"
          >
            {{ collapsed ? short(t('menu.cdrs')) : t('menu.cdrs') }}
          </button>
          <button
            v-if="can('ops.recording.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/recording') }"
            @click="go('/ops/recording')"
          >
            {{ collapsed ? short(t('menu.recording')) : t('menu.recording') }}
          </button>
          <button
            v-if="can('ops.cdr.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/tasks') }"
            @click="go('/ops/tasks')"
          >
            {{ collapsed ? short(t('menu.tasks')) : t('menu.tasks') }}
          </button>
        </template>

        <template v-if="showRisk">
          <div v-if="!collapsed" class="glabel">{{ t('menu.gRisk') }}</div>
          <button
            type="button"
            class="item"
            :class="{ on: isOn('/ops/risk') }"
            @click="go('/ops/risk')"
          >
            {{ collapsed ? short(t('menu.gRisk')) : t('menu.gRisk') }}
          </button>
        </template>

        <template v-if="showTools">
          <div v-if="!collapsed" class="glabel">{{ t('menu.gTools') }}</div>
          <button
            v-if="can('ops.registrations.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/registrations') }"
            @click="go('/ops/registrations')"
          >
            {{ collapsed ? short(t('menu.registrations')) : t('menu.registrations') }}
          </button>
          <button
            v-if="can('ops.teardown.write')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/teardown') }"
            @click="go('/ops/teardown')"
          >
            {{ collapsed ? short(t('menu.teardown')) : t('menu.teardown') }}
          </button>
          <button
            v-if="can('ops.reports.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/reports') }"
            @click="go('/ops/reports')"
          >
            {{ collapsed ? short(t('menu.reports')) : t('menu.reports') }}
          </button>
          <button
            v-if="can('ops.webhooks.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/webhooks') }"
            @click="go('/ops/webhooks')"
          >
            {{ collapsed ? short(t('menu.webhooks')) : t('menu.webhooks') }}
          </button>
          <button
            v-if="can('ops.axb.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/axb') }"
            @click="go('/ops/axb')"
          >
            {{ collapsed ? short(t('menu.axb')) : t('menu.axb') }}
          </button>
        </template>

        <template v-if="showSystem">
          <div v-if="!collapsed" class="glabel">{{ t('menu.gSystem') }}</div>
          <button
            v-if="can('ops.system.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/keys') }"
            @click="go('/ops/keys')"
          >
            {{ collapsed ? short(t('menu.keys')) : t('menu.keys') }}
          </button>
          <button
            v-if="can('ops.users.admin')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/users') }"
            @click="go('/ops/users')"
          >
            {{ collapsed ? short(t('menu.users')) : t('menu.users') }}
          </button>
          <button
            v-if="can('ops.system.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/system') }"
            @click="go('/ops/system')"
          >
            {{ collapsed ? short(t('menu.system')) : t('menu.system') }}
          </button>
          <button
            v-if="can('ops.accounts.topup')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/approvals') }"
            @click="go('/ops/approvals')"
          >
            {{ collapsed ? short(t('menu.approvals')) : t('menu.approvals') }}
          </button>
          <button
            v-if="can('ops.audit.read')"
            type="button"
            class="item"
            :class="{ on: isOn('/ops/audit') }"
            @click="go('/ops/audit')"
          >
            {{ collapsed ? short(t('menu.audit')) : t('menu.audit') }}
          </button>
        </template>
      </nav>

      <div class="sider-foot">
        <button type="button" class="collapse-btn" @click="collapsed = !collapsed">
          {{ collapsed ? '»' : '«' }}
        </button>
        <div v-if="!collapsed" class="health-card" :class="{ bad: coreDown }">
          <span class="dot" />
          <div>
            <strong>{{ coreDown ? t('dashboard.coreDown') : t('layout.systemOk') }}</strong>
            <span>{{ coreDown ? t('layout.coreBannerBody') : t('layout.systemOkHint') }}</span>
          </div>
        </div>
      </div>
    </a-layout-sider>

    <a-layout class="ops-main">
      <a-layout-header class="ops-header">
        <div class="title-block">
          <div class="title">{{ pageTitle }}</div>
          <div v-if="pageHint" class="hint">{{ pageHint }}</div>
        </div>
        <a-space :size="12">
          <a-button size="mini" type="text" @click="toggleLocale()">
            {{ locale === 'zh-CN' ? 'English' : '中文' }}
          </a-button>
          <a-dropdown @select="onUserMenu">
            <button type="button" class="user-chip">
              <span class="avatar">{{ initials }}</span>
              <span class="user-name">{{ session.user?.username || '—' }}</span>
            </button>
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
import { computed, onMounted, onUnmounted, ref } from 'vue'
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
const sidebarW = 248

const route = useRoute()
const router = useRouter()
const session = useSession()
const collapsed = ref(false)

const pageTitle = computed(() => (route.meta.title as string) || '')
const pageHint = computed(() => (route.meta.hint as string) || '')
const initials = computed(() => (session.user?.username ?? '?').slice(0, 2).toUpperCase())

function can(permission: string): boolean {
  return session.can(permission)
}

function isOn(path: string): boolean {
  if (path === '/ops/accounts') return route.path.startsWith('/ops/accounts')
  if (path === '/ops/rates') return route.path.startsWith('/ops/rates')
  if (path === '/ops/gateways') return route.path.startsWith('/ops/gateways')
  if (path === '/ops/risk') return route.path.startsWith('/ops/risk')
  return route.path === path || route.path.startsWith(path + '/')
}

function short(label: string): string {
  return label.slice(0, 1)
}

function go(path: string) {
  router.push(path)
}

const showOverview = computed(() => can('ops.dashboard.read'))
const showRouting = computed(
  () => can('ops.rates.read') || can('ops.gateways.read') || can('ops.dids.read'),
)
const showMedia = computed(() => can('ops.cdr.read') || can('ops.recording.read'))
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
  background: var(--gvos-canvas);
}

.ops-sider {
  background: var(--gvos-sage) !important;
  border-right: 1px solid var(--gvos-line);
  display: flex;
  flex-direction: column;
}

.ops-sider :deep(.arco-layout-sider-children) {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
}

.brand {
  height: 64px;
  flex: none;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 18px;
  color: var(--gvos-brand);
}

.mark {
  display: grid;
  place-items: center;
  color: var(--gvos-brand);
  flex: none;
}

.brand-text {
  display: flex;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
}

.brand-text .name {
  font-size: 18px;
  font-weight: 650;
  color: var(--gvos-ink);
  letter-spacing: -0.01em;
}

.brand-text .tag {
  font-size: 11px;
  font-weight: 500;
  padding: 2px 7px;
  border-radius: 999px;
  background: var(--gvos-brand-soft);
  color: var(--gvos-brand);
}

.nav {
  flex: 1;
  overflow: auto;
  padding: 4px 10px 16px;
}

.nav::-webkit-scrollbar {
  width: 6px;
}
.nav::-webkit-scrollbar-thumb {
  background: var(--gvos-sage-deep);
  border-radius: 3px;
}

.glabel {
  margin: 14px 10px 6px;
  font-size: 11px;
  font-weight: 500;
  letter-spacing: 0.04em;
  color: var(--gvos-muted);
}

.item {
  display: flex;
  align-items: center;
  width: 100%;
  height: 36px;
  margin: 2px 0;
  padding: 0 12px;
  border: 0;
  border-radius: 10px;
  background: transparent;
  color: #3d4f46;
  font-size: 13.5px;
  text-align: left;
  cursor: pointer;
}

.item:hover {
  background: rgba(255, 255, 255, 0.55);
  color: var(--gvos-ink);
}

.item.on {
  background: #fff;
  color: var(--gvos-brand);
  font-weight: 600;
  box-shadow: 0 1px 2px rgba(28, 43, 36, 0.05);
}

.sider-foot {
  flex: none;
  padding: 10px 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.collapse-btn {
  align-self: flex-start;
  height: 28px;
  width: 28px;
  border: 0;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.55);
  color: var(--gvos-muted);
  cursor: pointer;
}

.health-card {
  display: flex;
  gap: 10px;
  align-items: flex-start;
  padding: 12px;
  border-radius: 12px;
  background: #fff;
  border: 1px solid var(--gvos-line);
}

.health-card .dot {
  width: 8px;
  height: 8px;
  margin-top: 5px;
  border-radius: 50%;
  background: var(--gvos-brand);
  flex: none;
}

.health-card.bad .dot {
  background: #c45508;
}

.health-card strong {
  display: block;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--gvos-ink);
}

.health-card span {
  display: block;
  margin-top: 2px;
  font-size: 11.5px;
  color: var(--gvos-muted);
  line-height: 1.4;
}

.ops-main {
  min-width: 0;
  background: var(--gvos-canvas);
}

.ops-header {
  height: auto;
  min-height: 72px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 16px 28px 8px;
  background: transparent;
  border: 0;
}

.title-block .title {
  font-size: 22px;
  font-weight: 650;
  letter-spacing: -0.02em;
  color: var(--gvos-ink);
  line-height: 1.2;
}

.title-block .hint {
  margin-top: 4px;
  font-size: 13px;
  color: var(--gvos-muted);
}

.user-chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 36px;
  padding: 0 10px 0 4px;
  border: 1px solid var(--gvos-line);
  border-radius: 999px;
  background: #fff;
  cursor: pointer;
}

.avatar {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  background: var(--gvos-brand-soft);
  color: var(--gvos-brand);
  font-size: 11px;
  font-weight: 650;
}

.user-name {
  font-size: 13px;
  color: var(--gvos-ink);
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.core-banner {
  flex-shrink: 0;
  margin: 0 28px;
}

.ops-content {
  padding: 12px 28px 36px;
  overflow: auto;
  background: transparent;
}
</style>
