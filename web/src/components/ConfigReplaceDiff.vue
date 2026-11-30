<template>
  <div v-if="diff" class="config-diff">
    <div class="summary">
      <span>{{ label }}：</span>
      <span>新增 <b class="add">{{ diff.added.length }}</b></span>
      <span>· 移除 <b class="del">{{ diff.removed.length }}</b></span>
      <span>· 变更 <b class="chg">{{ diff.changed.length }}</b></span>
      <span>· 保留 <b>{{ diff.kept }}</b></span>
    </div>
    <ul v-if="diff.removed.length" class="del-list">
      <li v-for="id in diff.removed" :key="'rm-' + id">移除 {{ id }}</li>
    </ul>
    <ul v-if="diff.added.length && showAdded" class="add-list">
      <li v-for="id in diff.added" :key="'ad-' + id">新增 {{ id }}</li>
    </ul>
    <ul v-if="diff.changed.length" class="chg-list">
      <li v-for="id in diff.changed" :key="'ch-' + id">变更 {{ id }}</li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import type { ConfigDiffResult } from '@/utils/configDiff'

withDefaults(
  defineProps<{
    diff: ConfigDiffResult | null
    label?: string
    showAdded?: boolean
  }>(),
  {
    label: 'Diff',
    showAdded: false,
  },
)
</script>

<style scoped>
.config-diff {
  margin-bottom: 12px;
  padding: 14px 16px;
  background: #f7faf8;
  border: 1px solid var(--gvos-line);
  border-radius: 12px;
  font-size: 13px;
}
.summary {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 8px;
}
.add { color: rgb(var(--green-6)); }
.del { color: rgb(var(--red-6)); }
.chg { color: rgb(var(--orange-6)); }
.del-list,
.add-list,
.chg-list {
  margin: 4px 0 0 18px;
}
.del-list { color: rgb(var(--red-6)); }
.add-list { color: rgb(var(--green-6)); }
.chg-list { color: rgb(var(--orange-6)); }
</style>
