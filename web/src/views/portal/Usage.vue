<template>
  <PageShell
    :title="t('portal.usageTitle')"
    :loading="loading"
    :empty="!loading && !rows.length && !raw"
    :error="errorText"
    @clear-error="errorText = ''"
  >
    <template #extra>
      <a-button @click="load">{{ t('common.refresh') }}</a-button>
    </template>

    <a-table v-if="rows.length" :data="rows" :pagination="false" row-key="_i" size="medium">
      <template #columns>
        <a-table-column v-for="col in cols" :key="col" :title="col" :data-index="col" />
      </template>
    </a-table>
    <pre v-else-if="raw" class="raw">{{ raw }}</pre>
  </PageShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import { portal, errText } from '@/api/portal'
import PageShell from '@/components/PageShell.vue'

const { t } = useI18n()
const loading = ref(false)
const errorText = ref('')
const usage = ref<unknown>(null)

const rows = computed(() => {
  const u = usage.value
  if (!u || typeof u !== 'object') return [] as Record<string, unknown>[]
  const obj = u as Record<string, unknown>
  const items = obj.items ?? obj.usage ?? obj.data
  if (!Array.isArray(items)) return []
  return items.map((row, i) =>
    typeof row === 'object' && row ? { ...(row as Record<string, unknown>), _i: i } : { value: row, _i: i },
  )
})

const cols = computed(() => {
  const keys = new Set<string>()
  for (const row of rows.value) {
    Object.keys(row).forEach((k) => {
      if (k !== '_i') keys.add(k)
    })
  }
  return [...keys]
})

const raw = computed(() => {
  if (rows.value.length || !usage.value) return ''
  try {
    return JSON.stringify(usage.value, null, 2)
  } catch {
    return String(usage.value)
  }
})

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    usage.value = await portal.packageUsage()
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errorText.value)
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.raw {
  margin: 0;
  padding: 14px 16px;
  background: #f7faf8;
  border: 1px solid var(--gvos-line);
  border-radius: 12px;
  font-size: 12px;
  overflow: auto;
  max-height: 420px;
}
</style>
