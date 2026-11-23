<template>
  <a-layout class="ops-layout">
    <a-layout-sider :width="220" :collapsible="true" breakpoint="lg">
      <div class="brand">{{ brandName }} <span class="tag">{{ t('menu.ops') }}</span></div>
      <a-menu :selected-keys="selected" @menu-item-click="onMenu">
        <a-menu-item key="/ops/dashboard">{{ t('menu.dashboard') }}</a-menu-item>
        <a-menu-item v-if="can('ops.accounts.read')" key="/ops/accounts">{{ t('menu.accounts') }}</a-menu-item>
        <a-menu-item v-if="can('ops.rates.read')" key="/ops/rates">{{ t('menu.rates') }}</a-menu-item>
        <a-menu-item v-if="can('ops.gateways.read')" key="/ops/gateways">{{ t('menu.gateways') }}</a-menu-item>
        <a-menu-item v-if="can('ops.cdr.read')" key="/ops/cdrs">{{ t('menu.cdrs') }}</a-menu-item>
        <a-menu-item v-if="can('ops.recording.read')" key="/ops/recording">{{ t('menu.recording') }}</a-menu-item>
        <a-menu-item v-if="can('ops.risk.read')" key="/ops/risk-rules">{{ t('menu.riskRules') }}</a-menu-item>
        <a-menu-item v-if="can('ops.blocklist.read')" key="/ops/blocklist">{{ t('menu.blocklist') }}</a-menu-item>
        <a-menu-item v-if="can('ops.ipallow.read')" key="/ops/ipallow">{{ t('menu.ipallow') }}</a-menu-item>
        <a-menu-item v-if="can('ops.registrations.read')" key="/ops/registrations">{{ t('menu.registrations') }}</a-menu-item>
        <a-menu-item v-if="can('ops.reports.read')" key="/ops/reports">{{ t('menu.reports') }}</a-menu-item>
        <a-menu-item v-if="can('ops.webhooks.read')" key="/ops/webhooks">{{ t('menu.webhooks') }}</a-menu-item>
        <a-menu-item v-if="can('ops.axb.read')" key="/ops/axb">{{ t('menu.axb') }}</a-menu-item>
        <a-menu-item v-if="can('ops.cdr.read')" key="/ops/tasks">{{ t('menu.tasks') }}</a-menu-item>
        <a-menu-item v-if="can('ops.dashboard.read')" key="/ops/realtime">{{ t('menu.realtime') }}</a-menu-item>
        <a-menu-item v-if="can('ops.dashboard.read')" key="/ops/alerts">{{ t('menu.alerts') }}</a-menu-item>
        <a-menu-item v-if="can('ops.system.read')" key="/ops/keys">{{ t('menu.keys') }}</a-menu-item>
        <a-menu-item v-if="can('ops.users.admin')" key="/ops/users">{{ t('menu.users') }}</a-menu-item>
        <a-menu-item v-if="can('ops.system.read')" key="/ops/system">{{ t('menu.system') }}</a-menu-item>
        <a-menu-item v-if="can('ops.audit.read')" key="/ops/audit">{{ t('menu.audit') }}</a-menu-item>
      </a-menu>
    </a-layout-sider>
    <a-layout>
      <a-layout-header class="ops-header">
        <div class="title">{{ route.meta.title }}</div>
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
      <a-layout-content class="ops-content">
        <router-view />
      </a-layout-content>
    </a-layout>
  </a-layout>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useSession } from '@/store/session'
import { logout } from '@/api/client'
import { currentLocale, toggleLocale } from '@/i18n'
import { brand } from '@/config/brand'

const { t } = useI18n()
const locale = computed(() => currentLocale())
const brandName = brand.name

const route = useRoute()
const router = useRouter()
const session = useSession()

const selected = computed(() => [route.path])
const initials = computed(() => (session.user?.username ?? '?').slice(0, 2).toUpperCase())

function can(permission: string): boolean {
  return session.can(permission)
}

function onMenu(key: string) {
  router.push(key)
}

function onUserMenu(value: string | number | Record<string, unknown> | undefined) {
  if (value === 'logout') {
    doLogout()
  }
}

async function doLogout() {
  await logout()
  session.clear()
  router.push('/login')
}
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
.ops-content {
  padding: 16px;
  overflow: auto;
  background: var(--color-fill-2);
}
</style>
