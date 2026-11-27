<template>
  <a-layout class="portal-layout">
    <a-layout-sider :width="200" :collapsible="true" breakpoint="lg">
      <div class="brand">{{ brandName }} <span class="tag">{{ t('menu.portal') }}</span></div>
      <a-menu :selected-keys="[route.path]" @menu-item-click="(k: string) => router.push(k)">
        <a-menu-item v-if="can('portal.dashboard.read')" key="/portal/dashboard">{{ t('menu.pOverview') }}</a-menu-item>
        <a-menu-item v-if="can('portal.accounts.read')" key="/portal/accounts">{{ t('menu.pAccounts') }}</a-menu-item>
        <a-menu-item v-if="can('portal.cdr.read')" key="/portal/cdrs">{{ t('menu.pCdrs') }}</a-menu-item>
        <a-menu-item v-if="can('portal.packages.read')" key="/portal/usage">{{ t('menu.pUsage') }}</a-menu-item>
        <a-menu-item v-if="can('portal.webhooks.read')" key="/portal/webhooks">{{ t('menu.pWebhooks') }}</a-menu-item>
        <a-menu-item v-if="can('portal.dashboard.read')" key="/portal/settings">{{ t('menu.pSettings') }}</a-menu-item>
      </a-menu>
    </a-layout-sider>
    <a-layout>
      <a-layout-header class="portal-header">
        <div class="title">{{ route.meta.title }}</div>
        <a-space>
          <a-button size="mini" type="text" @click="toggleLocale()">
            {{ locale === 'zh-CN' ? 'English' : '中文' }}
          </a-button>
          <a-button size="small" @click="onLogout">{{ t('common.logout') }}</a-button>
        </a-space>
      </a-layout-header>
      <a-layout-content class="portal-content">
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

function can(permission: string): boolean {
  return session.can(permission)
}

async function onLogout() {
  await logout()
  session.clear()
  router.push('/login')
}
</script>

<style scoped>
.portal-layout {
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
.portal-header {
  height: 56px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  background: var(--color-bg-2);
  border-bottom: 1px solid var(--color-border-2);
}
.portal-header .title {
  font-size: 16px;
  font-weight: 500;
}
.portal-content {
  padding: 16px;
  overflow: auto;
  background: var(--color-fill-2);
}
</style>
