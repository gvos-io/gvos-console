<template>
  <a-card title="IP 准入">
    <a-alert type="warning" style="margin-bottom: 12px">
      准入列表默认拒绝（default-deny）：清空规则 = 所有 SIP 源将被拒，需二次确认（confirm_empty）。
    </a-alert>
    <div class="toolbar">
      <a-button type="primary" @click="creating = true">新增规则</a-button>
      <a-button status="danger" :disabled="!rules.length" @click="clearAll">清空白名单</a-button>
    </div>
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-table v-if="rules.length" :data="rules" :pagination="false" row-key="id" size="medium">
        <template #columns>
          <a-table-column title="ID" data-index="id" :width="100" />
          <a-table-column title="CIDR" data-index="cidr" />
          <a-table-column title="动作" :width="100">
            <template #cell="{ record }">{{ record.action ?? 'allow' }}</template>
          </a-table-column>
          <a-table-column title="操作" :width="90">
            <template #cell="{ record }">
              <a-popconfirm content="确认删除？若为最后一条将被拒绝（409）。" type="warning" @ok="del(record.id)">
                <a-button size="mini" status="danger" type="text">删除</a-button>
              </a-popconfirm>
            </template>
          </a-table-column>
        </template>
      </a-table>
      <a-empty v-else description="准入列表为空（default-deny）" />
    </a-spin>

    <a-modal v-model:visible="creating" title="新增 IP 准入规则" @before-ok="create" unmount-on-close>
      <a-form :model="form" layout="vertical">
        <a-form-item label="规则 ID" required>
          <a-input v-model="form.id" placeholder="如 office / net（唯一）" />
        </a-form-item>
        <a-form-item label="CIDR" required>
          <a-input v-model="form.cidr" placeholder="如 10.1.2.0/24 或 127.0.0.1/32" />
          <template #extra>单 IP 请写 /32；裸 IP 会自动补成 /32</template>
        </a-form-item>
        <a-form-item label="动作">
          <a-select v-model="form.action">
            <a-option value="allow">allow</a-option>
            <a-option value="deny">deny</a-option>
          </a-select>
        </a-form-item>
      </a-form>
    </a-modal>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Message, Modal } from '@arco-design/web-vue'
import { api, errText, type IpRule } from '@/api/ops'

const rules = ref<IpRule[]>([])
const loading = ref(false)
const creating = ref(false)
const form = reactive({ id: '', cidr: '', action: 'allow' })

function normalizeCidr(raw: string): string {
  const s = raw.trim()
  if (!s) return s
  if (s.includes('/')) return s
  // Bare IPv4/IPv6 → host route.
  return `${s}/32`
}

async function load() {
  loading.value = true
  try {
    // Core returns {rules,count}; CursorPage shape uses items.
    const page = (await api.ipRules()) as { items?: IpRule[]; rules?: IpRule[] }
    rules.value = page.items ?? page.rules ?? []
  } catch (err) {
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
    // POST is full-set replace — merge onto the currently loaded list.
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
    Message.success('已添加')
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
    Message.success('已删除')
    await load()
  } catch (err) {
    Message.error(errText(err))
  }
}

// FR-IP-001: emptying requires the double-confirm + confirm_empty.
function clearAll() {
  Modal.confirm({
    title: '清空 IP 准入列表',
    content: '这将使所有 SIP 源被立即拒绝（default-deny，边缘数秒内生效）。确定清空？',
    okText: '确认清空',
    cancelText: '取消',
    onOk: async () => {
      try {
        await api.putIpRulesEmpty([])
        Message.success('已清空')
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
.toolbar { display: flex; gap: 12px; margin-bottom: 12px; }
</style>
