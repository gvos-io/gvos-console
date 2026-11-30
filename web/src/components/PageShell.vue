<template>
  <a-card class="page-shell" :bordered="true" :aria-label="title">
    <div v-if="$slots.extra || $slots.toolbar || subtitle" class="shell-top">
      <div class="shell-head">
        <p v-if="subtitle" class="shell-sub">{{ subtitle }}</p>
        <div v-else class="shell-spacer" />
        <div v-if="$slots.extra" class="shell-extra">
          <slot name="extra" />
        </div>
      </div>

      <div v-if="$slots.toolbar" class="toolbar">
        <div class="toolbar-left">
          <slot name="toolbar" />
        </div>
      </div>
    </div>

    <a-alert
      v-if="error"
      type="error"
      :title="error"
      closable
      class="page-alert"
      @close="$emit('clear-error')"
    />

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
  subtitle?: string
  loading?: boolean
  empty?: boolean
  emptyText?: string
  error?: string
}>()

defineEmits<{ 'clear-error': [] }>()

const { t } = useI18n()
</script>

<style scoped>
.page-shell {
  border-radius: var(--gvos-radius);
}

.page-shell :deep(.arco-card-body) {
  padding-top: 16px !important;
}

.shell-top {
  margin-bottom: 14px;
}

.shell-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.shell-spacer {
  flex: 1;
}

.shell-sub {
  margin: 0;
  font-size: 13px;
  color: var(--gvos-muted);
  flex: 1;
}

.shell-extra {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}

.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  margin-top: 12px;
  flex-wrap: wrap;
}

.toolbar-left {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}

.page-alert {
  margin-bottom: 12px;
}
</style>
