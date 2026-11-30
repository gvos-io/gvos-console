<template>
  <a-card :title="t('configDiff.ratesTitle')">
    <div class="nav">
      <a-button type="text" @click="router.push('/ops/rates')">{{ t('configDiff.backRates') }}</a-button>
    </div>
    <a-alert type="warning" style="margin-bottom: 12px">
      {{ t('rates.replaceWarning') }}
    </a-alert>
    <a-alert v-if="parseError" type="error" style="margin-bottom: 12px" :title="parseError" />

    <ConfigReplaceDiff :diff="diff" :label="t('configDiff.ratesDiff')" />

    <a-form :model="{}" layout="vertical">
      <a-form-item :label="t('rates.jsonPlaceholder')">
        <a-textarea
          v-model="jsonText"
          :auto-size="{ minRows: 10, maxRows: 24 }"
          placeholder='[{"prefix":"86","price":0.06,"init_dur":60,"step_dur":6}]'
          @change="onEdit"
        />
      </a-form-item>
      <a-space>
        <a-button @click="format">{{ t('rates.validate') }}</a-button>
        <a-button @click="computeDiff">{{ t('common.computeDiff') }}</a-button>
        <a-button type="primary" status="danger" :disabled="!diff" :loading="submitting" @click="submit">
          {{ t('rates.submit') }}
        </a-button>
      </a-space>
      <div v-if="parsedCount >= 0" class="hint">{{ t('rates.previewCount', { n: parsedCount }) }}</div>
    </a-form>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Message, Modal } from '@arco-design/web-vue'
import { api, errText, type Rate } from '@/api/ops'
import ConfigReplaceDiff from '@/components/ConfigReplaceDiff.vue'
import { diffKeyedArrays, diffSummary, type ConfigDiffResult } from '@/utils/configDiff'

const KEYS = ['prefix']
const { t } = useI18n()
const router = useRouter()
const jsonText = ref('[]')
const original = ref<Rate[]>([])
const submitting = ref(false)
const parseError = ref('')
const parsedCount = ref(-1)
const diff = ref<ConfigDiffResult | null>(null)

async function load() {
  try {
    const page = await api.rates()
    original.value = page.items ?? []
    jsonText.value = JSON.stringify(original.value, null, 2)
    parsedCount.value = original.value.length
    diff.value = null
  } catch (err) {
    Message.error(errText(err))
  }
}

function parse(): Rate[] | null {
  try {
    const parsed = JSON.parse(jsonText.value)
    if (!Array.isArray(parsed)) throw new Error('not array')
    for (const [i, row] of parsed.entries()) {
      if (!row || typeof row !== 'object') throw new Error(`第 ${i + 1} 项不是对象`)
      if (!('prefix' in row)) throw new Error(`第 ${i + 1} 项缺少 prefix`)
      if (!('price' in row)) throw new Error(`第 ${i + 1} 项缺少 price`)
    }
    parseError.value = ''
    parsedCount.value = parsed.length
    return parsed as Rate[]
  } catch (e) {
    parseError.value = e instanceof Error ? e.message : 'JSON 格式错误：需为对象数组'
    parsedCount.value = -1
    diff.value = null
    return null
  }
}

function onEdit() {
  diff.value = null
  parseError.value = ''
}

function format() {
  const parsed = parse()
  if (parsed) {
    jsonText.value = JSON.stringify(parsed, null, 2)
    Message.success(t('rates.validOk'))
  }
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
    title: t('rates.confirmReplace'),
    content: `${diffSummary(diff.value)}。${t('rates.replaceConfirmBody', { n: parsed.length })}`,
    okText: t('common.confirmReplace'),
    cancelText: t('common.cancel'),
    onOk: async () => {
      submitting.value = true
      try {
        await api.putRates(parsed)
        Message.success(t('configDiff.ratesUpdated'))
        await load()
        router.push('/ops/rates')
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
  margin: 0 0 12px;
}
.hint {
  margin-top: 8px;
  color: var(--gvos-muted);
  font-size: 12px;
  line-height: 1.45;
}
</style>
