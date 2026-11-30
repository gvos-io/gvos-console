<template>
  <div class="hub gvos-stack">
    <div class="hub-nav gvos-toolbar">
      <a-button type="text" @click="router.push('/ops/accounts')">{{ t('accountHub.backList') }}</a-button>
      <a-space>
        <a-button size="small" @click="load">{{ t('common.refresh') }}</a-button>
        <a-button
          v-if="can('ops.accounts.topup')"
          type="primary"
          :disabled="!account"
          @click="topupOpen = true"
        >
          {{ t('accounts.topup') }}
        </a-button>
        <a-button
          v-if="can('ops.accounts.topup')"
          type="outline"
          :disabled="!account"
          @click="approvalOpen = true"
        >
          {{ t('approvals.submitApproval') }}
        </a-button>
        <a-button
          v-if="can('ops.accounts.write')"
          type="text"
          @click="router.push({ path: '/ops/approvals', query: { tab: 'tickets', account_id: id } })"
        >
          {{ t('approvals.ticketShort') }}
        </a-button>
        <a-button
          v-if="can('ops.cdr.read')"
          type="outline"
          @click="router.push({ path: '/ops/cdrs', query: { account_id: id } })"
        >
          {{ t('accountHub.allCdrs') }}
        </a-button>
      </a-space>
    </div>

    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-alert v-if="loadError" type="error" :title="loadError" style="margin-bottom: 12px" />

      <template v-if="account">
        <div class="gvos-kpi-grid">
          <div class="gvos-kpi">
            <div class="label">{{ t('accounts.credit') }}</div>
            <div class="value brand">{{ account.credit ?? '—' }}</div>
          </div>
          <div class="gvos-kpi">
            <div class="label">{{ t('accounts.type') }}</div>
            <div class="value sm">{{ account.postpaid ? t('accounts.postpaid') : t('accounts.prepaid') }}</div>
          </div>
          <div class="gvos-kpi">
            <div class="label">{{ t('accounts.rateGroup') }}</div>
            <div class="value sm">{{ account.rate_group ?? '—' }}</div>
          </div>
          <div class="gvos-kpi">
            <div class="label">{{ t('accountHub.recentCdrs') }}</div>
            <div class="value">{{ cdrs.length }}</div>
          </div>
        </div>

        <a-card :title="t('accountHub.profile')">
          <a-descriptions :column="{ xs: 1, sm: 2, md: 3 }" bordered size="medium">
            <a-descriptions-item label="账户 ID">{{ account.id }}</a-descriptions-item>
            <a-descriptions-item label="名称">{{ account.name }}</a-descriptions-item>
            <a-descriptions-item v-if="account.username" label="用户名">{{ account.username }}</a-descriptions-item>
            <a-descriptions-item v-if="account.parent_id" label="父账户">{{ account.parent_id }}</a-descriptions-item>
            <a-descriptions-item v-if="account.status" label="状态">{{ account.status }}</a-descriptions-item>
          </a-descriptions>
        </a-card>

        <a-card>
          <a-tabs v-model:active-key="tab" type="rounded">
            <a-tab-pane key="cdrs" :title="t('accountHub.recentCdrs')">
              <a-alert v-if="cdrsError" type="warning" style="margin-bottom: 8px">
                {{ t('accountHub.cdrsUnavailable') }}：{{ cdrsError }}
              </a-alert>
              <a-table v-else-if="cdrs.length" :data="cdrs" :pagination="false" row-key="call_id" size="small">
                <template #columns>
                  <a-table-column title="Call ID" data-index="call_id" :width="180" />
                  <a-table-column :title="t('cdr.dest')" data-index="dest" :width="130" />
                  <a-table-column :title="t('cdr.duration')" :width="90">
                    <template #cell="{ record }">{{ record.duration ?? '—' }}</template>
                  </a-table-column>
                  <a-table-column :title="t('cdr.cost')" :width="90">
                    <template #cell="{ record }">{{ record.cost ?? '—' }}</template>
                  </a-table-column>
                  <a-table-column title="操作" :width="100">
                    <template #cell="{ record }">
                      <a-button
                        v-if="can('ops.recording.read') && record.call_id"
                        size="mini"
                        type="text"
                        @click="goRecording(String(record.call_id))"
                      >
                        {{ t('menu.recording') }}
                      </a-button>
                    </template>
                  </a-table-column>
                </template>
              </a-table>
              <a-empty v-else :description="t('common.empty')" />
            </a-tab-pane>

            <a-tab-pane key="usage" :title="t('accountHub.packageUsage')">
              <a-alert v-if="packageError" type="warning" style="margin-bottom: 8px">
                {{ t('accountHub.usageUnavailable') }}：{{ packageError }}
              </a-alert>
              <template v-else-if="packageRows.length">
                <a-table :data="packageRows" :pagination="false" row-key="_i" size="small">
                  <template #columns>
                    <a-table-column
                      v-for="col in packageCols"
                      :key="col"
                      :title="col"
                      :data-index="col"
                    />
                  </template>
                </a-table>
              </template>
              <pre v-else-if="packageRaw" class="pkg-raw">{{ packageRaw }}</pre>
              <a-empty v-else :description="t('accountHub.noUsage')" />
            </a-tab-pane>

            <a-tab-pane key="notes" :title="t('approvals.notesTab')">
              <div class="note-form">
                <a-textarea v-model="noteBody" :auto-size="{ minRows: 2, maxRows: 6 }" :placeholder="t('approvals.notePlaceholder')" />
                <a-button
                  v-if="can('ops.accounts.write')"
                  type="primary"
                  :loading="noteSaving"
                  style="margin-top: 8px"
                  @click="addNote"
                >
                  {{ t('approvals.addNote') }}
                </a-button>
              </div>
              <a-spin :loading="notesLoading" style="width: 100%; display: block; margin-top: 12px">
                <a-list v-if="notes.length" :bordered="false">
                  <a-list-item v-for="n in notes" :key="String(n.id)">
                    <a-list-item-meta :title="fmtNoteTime(n.created_at)" :description="String(n.body ?? '')" />
                  </a-list-item>
                </a-list>
                <a-empty v-else :description="t('approvals.noNotes')" />
              </a-spin>
            </a-tab-pane>
          </a-tabs>
        </a-card>
      </template>
    </a-spin>

    <a-drawer :visible="topupOpen" :width="380" unmount-on-close @cancel="topupOpen = false">
      <template #title>{{ t('accounts.topupTitle', { id }) }}</template>
      <a-form :model="topupForm" layout="vertical">
        <a-form-item :label="t('accounts.delta')" required>
          <a-input-number v-model="topupForm.delta" :precision="2" />
        </a-form-item>
        <a-form-item :label="t('accounts.reason')">
          <a-input v-model="topupForm.reason" :placeholder="t('accounts.reasonPlaceholder')" />
        </a-form-item>
        <a-button type="primary" long :loading="submitting" @click="submitTopup">{{ t('common.submit') }}</a-button>
      </a-form>
    </a-drawer>

    <a-drawer :visible="approvalOpen" :width="380" unmount-on-close @cancel="approvalOpen = false">
      <template #title>{{ t('approvals.approvalDrawer') }}</template>
      <a-form :model="topupForm" layout="vertical">
        <a-form-item :label="t('accounts.delta')" required>
          <a-input-number v-model="topupForm.delta" :precision="2" />
        </a-form-item>
        <a-form-item :label="t('accounts.reason')">
          <a-input v-model="topupForm.reason" />
        </a-form-item>
        <a-button type="primary" long :loading="submitting" @click="submitApproval">{{ t('approvals.submitApproval') }}</a-button>
      </a-form>
    </a-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Message, Modal } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'
import { api as opsApi } from '@/api/ops'
import { useSession } from '@/store/session'
import { v4 as uuidv4 } from 'uuid'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const session = useSession()

const id = computed(() => String(route.params.id))

function can(permission: string): boolean {
  return session.can(permission)
}

const account = ref<Record<string, unknown> | null>(null)
const cdrs = ref<Record<string, unknown>[]>([])
const cdrsError = ref('')
const packageError = ref('')
const packageUsage = ref<unknown>(null)
const loading = ref(false)
const loadError = ref('')
const tab = ref('cdrs')
const topupOpen = ref(false)
const approvalOpen = ref(false)
const submitting = ref(false)
const topupForm = ref({ delta: 0, reason: '' })
const idemKey = ref(uuidv4())
const notes = ref<Record<string, unknown>[]>([])
const notesLoading = ref(false)
const noteBody = ref('')
const noteSaving = ref(false)

const packageRows = computed(() => {
  const u = packageUsage.value
  if (!u || typeof u !== 'object') return [] as Record<string, unknown>[]
  const obj = u as Record<string, unknown>
  const items = obj.items ?? obj.usage ?? obj.data
  if (Array.isArray(items)) {
    return items.map((row, i) =>
      typeof row === 'object' && row
        ? { ...(row as Record<string, unknown>), _i: i }
        : { value: row, _i: i },
    )
  }
  return []
})

const packageCols = computed(() => {
  const keys = new Set<string>()
  for (const row of packageRows.value) {
    Object.keys(row).forEach((k) => {
      if (k !== '_i') keys.add(k)
    })
  }
  return [...keys]
})

const packageRaw = computed(() => {
  if (packageRows.value.length || !packageUsage.value) return ''
  try {
    return JSON.stringify(packageUsage.value, null, 2)
  } catch {
    return String(packageUsage.value)
  }
})

function goRecording(callId: string) {
  router.push({ path: '/ops/recording', query: { call_id: callId } })
}

async function loadNotes() {
  notesLoading.value = true
  try {
    const { data } = await http.get<{ items: Record<string, unknown>[] }>(
      `/ops/accounts/${encodeURIComponent(id.value)}/notes`,
    )
    notes.value = data.items ?? []
  } catch {
    notes.value = []
  } finally {
    notesLoading.value = false
  }
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const { data } = await http.get<{
      account: Record<string, unknown>
      cdrs: { items?: Record<string, unknown>[] } | null
      package_usage: unknown
      cdrs_error: string
      package_error: string
    }>(`/ops/accounts/${encodeURIComponent(id.value)}/detail`)
    account.value = data.account
    cdrs.value = data.cdrs?.items ?? []
    cdrsError.value = data.cdrs_error || ''
    packageError.value = data.package_error || ''
    packageUsage.value = data.package_usage
    await loadNotes()
  } catch (err) {
    loadError.value = errText(err)
    account.value = null
    Message.error(loadError.value)
  } finally {
    loading.value = false
  }
}

async function addNote() {
  if (!noteBody.value.trim()) {
    Message.warning(t('approvals.needNote'))
    return
  }
  noteSaving.value = true
  try {
    await http.post(`/ops/accounts/${encodeURIComponent(id.value)}/notes`, { body: noteBody.value.trim() })
    noteBody.value = ''
    Message.success(t('approvals.noteAdded'))
    await loadNotes()
  } catch (err) {
    Message.error(errText(err))
  } finally {
    noteSaving.value = false
  }
}

function fmtNoteTime(v: unknown): string {
  if (!v) return '—'
  return new Date(String(v)).toLocaleString('zh-CN', { hour12: false })
}

async function submitApproval() {
  const { delta, reason } = topupForm.value
  if (!delta) {
    Message.warning(t('accounts.nonzero'))
    return
  }
  submitting.value = true
  try {
    await http.post('/ops/approvals', {
      kind: 'topup',
      account_id: id.value,
      delta,
      reason,
    })
    Message.success(t('approvals.approvalSubmitted'))
    approvalOpen.value = false
    router.push({ path: '/ops/approvals', query: { tab: 'approvals' } })
  } catch (err) {
    Message.error(errText(err))
  } finally {
    submitting.value = false
  }
}

function submitTopup() {
  const { delta, reason } = topupForm.value
  if (!delta) {
    Message.warning(t('accounts.nonzero'))
    return
  }
  Modal.confirm({
    title: t('accounts.confirmTopup'),
    content: `账户 ${id.value}，delta = ${delta}（${delta > 0 ? '充值' : '扣减'}）${reason ? `，备注：${reason}` : ''}`,
    okText: '确认执行',
    cancelText: t('common.cancel'),
    onOk: async () => {
      submitting.value = true
      try {
        await opsApi.topup(id.value, delta, reason, idemKey.value)
        Message.success('已提交')
        topupOpen.value = false
        idemKey.value = uuidv4()
        await load()
      } catch (err) {
        Message.error(errText(err))
      } finally {
        submitting.value = false
      }
    },
  })
}

watch(id, () => load())
onMounted(load)
</script>

<style scoped>
.pkg-raw {
  margin: 0;
  padding: 14px 16px;
  background: #f7faf8;
  border: 1px solid var(--gvos-line);
  border-radius: 12px;
  font-size: 12px;
  overflow: auto;
  max-height: 360px;
}
.note-form {
  max-width: 560px;
}
</style>
