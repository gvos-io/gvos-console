<template>
  <PageShell
    :title="t('menu.audit')"
    :loading="loading"
    :empty="!loading && !rows.length"
    :empty-text="t('audit.empty')"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <template #toolbar>
      <a-input-search
        v-model="actionFilter"
        :placeholder="t('audit.actionFilter')"
        style="width: 280px"
        search-button
        allow-clear
        @search="reset"
      />
    </template>
    <template #extra>
      <a-button @click="reset">{{ t('common.refresh') }}</a-button>
    </template>

    <a-table v-if="rows.length" :data="rows" :pagination="false" row-key="id" size="medium">
      <template #columns>
        <a-table-column :title="t('audit.time')" data-index="created_at" :width="180">
          <template #cell="{ record }">{{ fmtTime(record.created_at) }}</template>
        </a-table-column>
        <a-table-column :title="t('audit.actor')" data-index="actor_username" :width="120" />
        <a-table-column :title="t('audit.action')" data-index="action" :width="160" />
        <a-table-column :title="t('audit.resource')">
          <template #cell="{ record }">
            {{ record.resource_type }}{{ record.resource_id ? ` / ${record.resource_id}` : '' }}
          </template>
        </a-table-column>
        <a-table-column :title="t('audit.result')" :width="90">
          <template #cell="{ record }">
            <a-tag :color="record.success ? 'green' : 'red'">
              {{ record.success ? t('audit.success') : t('audit.failed') }}
            </a-tag>
          </template>
        </a-table-column>
        <a-table-column title="IP" data-index="ip" :width="130" />
      </template>
    </a-table>
    <div v-if="rows.length" class="pager">
      <a-button v-if="nextCursor" :loading="loading" @click="loadMore">{{ t('common.loadMore') }}</a-button>
      <span v-else class="end">{{ t('common.endOfList') }}</span>
    </div>
  </PageShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { listAudit, errText, type AuditItem } from '@/api/client'
import { Message } from '@arco-design/web-vue'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()

const rows = ref<AuditItem[]>([])
const nextCursor = ref('')
const loading = ref(false)
const errorText = ref('')
const actionFilter = ref('')

async function load(cursor?: string) {
  loading.value = true
  errorText.value = ''
  try {
    const page = await listAudit({
      cursor: cursor || undefined,
      limit: 50,
      action: actionFilter.value || undefined,
    })
    if (cursor) rows.value.push(...page.items)
    else rows.value = page.items
    nextCursor.value = page.next_cursor
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

function loadMore() {
  if (nextCursor.value) load(nextCursor.value)
}

function reset() {
  nextCursor.value = ''
  load()
}

function fmtTime(iso: string): string {
  return new Date(iso).toLocaleString('zh-CN', { hour12: false })
}

onMounted(() => load())
</script>

<style scoped>
.pager {
  margin-top: 12px;
  display: flex;
  justify-content: center;
}
.end {
  color: var(--color-text-3);
}
</style>