<template>
  <a-card :title="`账户详情（FR-ACCT-004）— ${id}`">
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-descriptions v-if="account" :column="3" bordered size="medium" style="margin-bottom: 16px" title="基本信息">
        <a-descriptions-item label="账户 ID">{{ account.id }}</a-descriptions-item>
        <a-descriptions-item label="名称">{{ account.name }}</a-descriptions-item>
        <a-descriptions-item label="费率组">{{ account.rate_group ?? '—' }}</a-descriptions-item>
        <a-descriptions-item label="类型">{{ account.postpaid ? '后付' : '预付' }}</a-descriptions-item>
        <a-descriptions-item label="余额/信用">{{ account.credit ?? '—' }}</a-descriptions-item>
      </a-descriptions>

      <a-tabs default-active-key="cdrs">
        <a-tab-pane key="cdrs" title="最近话单">
          <a-alert v-if="cdrsError" type="warning">话单不可用：{{ cdrsError }}</a-alert>
          <a-table v-else-if="cdrs.length" :data="cdrs" :pagination="false" row-key="call_id" size="small">
            <template #columns>
              <a-table-column title="Call ID" data-index="call_id" :width="180" />
              <a-table-column title="目的地" data-index="dest" :width="130" />
              <a-table-column title="时长(秒)" :width="90">
                <template #cell="{ record }">{{ record.duration ?? '—' }}</template>
              </a-table-column>
              <a-table-column title="费用" :width="90">
                <template #cell="{ record }">{{ record.cost ?? '—' }}</template>
              </a-table-column>
            </template>
          </a-table>
          <a-empty v-else description="暂无话单" />
        </a-tab-pane>
        <a-tab-pane key="usage" title="套餐用量">
          <a-alert v-if="packageError" type="warning">用量不可用：{{ packageError }}</a-alert>
          <a-empty v-else description="暂无套餐用量" />
        </a-tab-pane>
      </a-tabs>
    </a-spin>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'

const route = useRoute()
const id = String(route.params.id)

const account = ref<Record<string, unknown> | null>(null)
const cdrs = ref<Record<string, unknown>[]>([])
const cdrsError = ref('')
const packageError = ref('')
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const { data } = await http.get<{
      account: Record<string, unknown>
      cdrs: { items?: Record<string, unknown>[] } | null
      package_usage: unknown
      cdrs_error: string
      package_error: string
    }>(`/ops/accounts/${encodeURIComponent(id)}/detail`)
    account.value = data.account
    cdrs.value = data.cdrs?.items ?? []
    cdrsError.value = data.cdrs_error
    packageError.value = data.package_error
  } catch (err) {
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>
