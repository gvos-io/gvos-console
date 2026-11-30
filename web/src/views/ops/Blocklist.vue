<template>
  <div>
    <PageShell
      :title="t('menu.blocklist')"
      :loading="loading"
      :empty="!loading && !entries.length"
      :empty-text="t('blocklist.empty')"
      :error="errorText"
      @clear-error="errorText = ''"
    >
      <template #extra>
        <a-button @click="load">{{ t('common.refresh') }}</a-button>
        <a-button type="primary" @click="creating = true">{{ t('common.create') }}</a-button>
      </template>

      <a-table v-if="entries.length" :data="entries" :pagination="false" row-key="id" size="medium">
        <template #columns>
          <a-table-column :title="t('blocklist.idColumn')" data-index="id" :width="200" />
          <a-table-column :title="t('blocklist.kind')" data-index="kind" :width="100" />
          <a-table-column :title="t('blocklist.scope')" data-index="scope" :width="100" />
          <a-table-column :title="t('blocklist.pattern')" data-index="pattern" />
          <a-table-column :title="t('common.actions')" :width="90">
            <template #cell="{ record }">
              <a-popconfirm :content="t('blocklist.deleteConfirm')" type="warning" @ok="del(record.id)">
                <a-button size="mini" status="danger" type="text">{{ t('common.delete') }}</a-button>
              </a-popconfirm>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </PageShell>

    <a-modal v-model:visible="creating" :title="t('blocklist.createTitle')" @before-ok="create" unmount-on-close>
      <a-form :model="form" layout="vertical">
        <a-form-item :label="t('blocklist.kind')" required>
          <a-radio-group v-model="form.kind">
            <a-radio value="black">black（黑名单）</a-radio>
            <a-radio value="white">white（白名单）</a-radio>
          </a-radio-group>
        </a-form-item>
        <a-form-item :label="t('blocklist.scope')" required>
          <a-select v-model="form.scope">
            <a-option value="src">{{ t('blocklist.src') }}</a-option>
            <a-option value="dest">{{ t('blocklist.dest') }}</a-option>
          </a-select>
        </a-form-item>
        <a-form-item :label="t('blocklist.patternLabel')" required>
          <a-input v-model="form.pattern" :placeholder="t('blocklist.patternPlaceholder')" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import { api, errText, type BlocklistEntry } from '@/api/ops'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()

const entries = ref<BlocklistEntry[]>([])
const loading = ref(false)
const errorText = ref('')
const creating = ref(false)
const form = reactive({ kind: 'black', scope: 'dest', pattern: '' })

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const page = await api.blocklist()
    entries.value = page.items ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

async function create() {
  if (!form.pattern.trim()) {
    Message.error(t('blocklist.patternRequired'))
    return false
  }
  try {
    await api.addBlocklist({ kind: form.kind, scope: form.scope, pattern: form.pattern.trim() })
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
    await api.deleteBlocklist(id)
    Message.success(t('common.deleted'))
    await load()
  } catch (err) {
    Message.error(errText(err))
  }
}

onMounted(load)
</script>