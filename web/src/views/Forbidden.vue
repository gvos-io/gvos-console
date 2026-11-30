<template>
  <div class="center-page">
    <a-result status="403" :title="t('error.FORBIDDEN')" :subtitle="t('forbidden.hint')">
      <template #extra>
        <a-space>
          <a-button type="primary" @click="goHome">{{ t('forbidden.goHome') }}</a-button>
          <a-button @click="goBack">{{ t('forbidden.goBack') }}</a-button>
        </a-space>
      </template>
    </a-result>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useSession } from '@/store/session'

const { t } = useI18n()
const router = useRouter()
const session = useSession()

function goHome() {
  router.push(session.isTenant ? '/portal/dashboard' : '/ops/dashboard')
}

function goBack() {
  router.back()
}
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
