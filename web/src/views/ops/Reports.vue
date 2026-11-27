<template>
  <PageShell
    :title="t('menu.reports')"
    :loading="loading"
    :empty="!loading && !reports.length && !views.length"
    :empty-text="t('reports.empty')"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <template #extra>
      <a-button @click="load">{{ t('common.refresh') }}</a-button>
      <a-button v-if="canWrite" type="primary" status="warning" @click="rollup">{{ t('reports.rollup') }}</a-button>
    </template>

    <div v-if="reports.length || views.length">
      <h4 class="section-title">{{ t('reports.listTitle') }}</h4>
      <a-table v-if="reports.length" :data="reports" :pagination="false" row-key="id" size="medium" style="margin-bottom: 24px">
        <template #columns>
          <a-table-column :title="t('reports.reportCol')" data-index="name" />
          <a-table-column :title="t('reports.periodCol')" data-index="period" :width="120" />
        </template>
      </a-table>
      <a-empty v-else :description="t('reports.empty')" style="margin-bottom: 24px" />

      <h4 class="section-title">{{ t('reports.viewsTitle') }}</h4>
      <a-table v-if="views.length" :data="views" :pagination="false" row-key="id" size="medium">
        <template #columns>
          <a-table-column :title="t('reports.viewCol')" data-index="name" />
        </template>
      </a-table>
      <a-empty v-else :description="t('reports.noViews')" />
    </div>
  </PageShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message, Modal } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'
import { useSession } from '@/store/session'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()

const session = useSession()
const canWrite = computed(() => session.can('ops.reports.write'))
const reports = ref<Record<string, unknown>[]>([])
const views = ref<Record<string, unknown>[]>([])
const loading = ref(false)
const errorText = ref('')

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const [r, v] = await Promise.all([
      httpGet('/ops/reports'),
      httpGet('/ops/reports/views'),
    ])
    reports.value = (r.items ?? []) as Record<string, unknown>[]
    views.value = (v.items ?? []) as Record<string, unknown>[]
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

async function httpGet(p: string): Promise<{ items?: unknown[] }> {
  const { data } = await http.get<{ items?: unknown[] }>(p)
  return data
}

function rollup() {
  Modal.confirm({
    title: t('reports.rollupTitle'),
    content: t('reports.rollupBody'),
    onOk: async () => {
      try {
        await http.post('/ops/reports/rollup', {})
        Message.success(t('reports.rollupOk'))
        await load()
      } catch (err) {
        Message.error(errText(err))
      }
    },
  })
}

onMounted(load)
</script>

<style scoped>
.section-title {
  margin: 0 0 12px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-2);
}
</style>