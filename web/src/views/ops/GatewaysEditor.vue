<template>
  <a-card :title="t('configDiff.gatewayTitle')">
    <div class="nav">
      <a-button type="text" @click="router.push('/ops/gateways')">{{ t('configDiff.backGateways') }}</a-button>
    </div>
    <a-alert type="warning" style="margin-bottom: 12px">
      {{ t('gateways.replaceWarning') }}
    </a-alert>
    <a-alert v-if="parseError" type="error" style="margin-bottom: 12px" :title="parseError" />

    <ConfigReplaceDiff :diff="diff" :label="t('configDiff.gatewayDiff')" show-added />

    <a-form :model="{}" layout="vertical">
      <a-form-item :label="t('configDiff.gatewayJson')">
        <a-textarea v-model="jsonText" :auto-size="{ minRows: 8, maxRows: 20 }" @change="onEdit" />
      </a-form-item>
      <a-space>
        <a-button @click="computeDiff">{{ t('common.computeDiff') }}</a-button>
        <a-button type="primary" status="danger" :disabled="!diff" :loading="submitting" @click="submit">
          {{ t('configDiff.replaceWhole') }}
        </a-button>
      </a-space>
    </a-form>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Message, Modal } from '@arco-design/web-vue'
import { api, errText, type Gateway } from '@/api/ops'
import ConfigReplaceDiff from '@/components/ConfigReplaceDiff.vue'
import { diffKeyedArrays, diffSummary, type ConfigDiffResult } from '@/utils/configDiff'

const KEYS = ['id']
const { t } = useI18n()
const router = useRouter()
const jsonText = ref('[]')
const original = ref<Gateway[]>([])
const diff = ref<ConfigDiffResult | null>(null)
const submitting = ref(false)
const parseError = ref('')

async function load() {
  try {
    const page = await api.gateways()
    original.value = page.items ?? []
    jsonText.value = JSON.stringify(original.value, null, 2)
    diff.value = null
  } catch (err) {
    Message.error(errText(err))
  }
}

function parse(): Gateway[] | null {
  try {
    const parsed = JSON.parse(jsonText.value)
    if (!Array.isArray(parsed)) throw new Error('not array')
    for (const [i, row] of parsed.entries()) {
      if (!row || typeof row !== 'object') throw new Error(`第 ${i + 1} 项不是对象`)
      if (!('id' in row)) throw new Error(`第 ${i + 1} 项缺少 id`)
    }
    parseError.value = ''
    return parsed as Gateway[]
  } catch (e) {
    parseError.value = e instanceof Error ? e.message : 'JSON 格式错误'
    diff.value = null
    return null
  }
}

function onEdit() {
  diff.value = null
  parseError.value = ''
}

function computeDiff() {
  const parsed = parse()
  if (!parsed) return
  diff.value = diffKeyedArrays(original.value, parsed, KEYS)
  Message.success(t('configDiff.diffUpdated'))
}

function submit() {
  const parsed = parse()
  if (!parsed || !diff.value) return
  Modal.confirm({
    title: t('configDiff.confirmGateway'),
    content: `${diffSummary(diff.value)}。${t('configDiff.gatewayReplaceBody')}`,
    okText: t('common.confirmReplace'),
    cancelText: t('common.cancel'),
    onOk: async () => {
      submitting.value = true
      try {
        await api.putGateways(parsed)
        Message.success(t('configDiff.gatewayReplaced'))
        router.push('/ops/gateways')
      } catch (err) {
        Message.error(errText(err))
      } finally {
        submitting.value = false
      }
    },
  })
}

onMounted(load)
</script>

<style scoped>
.nav {
  margin: -4px 0 8px;
}
</style>