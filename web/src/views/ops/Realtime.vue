<template>
  <div class="rt gvos-stack">
    <div class="gvos-toolbar">
      <div>
        <div class="page-kicker">{{ t('menu.gOverview') }}</div>
        <h1 class="page-title">{{ t('menu.realtime') }}</h1>
      </div>
      <a-space>
        <span class="status-pill" :class="{ on: connected }">
          <i class="dot" />
          {{ connected ? t('realtime.connected') : t('realtime.disconnected') }}
        </span>
        <a-switch v-model="live" size="small" />
      </a-space>
    </div>

    <div class="gvos-kpi-grid">
      <div class="gvos-kpi">
        <div class="label">{{ t('dashboard.liveCalls') }}</div>
        <div class="value brand">{{ stats.live_calls ?? '—' }}</div>
      </div>
      <div class="gvos-kpi">
        <div class="label">{{ t('dashboard.cdrCount') }}</div>
        <div class="value">{{ stats.cdrs ?? '—' }}</div>
      </div>
      <div class="gvos-kpi">
        <div class="label">{{ t('dashboard.mode') }}</div>
        <div class="value sm">{{ stats.mode ?? '—' }}</div>
      </div>
      <div class="gvos-kpi">
        <div class="label">{{ t('realtime.eventStream') }}</div>
        <div class="value">{{ eventCount }}</div>
      </div>
    </div>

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
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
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

function connect() {
  if (es) return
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
  return (
    { cdr: 'arcoblue', risk: 'orangered', admin_changed: 'green', recording: 'cyan', alertmanager: 'red' }[kind] ??
    'gray'
  )
}

watch(live, (v) => (v ? connect() : disconnect()))
onMounted(connect)
onBeforeUnmount(disconnect)
</script>

<style scoped>
.page-kicker {
  font-size: 12px;
  color: var(--gvos-muted);
  margin-bottom: 4px;
}
.page-title {
  margin: 0;
  font-size: 22px;
  font-weight: 650;
  letter-spacing: -0.02em;
  color: var(--gvos-ink);
}
.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 30px;
  padding: 0 12px;
  border-radius: 999px;
  background: #f0f0ee;
  color: var(--gvos-muted);
  font-size: 12px;
}
.status-pill.on {
  background: var(--gvos-brand-soft);
  color: var(--gvos-brand);
}
.status-pill .dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: currentColor;
}
.feed {
  max-height: 420px;
  overflow: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.feed-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 12px;
  background: #f7faf8;
}
.time {
  color: var(--gvos-muted);
  font-size: 12px;
  min-width: 72px;
  padding-top: 2px;
}
.payload {
  font-size: 12px;
  word-break: break-all;
  color: var(--gvos-ink);
  line-height: 1.45;
}
</style>
