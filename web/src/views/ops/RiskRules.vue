<template>
  <a-card title="风控规则（FR-RISK-001/002）">
    <div class="toolbar">
      <a-button type="primary" status="danger" @click="openEdit">编辑规则集（整组替换）</a-button>
      <span class="hint">替换前需二次确认；审计记录摘要</span>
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

    <a-modal v-model:visible="editing" title="风控规则整组替换" :width="640" @before-ok="submit" unmount-on-close>
      <a-alert type="warning" style="margin-bottom: 12px">整组替换，立即生效。</a-alert>
      <a-textarea v-model="jsonText" :auto-size="{ minRows: 8, maxRows: 18 }" />
    </a-modal>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { api, errText } from '@/api/ops'

const rules = ref<Record<string, unknown>[]>([])
const loading = ref(false)
const editing = ref(false)
const jsonText = ref('[]')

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
  editing.value = true
}

async function submit() {
  try {
    const parsed = JSON.parse(jsonText.value)
    if (!Array.isArray(parsed)) throw new Error('not array')
    await api.putRiskRules(parsed)
    Message.success('规则已替换')
    await load()
    return true
  } catch (err) {
    if (String(err).includes('not array')) Message.error('需为 JSON 数组')
    else Message.error(errText(err))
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
