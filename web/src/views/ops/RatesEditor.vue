<template>
  <a-card title="费率编辑（整组替换）">
    <div class="nav">
      <a-button type="text" @click="router.push('/ops/rates')">← 返回费率表</a-button>
    </div>
    <a-alert type="warning" style="margin-bottom: 12px">
      {{ t('rates.replaceWarning') }}
    </a-alert>
    <a-alert v-if="parseError" type="error" style="margin-bottom: 12px" :title="parseError" />
    <a-form :model="{}" layout="vertical">
      <a-form-item :label="t('rates.jsonPlaceholder')">
        <a-textarea
          v-model="jsonText"
          :auto-size="{ minRows: 10, maxRows: 24 }"
          placeholder='[{"prefix":"86","price":0.06,"init_dur":60,"step_dur":6}]'
          @change="parseError = ''"
        />
      </a-form-item>
      <a-space>
        <a-button @click="format">{{ t('rates.validate') }}</a-button>
        <a-button type="primary" :loading="submitting" @click="submit">{{ t('rates.submit') }}</a-button>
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

const { t } = useI18n()
const router = useRouter()
const jsonText = ref('[]')
const submitting = ref(false)
const parseError = ref('')
const parsedCount = ref(-1)

async function load() {
  try {
    const page = await api.rates()
    jsonText.value = JSON.stringify(page.items ?? [], null, 2)
    parsedCount.value = (page.items ?? []).length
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
    return null
  }
}

function format() {
  const parsed = parse()
  if (parsed) {
    jsonText.value = JSON.stringify(parsed, null, 2)
    Message.success(t('rates.validOk'))
  }
}

function submit() {
  const parsed = parse()
  if (!parsed) return
  Modal.confirm({
    title: t('rates.confirmReplace'),
    content: `将用 ${parsed.length} 条费率替换现有全部费率。此操作立即生效。`,
    okText: '确认替换',
    cancelText: t('common.cancel'),
    onOk: async () => {
      submitting.value = true
      try {
        await api.putRates(parsed)
        Message.success('费率已更新')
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
  margin: -4px 0 8px;
}
.hint {
  margin-top: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}
</style>
