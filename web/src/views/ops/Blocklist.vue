<template>
  <div>
    <PageShell
      title="黑名单"
      :loading="loading"
      :empty="!loading && !entries.length"
      empty-text="黑名单为空"
      :error="errorText"
      @clear-error="errorText = ''"
    >
      <template #extra>
        <a-button type="primary" @click="creating = true">新增</a-button>
        <a-button @click="load">刷新</a-button>
      </template>

      <a-table v-if="entries.length" :data="entries" :pagination="false" row-key="id" size="medium">
        <template #columns>
          <a-table-column title="ID（scope:pattern）" data-index="id" :width="200" />
          <a-table-column title="类型" data-index="kind" :width="100" />
          <a-table-column title="范围" data-index="scope" :width="100" />
          <a-table-column title="模式" data-index="pattern" />
          <a-table-column title="操作" :width="90">
            <template #cell="{ record }">
              <a-popconfirm content="确认删除该条目？" type="warning" @ok="del(record.id)">
                <a-button size="mini" status="danger" type="text">删除</a-button>
              </a-popconfirm>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </PageShell>

    <a-modal v-model:visible="creating" title="新增黑名单" @before-ok="create" unmount-on-close>
      <a-form :model="form" layout="vertical">
        <a-form-item label="类型" required>
          <a-radio-group v-model="form.kind">
            <a-radio value="black">black（黑名单）</a-radio>
            <a-radio value="white">white（白名单）</a-radio>
          </a-radio-group>
        </a-form-item>
        <a-form-item label="范围" required>
          <a-select v-model="form.scope">
            <a-option value="src">src（主叫）</a-option>
            <a-option value="dest">dest（被叫）</a-option>
          </a-select>
        </a-form-item>
        <a-form-item label="模式（号码/前缀）" required>
          <a-input v-model="form.pattern" placeholder="如 86139 或 00852" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { api, errText, type BlocklistEntry } from '@/api/ops'
import PageShell from '@/components/PageShell.vue'

const entries = ref<BlocklistEntry[]>([])
const loading = ref(false)
const errorText = ref('')
const creating = ref(false)
const form = reactive({ kind: 'black', scope: 'dest', pattern: '' })

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const page = await api.blocklist()
    entries.value = page.items ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

async function create() {
  if (!form.pattern.trim()) {
    Message.error('模式不能为空')
    return false
  }
  try {
    await api.addBlocklist({ kind: form.kind, scope: form.scope, pattern: form.pattern.trim() })
    Message.success('已添加')
    await load()
    return true
  } catch (err) {
    Message.error(errText(err))
    return false
  }
}

async function del(id: string) {
  try {
    await api.deleteBlocklist(id)
    Message.success('已删除')
    await load()
  } catch (err) {
    Message.error(errText(err))
  }
}

onMounted(load)
</script>
