<template>
  <PageShell
    :title="t('menu.accounts')"
    :subtitle="t('accounts.pageHint', { n: filtered.length })"
    :loading="loading"
    :empty="!loading && !filtered.length"
    :empty-text="t('accounts.empty')"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <template #toolbar>
      <a-input-search
        v-model="keyword"
        :placeholder="t('accounts.filterPlaceholder')"
        style="width: 240px"
        search-button
        allow-clear
        @search="reload"
      />
      <a-input
        v-model="parentId"
        :placeholder="t('accounts.parentPlaceholder')"
        allow-clear
        style="width: 140px"
        @press-enter="reload"
      />
      <a-checkbox v-model="rootsOnly">{{ t('accounts.rootsOnly') }}</a-checkbox>
      <a-button type="primary" @click="reload">{{ t('common.search') }}</a-button>
    </template>
    <template #extra>
      <a-button @click="reload">{{ t('common.refresh') }}</a-button>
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
        <a-table-column title="名称" data-index="name">
          <template #cell="{ record }">
            <span :style="{ paddingLeft: `${depth(record) * 14}px` }">{{ record.name }}</span>
          </template>
        </a-table-column>
        <a-table-column title="父账户" data-index="parent_id" :width="110">
          <template #cell="{ record }">
            <a-button
              v-if="record.parent_id"
              size="mini"
              type="text"
              @click="filterParent(String(record.parent_id))"
            >
              {{ record.parent_id }}
            </a-button>
            <span v-else>—</span>
          </template>
        </a-table-column>
        <a-table-column :title="t('accounts.rateGroup')" data-index="rate_group" :width="120" />
        <a-table-column :title="t('accounts.type')" :width="100">
          <template #cell="{ record }">{{ record.postpaid ? t('accounts.postpaid') : t('accounts.prepaid') }}</template>
        </a-table-column>
        <a-table-column :title="t('accounts.credit')" :width="130" align="right">
          <template #cell="{ record }">
            <span class="credit" :class="{ low: isLow(record.credit) }">{{ record.credit ?? '—' }}</span>
          </template>
        </a-table-column>
        <a-table-column :title="t('common.actions')" :width="150">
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
const parentId = ref('')
const rootsOnly = ref(false)
const topupTarget = ref('')
const submitting = ref(false)
const topupForm = ref({ delta: 0, reason: '' })
const idemKey = ref(uuidv4())

const byId = computed(() => {
  const m = new Map<string, Account>()
  for (const a of accounts.value) m.set(a.id, a)
  return m
})

function depth(a: Account): number {
  let d = 0
  let cur = a.parent_id
  const seen = new Set<string>()
  while (cur && !seen.has(String(cur)) && d < 8) {
    seen.add(String(cur))
    d++
    cur = byId.value.get(String(cur))?.parent_id
  }
  return d
}

const filtered = computed(() => {
  // Prefer tree-ish order: parents before children when unfiltered.
  const list = [...accounts.value]
  list.sort((a, b) => {
    const da = depth(a)
    const db = depth(b)
    if (da !== db) return da - db
    return String(a.id).localeCompare(String(b.id))
  })
  const q = keyword.value.trim()
  if (!q) return list
  return list.filter(
    (a) =>
      (a.name ?? '').includes(q) ||
      String(a.id).includes(q) ||
      String(a.username ?? '').includes(q),
  )
})

function filterParent(id: string) {
  parentId.value = id
  rootsOnly.value = false
  reload()
}

// Response-ordering guard: a filter/keyword change while the previous
// request is in flight must not let the stale response land last.
let reloadSeq = 0

async function reload() {
  const seq = ++reloadSeq
  loading.value = true
  errorText.value = ''
  try {
    const params: Record<string, unknown> = {}
    if (parentId.value.trim()) params.parent_id = parentId.value.trim()
    if (rootsOnly.value) params.roots = '1'
    if (keyword.value.trim()) params.q = keyword.value.trim()
    const page = await opsApi.accounts(params)
    if (seq !== reloadSeq) return
    accounts.value = page.items ?? []
  } catch (err) {
    if (seq !== reloadSeq) return
    errorText.value = errText(err)
    Message.error(errorText.value)
  } finally {
    if (seq === reloadSeq) loading.value = false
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
        await reload()
      } catch (err) {
        Message.error(errText(err))
      } finally {
        submitting.value = false
      }
    },
  })
}

function isLow(credit: unknown): boolean {
  const n = Number(credit)
  return Number.isFinite(n) && n < 1000
}

onMounted(reload)
</script>

<style scoped>
.credit {
  font-variant-numeric: tabular-nums;
  font-weight: 560;
}
.credit.low {
  color: #b42318;
}
:deep(.arco-drawer-body) {
  background: var(--gvos-canvas);
}
</style>
