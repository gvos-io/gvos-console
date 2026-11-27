<template>
  <PageShell
    :title="t('menu.registrations')"
    :loading="loading"
    :empty="!loading && !filtered.length"
    :empty-text="t('registrations.empty')"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <template #toolbar>
      <a-input-search v-model="keyword" :placeholder="t('registrations.filterPlaceholder')" style="width: 240px" search-button allow-clear />
    </template>
    <template #extra>
      <a-button @click="load">{{ t('common.refresh') }}</a-button>
    </template>

    <a-table v-if="filtered.length" :data="filtered" :pagination="false" row-key="aor" size="medium">
      <template #columns>
        <a-table-column title="AOR" data-index="aor" :width="280" />
        <a-table-column title="Contact" data-index="contact" />
        <a-table-column :title="t('common.status')" :width="100">
          <template #cell="{ record }">
            <a-tag :color="record.expires && record.expires > 0 ? 'green' : 'gray'">
              {{ record.expires && record.expires > 0 ? t('registrations.online') : t('registrations.expired') }}
            </a-tag>
          </template>
        </a-table-column>
      </template>
    </a-table>
  </PageShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import { api, errText } from '@/api/ops'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()

const rows = ref<Record<string, unknown>[]>([])
const keyword = ref('')
const loading = ref(false)
const errorText = ref('')

const filtered = computed(() =>
  keyword.value
    ? rows.value.filter((r) => JSON.stringify(r).includes(keyword.value))
    : rows.value,
)

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const page = await api.registrations()
    rows.value = page.items ?? []
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>