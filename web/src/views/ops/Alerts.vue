<template>
  <PageShell
    title="告警中心"
    :loading="loading"
    :empty="!loading && !alerts.length"
    empty-text="暂无告警"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <template #toolbar>
      <a-select v-model="statusFilter" style="width: 140px" placeholder="状态" allow-clear>
        <a-option value="">全部状态</a-option>
        <a-option value="firing">firing</a-option>
        <a-option value="resolved">resolved</a-option>
      </a-select>
      <a-select v-model="severityFilter" style="width: 140px" placeholder="级别" allow-clear>
        <a-option value="">全部级别</a-option>
        <a-option value="critical">critical</a-option>
        <a-option value="warning">warning</a-option>
        <a-option value="info">info</a-option>
      </a-select>
      <a-button type="primary" @click="load">查询</a-button>
    </template>

    <a-table v-if="alerts.length" :data="alerts" :pagination="false" row-key="id" size="medium">
      <template #columns>
        <a-table-column title="状态" :width="100">
          <template #cell="{ record }">
            <a-tag :color="record.status === 'firing' ? 'red' : 'green'">{{ record.status }}</a-tag>
          </template>
        </a-table-column>
        <a-table-column title="级别" :width="100">
          <template #cell="{ record }">
            <a-tag v-if="record.severity" :color="severityColor(record.severity)" size="small">{{ record.severity }}</a-tag>
          </template>
        </a-table-column>
        <a-table-column title="告警名" data-index="name" :width="220" />
        <a-table-column title="实例" data-index="instance" :width="160" />
        <a-table-column title="描述">
          <template #cell="{ record }">{{ record.annotations?.description ?? '—' }}</template>
        </a-table-column>
        <a-table-column title="开始时间" :width="170">
          <template #cell="{ record }">{{ fmt(record.starts_at) }}</template>
        </a-table-column>
      </template>
    </a-table>
  </PageShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'
import PageShell from '@/components/PageShell.vue'

interface AlertRow {
  id: string
  status: string
  name: string
  severity: string
  instance: string
  annotations: { description?: string }
  starts_at: string
}

const alerts = ref<AlertRow[]>([])
const loading = ref(false)
const errorText = ref('')
const statusFilter = ref('')
const severityFilter = ref('')

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const { data } = await http.get<{ items: AlertRow[] }>('/alerts', {
      params: {
        status: statusFilter.value || undefined,
        severity: severityFilter.value || undefined,
      },
    })
    alerts.value = data.items ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

function severityColor(s: string): string {
  return { critical: 'red', warning: 'orange', info: 'blue' }[s] ?? 'gray'
}

function fmt(iso: string): string {
  if (!iso) return '—'
  return new Date(iso).toLocaleString('zh-CN', { hour12: false })
}

onMounted(load)
</script>
