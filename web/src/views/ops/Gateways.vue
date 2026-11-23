<template>
  <a-card title="网关列表（FR-GW-001）">
    <div class="toolbar">
      <a-button type="primary" status="danger" @click="openEditor">整组替换</a-button>
      <span class="hint">替换前展示 diff；删除单条走行操作</span>
    </div>
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-table v-if="gws.length" :data="gws" :pagination="false" row-key="id" size="medium">
        <template #columns>
          <a-table-column title="ID" data-index="id" :width="120" />
          <a-table-column title="地址" data-index="addr" />
          <a-table-column title="优先级" data-index="priority" :width="90" />
          <a-table-column title="状态" :width="90">
            <template #cell="{ record }">
              <a-tag :color="record.enabled ? 'green' : 'gray'">{{ record.enabled ? '启用' : '停用' }}</a-tag>
            </template>
          </a-table-column>
          <a-table-column title="操作" :width="90">
            <template #cell="{ record }">
              <a-popconfirm content="确认删除该网关？" type="warning" @ok="del(record.id)">
                <a-button size="mini" status="danger" type="text">删除</a-button>
              </a-popconfirm>
            </template>
          </a-table-column>
        </template>
      </a-table>
      <a-empty v-else description="暂无网关" />
    </a-spin>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { api, errText, type Gateway } from '@/api/ops'
import { useRouter } from 'vue-router'

const router = useRouter()
const gws = ref<Gateway[]>([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const page = await api.gateways()
    gws.value = page.items ?? []
  } catch (err) {
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

async function del(id: string) {
  try {
    await api.deleteGateway(id)
    Message.success('已删除')
    await load()
  } catch (err) {
    Message.error(errText(err))
  }
}

function openEditor() {
  router.push('/ops/gateways-editor')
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
