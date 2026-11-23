<template>
  <a-card title="操作员与角色（FR-SYS-002）">
    <div class="toolbar">
      <a-button type="primary" @click="openCreate">新建操作员</a-button>
    </div>
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-table v-if="users.length" :data="users" :pagination="false" row-key="id" size="medium">
        <template #columns>
          <a-table-column title="用户名" data-index="username" :width="140" />
          <a-table-column title="姓名" data-index="display_name" :width="140" />
          <a-table-column title="角色" :width="200">
            <template #cell="{ record }">{{ parseRoles(record.roles).join(', ') || '—' }}</template>
          </a-table-column>
          <a-table-column title="租户" :width="120">
            <template #cell="{ record }">{{ record.tenant_id || '—' }}</template>
          </a-table-column>
          <a-table-column title="状态" :width="90">
            <template #cell="{ record }">
              <a-tag :color="record.status === 'active' ? 'green' : 'gray'">
                {{ record.status === 'active' ? '启用' : '停用' }}
              </a-tag>
            </template>
          </a-table-column>
          <a-table-column title="操作" :width="200">
            <template #cell="{ record }">
              <a-space>
                <a-button size="mini" type="text" @click="toggleStatus(record)">
                  {{ record.status === 'active' ? '停用' : '启用' }}
                </a-button>
                <a-button size="mini" type="text" @click="resetPassword(record.id)">重置密码</a-button>
              </a-space>
            </template>
          </a-table-column>
        </template>
      </a-table>
      <a-empty v-else description="暂无操作员" />
    </a-spin>

    <a-modal v-model:visible="creating" title="新建操作员" @before-ok="create" unmount-on-close>
      <a-form :model="form" layout="vertical">
        <a-form-item label="用户名" required>
          <a-input v-model="form.username" />
        </a-form-item>
        <a-form-item label="初始密码（≥8 位）" required>
          <a-input-password v-model="form.password" />
        </a-form-item>
        <a-form-item label="姓名">
          <a-input v-model="form.displayName" />
        </a-form-item>
        <a-form-item label="角色" required>
          <a-select v-model="form.roles" multiple placeholder="选择角色">
            <a-option v-for="r in roles" :key="r.code" :value="r.code">{{ r.name }}</a-option>
          </a-select>
        </a-form-item>
        <a-form-item label="租户 ID（留空 = 运营员）">
          <a-input v-model="form.tenantId" placeholder="非空则仅可登录租户台" allow-clear />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:visible="resetting" title="临时密码（仅展示一次）" :mask-closable="false" @ok="resetting = false">
      <a-alert type="warning" style="margin-bottom: 12px">请立即转交并要求对方首次登录后修改。</a-alert>
      <code class="temp-pw">{{ tempPassword }}</code>
    </a-modal>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'

interface UserRow {
  id: string
  username: string
  display_name: string
  tenant_id: string
  status: string
  roles: string
}

const users = ref<UserRow[]>([])
const roles = ref<{ code: string; name: string }[]>([])
const loading = ref(false)
const creating = ref(false)
const form = reactive({ username: '', password: '', displayName: '', roles: [] as string[], tenantId: '' })
const resetting = ref(false)
const tempPassword = ref('')

function parseRoles(raw: string): string[] {
  try {
    return JSON.parse(raw)
  } catch {
    return []
  }
}

async function load() {
  loading.value = true
  try {
    const [u, r] = await Promise.all([
      http.get<{ items: UserRow[] }>('/users'),
      http.get<{ items: { code: string; name: string }[] }>('/roles'),
    ])
    users.value = u.data.items ?? []
    roles.value = r.data.items ?? []
  } catch (err) {
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

function openCreate() {
  Object.assign(form, { username: '', password: '', displayName: '', roles: [], tenantId: '' })
  creating.value = true
}

async function create() {
  if (!form.username || form.password.length < 8 || !form.roles.length) {
    Message.error('用户名、密码（≥8 位）与角色必填')
    return false
  }
  try {
    await http.post('/users', {
      username: form.username,
      password: form.password,
      display_name: form.displayName,
      roles: form.roles,
      tenant_id: form.tenantId,
    })
    Message.success('已创建')
    await load()
    return true
  } catch (err) {
    Message.error(errText(err))
    return false
  }
}

async function toggleStatus(record: UserRow) {
  const next = record.status === 'active' ? 'disabled' : 'active'
  try {
    await http.put(`/users/${record.id}`, { status: next })
    Message.success(next === 'active' ? '已启用' : '已停用')
    await load()
  } catch (err) {
    Message.error(errText(err))
  }
}

async function resetPassword(id: string) {
  try {
    const { data } = await http.post<{ temp_password: string }>(`/users/${id}/reset-password`)
    tempPassword.value = data.temp_password
    resetting.value = true
  } catch (err) {
    Message.error(errText(err))
  }
}

onMounted(load)
</script>

<style scoped>
.toolbar { display: flex; gap: 12px; margin-bottom: 12px; }
.temp-pw {
  display: block;
  padding: 12px;
  background: var(--color-fill-2);
  border-radius: 4px;
  font-size: 16px;
  text-align: center;
}
</style>
