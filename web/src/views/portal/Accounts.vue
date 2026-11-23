<template>
  <a-card title="子账户">
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-table v-if="rows.length" :data="rows" :pagination="false" row-key="id" size="medium">
        <template #columns>
          <a-table-column title="ID" data-index="id" :width="100" />
          <a-table-column title="名称" data-index="name" />
          <a-table-column title="余额/信用" :width="120">
            <template #cell="{ record }">{{ record.credit ?? '—' }}</template>
          </a-table-column>
        </template>
      </a-table>
      <a-empty v-else description="暂无子账户" />
    </a-spin>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { portal, errText } from '@/api/portal'

const rows = ref<Record<string, unknown>[]>([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const page = await portal.accounts()
    rows.value = page.items ?? []
  } catch (err) {
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>
