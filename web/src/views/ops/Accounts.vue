<template>
  <a-card title="账户列表（FR-ACCT-001）">
    <div class="toolbar">
      <a-input-search
        v-model="keyword"
        placeholder="按名称过滤（前端）"
        style="width: 240px"
        search-button
        @search="() => (filtered = accounts)"
      />
      <a-button v-if="can('ops.accounts.topup')" type="primary" @click="topupTarget = accounts[0]?.id ?? ''" :disabled="!accounts.length">
        充值/调账
      </a-button>
    </div>

    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-table v-if="accounts.length" :data="accounts" :pagination="false" row-key="id" size="medium">
        <template #columns>
          <a-table-column title="账户 ID" data-index="id" :width="100" />
          <a-table-column title="名称" data-index="name" />
          <a-table-column title="费率组" data-index="rate_group" :width="120" />
          <a-table-column title="类型" :width="100">
            <template #cell="{ record }">{{ record.postpaid ? '后付' : '预付' }}</template>
          </a-table-column>
          <a-table-column title="余额/信用" :width="120">
            <template #cell="{ record }">{{ record.credit ?? '—' }}</template>
          </a-table-column>
          <a-table-column title="操作" :width="140">
            <template #cell="{ record }">
              <a-space>
                <a-button v-if="can('ops.accounts.topup')" size="mini" type="text" @click="topupTarget = record.id">充值</a-button>
                <a-button size="mini" type="text" @click="router.push(`/ops/accounts/${record.id}`)">详情</a-button>
              </a-space>
            </template>
          </a-table-column>
        </template>
      </a-table>
      <a-empty v-else description="暂无账户" />
    </a-spin>

    <!-- Topup drawer (FR-ACCT-003): confirm + idempotency key reuse. -->
    <a-drawer :visible="!!topupTarget" :width="380" unmount-on-close @cancel="topupTarget = ''">
      <template #title>充值 / 调账 — 账户 {{ topupTarget }}</template>
      <a-form :model="topupForm" layout="vertical">
        <a-form-item label="金额（delta，正=充值，负=扣减）" required>
          <a-input-number v-model="topupForm.delta" :precision="2" placeholder="如 100 或 -50" />
        </a-form-item>
        <a-form-item label="备注">
          <a-input v-model="topupForm.reason" placeholder="调账原因" />
        </a-form-item>
        <a-button type="primary" long :loading="submitting" @click="submitTopup">提交</a-button>
      </a-form>
    </a-drawer>
  </a-card>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { api as opsApi, errText, type Account } from '@/api/ops'
import { useSession } from '@/store/session'
import { v4 as uuidv4 } from 'uuid'

const router = useRouter()
const session = useSession()

function can(permission: string): boolean {
  return session.can(permission)
}

const accounts = ref<Account[]>([])
const loading = ref(false)
const keyword = ref('')
const topupTarget = ref('')
const submitting = ref(false)
const topupForm = ref({ delta: 0, reason: '' })
// One idempotency key per drawer session; regenerated after success.
const idemKey = ref(uuidv4())

const filtered = computed(() =>
  keyword.value
    ? accounts.value.filter((a) => (a.name ?? '').includes(keyword.value))
    : accounts.value,
)

async function load() {
  loading.value = true
  try {
    const page = await opsApi.accounts()
    accounts.value = page.items ?? []
  } catch (err) {
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

function submitTopup() {
  const { delta, reason } = topupForm.value
  if (!delta) {
    Message.warning('金额必须非零')
    return
  }
  // Second confirmation per spec (account, amount, direction).
  Modal.confirm({
    title: '确认充值/调账',
    content: `账户 ${topupTarget.value}，delta = ${delta}（${delta > 0 ? '充值' : '扣减'}）${reason ? `，备注：${reason}` : ''}`,
    okText: '确认执行',
    cancelText: '取消',
    onOk: async () => {
      submitting.value = true
      try {
        await opsApi.topup(topupTarget.value, delta, reason, idemKey.value)
        Message.success('已提交')
        topupTarget.value = ''
        idemKey.value = uuidv4() // next form gets a fresh key
        await load()
      } catch (err) {
        Message.error(errText(err))
      } finally {
        submitting.value = false
      }
    },
  })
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
