<template>
  <div>
    <!-- FR-DASH-001: cards reflect core /v1/stats fields as-is; the
         unavailable state renders instead of a blank page when core
         is down. No config changes live on this page. -->
    <a-spin :loading="loading" style="width: 100%; display: block">
      <template v-if="errorText">
        <a-result status="warning" title="gvos-core 不可用" :subtitle="errorText">
          <template #extra>
            <a-button type="primary" @click="reload">重试</a-button>
          </template>
        </a-result>
      </template>
      <a-grid v-else :cols="4" :col-gap="16" :row-gap="16">
        <a-grid-item>
          <a-card title="当前通话">
            <div class="stat">{{ stat('live_calls', '—') }}</div>
          </a-card>
        </a-grid-item>
        <a-grid-item>
          <a-card title="话单数">
            <div class="stat">{{ stat('cdrs', '—') }}</div>
          </a-card>
        </a-grid-item>
        <a-grid-item>
          <a-card title="运行时长">
            <div class="stat">{{ uptime }}</div>
          </a-card>
        </a-grid-item>
        <a-grid-item>
          <a-card title="运行模式">
            <div class="stat">{{ stat('mode', '—') }}</div>
          </a-card>
        </a-grid-item>
      </a-grid>
    </a-spin>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { dashboardStats, errText } from '@/api/client'

const stats = ref<Record<string, unknown> | null>(null)
const loading = ref(false)
const errorText = ref('')

const uptime = computed(() => {
  const seconds = Number(stats.value?.uptime_s)
  if (!Number.isFinite(seconds)) return '—'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  return h > 0 ? `${h} 时 ${m} 分` : `${m} 分`
})

function stat(key: string, fallback: string): string {
  const v = stats.value?.[key]
  return v === undefined || v === null ? fallback : String(v)
}

async function reload() {
  loading.value = true
  errorText.value = ''
  try {
    stats.value = await dashboardStats()
  } catch (err) {
    errorText.value = errText(err)
    stats.value = null
  } finally {
    loading.value = false
  }
}

onMounted(reload)
</script>

<style scoped>
.stat {
  font-size: 28px;
  font-weight: 600;
  color: var(--color-text-1);
}
</style>
