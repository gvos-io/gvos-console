<template>
  <div class="login-page">
    <div class="login-card">
      <div class="brand">{{ brandName }}</div>
      <div class="sub">{{ t('login.brandTag') }}</div>
      <a-form :model="form" layout="vertical" @submit="onSubmit">
        <a-form-item field="username" :label="t('login.username')">
          <a-input v-model="form.username" :placeholder="t('login.username')" allow-clear />
        </a-form-item>
        <a-form-item field="password" :label="t('login.password')">
          <a-input-password v-model="form.password" :placeholder="t('login.password')" allow-clear />
        </a-form-item>
        <a-button type="primary" html-type="submit" long :loading="loading">{{ t('common.login') }}</a-button>
      </a-form>
      <div class="locale-switch">
        <a-button size="mini" type="text" @click="toggleLocale()">
          {{ locale === 'zh-CN' ? 'English' : '中文' }}
        </a-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { useI18n } from 'vue-i18n'
import { login } from '@/api/client'
import { currentLocale, errTextI18n, toggleLocale } from '@/i18n'
import { brand } from '@/config/brand'
import { useSession } from '@/store/session'

const router = useRouter()
const route = useRoute()
const session = useSession()
const { t } = useI18n()
const locale = computed(() => currentLocale())

const brandName = brand.name
const form = ref({ username: '', password: '' })
const loading = ref(false)

async function onSubmit() {
  if (!form.value.username || !form.value.password) {
    Message.warning(t('login.needInput'))
    return
  }
  loading.value = true
  try {
    const result = await login(form.value.username, form.value.password)
    session.set(result.access_token, result.user, result.refresh_token)
    // Tenant users land in the portal; ops users land in the console.
    const target = result.user.tenant_id ? '/portal/dashboard' : '/ops/dashboard'
    router.push((route.query.redirect as string) || target)
  } catch (err) {
    Message.error(errTextI18n(err))
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--color-fill-2);
}
.login-card {
  width: 360px;
  padding: 36px 32px 20px;
  background: var(--color-bg-2);
  border-radius: 8px;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.08);
}
.brand {
  font-size: 28px;
  font-weight: 600;
  letter-spacing: 1px;
  color: rgb(var(--primary-6));
}
.sub {
  margin: 4px 0 24px;
  color: var(--color-text-3);
}
.locale-switch {
  margin-top: 12px;
  text-align: center;
}
</style>
