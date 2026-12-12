<template>
  <PageShell
    :title="t('menu.cdrs')"
    :loading="loading"
    :empty="!loading && !rows.length"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <template #toolbar>
      <a-input
        v-model="filters.account_id"
        :placeholder="t('cdr.account')"
        allow-clear
        style="width: 140px"
        @press-enter="reload"
      />
      <a-input
        v-model="filters.dest"
        :placeholder="t('cdr.dest')"
        allow-clear
        style="width: 140px"
        @press-enter="reload"
      />
      <a-input
        v-model="filters.call_id"
        placeholder="Call ID"
        allow-clear
        style="width: 180px"
        @press-enter="reload"
      />
      <a-button type="primary" @click="reload">{{ t('common.search') }}</a-button>
    </template>
    <template #extra>
      <a-dropdown>
        <a-button>{{ t('cdr.columns') }}</a-button>
        <template #content>
          <a-doption v-for="c in allColumns" :key="c.key" @click="toggleCol(c.key)">
            <a-checkbox :model-value="visible[c.key]" @click.stop="toggleCol(c.key)">
              {{ c.label }}
            </a-checkbox>
          </a-doption>
        </template>
      </a-dropdown>
      <a-button :disabled="!rows.length" @click="exportCsv">{{ t('common.exportCsv') }}</a-button>
      <a-button v-if="can('ops.cdr.read')" type="outline" :loading="exporting" @click="startFullExport">
        {{ t('cdr.fullExport') }}
      </a-button>
      <a-button @click="reload">{{ t('common.refresh') }}</a-button>
    </template>

    <a-table v-if="rows.length" :data="rows" :pagination="false" row-key="call_id" size="medium">
      <template #columns>
        <a-table-column v-if="visible.call_id" title="Call ID" data-index="call_id" :width="200" />
        <a-table-column v-if="visible.account_id" :title="t('cdr.account')" data-index="account_id" :width="100" />
        <a-table-column v-if="visible.dest" :title="t('cdr.dest')" data-index="dest" :width="140" />
        <a-table-column v-if="visible.duration" :title="t('cdr.duration')" :width="90">
          <template #cell="{ record }">{{ record.duration ?? '—' }}</template>
        </a-table-column>
        <a-table-column v-if="visible.billed_secs" :title="t('cdr.billedSecs')" :width="90">
          <template #cell="{ record }">{{ record.billed_secs ?? '—' }}</template>
        </a-table-column>
        <a-table-column v-if="visible.cost" :title="t('cdr.cost')" :width="100">
          <template #cell="{ record }">{{ record.cost ?? '—' }}</template>
        </a-table-column>
        <a-table-column :title="t('cdr.actions')" :width="120" fixed="right">
          <template #cell="{ record }">
            <a-space>
              <a-button
                v-if="can('ops.recording.read') && record.call_id"
                size="mini"
                type="text"
                @click="goRecording(String(record.call_id))"
              >
                {{ t('menu.recording') }}
              </a-button>
              <a-button
                v-if="can('ops.accounts.read') && record.account_id"
                size="mini"
                type="text"
                @click="router.push(`/ops/accounts/${record.account_id}`)"
              >
                {{ t('menu.accounts') }}
              </a-button>
            </a-space>
          </template>
        </a-table-column>
      </template>
    </a-table>

    <div class="pager">
      <a-button v-if="nextCursor" :loading="loading" @click="loadMore">{{ t('common.loadMore') }}</a-button>
      <span v-else class="end">{{ rows.length ? t('common.endOfList') : '' }}</span>
    </div>
  </PageShell>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import http from '@/api/client'
import { api, errText, type CdrRow } from '@/api/ops'
import { useSession } from '@/store/session'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const session = useSession()

function can(permission: string): boolean {
  return session.can(permission)
}

const rows = ref<CdrRow[]>([])
const nextCursor = ref('')
const loading = ref(false)
const exporting = ref(false)
const errorText = ref('')

const filters = reactive({
  account_id: String(route.query.account_id ?? ''),
  dest: String(route.query.dest ?? ''),
  call_id: String(route.query.call_id ?? ''),
})

const allColumns = [
  { key: 'call_id', label: 'Call ID' },
  { key: 'account_id', label: '账户' },
  { key: 'dest', label: '目的地' },
  { key: 'duration', label: '时长' },
  { key: 'billed_secs', label: '计费秒' },
  { key: 'cost', label: '费用' },
] as const

type ColKey = (typeof allColumns)[number]['key']

const visible = reactive<Record<ColKey, boolean>>({
  call_id: true,
  account_id: true,
  dest: true,
  duration: true,
  billed_secs: true,
  cost: true,
})

function toggleCol(key: ColKey) {
  visible[key] = !visible[key]
}

function queryParams(cursor?: string) {
  const params: Record<string, unknown> = { limit: 50 }
  if (cursor) params.cursor = cursor
  if (filters.account_id.trim()) params.account_id = filters.account_id.trim()
  if (filters.dest.trim()) params.dest = filters.dest.trim()
  if (filters.call_id.trim()) params.call_id = filters.call_id.trim()
  return params
}

// Response-ordering guard: overlapping requests (fast filter edits, a
// reload while load-more is in flight) must not let a slow OLD
// response overwrite or append to the table — only the newest request
// owns the view.
let loadSeq = 0

async function load(cursor?: string) {
  const seq = ++loadSeq
  loading.value = true
  errorText.value = ''
  try {
    const page = await api.cdrs(queryParams(cursor))
    if (seq !== loadSeq) return
    if (cursor) rows.value.push(...(page.items ?? []))
    else rows.value = page.items ?? []
    nextCursor.value = page.next_cursor ?? ''
  } catch (err) {
    if (seq !== loadSeq) return
    errorText.value = errText(err)
    Message.error(errorText.value)
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

function reload() {
  router.replace({
    path: '/ops/cdrs',
    query: {
      ...(filters.account_id.trim() ? { account_id: filters.account_id.trim() } : {}),
      ...(filters.dest.trim() ? { dest: filters.dest.trim() } : {}),
      ...(filters.call_id.trim() ? { call_id: filters.call_id.trim() } : {}),
    },
  })
  load()
}

function loadMore() {
  if (nextCursor.value) load(nextCursor.value)
}

function goRecording(callId: string) {
  router.push({ path: '/ops/recording', query: { call_id: callId } })
}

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

async function startFullExport() {
  exporting.value = true
  try {
    await http.post('/tasks', { type: 'cdr_export' })
    Message.success(t('cdr.exportStarted'))
    router.push('/ops/tasks')
  } catch (err) {
    Message.error(errText(err))
  } finally {
    exporting.value = false
  }
}

watch(
  () => route.query,
  (q) => {
    filters.account_id = String(q.account_id ?? '')
    filters.dest = String(q.dest ?? '')
    filters.call_id = String(q.call_id ?? '')
  },
)

onMounted(() => load())
</script>

<style scoped>
.pager {
  margin-top: 14px;
  display: flex;
  justify-content: center;
}
.end {
  color: var(--gvos-muted);
}
</style>
