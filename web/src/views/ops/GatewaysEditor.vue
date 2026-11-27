<template>
  <a-card title="网关整组替换">
    <div class="nav">
      <a-button type="text" @click="router.push('/ops/gateways')">← 返回网关列表</a-button>
    </div>
    <a-alert type="warning" style="margin-bottom: 12px">
      <strong>将替换整套网关配置</strong>。提交前请核对 diff。
    </a-alert>
    <a-alert v-if="parseError" type="error" style="margin-bottom: 12px" :title="parseError" />

    <ConfigReplaceDiff :diff="diff" label="网关 Diff" show-added />

    <a-form :model="{}" layout="vertical">
      <a-form-item label="网关集 JSON（数组：id/addr/priority/enabled）">
        <a-textarea v-model="jsonText" :auto-size="{ minRows: 8, maxRows: 20 }" @change="onEdit" />
      </a-form-item>
      <a-space>
        <a-button @click="computeDiff">计算 Diff</a-button>
        <a-button type="primary" status="danger" :disabled="!diff" :loading="submitting" @click="submit">
          确认整组替换
        </a-button>
      </a-space>
    </a-form>
  </a-card>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { api, errText, type Gateway } from '@/api/ops'
import ConfigReplaceDiff from '@/components/ConfigReplaceDiff.vue'
import { diffKeyedArrays, diffSummary, type ConfigDiffResult } from '@/utils/configDiff'

const KEYS = ['id']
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
  Message.success('Diff 已更新')
}

function submit() {
  const parsed = parse()
  if (!parsed || !diff.value) return
  Modal.confirm({
    title: '整组替换网关',
    content: `${diffSummary(diff.value)}。替换立即生效并影响路由。`,
    okText: '确认替换',
    cancelText: '取消',
    onOk: async () => {
      submitting.value = true
      try {
        await api.putGateways(parsed)
        Message.success('网关集已替换')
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
