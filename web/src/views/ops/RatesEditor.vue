<template>
  <a-card title="费率编辑（整组替换）— FR-RATE-002">
    <a-alert type="warning" style="margin-bottom: 12px">
      PUT /v1/admin/rates 为<strong>整组替换</strong>语义：提交将完全替换现有费率表。
    </a-alert>
    <a-form :model="{}" layout="vertical">
      <a-form-item label="费率集 JSON（数组：prefix/price/init_dur/step_dur）">
        <a-textarea v-model="jsonText" :auto-size="{ minRows: 10, maxRows: 24 }" placeholder='[{"prefix":"86","price":0.06,"init_dur":60,"step_dur":6}]' />
      </a-form-item>
      <a-space>
        <a-button @click="format">校验并格式化</a-button>
        <a-button type="primary" :loading="submitting" @click="submit">提交替换</a-button>
      </a-space>
    </a-form>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Message, Modal } from '@arco-design/web-vue'
import { api, errText, type Rate } from '@/api/ops'

const jsonText = ref('[]')
const submitting = ref(false)

async function load() {
  try {
    const page = await api.rates()
    jsonText.value = JSON.stringify(page.items ?? [], null, 2)
  } catch (err) {
    Message.error(errText(err))
  }
}

function parse(): Rate[] | null {
  try {
    const parsed = JSON.parse(jsonText.value)
    if (!Array.isArray(parsed)) throw new Error('not array')
    return parsed
  } catch {
    Message.error('JSON 格式错误：需为对象数组')
    return null
  }
}

function format() {
  const parsed = parse()
  if (parsed) jsonText.value = JSON.stringify(parsed, null, 2)
}

function submit() {
  const parsed = parse()
  if (!parsed) return
  Modal.confirm({
    title: '确认整组替换费率',
    content: `将用 ${parsed.length} 条费率替换现有全部费率。此操作立即生效。`,
    okText: '确认替换',
    cancelText: '取消',
    onOk: async () => {
      submitting.value = true
      try {
        await api.putRates(parsed)
        Message.success('费率已更新')
        await load()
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
