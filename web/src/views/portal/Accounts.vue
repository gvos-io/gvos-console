<template>
  <PageShell
    :title="t('menu.pAccounts')"
    :subtitle="t('accounts.pageHint', { n: rows.length })"
    :loading="loading"
    :empty="!loading && !rows.length"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <template #extra>
      <a-button @click="load">{{ t('common.refresh') }}</a-button>
    </template>

    <a-table v-if="rows.length" :data="rows" :pagination="false" row-key="id" size="medium">
      <template #columns>
        <a-table-column title="ID" data-index="id" :width="100" />
        <a-table-column :title="t('common.name')" data-index="name" />
        <a-table-column :title="t('accounts.credit')" :width="130" align="right">
          <template #cell="{ record }">
            <span class="credit" :class="{ low: isLow(record.credit) }">{{ record.credit ?? '—' }}</span>
          </template>
        </a-table-column>
      </template>
    </a-table>
  </PageShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import { portal, errText } from '@/api/portal'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()

const rows = ref<Record<string, unknown>[]>([])
const loading = ref(false)
const errorText = ref('')

function isLow(credit: unknown): boolean {
  const n = Number(credit)
  return Number.isFinite(n) && n < 1000
}

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const page = await portal.accounts()
    rows.value = page.items ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errorText.value)
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.credit {
  font-variant-numeric: tabular-nums;
  font-weight: 560;
}
.credit.low {
  color: #b42318;
}
</style>
