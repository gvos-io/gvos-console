<template>
  <a-card title="我的话单">
    <div class="toolbar">
      <a-button @click="load()">刷新</a-button>
      <a-button :disabled="!rows.length" @click="exportCsv">导出当前页 CSV</a-button>
    </div>
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-table v-if="rows.length" :data="rows" :pagination="false" row-key="call_id" size="medium">
        <template #columns>
          <a-table-column title="Call ID" data-index="call_id" :width="180" />
          <a-table-column title="目的地" data-index="dest" :width="140" />
          <a-table-column title="时长(秒)" :width="90">
            <template #cell="{ record }">{{ record.duration ?? '—' }}</template>
          </a-table-column>
          <a-table-column title="费用" :width="90">
            <template #cell="{ record }">{{ record.cost ?? '—' }}</template>
          </a-table-column>
        </template>
      </a-table>
      <a-empty v-else description="暂无话单" />
    </a-spin>
    <div class="pager">
      <a-button v-if="nextCursor" :loading="loading" @click="loadMore">加载更多</a-button>
    </div>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { portal, errText } from '@/api/portal'

const rows = ref<Record<string, unknown>[]>([])
const nextCursor = ref('')
const loading = ref(false)

async function load(cursor?: string) {
  loading.value = true
  try {
    const page = await portal.cdrs({ cursor: cursor || undefined, limit: 50 })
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

function exportCsv() {
  const keys = Array.from(new Set(rows.value.flatMap((r) => Object.keys(r))))
  const csv = [
    keys.join(','),
    ...rows.value.map((r) => keys.map((k) => String(r[k] ?? '')).join(',')),
  ].join('\n')
  const blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8' })
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = `my-cdr-${Date.now()}.csv`
  a.click()
}

onMounted(() => load())
</script>

<style scoped>
.toolbar { display: flex; gap: 12px; margin-bottom: 12px; }
.pager { margin-top: 12px; display: flex; justify-content: center; }
</style>
