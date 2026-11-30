<template>
  <div>
    <PageShell
      :title="t('menu.riskRules')"
      :subtitle="t('configDiff.replaceHint')"
      :loading="loading"
      :empty="!loading && !rules.length"
      :empty-text="t('configDiff.emptyRules')"
      :error="errorText"
      @clear-error="errorText = ''"
    >
      <template #extra>
        <a-button @click="load">{{ t('common.refresh') }}</a-button>
        <a-button type="primary" status="danger" @click="openEdit">{{ t('risk.editRules') }}</a-button>
      </template>

      <a-table v-if="rules.length" :data="rules" :pagination="false" row-key="index" size="medium">
        <template #columns>
          <a-table-column title="#" :width="60">
            <template #cell="{ rowIndex }">{{ rowIndex + 1 }}</template>
          </a-table-column>
          <a-table-column :title="t('risk.rulesJson')">
            <template #cell="{ record }">
              <code class="rule-json">{{ JSON.stringify(record) }}</code>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </PageShell>

    <a-modal
      v-model:visible="editing"
      :title="t('configDiff.riskReplaceTitle')"
      :width="720"
      :ok-button-props="{ disabled: !diff, status: 'danger' }"
      :ok-text="t('common.confirmReplace')"
      @before-ok="submit"
      unmount-on-close
    >
      <a-alert type="warning" style="margin-bottom: 12px">{{ t('configDiff.computeFirst') }}</a-alert>
      <a-alert v-if="parseError" type="error" style="margin-bottom: 12px" :title="parseError" />
      <ConfigReplaceDiff :diff="diff" :label="t('configDiff.rulesDiff')" show-added />
      <a-textarea v-model="jsonText" :auto-size="{ minRows: 8, maxRows: 18 }" @change="onEdit" />
      <a-button style="margin-top: 8px" @click="computeDiff">{{ t('common.computeDiff') }}</a-button>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import { api, errText } from '@/api/ops'
import PageShell from '@/components/PageShell.vue'
import ConfigReplaceDiff from '@/components/ConfigReplaceDiff.vue'
import { diffKeyedArrays, type ConfigDiffResult } from '@/utils/configDiff'

/** Prefer name/id; fall back to JSON fingerprint via empty key list. */
const KEYS = ['id', 'name', 'rule_id']

const { t } = useI18n()

const rules = ref<Record<string, unknown>[]>([])
const loading = ref(false)
const errorText = ref('')
const editing = ref(false)
const jsonText = ref('[]')
const parseError = ref('')
const diff = ref<ConfigDiffResult | null>(null)

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const result = await api.riskRules()
    rules.value = (result.items ?? []) as Record<string, unknown>[]
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errorText.value)
  } finally {
    loading.value = false
  }
}

function openEdit() {
  jsonText.value = JSON.stringify(rules.value, null, 2)
  parseError.value = ''
  diff.value = null
  editing.value = true
}

function onEdit() {
  diff.value = null
  parseError.value = ''
}

function parse(): Record<string, unknown>[] | null {
  try {
    const parsed = JSON.parse(jsonText.value)
    if (!Array.isArray(parsed)) throw new Error('not array')
    parseError.value = ''
    return parsed as Record<string, unknown>[]
  } catch (e) {
    parseError.value = e instanceof Error ? e.message : '需为 JSON 数组'
    diff.value = null
    return null
  }
}

function computeDiff() {
  const parsed = parse()
  if (!parsed) return
  diff.value = diffKeyedArrays(rules.value, parsed, KEYS)
  Message.success(t('configDiff.diffUpdated'))
}

async function submit() {
  const parsed = parse()
  if (!parsed || !diff.value) {
    Message.warning(t('configDiff.needDiff'))
    return false
  }
  try {
    await api.putRiskRules(parsed)
    Message.success(t('configDiff.rulesReplaced'))
    await load()
    return true
  } catch (err) {
    Message.error(errText(err))
    return false
  }
}

onMounted(load)
</script>

<style scoped>
.rule-json {
  font-size: 12px;
  word-break: break-all;
  color: var(--gvos-ink);
}
</style>
