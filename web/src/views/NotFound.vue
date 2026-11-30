<template>
  <div class="center-page">
    <a-result status="404" :subtitle="t('error.NOT_FOUND')">
      <template #extra>
        <a-button type="primary" @click="$router.push('/')">{{ t('forbidden.goHome') }}</a-button>
      </template>
    </a-result>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>

<style scoped>
.center-page {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 32px;
  background: var(--gvos-canvas);
}
</style>
