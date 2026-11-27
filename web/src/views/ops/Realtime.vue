<template>
  <a-card :title="t('menu.realtime')">
    <template #extra>
      <a-tag :color="connected ? 'green' : 'gray'">{{ connected ? t('realtime.connected') : t('realtime.disconnected') }}</a-tag>
      <a-switch v-model="live" size="small" style="margin-left: 12px" />
    </template>

    <!-- Live stats cards from the SSE stats snapshots. -->
    <a-grid :cols="4" :col-gap="16" :row-gap="16" style="margin-bottom: 16px">
      <a-grid-item>
        <a-card :title="t('dashboard.liveCalls')">
          <div class="stat">{{ stats.live_calls ?? '—' }}</div>
        </a-card>
      </a-grid-item>
      <a-grid-item>
        <a-card :title="t('dashboard.cdrCount')">
          <div class="stat">{{ stats.cdrs ?? '—' }}</div>
        </a-card>
      </a-grid-item>
      <a-grid-item>
        <a-card :title="t('dashboard.mode')">
          <div class="stat small">{{ stats.mode ?? '—' }}</div>
        </a-card>
      </a-grid-item>
      <a-grid-item>
        <a-card :title="t('realtime.eventStream')">
          <div class="stat">{{ eventCount }}</div>
        </a-card>
      </a-grid-item>
    </a-grid>

    <!-- Event feed: cdr / risk / admin_changed / alertmanager. -->
    <a-card :title="t('realtime.eventStreamHint')">
      <div class="feed">
        <div v-for="ev in feed" :key="ev.key" class="feed-row">
          <a-tag :color="kindColor(ev.kind)" size="small">{{ ev.kind }}</a-tag>
          <span class="time">{{ ev.time }}</span>
          <code class="payload">{{ ev.text }}</code>
        </div>
        <a-empty v-if="!feed.length" :description="t('realtime.waiting')" />
      </div>
    </a-card>
  </a-card>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSession } from '@/store/session'

const { t } = useI18n()

interface RtEvent {
  kind: string
  subject?: string
  data: unknown
  at: string
}

const session = useSession()
const live = ref(true)
const connected = ref(false)
const stats = ref<Record<string, unknown>>({})
const eventCount = ref(0)
const feed = ref<{ key: number; kind: string; time: string; text: string }[]>([])
let es: EventSource | null = null
let feedSeq = 0

const connectedLive = computed(() => connected.value && live.value)

function connect() {
  if (es) return
  // EventSource cannot set Authorization headers; the token rides as
  // a query param on this read-only stream (short-lived 8h JWT).
  es = new EventSource(`/api/v1/ops/realtime/stream?access_token=${session.token}`)
  es.onopen = () => (connected.value = true)
  es.onerror = () => (connected.value = false)
  for (const kind of ['hello', 'stats', 'cdr', 'risk', 'admin_changed', 'recording', 'alertmanager']) {
    es.addEventListener(kind, (e) => {
      const msg = JSON.parse((e as MessageEvent).data) as RtEvent
      if (msg.kind === 'stats') {
        stats.value = (msg.data ?? {}) as Record<string, unknown>
        return
      }
      if (msg.kind === 'hello') {
        connected.value = true
        return
      }
      push(msg)
    })
  }
}

function disconnect() {
  es?.close()
  es = null
  connected.value = false
}

function push(msg: RtEvent) {
  eventCount.value++
  feed.value.unshift({
    key: feedSeq++,
    kind: msg.kind,
    time: new Date(msg.at || Date.now()).toLocaleTimeString('zh-CN', { hour12: false }),
    text: truncate(JSON.stringify(msg.data)),
  })
  if (feed.value.length > 200) feed.value.pop()
}

function truncate(s: string): string {
  return s.length > 160 ? s.slice(0, 160) + '…' : s
}

function kindColor(kind: string): string {
  return { cdr: 'arcoblue', risk: 'orangered', admin_changed: 'purple', recording: 'cyan', alertmanager: 'red' }[kind] ?? 'gray'
}

watch(live, (v) => (v ? connect() : disconnect()))
onMounted(connect)
onBeforeUnmount(disconnect)
</script>

<style scoped>
.stat { font-size: 26px; font-weight: 600; }
.stat.small { font-size: 18px; }
.feed { max-height: 360px; overflow: auto; display: flex; flex-direction: column; gap: 6px; }
.feed-row { display: flex; align-items: center; gap: 8px; }
.time { color: var(--color-text-3); font-size: 12px; min-width: 72px; }
.payload { font-size: 12px; word-break: break-all; }
</style>