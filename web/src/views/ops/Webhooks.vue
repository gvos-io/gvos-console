<template>
  <a-card :title="t('menu.webhooks')">
    <a-tabs v-model:active-key="tab">
      <a-tab-pane key="subs" :title="t('webhooks.subsTab')">
        <div class="toolbar">
          <a-button v-if="can('ops.webhooks.write')" type="primary" @click="creating = true">
            {{ t('common.create') }}
          </a-button>
          <a-button @click="load">{{ t('common.refresh') }}</a-button>
        </div>
        <a-spin :loading="loading" style="width: 100%; display: block">
          <a-table v-if="hooks.length" :data="hooks" :pagination="false" row-key="id" size="medium">
            <template #columns>
              <a-table-column title="ID" data-index="id" :width="100" />
              <a-table-column title="URL" data-index="url" />
              <a-table-column :title="t('webhooks.events')" :width="200">
                <template #cell="{ record }">{{ (record.events ?? []).join(', ') }}</template>
              </a-table-column>
              <a-table-column title="操作" :width="90">
                <template #cell="{ record }">
                  <a-popconfirm
                    v-if="can('ops.webhooks.write')"
                    :content="t('webhooks.deleteConfirm')"
                    type="warning"
                    @ok="del(record.id)"
                  >
                    <a-button size="mini" status="danger" type="text">{{ t('common.delete') }}</a-button>
                  </a-popconfirm>
                </template>
              </a-table-column>
            </template>
          </a-table>
          <a-empty v-else :description="t('common.empty')" />
        </a-spin>
      </a-tab-pane>

      <a-tab-pane key="deliveries" :title="t('webhooks.deliveriesTab')">
        <a-result status="info" :title="t('webhooks.deliveriesGapTitle')">
          <template #subtitle>{{ t('webhooks.deliveriesGapBody') }}</template>
        </a-result>
      </a-tab-pane>
    </a-tabs>

    <a-modal v-model:visible="creating" :title="t('webhooks.createTitle')" @before-ok="create" unmount-on-close>
      <a-form :model="form" layout="vertical">
        <a-form-item label="URL" required>
          <a-input v-model="form.url" placeholder="https://hooks.example.com/gvos" />
          <template #extra>{{ t('webhooks.urlHint') }}</template>
        </a-form-item>
        <a-form-item :label="t('webhooks.events')" required>
          <a-select v-model="form.events" multiple :placeholder="t('webhooks.eventsPlaceholder')">
            <a-option value="gvos.cdr.completed">gvos.cdr.completed</a-option>
            <a-option value="gvos.call.teardown">gvos.call.teardown</a-option>
          </a-select>
        </a-form-item>
      </a-form>
      <a-alert v-if="secret" type="warning" style="margin-top: 8px">
        {{ t('webhooks.secretOnce') }}：<code>{{ secret }}</code>
      </a-alert>
    </a-modal>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'
import { useSession } from '@/store/session'

interface Hook {
  id: string
  url: string
  events?: string[]
}

const { t } = useI18n()
const session = useSession()

function can(permission: string): boolean {
  return session.can(permission)
}

const tab = ref('subs')
const hooks = ref<Hook[]>([])
const loading = ref(false)
const creating = ref(false)
const secret = ref('')
const form = reactive({ url: '', events: [] as string[] })

async function load() {
  loading.value = true
  try {
    const { data } = await http.get<{ items?: Hook[]; webhooks?: Hook[] }>('/ops/webhooks')
    hooks.value = data.items ?? data.webhooks ?? []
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
    Message.error(t('webhooks.needEvents'))
    return false
  }
  try {
    const { data } = await http.post<Hook & { secret?: string }>('/ops/webhooks', {
      url: form.url.trim(),
      events: form.events,
    })
    if (data.secret) secret.value = data.secret
    Message.success(t('dids.saved'))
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
    Message.success(t('common.delete'))
    await load()
  } catch (err) {
    Message.error(errText(err))
  }
}

onMounted(load)
</script>

<style scoped>
.toolbar {
  display: flex;
  gap: 12px;
  margin-bottom: 12px;
}
</style>
