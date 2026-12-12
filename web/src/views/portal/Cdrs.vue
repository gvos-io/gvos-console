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
      <a-button :type="live ? 'primary' : 'outline'" @click="toggleLive">
        {{ live ? '停止直播' : 'CDR 直播' }}
      </a-button>
      <a-button :disabled="!rows.length" @click="exportCsv">{{ t('common.exportCsv') }}</a-button>
      <a-button @click="reload">{{ t('common.refresh') }}</a-button>
    </template>
    <a-alert v-if="live" type="info" class="live-banner">已连接话单直播流（WebSocket）</a-alert>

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
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import { portal, errText } from '@/api/portal'
import PageShell from '@/components/PageShell.vue'
import { useSession } from '@/store/session'

const { t } = useI18n()
const session = useSession()
const rows = ref<Record<string, unknown>[]>([])
const nextCursor = ref('')
const loading = ref(false)
const errorText = ref('')
const dest = ref('')
const live = ref(false)
let ws: WebSocket | null = null

const filtered = computed(() => {
  const q = dest.value.trim()
  if (!q) return rows.value
  return rows.value.filter((r) => String(r.dest ?? '').includes(q))
})

// Response-ordering guard: a reload while load-more is in flight must
// not let the stale page append into the fresh list.
let loadSeq = 0

async function load(cursor?: string) {
  const seq = ++loadSeq
  loading.value = true
  errorText.value = ''
  try {
    const page = await portal.cdrs({ cursor: cursor || undefined, limit: 50 })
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
  const url = URL.createObjectURL(blob)
  a.href = url
  a.download = `my-cdr-${Date.now()}.csv`
  a.click()
  URL.revokeObjectURL(url) // the blob stays registered for the page's life otherwise
}

function toggleLive() {
  if (live.value) {
    ws?.close()
    ws = null
    live.value = false
    return
  }
  const proto = location.protocol === 'https:' ? 'wss' : 'ws'
  const url = `${proto}://${location.host}/api/v1/portal/cdr-stream?access_token=${encodeURIComponent(session.token)}`
  ws = new WebSocket(url)
  ws.onopen = () => {
    live.value = true
    Message.success('直播已连接')
  }
  ws.onmessage = (ev) => {
    try {
      const msg = JSON.parse(String(ev.data)) as Record<string, unknown>
      if (msg.ctrl) {
        // Stream control frames (resume/dropped) carry no CDR row.
        return
      }
      const data = (msg.data as Record<string, unknown>) || msg
      rows.value = [data, ...rows.value].slice(0, 200)
    } catch {
      /* ignore non-json frames */
    }
  }
  ws.onerror = () => Message.error('直播连接失败')
  ws.onclose = () => {
    live.value = false
    ws = null
  }
}

onMounted(() => load())
onUnmounted(() => {
  ws?.close()
})
</script>

<style scoped>
.live-banner {
  margin-bottom: 12px;
  border-radius: 12px;
}
.pager {
  margin-top: 14px;
  display: flex;
  justify-content: center;
}
</style>
