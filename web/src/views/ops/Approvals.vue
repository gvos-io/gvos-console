<template>
  <PageShell
    title="审批 / 工单"
    :loading="loading"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <a-tabs v-model:active-key="tab">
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
            <a-table-column title="账户" data-index="resource_id" :width="100" />
            <a-table-column title="状态" data-index="status" :width="100" />
            <a-table-column title="Payload">
              <template #cell="{ record }">{{ JSON.stringify(record.payload) }}</template>
            </a-table-column>
            <a-table-column title="操作" :width="160">
              <template #cell="{ record }">
                <a-space v-if="record.status === 'pending'">
                  <a-button size="mini" type="text" @click="decide(record.id, 'approved')">通过</a-button>
                  <a-button size="mini" type="text" status="danger" @click="decide(record.id, 'rejected')">驳回</a-button>
                </a-space>
              </template>
            </a-table-column>
          </template>
        </a-table>
      </a-tab-pane>
      <a-tab-pane key="tickets" title="工单">
        <div class="toolbar">
          <a-button type="primary" @click="showTicket = true">新建工单</a-button>
          <a-button @click="loadTickets">刷新</a-button>
        </div>
        <a-table :data="tickets" :pagination="false" row-key="id" size="medium">
          <template #columns>
            <a-table-column title="标题" data-index="title" />
            <a-table-column title="状态" data-index="status" :width="100" />
            <a-table-column title="账户" data-index="account_id" :width="100" />
            <a-table-column title="操作" :width="120">
              <template #cell="{ record }">
                <a-button
                  v-if="record.status === 'open'"
                  size="mini"
                  type="text"
                  @click="closeTicket(record.id)"
                >
                  关闭
                </a-button>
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
import { onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'
import PageShell from '@/components/PageShell.vue'

const tab = ref('approvals')
const loading = ref(false)
const errorText = ref('')
const status = ref('pending')
const approvals = ref<Record<string, unknown>[]>([])
const tickets = ref<Record<string, unknown>[]>([])
const showCreate = ref(false)
const showTicket = ref(false)
const form = reactive({ account_id: '', delta: 10, reason: '' })
const ticket = reactive({ title: '', body: '', account_id: '' })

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
    const { data } = await http.get<{ items: Record<string, unknown>[] }>('/ops/tickets')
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

async function closeTicket(id: string) {
  try {
    await http.put(`/ops/tickets/${id}`, { status: 'closed' })
    await loadTickets()
  } catch (err) {
    Message.error(errText(err))
  }
}

onMounted(() => {
  loadApprovals()
  loadTickets()
})
</script>

<style scoped>
.toolbar { display: flex; gap: 12px; margin-bottom: 12px; flex-wrap: wrap; }
</style>
