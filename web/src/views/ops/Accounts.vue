<template>
  <PageShell
    title="账户列表"
    :loading="loading"
    :empty="!loading && !filtered.length"
    empty-text="暂无账户"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <template #toolbar>
      <a-input-search
        v-model="keyword"
        placeholder="按名称过滤"
        style="width: 240px"
        search-button
        allow-clear
      />
    </template>
    <template #extra>
      <a-button size="small" @click="load">{{ t('common.refresh') }}</a-button>
      <a-button
        v-if="can('ops.accounts.topup')"
        type="primary"
        :disabled="!accounts.length"
        @click="topupTarget = accounts[0]?.id ?? ''"
      >
        {{ t('accounts.topup') }}
      </a-button>
    </template>

    <a-table v-if="filtered.length" :data="filtered" :pagination="false" row-key="id" size="medium">
      <template #columns>
        <a-table-column title="账户 ID" data-index="id" :width="100" />
        <a-table-column title="名称" data-index="name" />
        <a-table-column :title="t('accounts.rateGroup')" data-index="rate_group" :width="120" />
        <a-table-column :title="t('accounts.type')" :width="100">
          <template #cell="{ record }">{{ record.postpaid ? t('accounts.postpaid') : t('accounts.prepaid') }}</template>
        </a-table-column>
        <a-table-column :title="t('accounts.credit')" :width="120">
          <template #cell="{ record }">{{ record.credit ?? '—' }}</template>
        </a-table-column>
        <a-table-column title="操作" :width="140">
          <template #cell="{ record }">
            <a-space>
              <a-button v-if="can('ops.accounts.topup')" size="mini" type="text" @click="topupTarget = record.id">
                {{ t('accounts.topup') }}
              </a-button>
              <a-button size="mini" type="text" @click="router.push(`/ops/accounts/${record.id}`)">
                {{ t('common.detail') }}
              </a-button>
            </a-space>
          </template>
        </a-table-column>
      </template>
    </a-table>

  </PageShell>

  <a-drawer :visible="!!topupTarget" :width="380" unmount-on-close @cancel="topupTarget = ''">
    <template #title>{{ t('accounts.topupTitle', { id: topupTarget }) }}</template>
    <a-form :model="topupForm" layout="vertical">
      <a-form-item :label="t('accounts.delta')" required>
        <a-input-number v-model="topupForm.delta" :precision="2" placeholder="如 100 或 -50" />
      </a-form-item>
      <a-form-item :label="t('accounts.reason')">
        <a-input v-model="topupForm.reason" :placeholder="t('accounts.reasonPlaceholder')" />
      </a-form-item>
      <a-button type="primary" long :loading="submitting" @click="submitTopup">{{ t('common.submit') }}</a-button>
    </a-form>
  </a-drawer>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Message, Modal } from '@arco-design/web-vue'
import { api as opsApi, errText, type Account } from '@/api/ops'
import { useSession } from '@/store/session'
import PageShell from '@/components/PageShell.vue'
import { v4 as uuidv4 } from 'uuid'

const { t } = useI18n()
const router = useRouter()
const session = useSession()

function can(permission: string): boolean {
  return session.can(permission)
}

const accounts = ref<Account[]>([])
const loading = ref(false)
const errorText = ref('')
const keyword = ref('')
const topupTarget = ref('')
const submitting = ref(false)
const topupForm = ref({ delta: 0, reason: '' })
const idemKey = ref(uuidv4())

const filtered = computed(() =>
  keyword.value
    ? accounts.value.filter((a) => (a.name ?? '').includes(keyword.value))
    : accounts.value,
)

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const page = await opsApi.accounts()
    accounts.value = page.items ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errorText.value)
  } finally {
    loading.value = false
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
    content: `账户 ${topupTarget.value}，delta = ${delta}（${delta > 0 ? '充值' : '扣减'}）${reason ? `，备注：${reason}` : ''}`,
    okText: '确认执行',
    cancelText: t('common.cancel'),
    onOk: async () => {
      submitting.value = true
      try {
        await opsApi.topup(topupTarget.value, delta, reason, idemKey.value)
        Message.success('已提交')
        topupTarget.value = ''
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

onMounted(load)
</script>
