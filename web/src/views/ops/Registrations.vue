<template>
  <a-card title="注册镜像（FR-REG-001，只读）">
    <div class="toolbar">
      <a-input-search v-model="keyword" placeholder="按用户过滤（前端）" style="width: 240px" search-button />
      <a-button @click="load">刷新</a-button>
    </div>
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-table v-if="filtered.length" :data="filtered" :pagination="false" row-key="aor" size="medium">
        <template #columns>
          <a-table-column title="AOR" data-index="aor" :width="280" />
          <a-table-column title="Contact" data-index="contact" />
          <a-table-column title="状态" :width="100">
            <template #cell="{ record }">
              <a-tag :color="record.expires && record.expires > 0 ? 'green' : 'gray'">
                {{ record.expires && record.expires > 0 ? '在线' : '过期' }}
              </a-tag>
            </template>
          </a-table-column>
        </template>
      </a-table>
      <a-empty v-else description="暂无注册" />
    </a-spin>
  </a-card>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { api, errText } from '@/api/ops'

const rows = ref<Record<string, unknown>[]>([])
const keyword = ref('')
const loading = ref(false)

const filtered = computed(() =>
  keyword.value
    ? rows.value.filter((r) => JSON.stringify(r).includes(keyword.value))
    : rows.value,
)

async function load() {
  loading.value = true
  try {
    const page = await api.registrations()
    rows.value = page.items ?? []
  } catch (err) {
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.toolbar { display: flex; gap: 12px; margin-bottom: 12px; }
</style>
