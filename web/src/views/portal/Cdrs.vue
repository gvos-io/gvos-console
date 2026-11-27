<template>
  <PageShell
    :title="t('menu.pCdrs')"
    :loading="loading"
    :empty="!loading && !rows.length"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <template #toolbar>
      <a-input
        v-model="dest"
        :placeholder="t('cdr.dest')"
        allow-clear
        style="width: 160px"
        @press-enter="reload"
      />
      <a-button type="primary" @click="reload">{{ t('common.search') }}</a-button>
    </template>
    <template #extra>
      <a-button :disabled="!rows.length" @click="exportCsv">{{ t('common.exportCsv') }}</a-button>
      <a-button @click="reload">{{ t('common.refresh') }}</a-button>
    </template>

    <a-table v-if="rows.length" :data="filtered" :pagination="false" row-key="call_id" size="medium">
      <template #columns>
        <a-table-column title="Call ID" data-index="call_id" :width="180" />
        <a-table-column :title="t('cdr.dest')" data-index="dest" :width="140" />
        <a-table-column :title="t('cdr.duration')" :width="90">
          <template #cell="{ record }">{{ record.duration ?? '—' }}</template>
        </a-table-column>
        <a-table-column :title="t('cdr.cost')" :width="90">
          <template #cell="{ record }">{{ record.cost ?? '—' }}</template>
        </a-table-column>
      </template>
    </a-table>

    <div class="pager">
      <a-button v-if="nextCursor" :loading="loading" @click="loadMore">{{ t('common.loadMore') }}</a-button>
    </div>
  </PageShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import { portal, errText } from '@/api/portal'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()
const rows = ref<Record<string, unknown>[]>([])
const nextCursor = ref('')
const loading = ref(false)
const errorText = ref('')
const dest = ref('')

const filtered = computed(() => {
  const q = dest.value.trim()
  if (!q) return rows.value
  return rows.value.filter((r) => String(r.dest ?? '').includes(q))
})

async function load(cursor?: string) {
  loading.value = true
  errorText.value = ''
  try {
    const page = await portal.cdrs({ cursor: cursor || undefined, limit: 50 })
    if (cursor) rows.value.push(...(page.items ?? []))
    else rows.value = page.items ?? []
    nextCursor.value = page.next_cursor ?? ''
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errorText.value)
  } finally {
    loading.value = false
  }
}

function reload() {
  load()
}

function loadMore() {
  if (nextCursor.value) load(nextCursor.value)
}

function exportCsv() {
  const data = filtered.value
  if (!data.length) return
  const keys = Array.from(new Set(data.flatMap((r) => Object.keys(r))))
  const esc = (v: unknown) => {
    const s = v === null || v === undefined ? '' : String(v)
    return /[",\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s
  }
  const csv = [keys.join(','), ...data.map((r) => keys.map((k) => esc(r[k])).join(','))].join('\n')
  const blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8' })
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = `my-cdr-${Date.now()}.csv`
  a.click()
}

onMounted(() => load())
</script>

<style scoped>
.pager {
  margin-top: 12px;
  display: flex;
  justify-content: center;
}
</style>
