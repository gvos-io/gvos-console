<template>
  <div class="portal-dash">
    <a-spin :loading="loading" style="width: 100%; display: block">
      <header class="hero-head">
        <div>
          <h1>{{ t('dashboard.greetPortal') }}</h1>
          <p>{{ t('dashboard.welcomePortal') }}</p>
        </div>
      </header>

      <section class="hero-card">
        <div>
          <div class="kicker">{{ t('dashboard.myTenant') }}</div>
          <div class="hero-name">{{ me?.name || '—' }}</div>
        </div>
        <div class="hero-balance">
          <div class="kicker">{{ t('dashboard.balance') }}</div>
          <div class="hero-num">{{ me?.credit ?? '—' }}</div>
        </div>
      </section>

      <div class="metric-row">
        <article class="metric">
          <div class="kicker">{{ t('dashboard.totalCalls') }}</div>
          <div class="metric-num">{{ stats?.calls ?? '—' }}</div>
        </article>
        <article class="metric">
          <div class="kicker">{{ t('dashboard.totalCost') }}</div>
          <div class="metric-num">{{ stats?.cost ?? '—' }}</div>
        </article>
      </div>

      <section class="panel">
        <div class="panel-h">
          <h2>{{ t('dashboard.shortcuts') }}</h2>
        </div>
        <div class="shortcut-grid">
          <button
            v-if="can('portal.cdr.read')"
            type="button"
            class="shortcut"
            @click="router.push('/portal/cdrs')"
          >
            <strong>{{ t('menu.pCdrs') }}</strong>
            <span>{{ t('dashboard.descCdrs') }}</span>
          </button>
          <button
            v-if="can('portal.packages.read')"
            type="button"
            class="shortcut"
            @click="router.push('/portal/usage')"
          >
            <strong>{{ t('menu.pUsage') }}</strong>
            <span>{{ t('dashboard.descUsage') }}</span>
          </button>
          <button
            v-if="can('portal.accounts.read')"
            type="button"
            class="shortcut"
            @click="router.push('/portal/accounts')"
          >
            <strong>{{ t('menu.pAccounts') }}</strong>
            <span>{{ t('dashboard.descAccounts') }}</span>
          </button>
          <button
            v-if="can('portal.webhooks.read')"
            type="button"
            class="shortcut"
            @click="router.push('/portal/webhooks')"
          >
            <strong>{{ t('menu.pWebhooks') }}</strong>
            <span>{{ t('dashboard.descWebhooks') }}</span>
          </button>
          <button type="button" class="shortcut" @click="router.push('/portal/settings')">
            <strong>{{ t('menu.pSettings') }}</strong>
            <span>{{ t('dashboard.descSettings') }}</span>
          </button>
        </div>
      </section>
    </a-spin>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import { portal, errText } from '@/api/portal'
import { useSession } from '@/store/session'

const { t } = useI18n()
const router = useRouter()
const session = useSession()

function can(permission: string): boolean {
  return session.can(permission)
}

const me = ref<{ tenant_id: string; name: string; credit: number } | null>(null)
const stats = ref<{ calls: number; cost: number } | null>(null)
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    ;[me.value, stats.value] = await Promise.all([portal.me(), portal.stats()])
  } catch (err) {
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.portal-dash {
  display: flex;
  flex-direction: column;
  gap: 18px;
  max-width: 960px;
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
  gap: 24px;
  padding: 24px 26px;
  align-items: flex-end;
}

.kicker {
  font-size: 13px;
  color: var(--gvos-muted);
  margin-bottom: 8px;
}

.hero-name {
  font-size: 28px;
  font-weight: 650;
  letter-spacing: -0.02em;
  color: var(--gvos-ink);
}

.hero-num {
  font-size: 36px;
  font-weight: 650;
  letter-spacing: -0.03em;
  color: var(--gvos-brand);
  font-variant-numeric: tabular-nums;
}

.metric-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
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

.panel {
  padding: 8px;
}

.panel-h {
  padding: 12px 14px 6px;
}

.panel-h h2 {
  margin: 0;
  font-size: 15px;
  font-weight: 650;
}

.shortcut-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
  padding: 6px 8px 8px;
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
}
</style>
