<template>
  <div class="portal-dash">
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-grid :cols="{ xs: 1, sm: 3 }" :col-gap="16" :row-gap="16">
        <a-grid-item>
          <a-card :title="t('dashboard.myTenant')">
            <div class="stat">{{ me?.name || '—' }}</div>
          </a-card>
        </a-grid-item>
        <a-grid-item>
          <a-card :title="t('dashboard.balance')">
            <div class="stat">{{ me?.credit ?? '—' }}</div>
          </a-card>
        </a-grid-item>
        <a-grid-item>
          <a-card :title="t('dashboard.totalCalls')">
            <div class="stat">{{ stats?.calls ?? '—' }}</div>
          </a-card>
        </a-grid-item>
      </a-grid>

      <a-card :title="t('dashboard.shortcuts')" style="margin-top: 16px">
        <a-space wrap>
          <a-button v-if="can('portal.cdr.read')" type="outline" @click="router.push('/portal/cdrs')">
            {{ t('menu.pCdrs') }}
          </a-button>
          <a-button v-if="can('portal.packages.read')" type="outline" @click="router.push('/portal/usage')">
            {{ t('menu.pUsage') }}
          </a-button>
          <a-button v-if="can('portal.accounts.read')" type="outline" @click="router.push('/portal/accounts')">
            {{ t('menu.pAccounts') }}
          </a-button>
          <a-button v-if="can('portal.webhooks.read')" type="outline" @click="router.push('/portal/webhooks')">
            {{ t('menu.pWebhooks') }}
          </a-button>
          <a-button type="outline" @click="router.push('/portal/settings')">
            {{ t('menu.pSettings') }}
          </a-button>
        </a-space>
      </a-card>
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
.stat {
  font-size: 26px;
  font-weight: 600;
}
</style>
