<template>
  <a-card title="core API Key 管理（FR-KEY-001）">
    <div class="toolbar">
      <a-button type="primary" @click="creating = true">创建 Key</a-button>
      <span class="hint">明文 key 仅创建时展示一次</span>
    </div>
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-table v-if="keys.length" :data="keys" :pagination="false" row-key="prefix" size="medium">
        <template #columns>
          <a-table-column title="前缀" data-index="prefix" :width="160" />
          <a-table-column title="角色" data-index="role" :width="140" />
          <a-table-column title="租户" :width="160">
            <template #cell="{ record }">{{ record.tenant_id || '—' }}</template>
          </a-table-column>
          <a-table-column title="操作" :width="100">
            <template #cell="{ record }">
              <a-popconfirm content="吊销后使用该 key 的调用立即 401。确认吊销？" type="warning" @ok="revoke(record.prefix)">
                <a-button size="mini" status="danger" type="text">吊销</a-button>
              </a-popconfirm>
            </template>
          </a-table-column>
        </template>
      </a-table>
      <a-empty v-else description="暂无 API Key" />
    </a-spin>

    <a-modal v-model:visible="creating" title="创建 API Key" @before-ok="create" unmount-on-close>
      <a-form :model="form" layout="vertical">
        <a-form-item label="角色" required>
          <a-select v-model="form.role">
            <a-option value="admin">admin（管理面全权）</a-option>
            <a-option value="operator">operator（管理面操作）</a-option>
            <a-option value="tenant">tenant（租户面）</a-option>
            <a-option value="agent">agent（代理）</a-option>
          </a-select>
        </a-form-item>
        <a-form-item label="租户 ID（tenant/agent 角色建议填写）">
          <a-input v-model="form.tenantId" placeholder="可留空（继承创建者）" allow-clear />
        </a-form-item>
      </a-form>
    </a-modal>

    <!-- One-time plaintext display. -->
    <a-modal v-model:visible="showOnce" title="Key 已创建 — 请立即复制" :mask-closable="false" @ok="showOnce = false">
      <a-alert type="warning" style="margin-bottom: 12px">明文仅展示这一次，关闭后无法找回。</a-alert>
      <div class="key-box">
        <code>{{ plaintext }}</code>
        <a-button size="small" @click="copy">复制</a-button>
      </div>
    </a-modal>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { api, errText } from '@/api/ops'

const keys = ref<{ prefix: string; role: string; tenant_id?: string }[]>([])
const loading = ref(false)
const creating = ref(false)
const form = reactive({ role: 'operator', tenantId: '' })
const plaintext = ref('')
const showOnce = ref(false)

async function load() {
  loading.value = true
  try {
    const page = await api.keys()
    keys.value = page.items ?? []
  } catch (err) {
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
    Message.success('已复制到剪贴板')
  } catch {
    Message.warning('复制失败，请手动选择复制')
  }
}

async function revoke(prefix: string) {
  try {
    await api.revokeKey(prefix)
    Message.success('已吊销')
    await load()
  } catch (err) {
    Message.error(errText(err))
  }
}

onMounted(load)
</script>

<style scoped>
.toolbar { display: flex; align-items: center; gap: 12px; margin-bottom: 12px; }
.hint { color: var(--color-text-3); font-size: 12px; }
.key-box {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  background: var(--color-fill-2);
  border-radius: 4px;
  word-break: break-all;
}
</style>
