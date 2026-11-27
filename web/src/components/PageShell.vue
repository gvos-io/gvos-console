<template>
  <a-card :title="title">
    <div v-if="$slots.toolbar || $slots.extra" class="toolbar">
      <div class="toolbar-left">
        <slot name="toolbar" />
      </div>
      <div class="toolbar-right">
        <slot name="extra" />
      </div>
    </div>

    <a-alert v-if="error" type="error" :title="error" closable class="page-alert" @close="$emit('clear-error')" />

    <a-spin :loading="loading" style="width: 100%; display: block">
      <slot v-if="!empty" />
      <a-empty v-else :description="emptyText || t('common.empty')" />
    </a-spin>
  </a-card>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{
  title: string
  loading?: boolean
  empty?: boolean
  emptyText?: string
  error?: string
}>()

defineEmits<{ 'clear-error': [] }>()

const { t } = useI18n()
</script>

<style scoped>
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}
.toolbar-left,
.toolbar-right {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}
.page-alert {
  margin-bottom: 12px;
}
</style>
