<template>
  <a-card title="概览">
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-grid :cols="3" :col-gap="16" :row-gap="16">
        <a-grid-item>
          <a-card title="我的租户">
            <div class="stat">{{ me?.name || '—' }}</div>
          </a-card>
        </a-grid-item>
        <a-grid-item>
          <a-card title="余额">
            <div class="stat">{{ me?.credit ?? '—' }}</div>
          </a-card>
        </a-grid-item>
        <a-grid-item>
          <a-card title="累计通话">
            <div class="stat">{{ stats?.calls ?? '—' }}</div>
          </a-card>
        </a-grid-item>
      </a-grid>
    </a-spin>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { portal, errText } from '@/api/portal'

const me = ref<{ tenant_id: string; name: string; credit: number } | null>(null)
const stats = ref<{ calls: number; cost: number } | null>(null)
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    ;[me.value, stats.value] = await Promise.all([portal.me(), portal.stats()])
  } catch (err) {
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.stat {
  font-size: 26px;
  font-weight: 600;
}
</style>
