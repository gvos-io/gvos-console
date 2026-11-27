<template>
  <div class="rec-page">
    <a-card title="全局录音开关" style="margin-bottom: 16px">
      <a-space size="large">
        <a-switch :model-value="enabled" :loading="toggling" @change="toggle">
          <template #checked>已开启</template>
          <template #unchecked>已关闭</template>
        </a-switch>
        <span class="hint">切换立即影响后续通话；已有录音不受影响</span>
      </a-space>
    </a-card>

    <a-card title="录音回放">
      <a-form :model="{}" layout="inline" style="margin-bottom: 12px">
        <a-form-item label="Call ID">
          <a-input v-model="callId" placeholder="输入通话 ID 查询录音轨" style="width: 280px" allow-clear />
        </a-form-item>
        <a-button type="primary" :loading="searching" @click="search">查询</a-button>
      </a-form>
      <div v-if="tracks.length">
        <a-space direction="vertical" fill style="width: 100%">
          <div v-for="t in tracks" :key="t" class="track">
            <span class="track-name">{{ t }}</span>
            <audio :src="recordingUrl(callId, t)" controls preload="none" />
            <a-button size="small" :href="recordingUrl(callId, t)" :download="`rec-${callId}-${t}`">下载</a-button>
          </div>
        </a-space>
      </div>
      <a-empty v-else-if="searched" description="该通话无录音" />
    </a-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { api, errText, recordingUrl } from '@/api/ops'

const route = useRoute()
const enabled = ref(false)
const toggling = ref(false)
const callId = ref(String(route.query.call_id ?? ''))
const tracks = ref<string[]>([])
const searched = ref(false)
const searching = ref(false)

async function load() {
  try {
    const info = await api.recordingInfo()
    enabled.value = !!info.enabled
  } catch (err) {
    Message.error(errText(err))
  }
}

function toggle() {
  Modal.confirm({
    title: '切换全局录音',
    content: `确定${enabled.value ? '关闭' : '开启'}全局录音？`,
    onOk: async () => {
      toggling.value = true
      try {
        const info = await api.setRecording(!enabled.value)
        enabled.value = !!info.enabled
        Message.success('已更新')
      } catch (err) {
        Message.error(errText(err))
      } finally {
        toggling.value = false
      }
    },
  })
}

async function search() {
  if (!callId.value.trim()) {
    Message.warning('请输入 Call ID')
    return
  }
  searching.value = true
  searched.value = false
  try {
    const result = await api.recordingTracks(callId.value.trim())
    tracks.value = result.tracks ?? []
    searched.value = true
  } catch (err) {
    Message.error(errText(err))
    tracks.value = []
  } finally {
    searching.value = false
  }
}

onMounted(async () => {
  await load()
  if (callId.value.trim()) await search()
})
</script>

<style scoped>
.hint { color: var(--color-text-3); font-size: 12px; }
.track {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 0;
}
.track-name { min-width: 80px; color: var(--color-text-2); }
</style>
