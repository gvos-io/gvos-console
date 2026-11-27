<template>
  <PageShell
    title="审批 / 工单"
    :loading="loading"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <a-tabs v-model:active-key="tab" @change="onTabChange">
      <a-tab-pane key="approvals" title="充值审批">
        <div class="toolbar">
          <a-select v-model="status" style="width: 140px" @change="loadApprovals">
            <a-option value="pending">pending</a-option>
            <a-option value="approved">approved</a-option>
            <a-option value="rejected">rejected</a-option>
            <a-option value="">全部</a-option>
          </a-select>
          <a-button type="primary" @click="showCreate = true">发起审批</a-button>
          <a-button @click="loadApprovals">刷新</a-button>
        </div>
        <a-table :data="approvals" :pagination="false" row-key="id" size="medium">
          <template #columns>
            <a-table-column title="ID" data-index="id" :width="120" />
            <a-table-column title="账户" data-index="resource_id" :width="100">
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
            <a-table-column title="状态" data-index="status" :width="100">
              <template #cell="{ record }">
                <a-tag :color="approvalColor(String(record.status))">{{ record.status }}</a-tag>
              </template>
            </a-table-column>
            <a-table-column title="Payload">
              <template #cell="{ record }">{{ JSON.stringify(record.payload) }}</template>
            </a-table-column>
            <a-table-column title="操作" :width="160">
              <template #cell="{ record }">
                <a-space v-if="record.status === 'pending'">
                  <a-button size="mini" type="text" @click="decide(String(record.id), 'approved')">通过</a-button>
                  <a-button size="mini" type="text" status="danger" @click="decide(String(record.id), 'rejected')">驳回</a-button>
                </a-space>
              </template>
            </a-table-column>
          </template>
        </a-table>
      </a-tab-pane>
      <a-tab-pane key="tickets" title="工单">
        <div class="toolbar">
          <a-select v-model="ticketStatus" style="width: 140px" allow-clear placeholder="状态" @change="loadTickets">
            <a-option value="open">open</a-option>
            <a-option value="in_progress">in_progress</a-option>
            <a-option value="done">done</a-option>
            <a-option value="closed">closed</a-option>
          </a-select>
          <a-input
            v-model="ticketAccountFilter"
            style="width: 160px"
            allow-clear
            placeholder="账户 ID"
            @press-enter="loadTickets"
            @clear="loadTickets"
          />
          <a-button type="primary" @click="showTicket = true">新建工单</a-button>
          <a-button @click="loadTickets">刷新</a-button>
        </div>
        <a-table :data="tickets" :pagination="false" row-key="id" size="medium">
          <template #columns>
            <a-table-column title="标题" data-index="title" />
            <a-table-column title="状态" data-index="status" :width="120">
              <template #cell="{ record }">
                <a-tag :color="ticketColor(String(record.status))">{{ record.status }}</a-tag>
              </template>
            </a-table-column>
            <a-table-column title="账户" data-index="account_id" :width="120">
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
            <a-table-column title="更新" :width="160">
              <template #cell="{ record }">{{ fmtTime(record.updated_at) }}</template>
            </a-table-column>
            <a-table-column title="流转" :width="280">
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

    <a-modal v-model:visible="showCreate" title="发起充值审批" @before-ok="createApproval" unmount-on-close>
      <a-form :model="form" layout="vertical">
        <a-form-item label="账户 ID" required>
          <a-input v-model="form.account_id" />
        </a-form-item>
        <a-form-item label="金额 (±)" required>
          <a-input-number v-model="form.delta" :step="1" style="width: 100%" />
        </a-form-item>
        <a-form-item label="原因">
          <a-input v-model="form.reason" />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:visible="showTicket" title="新建工单" @before-ok="createTicket" unmount-on-close>
      <a-form :model="ticket" layout="vertical">
        <a-form-item label="标题" required>
          <a-input v-model="ticket.title" />
        </a-form-item>
        <a-form-item label="内容">
          <a-textarea v-model="ticket.body" />
        </a-form-item>
        <a-form-item label="关联账户">
          <a-input v-model="ticket.account_id" />
        </a-form-item>
      </a-form>
    </a-modal>
  </PageShell>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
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
  if (from === 'closed' && to === 'open') return '重新打开'
  if (to === 'in_progress') return '开始处理'
  if (to === 'done') return '标记完成'
  if (to === 'closed') return '关闭'
  if (to === 'open') return '退回 open'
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
    Message.error('账户与金额必填')
    return false
  }
  try {
    await http.post('/ops/approvals', { kind: 'topup', ...form })
    Message.success('已提交')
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
    Message.error('标题必填')
    return false
  }
  try {
    await http.post('/ops/tickets', { ...ticket })
    Message.success('已创建')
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
    Message.success(`已更新为 ${next}`)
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
.toolbar { display: flex; gap: 12px; margin-bottom: 12px; flex-wrap: wrap; align-items: center; }
</style>
