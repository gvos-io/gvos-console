<template>
  <a-card title="系统信息（FR-SYS-001）">
    <a-descriptions :column="1" bordered size="large">
      <a-descriptions-item label="console 版本">{{ info.console_version || '—' }}</a-descriptions-item>
      <a-descriptions-item label="core 地址">{{ info.core_base_url || '—' }}</a-descriptions-item>
      <a-descriptions-item label="core 健康">
        <a-tag :color="info.core_health === 'ok' ? 'green' : 'red'">
          {{ info.core_health === 'ok' ? '正常' : '不可达' }}
        </a-tag>
      </a-descriptions-item>
    </a-descriptions>
    <div class="actions">
      <a-button @click="load">刷新</a-button>
    </div>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { api, errText } from '@/api/ops'

const info = ref<Record<string, string>>({})

async function load() {
  try {
    info.value = await api.systemInfo()
  } catch (err) {
    Message.error(errText(err))
  }
}

onMounted(load)
</script>

<style scoped>
.actions { margin-top: 12px; }
</style>
