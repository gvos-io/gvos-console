<template>
  <a-card title="我的 Webhook">
    <div class="toolbar">
      <a-button type="primary" @click="creating = true">新增</a-button>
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
          <a-input v-model="form.url" placeholder="https://hooks.example.com/gvos" />
          <template #extra>
            须 https 公网地址（禁止 http / localhost / 私网 IP）
          </template>
        </a-form-item>
        <a-form-item label="订阅事件" required>
          <a-select v-model="form.events" multiple placeholder="选择合同事件">
            <a-option value="gvos.cdr.completed">gvos.cdr.completed（话单完成）</a-option>
            <a-option value="gvos.call.teardown">gvos.call.teardown（拆线）</a-option>
          </a-select>
        </a-form-item>
      </a-form>
    </a-modal>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { portal, errText } from '@/api/portal'

const hooks = ref<{ id: string; url: string; events?: string[] }[]>([])
const loading = ref(false)
const creating = ref(false)
const form = reactive({ url: '', events: [] as string[] })

async function load() {
  loading.value = true
  try {
    const page = (await portal.webhooks()) as {
      items?: { id: string; url: string; events?: string[] }[]
      webhooks?: { id: string; url: string; events?: string[] }[]
    }
    hooks.value = page.items ?? page.webhooks ?? []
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
  if (!form.events.length) {
    Message.error('至少选择一个订阅事件')
    return false
  }
  try {
    await portal.createWebhook({ url: form.url.trim(), events: form.events })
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
    await portal.deleteWebhook(id)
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
