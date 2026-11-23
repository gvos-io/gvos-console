<template>
  <a-card title="费率表（FR-RATE-001/002）">
    <div class="toolbar">
      <a-button type="primary" @click="openEditor">编辑费率集</a-button>
      <span class="hint">PUT 为整组替换语义，提交前需确认</span>
    </div>
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-table v-if="rates.length" :data="rates" :pagination="false" row-key="prefix" size="medium">
        <template #columns>
          <a-table-column title="前缀" data-index="prefix" :width="140" />
          <a-table-column title="价格" :width="120">
            <template #cell="{ record }">{{ record.price }}</template>
          </a-table-column>
          <a-table-column title="初始时长(秒)" :width="130">
            <template #cell="{ record }">{{ record.init_dur ?? '—' }}</template>
          </a-table-column>
          <a-table-column title="计费步长(秒)" :width="130">
            <template #cell="{ record }">{{ record.step_dur ?? '—' }}</template>
          </a-table-column>
        </template>
      </a-table>
      <a-empty v-else description="暂无费率" />
    </a-spin>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { api, errText, type Rate } from '@/api/ops'
import { useRouter } from 'vue-router'

const router = useRouter()
const rates = ref<Rate[]>([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const page = await api.rates()
    rates.value = page.items ?? []
  } catch (err) {
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

function openEditor() {
  // Editing goes to the generic rate editor (replace semantics with
  // JSON diff confirm lives in RatesEditor view).
  router.push('/ops/rates-editor')
}

onMounted(load)
</script>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}
.hint {
  color: var(--color-text-3);
  font-size: 12px;
}
</style>
