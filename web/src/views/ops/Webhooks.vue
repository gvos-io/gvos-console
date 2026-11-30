<template>
  <div>
    <PageShell :title="t('menu.webhooks')" :subtitle="t('webhooks.urlHint')" :loading="false">
      <a-tabs v-model:active-key="tab" type="rounded">
        <a-tab-pane key="subs" :title="t('webhooks.subsTab')">
          <div class="toolbar">
            <span class="spacer" />
            <a-button @click="load">{{ t('common.refresh') }}</a-button>
            <a-button v-if="can('ops.webhooks.write')" type="primary" @click="creating = true">
              {{ t('common.create') }}
            </a-button>
          </div>
          <a-spin :loading="loading" style="width: 100%; display: block">
            <a-table v-if="hooks.length" :data="hooks" :pagination="false" row-key="id" size="medium">
              <template #columns>
                <a-table-column title="ID" data-index="id" :width="120" />
                <a-table-column title="URL" data-index="url" />
                <a-table-column :title="t('webhooks.events')" :width="200">
                  <template #cell="{ record }">{{ (record.events ?? []).join(', ') }}</template>
                </a-table-column>
                <a-table-column title="操作" :width="180">
                  <template #cell="{ record }">
                    <a-space>
                      <a-button size="mini" type="text" @click="openDeliveries(record.id)">
                        {{ t('webhooks.deliveriesTab') }}
                      </a-button>
                      <a-popconfirm
                        v-if="can('ops.webhooks.write')"
                        :content="t('webhooks.deleteConfirm')"
                        type="warning"
                        @ok="del(record.id)"
                      >
                        <a-button size="mini" status="danger" type="text">{{ t('common.delete') }}</a-button>
                      </a-popconfirm>
                    </a-space>
                  </template>
                </a-table-column>
              </template>
            </a-table>
            <a-empty v-else :description="t('common.empty')" />
          </a-spin>
        </a-tab-pane>

        <a-tab-pane key="deliveries" :title="t('webhooks.deliveriesTab')">
          <div class="toolbar">
            <a-input v-model="deliverySubId" placeholder="subscription id" style="width: 240px" allow-clear />
            <a-button type="primary" @click="loadDeliveries">{{ t('common.search') }}</a-button>
            <span class="spacer" />
            <a-button @click="loadDeliveries">{{ t('common.refresh') }}</a-button>
          </div>
          <a-spin :loading="delivLoading" style="width: 100%; display: block">
            <a-table v-if="deliveries.length" :data="deliveries" :pagination="false" row-key="id" size="medium">
              <template #columns>
                <a-table-column title="ID" data-index="id" :width="80" />
                <a-table-column title="Sub" data-index="sub_id" :width="120" />
                <a-table-column title="Subject" data-index="subject" :width="160" />
                <a-table-column title="Status" data-index="status" :width="100" />
                <a-table-column title="Attempts" data-index="attempts" :width="90" />
                <a-table-column title="Error" data-index="last_error" />
                <a-table-column title="At" data-index="created_at" :width="170" />
                <a-table-column title="操作" :width="100">
                  <template #cell="{ record }">
                    <a-button
                      v-if="can('ops.webhooks.write')"
                      size="mini"
                      type="text"
                      :loading="replaying === record.id"
                      @click="replay(record.id)"
                    >
                      {{ t('webhooks.replay') }}
                    </a-button>
                  </template>
                </a-table-column>
              </template>
            </a-table>
            <a-empty v-else :description="t('webhooks.noDeliveries')" />
          </a-spin>
        </a-tab-pane>
      </a-tabs>
    </PageShell>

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
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'
import { useSession } from '@/store/session'
import PageShell from '@/components/PageShell.vue'

interface Hook {
  id: string
  url: string
  events?: string[]
}

interface Delivery {
  id: number
  sub_id?: string
  subject?: string
  status?: string
  attempts?: number
  last_error?: string
  created_at?: string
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

const deliveries = ref<Delivery[]>([])
const delivLoading = ref(false)
const deliverySubId = ref('')
const replaying = ref<number | null>(null)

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

function openDeliveries(subId: string) {
  deliverySubId.value = subId
  tab.value = 'deliveries'
  loadDeliveries()
}

async function loadDeliveries() {
  if (!deliverySubId.value.trim()) {
    Message.warning(t('webhooks.needSub'))
    return
  }
  delivLoading.value = true
  try {
    const { data } = await http.get<{ items?: Delivery[]; deliveries?: Delivery[] }>(
      `/ops/webhooks/${encodeURIComponent(deliverySubId.value.trim())}/deliveries`,
      { params: { limit: 50 } },
    )
    deliveries.value = data.items ?? data.deliveries ?? []
  } catch (err) {
    Message.error(errText(err))
    deliveries.value = []
  } finally {
    delivLoading.value = false
  }
}

async function replay(id: number) {
  replaying.value = id
  try {
    await http.post(`/ops/webhooks/deliveries/${id}/replay`)
    Message.success(t('webhooks.replayOk'))
    await loadDeliveries()
  } catch (err) {
    Message.error(errText(err))
  } finally {
    replaying.value = null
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
  gap: 10px;
  margin: 4px 0 16px;
  flex-wrap: wrap;
  align-items: center;
}
.spacer { flex: 1; min-width: 8px; }
:deep(.arco-tabs-content) { padding-top: 8px; }
</style>
