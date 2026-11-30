<template>
  <div>
    <PageShell
      :title="t('menu.ipallow')"
      :loading="loading"
      :empty="!loading && !rules.length"
      :empty-text="t('ipallow.empty')"
      :error="errorText"
      @clear-error="errorText = ''"
    >
      <template #toolbar>
        <a-alert type="warning" class="warn">
          {{ t('ipallow.denyWarning') }}
        </a-alert>
      </template>
      <template #extra>
        <a-button @click="load">{{ t('common.refresh') }}</a-button>
        <a-button status="danger" :disabled="!rules.length" @click="clearAll">{{ t('ipallow.clearAll') }}</a-button>
        <a-button type="primary" @click="creating = true">{{ t('ipallow.addRule') }}</a-button>
      </template>

      <a-table v-if="rules.length" :data="rules" :pagination="false" row-key="id" size="medium">
        <template #columns>
          <a-table-column title="ID" data-index="id" :width="100" />
          <a-table-column :title="t('ipallow.cidr')" data-index="cidr" />
          <a-table-column :title="t('ipallow.action')" :width="100">
            <template #cell="{ record }">{{ record.action ?? 'allow' }}</template>
          </a-table-column>
          <a-table-column :title="t('common.actions')" :width="90">
            <template #cell="{ record }">
              <a-popconfirm :content="t('ipallow.deleteConfirm')" type="warning" @ok="del(record.id)">
                <a-button size="mini" status="danger" type="text">{{ t('common.delete') }}</a-button>
              </a-popconfirm>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </PageShell>

    <a-modal v-model:visible="creating" :title="t('ipallow.createTitle')" @before-ok="create" unmount-on-close>
      <a-form :model="form" layout="vertical">
        <a-form-item :label="t('ipallow.ruleId')" required>
          <a-input v-model="form.id" :placeholder="t('ipallow.ruleIdPlaceholder')" />
        </a-form-item>
        <a-form-item :label="t('ipallow.cidr')" required>
          <a-input v-model="form.cidr" placeholder="如 10.1.2.0/24 或 127.0.0.1/32" />
          <template #extra>{{ t('ipallow.cidrExtra') }}</template>
        </a-form-item>
        <a-form-item :label="t('ipallow.action')">
          <a-select v-model="form.action">
            <a-option value="allow">allow</a-option>
            <a-option value="deny">deny</a-option>
          </a-select>
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message, Modal } from '@arco-design/web-vue'
import { api, errText, type IpRule } from '@/api/ops'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()

const rules = ref<IpRule[]>([])
const loading = ref(false)
const errorText = ref('')
const creating = ref(false)
const form = reactive({ id: '', cidr: '', action: 'allow' })

function normalizeCidr(raw: string): string {
  const s = raw.trim()
  if (!s) return s
  if (s.includes('/')) return s
  return `${s}/32`
}

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const page = (await api.ipRules()) as { items?: IpRule[]; rules?: IpRule[] }
    rules.value = page.items ?? page.rules ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

async function create() {
  const id = form.id.trim() || `rule-${Date.now().toString(36)}`
  const cidr = normalizeCidr(form.cidr)
  if (!cidr) {
    Message.error('CIDR 不能为空')
    return false
  }
  if (rules.value.some((r) => r.id === id)) {
    Message.error(`规则 ID「${id}」已存在`)
    return false
  }
  try {
    await api.putIpRules([
      ...rules.value.map((r) => ({
        id: r.id,
        cidr: String(r.cidr ?? ''),
        action: String(r.action ?? 'allow'),
        note: String(r.note ?? ''),
      })),
      { id, cidr, action: form.action, note: '' },
    ])
    form.id = ''
    form.cidr = ''
    form.action = 'allow'
    Message.success(t('common.added'))
    await load()
    return true
  } catch (err) {
    Message.error(errText(err))
    return false
  }
}

async function del(id: string) {
  try {
    await api.deleteIpRule(id)
    Message.success(t('common.deleted'))
    await load()
  } catch (err) {
    Message.error(errText(err))
  }
}

function clearAll() {
  Modal.confirm({
    title: t('ipallow.clearConfirmTitle'),
    content: t('ipallow.clearConfirmBody'),
    okText: t('ipallow.confirmClearOk'),
    cancelText: t('common.cancel'),
    onOk: async () => {
      try {
        await api.putIpRulesEmpty([])
        Message.success(t('ipallow.cleared'))
        await load()
      } catch (err) {
        Message.error(errText(err))
      }
    },
  })
}

onMounted(load)
</script>

<style scoped>
.warn {
  width: 100%;
  border-radius: 12px;
}
</style>