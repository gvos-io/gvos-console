<template>
  <a-layout class="portal-layout">
    <a-layout-sider
      class="portal-sider"
      :width="220"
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
          <span class="tag">{{ t('menu.portal') }}</span>
        </div>
      </div>

      <nav class="nav">
        <button
          v-if="can('portal.dashboard.read')"
          type="button"
          class="item"
          :class="{ on: route.path === '/portal/dashboard' }"
          @click="router.push('/portal/dashboard')"
        >
          {{ t('menu.pOverview') }}
        </button>
        <button
          v-if="can('portal.accounts.read')"
          type="button"
          class="item"
          :class="{ on: route.path === '/portal/accounts' }"
          @click="router.push('/portal/accounts')"
        >
          {{ t('menu.pAccounts') }}
        </button>
        <button
          v-if="can('portal.cdr.read')"
          type="button"
          class="item"
          :class="{ on: route.path === '/portal/cdrs' }"
          @click="router.push('/portal/cdrs')"
        >
          {{ t('menu.pCdrs') }}
        </button>
        <button
          v-if="can('portal.packages.read')"
          type="button"
          class="item"
          :class="{ on: route.path === '/portal/usage' }"
          @click="router.push('/portal/usage')"
        >
          {{ t('menu.pUsage') }}
        </button>
        <button
          v-if="can('portal.webhooks.read')"
          type="button"
          class="item"
          :class="{ on: route.path === '/portal/webhooks' }"
          @click="router.push('/portal/webhooks')"
        >
          {{ t('menu.pWebhooks') }}
        </button>
        <button
          v-if="can('portal.dashboard.read')"
          type="button"
          class="item"
          :class="{ on: route.path === '/portal/settings' }"
          @click="router.push('/portal/settings')"
        >
          {{ t('menu.pSettings') }}
        </button>
      </nav>

      <div class="sider-foot">
        <button type="button" class="collapse-btn" @click="collapsed = !collapsed">
          {{ collapsed ? '»' : '«' }}
        </button>
      </div>
    </a-layout-sider>

    <a-layout class="portal-main">
      <a-layout-header class="portal-header">
        <div class="title">{{ route.meta.title }}</div>
        <a-space :size="12">
          <a-button size="mini" type="text" @click="toggleLocale()">
            {{ locale === 'zh-CN' ? 'English' : '中文' }}
          </a-button>
          <button type="button" class="user-chip" @click="onLogout">
            <span class="avatar">{{ initials }}</span>
            <span class="user-name">{{ t('common.logout') }}</span>
          </button>
        </a-space>
      </a-layout-header>
      <a-layout-content class="portal-content">
        <router-view />
      </a-layout-content>
    </a-layout>
  </a-layout>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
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
const collapsed = ref(false)

const initials = computed(() => (session.user?.username ?? '?').slice(0, 2).toUpperCase())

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
  background: var(--gvos-canvas);
}

.portal-sider {
  background: var(--gvos-sage) !important;
  border-right: 1px solid var(--gvos-line);
}

.portal-sider :deep(.arco-layout-sider-children) {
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
}

.brand-text {
  display: flex;
  align-items: baseline;
  gap: 8px;
}

.brand-text .name {
  font-size: 18px;
  font-weight: 650;
  color: var(--gvos-ink);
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
  padding: 8px 10px 16px;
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
}

.item.on {
  background: #fff;
  color: var(--gvos-brand);
  font-weight: 600;
  box-shadow: 0 1px 2px rgba(28, 43, 36, 0.05);
}

.sider-foot {
  padding: 10px 12px 14px;
}

.collapse-btn {
  height: 28px;
  width: 28px;
  border: 0;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.55);
  color: var(--gvos-muted);
  cursor: pointer;
}

.portal-main {
  min-width: 0;
  background: var(--gvos-canvas);
}

.portal-header {
  height: auto;
  min-height: 72px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 28px 8px;
  background: transparent;
  border: 0;
}

.portal-header .title {
  font-size: 22px;
  font-weight: 650;
  letter-spacing: -0.02em;
  color: var(--gvos-ink);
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
}

.portal-content {
  padding: 12px 28px 36px;
  overflow: auto;
  background: transparent;
}
</style>
