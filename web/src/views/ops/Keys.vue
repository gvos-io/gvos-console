<template>
  <div>
    <PageShell
      :title="t('menu.keys')"
      :loading="loading"
      :empty="!loading && !keys.length"
      :empty-text="t('keys.empty')"
      :error="errorText"
      @clear-error="errorText = ''"
    >
      <template #toolbar>
        <span class="hint">{{ t('keys.onceWarning') }}</span>
      </template>
      <template #extra>
        <a-button @click="load">{{ t('common.refresh') }}</a-button>
        <a-button type="primary" @click="creating = true">{{ t('keys.create') }}</a-button>
      </template>

      <a-table v-if="keys.length" :data="keys" :pagination="false" row-key="prefix" size="medium">
        <template #columns>
          <a-table-column :title="t('keys.prefix')" data-index="prefix" :width="160" />
          <a-table-column :title="t('keys.role')" data-index="role" :width="140" />
          <a-table-column :title="t('keys.tenant')" :width="160">
            <template #cell="{ record }">{{ record.tenant_id || '—' }}</template>
          </a-table-column>
          <a-table-column :title="t('common.actions')" :width="100">
            <template #cell="{ record }">
              <a-popconfirm :content="t('keys.revokeConfirm')" type="warning" @ok="revoke(record.prefix)">
                <a-button size="mini" status="danger" type="text">{{ t('keys.revoke') }}</a-button>
              </a-popconfirm>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </PageShell>

    <a-modal v-model:visible="creating" :title="t('keys.createTitle')" @before-ok="create" unmount-on-close>
      <a-form :model="form" layout="vertical">
        <a-form-item :label="t('keys.role')" required>
          <a-select v-model="form.role">
            <a-option value="admin">admin（管理面全权）</a-option>
            <a-option value="operator">operator（管理面操作）</a-option>
            <a-option value="tenant">tenant（租户面）</a-option>
            <a-option value="agent">agent（代理）</a-option>
          </a-select>
        </a-form-item>
        <a-form-item :label="t('keys.tenantIdHint')">
          <a-input v-model="form.tenantId" :placeholder="t('keys.tenantIdPlaceholder')" allow-clear />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:visible="showOnce" :title="t('keys.onceTitle')" :mask-closable="false" @ok="showOnce = false">
      <a-alert type="warning" style="margin-bottom: 12px">{{ t('keys.onceBody') }}</a-alert>
      <div class="key-box">
        <code>{{ plaintext }}</code>
        <a-button size="small" @click="copy">{{ t('common.copy') }}</a-button>
      </div>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import { api, errText } from '@/api/ops'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()

const keys = ref<{ prefix: string; role: string; tenant_id?: string }[]>([])
const loading = ref(false)
const errorText = ref('')
const creating = ref(false)
const form = reactive({ role: 'operator', tenantId: '' })
const plaintext = ref('')
const showOnce = ref(false)

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const page = await api.keys()
    keys.value = page.items ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

async function create() {
  try {
    const result = await api.createKey(form.role, form.tenantId || undefined)
    plaintext.value = result.key
    showOnce.value = true
    await load()
    return true
  } catch (err) {
    Message.error(errText(err))
    return false
  }
}

async function copy() {
  try {
    await navigator.clipboard.writeText(plaintext.value)
    Message.success(t('keys.copied'))
  } catch {
    Message.warning(t('keys.copyFail'))
  }
}

async function revoke(prefix: string) {
  try {
    await api.revokeKey(prefix)
    Message.success(t('keys.revoked'))
    await load()
  } catch (err) {
    Message.error(errText(err))
  }
}

onMounted(load)
</script>

<style scoped>
.hint { color: var(--gvos-muted); font-size: 12px; }
.key-box {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 16px;
  background: #f7faf8;
  border: 1px solid var(--gvos-line);
  border-radius: 12px;
  word-break: break-all;
}
</style>