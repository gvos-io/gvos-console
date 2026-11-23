<template>
  <a-card title="话单查询（FR-CDR-001/002）">
    <div class="toolbar">
      <a-button @click="load()">刷新</a-button>
      <a-button @click="exportCsv" :disabled="!rows.length">导出当前页 CSV</a-button>
      <span class="hint">P0 导出为当前已加载行；全量异步导出 P1</span>
    </div>
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-table v-if="rows.length" :data="rows" :pagination="false" row-key="call_id" size="medium">
        <template #columns>
          <a-table-column title="Call ID" data-index="call_id" :width="200" />
          <a-table-column title="账户" data-index="account_id" :width="100" />
          <a-table-column title="目的地" data-index="dest" :width="140" />
          <a-table-column title="时长(秒)" :width="90">
            <template #cell="{ record }">{{ record.duration ?? '—' }}</template>
          </a-table-column>
          <a-table-column title="计费秒" :width="90">
            <template #cell="{ record }">{{ record.billed_secs ?? '—' }}</template>
          </a-table-column>
          <a-table-column title="费用" :width="100">
            <template #cell="{ record }">{{ record.cost ?? '—' }}</template>
          </a-table-column>
        </template>
      </a-table>
      <a-empty v-else description="暂无话单" />
    </a-spin>
    <div class="pager">
      <a-button v-if="nextCursor" :loading="loading" @click="loadMore">加载更多</a-button>
      <span v-else class="end">{{ rows.length ? '已到末页' : '' }}</span>
    </div>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { api, errText, type CdrRow } from '@/api/ops'

const rows = ref<CdrRow[]>([])
const nextCursor = ref('')
const loading = ref(false)

async function load(cursor?: string) {
  loading.value = true
  try {
    const page = await api.cdrs({ cursor: cursor || undefined, limit: 50 })
    if (cursor) rows.value.push(...(page.items ?? []))
    else rows.value = page.items ?? []
    nextCursor.value = page.next_cursor ?? ''
  } catch (err) {
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

function loadMore() {
  if (nextCursor.value) load(nextCursor.value)
}

// FR-CDR-002 P0: client-side CSV of loaded rows.
function exportCsv() {
  if (!rows.value.length) return
  const keys = Array.from(new Set(rows.value.flatMap((r) => Object.keys(r))))
  const esc = (v: unknown) => {
    const s = v === null || v === undefined ? '' : String(v)
    return /[",\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s
  }
  const csv = [keys.join(','), ...rows.value.map((r) => keys.map((k) => esc((r as Record<string, unknown>)[k])).join(','))].join('\n')
  const blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `cdr-${Date.now()}.csv`
  a.click()
  URL.revokeObjectURL(url)
}

onMounted(() => load())
</script>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}
.hint { color: var(--color-text-3); font-size: 12px; }
.pager { margin-top: 12px; display: flex; justify-content: center; }
.end { color: var(--color-text-3); }
</style>
