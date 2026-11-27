<template>
  <a-card title="网关整组替换">
    <div class="nav">
      <a-button type="text" @click="router.push('/ops/gateways')">← 返回网关列表</a-button>
    </div>
    <a-alert type="warning" style="margin-bottom: 12px">
      <strong>将替换整套网关配置</strong>。提交前请核对 diff。
    </a-alert>
    <a-alert v-if="parseError" type="error" style="margin-bottom: 12px" :title="parseError" />

    <!-- Diff summary: removed / added / kept. -->
    <div v-if="diff" class="diff">
      <div>新增 <b class="add">{{ diff.added.length }}</b> · 移除 <b class="del">{{ diff.removed.length }}</b> · 保留 <b>{{ diff.kept }}</b></div>
      <ul v-if="diff.removed.length" class="del-list">
        <li v-for="id in diff.removed" :key="id">移除网关 {{ id }}</li>
      </ul>
    </div>

    <a-form :model="{}" layout="vertical">
      <a-form-item label="网关集 JSON（数组：id/addr/priority/enabled）">
        <a-textarea v-model="jsonText" :auto-size="{ minRows: 8, maxRows: 20 }" />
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

const router = useRouter()
const jsonText = ref('[]')
const original = ref<Gateway[]>([])
const diff = ref<{ added: Gateway[]; removed: string[]; kept: number } | null>(null)
const submitting = ref(false)
const parseError = ref('')

async function load() {
  try {
    const page = await api.gateways()
    original.value = page.items ?? []
    jsonText.value = JSON.stringify(original.value, null, 2)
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

function computeDiff() {
  const parsed = parse()
  if (!parsed) return
  const oldIds = new Set(original.value.map((g) => g.id))
  const newIds = new Set(parsed.map((g) => g.id))
  diff.value = {
    added: parsed.filter((g) => !oldIds.has(g.id)),
    removed: [...oldIds].filter((id) => !newIds.has(id)),
    kept: parsed.filter((g) => oldIds.has(g.id)).length,
  }
  Message.success('Diff 已更新')
}

function submit() {
  const parsed = parse()
  if (!parsed || !diff.value) return
  Modal.confirm({
    title: '整组替换网关',
    content: `新增 ${diff.value.added.length}，移除 ${diff.value.removed.length}，保留 ${diff.value.kept}。替换立即生效并影响路由。`,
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
.diff {
  margin-bottom: 12px;
  padding: 8px 12px;
  background: var(--color-fill-2);
  border-radius: 4px;
}
.add { color: rgb(var(--green-6)); }
.del { color: rgb(var(--red-6)); }
.del-list { margin: 4px 0 0 18px; color: rgb(var(--red-6)); }
</style>
