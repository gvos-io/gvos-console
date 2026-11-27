<template>
  <PageShell
    title="费率表"
    :loading="loading"
    :empty="!loading && !rates.length"
    empty-text="暂无费率"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <template #toolbar>
      <span class="meta">{{ t('rates.count', { n: rates.length }) }}</span>
      <a-alert type="warning" banner style="flex: 1; min-width: 200px">
        {{ t('rates.replaceWarning') }}
      </a-alert>
    </template>
    <template #extra>
      <a-button @click="load">{{ t('common.refresh') }}</a-button>
      <a-button v-if="can('ops.rates.write')" type="primary" @click="openEditor">
        {{ t('rates.editor') }}
      </a-button>
    </template>

    <a-table v-if="rates.length" :data="rates" :pagination="false" row-key="prefix" size="medium">
      <template #columns>
        <a-table-column :title="t('rates.prefix')" data-index="prefix" :width="140" />
        <a-table-column :title="t('rates.price')" :width="120">
          <template #cell="{ record }">{{ record.price }}</template>
        </a-table-column>
        <a-table-column :title="t('rates.initDur')" :width="130">
          <template #cell="{ record }">{{ record.init_dur ?? '—' }}</template>
        </a-table-column>
        <a-table-column :title="t('rates.stepDur')" :width="130">
          <template #cell="{ record }">{{ record.step_dur ?? '—' }}</template>
        </a-table-column>
      </template>
    </a-table>
  </PageShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import { api, errText, type Rate } from '@/api/ops'
import { useSession } from '@/store/session'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()
const router = useRouter()
const session = useSession()
const rates = ref<Rate[]>([])
const loading = ref(false)
const errorText = ref('')

function can(permission: string): boolean {
  return session.can(permission)
}

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const page = await api.rates()
    rates.value = page.items ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errorText.value)
  } finally {
    loading.value = false
  }
}

function openEditor() {
  router.push('/ops/rates-editor')
}

onMounted(load)
</script>

<style scoped>
.meta {
  color: var(--color-text-3);
  font-size: 13px;
  white-space: nowrap;
}
</style>
