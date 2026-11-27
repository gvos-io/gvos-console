<template>
  <a-card title="风控规则">
    <div class="toolbar">
      <a-button type="primary" status="danger" @click="openEdit">编辑规则集（整组替换）</a-button>
      <span class="hint">替换前需核对 Diff 并二次确认；审计记录摘要</span>
    </div>
    <a-spin :loading="loading" style="width: 100%; display: block">
      <a-table v-if="rules.length" :data="rules" :pagination="false" row-key="index" size="medium">
        <template #columns>
          <a-table-column title="#" :width="60">
            <template #cell="{ rowIndex }">{{ rowIndex + 1 }}</template>
          </a-table-column>
          <a-table-column title="规则 JSON">
            <template #cell="{ record }">
              <code class="rule-json">{{ JSON.stringify(record) }}</code>
            </template>
          </a-table-column>
        </template>
      </a-table>
      <a-empty v-else description="暂无风控规则（默认无限制）" />
    </a-spin>

    <a-modal
      v-model:visible="editing"
      title="风控规则整组替换"
      :width="720"
      :ok-button-props="{ disabled: !diff, status: 'danger' }"
      ok-text="确认替换"
      @before-ok="submit"
      unmount-on-close
    >
      <a-alert type="warning" style="margin-bottom: 12px">整组替换，立即生效。请先计算 Diff。</a-alert>
      <a-alert v-if="parseError" type="error" style="margin-bottom: 12px" :title="parseError" />
      <ConfigReplaceDiff :diff="diff" label="规则 Diff" show-added />
      <a-textarea v-model="jsonText" :auto-size="{ minRows: 8, maxRows: 18 }" @change="onEdit" />
      <a-button style="margin-top: 8px" @click="computeDiff">计算 Diff</a-button>
    </a-modal>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { api, errText } from '@/api/ops'
import ConfigReplaceDiff from '@/components/ConfigReplaceDiff.vue'
import { diffKeyedArrays, type ConfigDiffResult } from '@/utils/configDiff'

/** Prefer name/id; fall back to JSON fingerprint via empty key list. */
const KEYS = ['id', 'name', 'rule_id']

const rules = ref<Record<string, unknown>[]>([])
const loading = ref(false)
const editing = ref(false)
const jsonText = ref('[]')
const parseError = ref('')
const diff = ref<ConfigDiffResult | null>(null)

async function load() {
  loading.value = true
  try {
    const result = await api.riskRules()
    rules.value = (result.items ?? []) as Record<string, unknown>[]
  } catch (err) {
    Message.error(errText(err))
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
  Message.success('Diff 已更新')
}

async function submit() {
  const parsed = parse()
  if (!parsed || !diff.value) {
    Message.warning('请先计算 Diff')
    return false
  }
  try {
    await api.putRiskRules(parsed)
    Message.success('规则已替换')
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
.toolbar { display: flex; align-items: center; gap: 12px; margin-bottom: 12px; }
.hint { color: var(--color-text-3); font-size: 12px; }
.rule-json { font-size: 12px; word-break: break-all; }
</style>
