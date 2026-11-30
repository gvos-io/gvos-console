<template>
  <div class="login-page">
    <div class="login-stage">
      <div class="intro">
        <div class="brand-row">
          <span class="mark" aria-hidden="true">
            <svg viewBox="0 0 16 16" width="22" height="22">
              <rect width="16" height="16" rx="4" fill="currentColor" />
              <path
                d="M3.5 11.5V8.5M8 11.5V5M12.5 11.5V3.5"
                stroke="#fff"
                stroke-width="1.6"
                stroke-linecap="round"
              />
            </svg>
          </span>
          <span class="brand">{{ brandName }}</span>
        </div>
        <h1>{{ t('login.heroTitle') }}</h1>
        <p>{{ t('login.brandTag') }}</p>
      </div>

      <div class="login-card">
        <h2>{{ t('common.login') }}</h2>
        <p class="lead">{{ t('login.sharedEntry') }}</p>
        <a-form :model="form" layout="vertical" @submit="onSubmit">
          <a-form-item field="username" :label="t('login.username')">
            <a-input v-model="form.username" :placeholder="t('login.username')" allow-clear size="large" />
          </a-form-item>
          <a-form-item field="password" :label="t('login.password')">
            <a-input-password
              v-model="form.password"
              :placeholder="t('login.password')"
              allow-clear
              size="large"
            />
          </a-form-item>
          <a-button type="primary" html-type="submit" long size="large" :loading="loading">
            {{ t('common.login') }}
          </a-button>
        </a-form>
        <div class="locale-switch">
          <a-button size="mini" type="text" @click="toggleLocale()">
            {{ locale === 'zh-CN' ? 'English' : '中文' }}
          </a-button>
        </div>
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
  padding: 32px;
  background: var(--gvos-canvas);
}

.login-stage {
  width: min(920px, 100%);
  display: grid;
  grid-template-columns: 1.05fr 0.95fr;
  gap: 28px;
  align-items: stretch;
}

@media (max-width: 800px) {
  .login-stage {
    grid-template-columns: 1fr;
  }
  .intro {
    padding: 8px 4px 0;
  }
}

.intro {
  padding: 28px 8px;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.brand-row {
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--gvos-brand);
  margin-bottom: 22px;
}

.mark {
  display: grid;
  place-items: center;
}

.brand {
  font-size: 22px;
  font-weight: 650;
  color: var(--gvos-ink);
  letter-spacing: -0.01em;
}

.intro h1 {
  margin: 0;
  font-size: 34px;
  line-height: 1.25;
  font-weight: 650;
  letter-spacing: -0.03em;
  color: var(--gvos-ink);
}

.intro p {
  margin: 12px 0 0;
  color: var(--gvos-muted);
  font-size: 15px;
  line-height: 1.5;
  max-width: 28em;
}

.login-card {
  padding: 32px 28px 22px;
  background: var(--gvos-surface);
  border: 1px solid var(--gvos-line);
  border-radius: 20px;
  box-shadow: var(--gvos-shadow);
}

.login-card h2 {
  margin: 0;
  font-size: 22px;
  font-weight: 650;
  color: var(--gvos-ink);
}

.lead {
  margin: 6px 0 22px;
  color: var(--gvos-muted);
  font-size: 13px;
}

.locale-switch {
  margin-top: 14px;
  text-align: center;
}
</style>
