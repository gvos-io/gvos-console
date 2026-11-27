<template>
  <div>
    <PageShell
      :title="t('axb.pageTitle')"
      :loading="loading"
      :empty="!loading && !binds.length"
      :empty-text="t('axb.empty')"
      :error="errorText"
      @clear-error="errorText = ''"
    >
      <template #extra>
        <a-button type="primary" @click="creating = true">{{ t('axb.create') }}</a-button>
        <a-button @click="load">{{ t('common.refresh') }}</a-button>
      </template>

      <a-table v-if="binds.length" :data="binds" :pagination="false" row-key="id" size="medium">
        <template #columns>
          <a-table-column title="ID" data-index="id" :width="100" />
          <a-table-column :title="t('axb.colA')" data-index="a" :width="150" />
          <a-table-column :title="t('axb.colX')" data-index="x" :width="150" />
          <a-table-column :title="t('axb.colB')" data-index="b" :width="150" />
          <a-table-column :title="t('common.actions')" :width="90">
            <template #cell="{ record }">
              <a-popconfirm :content="t('axb.unbindConfirm')" type="warning" @ok="unbind(record.id)">
                <a-button size="mini" status="danger" type="text">{{ t('axb.unbind') }}</a-button>
              </a-popconfirm>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </PageShell>

    <a-modal v-model:visible="creating" :title="t('axb.createTitle')" @before-ok="create" unmount-on-close>
      <a-form :model="form" layout="vertical">
        <a-form-item :label="t('axb.labelA')" required>
          <a-input v-model="form.a" placeholder="如 13900001111" />
        </a-form-item>
        <a-form-item :label="t('axb.labelB')" required>
          <a-input v-model="form.b" placeholder="如 13900002222" />
        </a-form-item>
        <a-form-item :label="t('axb.ttlMinutes')">
          <a-input-number v-model="form.ttlMinutes" :min="1" :max="1440" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import http, { errText } from '@/api/client'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()

interface Bind {
  id: string
  a?: string
  x?: string
  b?: string
}

const binds = ref<Bind[]>([])
const loading = ref(false)
const errorText = ref('')
const creating = ref(false)
const form = reactive({ a: '', b: '', ttlMinutes: 60 })

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const { data } = await http.get<{ items: Bind[] }>('/ops/axb/bindings')
    binds.value = data.items ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

async function create() {
  if (!form.a.trim() || !form.b.trim()) {
    Message.error('A/B 号必填')
    return false
  }
  try {
    const { data } = await http.post<Bind>('/ops/axb/bindings', {
      a: form.a.trim(),
      b: form.b.trim(),
      ttl_minutes: form.ttlMinutes,
    })
    Message.success(`已绑定，隐私号 X：${data.x ?? '见列表'}`)
    await load()
    return true
  } catch (err) {
    Message.error(errText(err))
    return false
  }
}

async function unbind(id: string) {
  try {
    await http.delete(`/ops/axb/bindings/${encodeURIComponent(id)}`)
    Message.success('已解绑')
    await load()
  } catch (err) {
    Message.error(errText(err))
  }
}

onMounted(load)
</script>