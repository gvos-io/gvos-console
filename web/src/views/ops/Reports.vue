<template>
  <PageShell
    title="报表"
    :loading="loading"
    :empty="!loading && !reports.length && !views.length"
    empty-text="暂无报表数据"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <template #extra>
      <a-button @click="load">刷新</a-button>
      <a-button v-if="canWrite" type="primary" status="warning" @click="rollup">触发 Rollup 汇总</a-button>
    </template>

    <div v-if="reports.length || views.length">
      <h4 class="section-title">报表列表</h4>
      <a-table v-if="reports.length" :data="reports" :pagination="false" row-key="id" size="medium" style="margin-bottom: 24px">
        <template #columns>
          <a-table-column title="报表" data-index="name" />
          <a-table-column title="周期" data-index="period" :width="120" />
        </template>
      </a-table>
      <a-empty v-else description="暂无报表数据" style="margin-bottom: 24px" />

      <h4 class="section-title">报表视图</h4>
      <a-table v-if="views.length" :data="views" :pagination="false" row-key="id" size="medium">
        <template #columns>
          <a-table-column title="视图" data-index="name" />
        </template>
      </a-table>
      <a-empty v-else description="暂无视图" />
    </div>
  </PageShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Message, Modal } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'
import { useSession } from '@/store/session'
import PageShell from '@/components/PageShell.vue'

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
    title: '触发 Rollup 汇总',
    content: '将对报表数据执行汇总计算，可能耗时。',
    onOk: async () => {
      try {
        await http.post('/ops/reports/rollup', {})
        Message.success('汇总已触发')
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
