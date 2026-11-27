<template>
  <PageShell :title="t('teardown.title')" :loading="false">
    <a-alert type="warning" style="margin-bottom: 16px">
      {{ t('teardown.warning') }}
    </a-alert>
    <a-alert v-if="lastVia" type="info" style="margin-bottom: 16px">
      {{ t('teardown.lastVia', { via: lastVia }) }}
    </a-alert>

    <a-form :model="form" layout="vertical" style="max-width: 480px">
      <a-form-item :label="t('teardown.callId')" required>
        <a-input v-model="form.call_id" placeholder="call_id" allow-clear />
      </a-form-item>
      <a-form-item :label="t('teardown.reason')">
        <a-input v-model="form.reason" :placeholder="t('teardown.reasonPlaceholder')" allow-clear />
      </a-form-item>
      <a-space>
        <a-button type="primary" status="danger" :loading="submitting" @click="submit">
          {{ t('teardown.submit') }}
        </a-button>
        <a-button v-if="can('ops.dashboard.read')" type="outline" @click="router.push('/ops/realtime')">
          {{ t('dashboard.goRealtime') }}
        </a-button>
      </a-space>
    </a-form>
  </PageShell>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Message, Modal } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'
import { useSession } from '@/store/session'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()
const router = useRouter()
const session = useSession()

function can(permission: string): boolean {
  return session.can(permission)
}

const form = reactive({ call_id: '', reason: '' })
const submitting = ref(false)
const lastVia = ref('')

function submit() {
  const callId = form.call_id.trim()
  if (!callId) {
    Message.warning(t('teardown.needCallId'))
    return
  }
  Modal.confirm({
    title: t('teardown.confirmTitle'),
    content: t('teardown.confirmBody', { id: callId }),
    okText: t('teardown.submit'),
    cancelText: t('common.cancel'),
    onOk: async () => {
      submitting.value = true
      try {
        const { data } = await http.post<{ via?: string }>(
          `/ops/calls/${encodeURIComponent(callId)}/teardown`,
          { reason: form.reason.trim() || undefined },
        )
        lastVia.value = data.via || 'core'
        Message.success(t('teardown.ok'))
        form.call_id = ''
      } catch (err) {
        Message.error(errText(err))
      } finally {
        submitting.value = false
      }
    },
  })
}
</script>
