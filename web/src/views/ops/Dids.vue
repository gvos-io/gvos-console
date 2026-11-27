<template>
  <PageShell
    title="DID 入局号码"
    :loading="loading"
    :empty="!loading && !rows.length"
    empty-text="暂无 DID"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <template #toolbar>
      <span class="meta">{{ t('dids.count', { n: rows.length }) }}</span>
      <a-alert type="info" banner style="flex: 1; min-width: 220px">
        {{ t('dids.hint') }}
      </a-alert>
    </template>
    <template #extra>
      <a-button @click="load">{{ t('common.refresh') }}</a-button>
      <a-button v-if="can('ops.dids.write')" type="primary" @click="openCreate">{{ t('common.create') }}</a-button>
    </template>

    <a-table v-if="rows.length" :data="rows" :pagination="false" row-key="id" size="medium">
      <template #columns>
        <a-table-column :title="t('dids.number')" data-index="did_number" :width="140" />
        <a-table-column :title="t('dids.account')" data-index="account_id" :width="120" />
        <a-table-column :title="t('dids.destType')" data-index="destination_type" :width="120" />
        <a-table-column :title="t('dids.destination')" data-index="destination" />
        <a-table-column title="状态" :width="90">
          <template #cell="{ record }">
            <a-tag :color="record.enabled ? 'green' : 'gray'">
              {{ record.enabled ? t('gateways.enabled') : t('gateways.disabled') }}
            </a-tag>
          </template>
        </a-table-column>
        <a-table-column title="操作" :width="160">
          <template #cell="{ record }">
            <a-space>
              <a-button
                v-if="can('ops.accounts.read') && record.account_id"
                size="mini"
                type="text"
                @click="router.push(`/ops/accounts/${record.account_id}`)"
              >
                {{ t('menu.accounts') }}
              </a-button>
              <a-popconfirm
                v-if="can('ops.dids.write')"
                :content="t('dids.deleteConfirm')"
                type="warning"
                @ok="del(record.did_number)"
              >
                <a-button size="mini" status="danger" type="text">{{ t('common.delete') }}</a-button>
              </a-popconfirm>
            </a-space>
          </template>
        </a-table-column>
      </template>
    </a-table>
  </PageShell>

  <a-modal v-model:visible="creating" :title="t('dids.createTitle')" :ok-loading="saving" @before-ok="create" unmount-on-close>
    <a-form :model="form" layout="vertical">
      <a-form-item :label="t('dids.number')" required>
        <a-input v-model="form.did_number" placeholder="E.164 / 号码" />
      </a-form-item>
      <a-form-item :label="t('dids.account')" required>
        <a-input v-model="form.account_id" :placeholder="t('dids.accountHint')" />
      </a-form-item>
      <a-form-item :label="t('dids.destType')" required>
        <a-select v-model="form.destination_type">
          <a-option value="user">user（注册用户）</a-option>
          <a-option value="external">external（外呼网关）</a-option>
          <a-option value="media_agent">media_agent（媒体坐席）</a-option>
        </a-select>
      </a-form-item>
      <a-form-item :label="t('dids.destination')" required>
        <a-input v-model="form.destination" :placeholder="t('dids.destHint')" />
      </a-form-item>
      <a-form-item :label="t('dids.enabled')">
        <a-switch v-model="form.enabled" />
      </a-form-item>
    </a-form>
  </a-modal>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'
import { useSession } from '@/store/session'
import PageShell from '@/components/PageShell.vue'

interface DidRow {
  id: string
  did_number: string
  account_id: string
  destination_type: string
  destination: string
  enabled: boolean
}

const { t } = useI18n()
const router = useRouter()
const session = useSession()

function can(permission: string): boolean {
  return session.can(permission)
}

const rows = ref<DidRow[]>([])
const loading = ref(false)
const errorText = ref('')
const creating = ref(false)
const saving = ref(false)
const form = reactive({
  did_number: '',
  account_id: '',
  destination_type: 'user',
  destination: '',
  enabled: true,
})

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const { data } = await http.get<{ dids?: DidRow[]; items?: DidRow[]; count?: number }>('/ops/dids')
    rows.value = data.dids ?? data.items ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errorText.value)
  } finally {
    loading.value = false
  }
}

function openCreate() {
  form.did_number = ''
  form.account_id = ''
  form.destination_type = 'user'
  form.destination = ''
  form.enabled = true
  creating.value = true
}

async function create() {
  if (!form.did_number.trim() || !form.account_id.trim() || !form.destination.trim()) {
    Message.warning(t('dids.required'))
    return false
  }
  saving.value = true
  try {
    await http.post('/ops/dids', {
      did_number: form.did_number.trim(),
      account_id: form.account_id.trim(),
      destination_type: form.destination_type,
      destination: form.destination.trim(),
      enabled: form.enabled,
    })
    Message.success(t('dids.saved'))
    await load()
    return true
  } catch (err) {
    Message.error(errText(err))
    return false
  } finally {
    saving.value = false
  }
}

async function del(number: string) {
  try {
    await http.delete(`/ops/dids/${encodeURIComponent(number)}`)
    Message.success(t('common.delete'))
    await load()
  } catch (err) {
    Message.error(errText(err))
  }
}

onMounted(load)
</script>

<style scoped>
.meta {
  color: var(--color-text-3);
  font-size: 13px;
  white-space: nowrap;
}
</style>
