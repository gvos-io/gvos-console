<template>
  <a-card :title="t('portal.settingsTitle')">
    <a-descriptions :column="1" bordered size="large" class="profile">
      <a-descriptions-item :label="t('users.username')">{{ session.user?.username || '—' }}</a-descriptions-item>
      <a-descriptions-item :label="t('users.displayName')">{{ session.user?.display_name || '—' }}</a-descriptions-item>
      <a-descriptions-item :label="t('users.tenant')">{{ session.user?.tenant_id || '—' }}</a-descriptions-item>
      <a-descriptions-item :label="t('users.roles')">{{ (session.user?.roles ?? []).join(', ') || '—' }}</a-descriptions-item>
    </a-descriptions>

    <a-divider />

    <a-form :model="{}" layout="vertical" class="prefs">
      <a-form-item :label="t('portal.locale')">
        <a-radio-group :model-value="locale" @update:model-value="onLocale">
          <a-radio value="zh-CN">中文</a-radio>
          <a-radio value="en-US">English</a-radio>
        </a-radio-group>
      </a-form-item>
      <a-form-item :label="t('portal.brandNote')">
        <div class="gvos-soft-box">{{ brandName }}</div>
      </a-form-item>
    </a-form>
  </a-card>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSession } from '@/store/session'
import { brand } from '@/config/brand'
import { currentLocale, setLocale } from '@/i18n'
import type { Locale } from '@/config/brand'

const { t } = useI18n()
const session = useSession()
const brandName = brand.name
const locale = computed(() => currentLocale())

function onLocale(v: string | number | boolean) {
  setLocale(String(v) as Locale)
}
</script>

<style scoped>
.profile {
  max-width: 640px;
}
.prefs {
  max-width: 420px;
}
</style>
