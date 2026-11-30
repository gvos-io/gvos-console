<template>
  <PageShell
    :title="t('menu.approvals')"
    :loading="loading"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <a-tabs v-model:active-key="tab" type="rounded" @change="onTabChange">
      <a-tab-pane key="approvals" :title="t('approvals.topupTab')">
        <div class="toolbar">
          <a-select v-model="status" style="width: 140px" @change="loadApprovals">
            <a-option value="pending">pending</a-option>
            <a-option value="approved">approved</a-option>
            <a-option value="rejected">rejected</a-option>
            <a-option value="">{{ t('approvals.all') }}</a-option>
          </a-select>
          <span class="spacer" />
          <a-button @click="loadApprovals">{{ t('common.refresh') }}</a-button>
          <a-button type="primary" @click="showCreate = true">{{ t('approvals.createApproval') }}</a-button>
        </div>
        <a-table :data="approvals" :pagination="false" row-key="id" size="medium">
          <template #columns>
            <a-table-column title="ID" data-index="id" :width="120" />
            <a-table-column :title="t('common.account')" data-index="resource_id" :width="100">
              <template #cell="{ record }">
                <router-link
                  v-if="record.resource_id"
                  :to="`/ops/accounts/${encodeURIComponent(String(record.resource_id))}`"
                >
                  {{ record.resource_id }}
                </router-link>
                <span v-else>—</span>
              </template>
            </a-table-column>
            <a-table-column :title="t('common.status')" data-index="status" :width="100">
              <template #cell="{ record }">
                <a-tag :color="approvalColor(String(record.status))">{{ record.status }}</a-tag>
              </template>
            </a-table-column>
            <a-table-column :title="t('approvals.payload')">
              <template #cell="{ record }">{{ JSON.stringify(record.payload) }}</template>
            </a-table-column>
            <a-table-column :title="t('common.actions')" :width="160">
              <template #cell="{ record }">
                <a-space v-if="record.status === 'pending'">
                  <a-button size="mini" type="text" @click="decide(String(record.id), 'approved')">{{ t('approvals.approve') }}</a-button>
                  <a-button size="mini" type="text" status="danger" @click="decide(String(record.id), 'rejected')">{{ t('approvals.reject') }}</a-button>
                </a-space>
              </template>
            </a-table-column>
          </template>
        </a-table>
      </a-tab-pane>
      <a-tab-pane key="tickets" :title="t('approvals.ticketsTab')">
        <div class="toolbar">
          <a-select v-model="ticketStatus" style="width: 140px" allow-clear :placeholder="t('common.status')" @change="loadTickets">
            <a-option value="open">open</a-option>
            <a-option value="in_progress">in_progress</a-option>
            <a-option value="done">done</a-option>
            <a-option value="closed">closed</a-option>
          </a-select>
          <a-input
            v-model="ticketAccountFilter"
            style="width: 160px"
            allow-clear
            :placeholder="t('approvals.accountId')"
            @press-enter="loadTickets"
            @clear="loadTickets"
          />
          <span class="spacer" />
          <a-button @click="loadTickets">{{ t('common.refresh') }}</a-button>
          <a-button type="primary" @click="showTicket = true">{{ t('approvals.createTicket') }}</a-button>
        </div>
        <a-table :data="tickets" :pagination="false" row-key="id" size="medium">
          <template #columns>
            <a-table-column :title="t('common.title')" data-index="title" />
            <a-table-column title="状态" data-index="status" :width="120">
              <template #cell="{ record }">
                <a-tag :color="ticketColor(String(record.status))">{{ record.status }}</a-tag>
              </template>
            </a-table-column>
            <a-table-column :title="t('common.account')" data-index="account_id" :width="120">
              <template #cell="{ record }">
                <router-link
                  v-if="record.account_id"
                  :to="`/ops/accounts/${encodeURIComponent(String(record.account_id))}`"
                >
                  {{ record.account_id }}
                </router-link>
                <span v-else>—</span>
              </template>
            </a-table-column>
            <a-table-column :title="t('common.updated')" :width="160">
              <template #cell="{ record }">{{ fmtTime(record.updated_at) }}</template>
            </a-table-column>
            <a-table-column :title="t('approvals.transition')" :width="280">
              <template #cell="{ record }">
                <a-space wrap>
                  <a-button
                    v-for="next in nextTicketStatuses(String(record.status))"
                    :key="next"
                    size="mini"
                    type="outline"
                    :status="next === 'closed' ? 'danger' : undefined"
                    @click="setTicketStatus(String(record.id), next)"
                  >
                    {{ ticketActionLabel(String(record.status), next) }}
                  </a-button>
                </a-space>
              </template>
            </a-table-column>
          </template>
        </a-table>
      </a-tab-pane>
    </a-tabs>

    <a-modal v-model:visible="showCreate" :title="t('approvals.createTopupTitle')" @before-ok="createApproval" unmount-on-close>
      <a-form :model="form" layout="vertical">
        <a-form-item :label="t('approvals.accountId')" required>
          <a-input v-model="form.account_id" />
        </a-form-item>
        <a-form-item :label="t('approvals.delta')" required>
          <a-input-number v-model="form.delta" :step="1" style="width: 100%" />
        </a-form-item>
        <a-form-item :label="t('approvals.reason')">
          <a-input v-model="form.reason" />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:visible="showTicket" :title="t('approvals.createTicketTitle')" @before-ok="createTicket" unmount-on-close>
      <a-form :model="ticket" layout="vertical">
        <a-form-item :label="t('common.title')" required>
          <a-input v-model="ticket.title" />
        </a-form-item>
        <a-form-item :label="t('approvals.ticketBody')">
          <a-textarea v-model="ticket.body" />
        </a-form-item>
        <a-form-item :label="t('approvals.linkedAccount')">
          <a-input v-model="ticket.account_id" />
        </a-form-item>
      </a-form>
    </a-modal>
  </PageShell>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'
import PageShell from '@/components/PageShell.vue'

/** open → in_progress → done → closed；允许退回与 reopen */
const TICKET_TRANSITIONS: Record<string, string[]> = {
  open: ['in_progress', 'closed'],
  in_progress: ['done', 'open', 'closed'],
  done: ['closed', 'in_progress'],
  closed: ['open'],
}

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const tab = ref(String(route.query.tab || 'approvals'))
const loading = ref(false)
const errorText = ref('')
const status = ref('pending')
const approvals = ref<Record<string, unknown>[]>([])
const tickets = ref<Record<string, unknown>[]>([])
const ticketStatus = ref<string | undefined>(undefined)
const ticketAccountFilter = ref(String(route.query.account_id || ''))
const showCreate = ref(false)
const showTicket = ref(false)
const form = reactive({ account_id: '', delta: 10, reason: '' })
const ticket = reactive({ title: '', body: '', account_id: '' })

function nextTicketStatuses(cur: string): string[] {
  return TICKET_TRANSITIONS[cur] ?? []
}

function ticketActionLabel(from: string, to: string): string {
  if (from === 'closed' && to === 'open') return t('approvals.reopen')
  if (to === 'in_progress') return t('approvals.start')
  if (to === 'done') return t('approvals.markDone')
  if (to === 'closed') return t('approvals.close')
  if (to === 'open') return t('approvals.backOpen')
  return to
}

function approvalColor(s: string): string {
  if (s === 'pending') return 'orangered'
  if (s === 'approved') return 'green'
  if (s === 'rejected') return 'red'
  return 'gray'
}

function ticketColor(s: string): string {
  if (s === 'open') return 'blue'
  if (s === 'in_progress') return 'orangered'
  if (s === 'done') return 'green'
  if (s === 'closed') return 'gray'
  return 'gray'
}

function fmtTime(v: unknown): string {
  if (!v) return '—'
  return new Date(String(v)).toLocaleString('zh-CN', { hour12: false })
}

async function loadApprovals() {
  loading.value = true
  errorText.value = ''
  try {
    const { data } = await http.get<{ items: Record<string, unknown>[] }>('/ops/approvals', {
      params: { status: status.value || undefined },
    })
    approvals.value = data.items ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

async function loadTickets() {
  try {
    const { data } = await http.get<{ items: Record<string, unknown>[] }>('/ops/tickets', {
      params: {
        status: ticketStatus.value || undefined,
        account_id: ticketAccountFilter.value.trim() || undefined,
      },
    })
    tickets.value = data.items ?? []
  } catch (err) {
    Message.error(errText(err))
  }
}

async function createApproval() {
  if (!form.account_id || !form.delta) {
    Message.error(t('approvals.needAccountDelta'))
    return false
  }
  try {
    await http.post('/ops/approvals', { kind: 'topup', ...form })
    Message.success(t('approvals.submitted'))
    await loadApprovals()
    return true
  } catch (err) {
    Message.error(errText(err))
    return false
  }
}

async function decide(id: string, decision: string) {
  try {
    await http.post(`/ops/approvals/${id}/decide`, { decision })
    Message.success(decision)
    await loadApprovals()
  } catch (err) {
    Message.error(errText(err))
  }
}

async function createTicket() {
  if (!ticket.title.trim()) {
    Message.error(t('approvals.needTitle'))
    return false
  }
  try {
    await http.post('/ops/tickets', { ...ticket })
    Message.success(t('approvals.created'))
    await loadTickets()
    return true
  } catch (err) {
    Message.error(errText(err))
    return false
  }
}

async function setTicketStatus(id: string, next: string) {
  try {
    await http.put(`/ops/tickets/${id}`, { status: next })
    Message.success(t('approvals.updatedTo', { status: next }))
    await loadTickets()
  } catch (err) {
    Message.error(errText(err))
  }
}

function onTabChange(key: string | number) {
  router.replace({
    query: {
      ...route.query,
      tab: String(key),
      account_id: key === 'tickets' && ticketAccountFilter.value ? ticketAccountFilter.value : undefined,
    },
  })
}

watch(ticketAccountFilter, (v) => {
  if (tab.value !== 'tickets') return
  router.replace({
    query: {
      ...route.query,
      tab: 'tickets',
      account_id: v.trim() || undefined,
    },
  })
})

onMounted(() => {
  if (route.query.account_id) {
    tab.value = 'tickets'
    ticket.account_id = String(route.query.account_id)
  }
  loadApprovals()
  loadTickets()
})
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
:deep(a) { color: var(--gvos-brand); text-decoration: none; }
:deep(a:hover) { text-decoration: underline; }
</style>
