<template>
  <PageShell
    title="网关列表"
    :loading="loading"
    :empty="!loading && !gws.length"
    empty-text="暂无网关"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <template #toolbar>
      <span class="meta">{{ t('gateways.count', { n: gws.length }) }}</span>
      <a-alert type="warning" banner style="flex: 1; min-width: 200px">
        {{ t('gateways.replaceWarning') }}
      </a-alert>
    </template>
    <template #extra>
      <a-button @click="load">{{ t('common.refresh') }}</a-button>
      <a-button v-if="can('ops.gateways.write')" type="primary" status="danger" @click="openEditor">
        {{ t('gateways.replaceAll') }}
      </a-button>
    </template>

    <a-table v-if="gws.length" :data="gws" :pagination="false" row-key="id" size="medium">
      <template #columns>
        <a-table-column title="ID" data-index="id" :width="120" />
        <a-table-column :title="t('gateways.addr')" data-index="addr" />
        <a-table-column :title="t('gateways.priority')" data-index="priority" :width="90" />
        <a-table-column title="状态" :width="90">
          <template #cell="{ record }">
            <a-tag :color="record.enabled ? 'green' : 'gray'">
              {{ record.enabled ? t('gateways.enabled') : t('gateways.disabled') }}
            </a-tag>
          </template>
        </a-table-column>
        <a-table-column title="操作" :width="90">
          <template #cell="{ record }">
            <a-popconfirm
              v-if="can('ops.gateways.write')"
              content="确认删除该网关？"
              type="warning"
              @ok="del(record.id)"
            >
              <a-button size="mini" status="danger" type="text">{{ t('common.delete') }}</a-button>
            </a-popconfirm>
          </template>
        </a-table-column>
      </template>
    </a-table>
  </PageShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import { api, errText, type Gateway } from '@/api/ops'
import { useSession } from '@/store/session'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()
const router = useRouter()
const session = useSession()
const gws = ref<Gateway[]>([])
const loading = ref(false)
const errorText = ref('')

function can(permission: string): boolean {
  return session.can(permission)
}

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const page = await api.gateways()
    gws.value = page.items ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errorText.value)
  } finally {
    loading.value = false
  }
}

async function del(id: string) {
  try {
    await api.deleteGateway(id)
    Message.success('已删除')
    await load()
  } catch (err) {
    Message.error(errText(err))
  }
}

function openEditor() {
  router.push('/ops/gateways-editor')
}

onMounted(load)
</script>

<style scoped>
.meta {
  color: var(--color-text-3);
  font-size: 13px;
  white-space: nowrap;
}
</style>
