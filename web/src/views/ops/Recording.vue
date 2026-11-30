<template>
  <div class="rec-page gvos-stack">
    <a-card :title="t('recording.globalSwitch')">
      <a-space size="large">
        <a-switch :model-value="enabled" :loading="toggling" @change="toggle">
          <template #checked>{{ t('recording.on') }}</template>
          <template #unchecked>{{ t('recording.off') }}</template>
        </a-switch>
        <span class="hint">{{ t('recording.switchHint') }}</span>
      </a-space>
    </a-card>

    <a-card :title="t('recording.playback')">
      <a-form :model="{}" layout="inline" class="search">
        <a-form-item :label="t('recording.callId')">
          <a-input v-model="callId" placeholder="输入通话 ID 查询录音轨" style="width: 280px" allow-clear />
        </a-form-item>
        <a-button type="primary" :loading="searching" @click="search">{{ t('recording.search') }}</a-button>
      </a-form>
      <div v-if="tracks.length" class="tracks">
        <div v-for="tr in tracks" :key="tr" class="track">
          <span class="track-name">{{ tr }}</span>
          <audio :src="recordingUrl(callId, tr)" controls preload="none" />
          <a-button size="small" :href="recordingUrl(callId, tr)" :download="`rec-${callId}-${tr}`">
            {{ t('common.download') }}
          </a-button>
        </div>
      </div>
      <a-empty v-else-if="searched" :description="t('recording.noRecording')" />
    </a-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Message, Modal } from '@arco-design/web-vue'
import { api, errText, recordingUrl } from '@/api/ops'

const { t } = useI18n()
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
  tracks.value = []
  try {
    const info = await api.recordingTracks(callId.value.trim())
    tracks.value = info.tracks ?? []
    searched.value = true
  } catch (err) {
    Message.error(errText(err))
  } finally {
    searching.value = false
  }
}

onMounted(() => {
  load()
  if (callId.value.trim()) search()
})
</script>

<style scoped>
.rec-page {
  max-width: 760px;
}
.hint {
  color: var(--gvos-muted);
  font-size: 12px;
  line-height: 1.45;
}
.search {
  margin-bottom: 14px;
}
.tracks {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.track {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  padding: 12px 14px;
  border-radius: 12px;
  background: #f7faf8;
  border: 1px solid var(--gvos-line);
}
.track-name {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  min-width: 80px;
}
</style>
