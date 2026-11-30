<template>
  <div>
    <PageShell
      :title="t('menu.users')"
      :loading="loading"
      :empty="!loading && !users.length"
      :empty-text="t('users.empty')"
      :error="errorText"
      @clear-error="errorText = ''"
    >
      <template #extra>
        <a-button @click="load">{{ t('common.refresh') }}</a-button>
        <a-button type="primary" @click="openCreate">{{ t('users.create') }}</a-button>
      </template>

      <a-table v-if="users.length" :data="users" :pagination="false" row-key="id" size="medium">
        <template #columns>
          <a-table-column :title="t('users.username')" data-index="username" :width="140" />
          <a-table-column :title="t('users.displayName')" data-index="display_name" :width="140" />
          <a-table-column :title="t('users.roles')" :width="200">
            <template #cell="{ record }">{{ parseRoles(record.roles).join(', ') || '—' }}</template>
          </a-table-column>
          <a-table-column :title="t('users.tenant')" :width="120">
            <template #cell="{ record }">{{ record.tenant_id || '—' }}</template>
          </a-table-column>
          <a-table-column :title="t('users.status')" :width="90">
            <template #cell="{ record }">
              <a-tag :color="record.status === 'active' ? 'green' : 'gray'">
                {{ record.status === 'active' ? t('users.enable') : t('users.disable') }}
              </a-tag>
            </template>
          </a-table-column>
          <a-table-column :title="t('common.actions')" :width="200">
            <template #cell="{ record }">
              <a-space>
                <a-button size="mini" type="text" @click="toggleStatus(record)">
                  {{ record.status === 'active' ? t('users.disable') : t('users.enable') }}
                </a-button>
                <a-button size="mini" type="text" @click="resetPassword(record.id)">{{ t('users.resetPassword') }}</a-button>
              </a-space>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </PageShell>

    <a-modal v-model:visible="creating" :title="t('users.createTitle')" @before-ok="create" unmount-on-close>
      <a-form :model="form" layout="vertical">
        <a-form-item :label="t('users.username')" required>
          <a-input v-model="form.username" />
        </a-form-item>
        <a-form-item :label="t('users.initPassword')" required>
          <a-input-password v-model="form.password" />
        </a-form-item>
        <a-form-item :label="t('users.displayName')">
          <a-input v-model="form.displayName" />
        </a-form-item>
        <a-form-item :label="t('users.roles')" required>
          <a-select v-model="form.roles" multiple :placeholder="t('users.rolesPlaceholder')">
            <a-option v-for="r in roles" :key="r.code" :value="r.code">{{ r.name }}</a-option>
          </a-select>
        </a-form-item>
        <a-form-item :label="t('users.tenantIdHint')">
          <a-input v-model="form.tenantId" placeholder="非空则仅可登录租户台" allow-clear />
        </a-form-item>
      </a-form>
    </a-modal>

    <a-modal v-model:visible="resetting" :title="t('users.tempOnceTitle')" :mask-closable="false" @ok="resetting = false">
      <a-alert type="warning" style="margin-bottom: 12px">{{ t('users.tempOnceBody') }}</a-alert>
      <code class="temp-pw">{{ tempPassword }}</code>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()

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
const errorText = ref('')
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
  errorText.value = ''
  try {
    const [u, r] = await Promise.all([
      http.get<{ items: UserRow[] }>('/users'),
      http.get<{ items: { code: string; name: string }[] }>('/roles'),
    ])
    users.value = u.data.items ?? []
    roles.value = r.data.items ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errorText.value)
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
    Message.error(t('users.requiredFields'))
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
    Message.success(t('approvals.created'))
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
    Message.success(next === 'active' ? t('users.enable') : t('users.disable'))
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
.temp-pw {
  display: block;
  padding: 14px 16px;
  background: #f7faf8;
  border: 1px solid var(--gvos-line);
  border-radius: 12px;
  font-size: 16px;
  text-align: center;
}
</style>
