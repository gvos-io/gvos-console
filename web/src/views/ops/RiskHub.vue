<template>
  <div class="risk-hub gvos-stack">
    <div>
      <div class="page-kicker">{{ t('menu.gRisk') }}</div>
      <a-tabs :active-key="active" type="rounded" @change="onTab">
        <a-tab-pane v-for="tab in tabs" :key="tab.key" :title="tab.title" />
      </a-tabs>
    </div>
    <router-view />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useSession } from '@/store/session'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const session = useSession()

function can(permission: string): boolean {
  return session.can(permission)
}

const tabs = computed(() => {
  const list: { key: string; path: string; title: string }[] = []
  if (can('ops.risk.read')) list.push({ key: 'rules', path: '/ops/risk/rules', title: t('menu.riskRules') })
  if (can('ops.blocklist.read')) list.push({ key: 'blocklist', path: '/ops/risk/blocklist', title: t('menu.blocklist') })
  if (can('ops.ipallow.read')) list.push({ key: 'ipallow', path: '/ops/risk/ipallow', title: t('menu.ipallow') })
  return list
})

const active = computed(() => {
  const p = route.path
  if (p.includes('blocklist')) return 'blocklist'
  if (p.includes('ipallow')) return 'ipallow'
  return 'rules'
})

function onTab(key: string | number) {
  const hit = tabs.value.find((x) => x.key === String(key))
  if (hit) router.push(hit.path)
}

onMounted(() => {
  const ok = tabs.value.some((x) => route.path === x.path || route.path.startsWith(x.path + '/'))
  if (!ok && tabs.value[0]) router.replace(tabs.value[0].path)
})
</script>

<style scoped>
.page-kicker {
  font-size: 12px;
  color: var(--gvos-muted);
  margin-bottom: 10px;
}
</style>
