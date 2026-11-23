<template>
  <a-card title="Webhook 管理（FR-WH-001）">
    <div class="toolbar">
      <a-button type="primary" @click="creating = true">新增 Webhook</a-button>
    </div>
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-table v-if="hooks.length" :data="hooks" :pagination="false" row-key="id" size="medium">
        <template #columns>
          <a-table-column title="ID" data-index="id" :width="100" />
          <a-table-column title="URL" data-index="url" />
          <a-table-column title="事件" :width="160">
            <template #cell="{ record }">{{ (record.events ?? []).join(', ') }}</template>
          </a-table-column>
          <a-table-column title="操作" :width="90">
            <template #cell="{ record }">
              <a-popconfirm content="确认删除？" type="warning" @ok="del(record.id)">
                <a-button size="mini" status="danger" type="text">删除</a-button>
              </a-popconfirm>
            </template>
          </a-table-column>
        </template>
      </a-table>
      <a-empty v-else description="暂无 Webhook" />
    </a-spin>

    <a-modal v-model:visible="creating" title="新增 Webhook" @before-ok="create" unmount-on-close>
      <a-form :model="form" layout="vertical">
        <a-form-item label="URL" required>
          <a-input v-model="form.url" placeholder="https://example.com/hook" />
        </a-form-item>
        <a-form-item label="订阅事件">
          <a-select v-model="form.events" multiple>
            <a-option value="cdr">cdr</a-option>
            <a-option value="low_balance">low_balance</a-option>
            <a-option value="risk_alert">risk_alert</a-option>
          </a-select>
        </a-form-item>
      </a-form>
      <a-alert v-if="secret" type="warning" style="margin-top: 8px">
        secret 仅展示一次：<code>{{ secret }}</code>
      </a-alert>
    </a-modal>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'

interface Hook {
  id: string
  url: string
  events?: string[]
}

const hooks = ref<Hook[]>([])
const loading = ref(false)
const creating = ref(false)
const secret = ref('')
const form = reactive({ url: '', events: [] as string[] })

async function load() {
  loading.value = true
  try {
    const { data } = await http.get<{ items: Hook[] }>('/ops/webhooks')
    hooks.value = data.items ?? []
  } catch (err) {
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

async function create() {
  if (!form.url.trim()) {
    Message.error('URL 必填')
    return false
  }
  try {
    const { data } = await http.post<Hook & { secret?: string }>('/ops/webhooks', {
      url: form.url.trim(),
      events: form.events,
    })
    if (data.secret) {
      secret.value = data.secret // one-time display per spec
    }
    Message.success('已创建')
    await load()
    return true
  } catch (err) {
    Message.error(errText(err))
    return false
  }
}

async function del(id: string) {
  try {
    await http.delete(`/ops/webhooks/${encodeURIComponent(id)}`)
    Message.success('已删除')
    await load()
  } catch (err) {
    Message.error(errText(err))
  }
}

onMounted(load)
</script>

<style scoped>
.toolbar { display: flex; gap: 12px; margin-bottom: 12px; }
</style>
