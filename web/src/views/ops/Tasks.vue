<template>
  <div>
    <PageShell
      :title="t('menu.tasks')"
      :loading="loading"
      :empty="!loading && !tasks.length"
      :empty-text="t('tasks.empty')"
      :error="errorText"
      @clear-error="errorText = ''"
    >
      <template #toolbar>
        <a-button @click="openImport('rate')">{{ t('tasks.importRates') }}</a-button>
        <a-button @click="openImport('account')">{{ t('tasks.importAccount') }}</a-button>
      </template>
      <template #extra>
        <a-button @click="load">{{ t('common.refresh') }}</a-button>
        <a-button type="primary" :loading="creating" @click="startExport">{{ t('tasks.newExport') }}</a-button>
      </template>

      <a-table v-if="tasks.length" :data="tasks" :pagination="false" row-key="id" size="medium">
        <template #columns>
          <a-table-column :title="t('tasks.type')" data-index="type" :width="120" />
          <a-table-column :title="t('tasks.status')" :width="110">
            <template #cell="{ record }">
              <a-tag :color="statusColor(record.status)">{{ record.status }}</a-tag>
            </template>
          </a-table-column>
          <a-table-column :title="t('tasks.progress')" :width="90">
            <template #cell="{ record }">{{ record.progress }}</template>
          </a-table-column>
          <a-table-column :title="t('tasks.createdAt')" :width="170">
            <template #cell="{ record }">{{ fmt(record.created_at) }}</template>
          </a-table-column>
          <a-table-column :title="t('tasks.result')">
            <template #cell="{ record }">
              <a-button v-if="record.status === 'succeeded'" size="small" type="text" @click="download(record)">
                {{ t('common.download') }}
              </a-button>
              <span v-else-if="record.error_message" class="err">{{ record.error_message }}</span>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </PageShell>

    <a-modal
      v-model:visible="importing"
      :title="importKind === 'account' ? t('tasks.importAccountTitle') : t('tasks.importTitle')"
      :width="620"
      :footer="false"
    >
      <a-steps :current="step" size="small" style="margin-bottom: 16px">
        <a-step :description="t('tasks.stepPaste')">{{ t('tasks.stepValidate') }}</a-step>
        <a-step :description="t('tasks.stepRows')">{{ t('tasks.stepPreview') }}</a-step>
        <a-step :description="t('tasks.stepSubmit')">{{ t('tasks.stepConfirm') }}</a-step>
      </a-steps>

      <div v-if="step === 0">
        <a-textarea
          v-model="csvText"
          :auto-size="{ minRows: 8, maxRows: 16 }"
          :placeholder="importPlaceholder"
        />
        <div class="modal-actions">
          <a-button type="primary" @click="preview">{{ t('tasks.validatePreview') }}</a-button>
        </div>
      </div>

      <div v-else-if="step === 1">
        <a-alert type="success" style="margin-bottom: 8px">
          {{ t('tasks.validRows', { n: valid.length, m: problems.length }) }}
        </a-alert>
        <a-alert v-if="problems.length" type="warning" style="margin-bottom: 8px">
          <ul class="problems">
            <li v-for="p in problems" :key="p.line">第 {{ p.line }} 行：{{ p.why }}</li>
          </ul>
        </a-alert>
        <a-table :data="valid" :pagination="false" size="small" style="margin-bottom: 8px">
          <template #columns>
            <template v-if="importKind === 'account'">
              <a-table-column title="name" data-index="name" />
              <a-table-column title="username" data-index="username" :width="120" />
              <a-table-column title="credit" data-index="credit" :width="100" />
            </template>
            <template v-else>
              <a-table-column title="prefix" data-index="prefix" :width="120" />
              <a-table-column title="price" data-index="price" :width="100" />
              <a-table-column title="init_dur" data-index="init_dur" :width="100" />
              <a-table-column title="step_dur" data-index="step_dur" :width="100" />
            </template>
          </template>
        </a-table>
        <div class="modal-actions">
          <a-button @click="step = 0">{{ t('tasks.prev') }}</a-button>
          <a-button type="primary" @click="step = 2">{{ t('tasks.next') }}</a-button>
        </div>
      </div>

      <div v-else>
        <a-alert type="warning">
          <template v-if="importKind === 'account'">{{ t('tasks.confirmAccountImport', { n: valid.length }) }}</template>
          <template v-else>{{ t('tasks.confirmImport', { n: valid.length }) }}</template>
        </a-alert>
        <div class="modal-actions">
          <a-button @click="step = 1">{{ t('tasks.prev') }}</a-button>
          <a-button type="primary" status="warning" :loading="creating" @click="submitImport">{{ t('tasks.confirmImportBtn') }}</a-button>
        </div>
      </div>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()

interface TaskRow {
  id: string
  type: string
  status: string
  progress: number
  result_uri: string
  error_message: string
  created_at: string
}

const tasks = ref<TaskRow[]>([])
const loading = ref(false)
const errorText = ref('')
const creating = ref(false)
const importing = ref(false)
const importKind = ref<'rate' | 'account'>('rate')
const step = ref(0)
const csvText = ref('')
const valid = ref<Record<string, unknown>[]>([])
const problems = ref<{ line: number; why: string }[]>([])
const importPlaceholder = computed(() =>
  importKind.value === 'account'
    ? 'name,username,parent_id,rate_group,credit\n客户A,3001,,default,10'
    : 'prefix,price,init_dur,step_dur\n86,0.06,60,6',
)

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const { data } = await http.get<{ items: TaskRow[] }>('/tasks')
    tasks.value = data.items ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

async function startExport() {
  creating.value = true
  try {
    await http.post('/tasks', { type: 'cdr_export' })
    Message.success('导出任务已创建')
    await load()
  } catch (err) {
    Message.error(errText(err))
  } finally {
    creating.value = false
  }
}

function openImport(kind: 'rate' | 'account') {
  importKind.value = kind
  step.value = 0
  csvText.value = ''
  valid.value = []
  problems.value = []
  importing.value = true
}

async function preview() {
  if (!csvText.value.trim()) {
    Message.warning('请粘贴 CSV 内容')
    return
  }
  try {
    const path = importKind.value === 'account' ? '/tasks/account-import/preview' : '/tasks/rate-import/preview'
    const { data } = await http.post<{ valid: Record<string, unknown>[]; problems: { line: number; why: string }[] }>(
      path,
      { csv: csvText.value },
    )
    valid.value = data.valid ?? []
    problems.value = data.problems ?? []
    if (!valid.value.length) {
      Message.warning('没有有效行')
      return
    }
    step.value = 1
  } catch (err) {
    Message.error(errText(err))
  }
}

async function submitImport() {
  creating.value = true
  try {
    if (importKind.value === 'account') {
      await http.post('/tasks', { type: 'account_import', accounts: valid.value })
    } else {
      await http.post('/tasks', { type: 'rate_import', rates: valid.value })
    }
    Message.success('导入任务已创建')
    importing.value = false
    await load()
  } catch (err) {
    Message.error(errText(err))
  } finally {
    creating.value = false
  }
}

function download(record: TaskRow) {
  void downloadAuthed(record)
}

function statusColor(s: string): string {
  return { succeeded: 'green', failed: 'red', running: 'blue', pending: 'orange' }[s] ?? 'gray'
}

function fmt(iso: string): string {
  return new Date(iso).toLocaleString('zh-CN', { hour12: false })
}

// Attach JWT to the download window (axios interceptors don't apply
// to window.open): pass token via query — no; the cleanest approach
// for MVP is fetch + blob.
async function downloadAuthed(record: TaskRow) {
  try {
    const { data } = await http.get(`/tasks/${record.id}/download`, { responseType: 'blob' })
    const a = document.createElement('a')
    a.href = URL.createObjectURL(data)
    a.download = `cdr-${record.id}.csv`
    a.click()
    URL.revokeObjectURL(a.href)
  } catch (err) {
    Message.error(errText(err))
  }
}

onMounted(load)
</script>

<style scoped>
.err { color: rgb(var(--red-6)); font-size: 12px; }
.modal-actions { margin-top: 12px; display: flex; justify-content: flex-end; gap: 8px; }
.problems { margin: 4px 0 0 16px; }
</style>
