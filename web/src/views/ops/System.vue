<template>
  <div>
    <PageShell :title="t('menu.system')" :loading="loading" :error="errorText" @clear-error="errorText = ''">
      <template #extra>
        <a-button @click="load">{{ t('common.refresh') }}</a-button>
      </template>

      <a-descriptions :column="1" bordered size="large" style="margin-bottom: 24px">
        <a-descriptions-item :label="t('system.consoleVersion')">{{ info.console_version || '—' }}</a-descriptions-item>
        <a-descriptions-item :label="t('system.coreUrl')">{{ info.core_base_url || '—' }}</a-descriptions-item>
        <a-descriptions-item :label="t('system.coreHealth')">
          <a-tag :color="info.core_health === 'ok' ? 'green' : 'red'">
            {{ info.core_health === 'ok' ? t('system.healthy') : t('system.unreachable') }}
          </a-tag>
        </a-descriptions-item>
        <a-descriptions-item :label="t('system.oidc')">
          <a-tag :color="oidc.enabled ? 'arcoblue' : 'gray'">
            {{ oidc.enabled ? t('system.oidcOn', { issuer: oidc.issuer }) : t('system.oidcOff') }}
          </a-tag>
        </a-descriptions-item>
        <a-descriptions-item :label="t('system.sessionBackend')">
          <a-tag :color="info.session_backend === 'redis' ? 'green' : 'orangered'">
            {{ info.session_backend || 'memory' }}
          </a-tag>
          <span v-if="info.redis_configured === 'true'" class="hint">
            {{ t('system.redisConfigured') }}
          </span>
        </a-descriptions-item>
      </a-descriptions>

      <h4 class="section">{{ t('system.brandSection') }}</h4>
      <a-form :model="brandForm" layout="vertical" style="max-width: 480px">
        <a-form-item :label="t('system.brandName')">
          <a-input v-model="brandForm.name" placeholder="gvos" />
        </a-form-item>
        <a-form-item :label="t('system.brandColor')">
          <a-input v-model="brandForm.color" placeholder="#0f6e56" allow-clear />
        </a-form-item>
        <a-form-item :label="t('system.brandLogo')">
          <a-input v-model="brandForm.logo" placeholder="https://cdn.example.com/logo.svg" allow-clear />
        </a-form-item>
        <a-form-item :label="t('system.brandDomain')">
          <a-input v-model="brandForm.domain" placeholder="console.example.com" allow-clear />
        </a-form-item>
        <a-space>
          <a-button type="primary" @click="saveBrand">{{ t('system.saveLocal') }}</a-button>
          <a-button @click="resetBrand">{{ t('system.resetDefault') }}</a-button>
        </a-space>
      </a-form>
    </PageShell>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Message } from '@arco-design/web-vue'
import { api, errText } from '@/api/ops'
import http from '@/api/client'
import PageShell from '@/components/PageShell.vue'
import { brand, persistBrand } from '@/config/brand'

const { t } = useI18n()

const info = ref<Record<string, string>>({})
const oidc = ref<{ enabled?: boolean; issuer?: string }>({})
const loading = ref(false)
const errorText = ref('')
const brandForm = reactive({
  name: brand.name,
  color: brand.color,
  logo: brand.logo,
  domain: brand.domain,
})

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    info.value = await api.systemInfo()
    const { data } = await http.get<{ enabled?: boolean; issuer?: string }>('/auth/oidc/config')
    oidc.value = data
  } catch (err) {
    errorText.value = errText(err)
    Message.error(errText(err))
  } finally {
    loading.value = false
  }
}

function saveBrand() {
  persistBrand({ ...brandForm })
  Message.success(t('system.brandSaved'))
  window.location.reload()
}

function resetBrand() {
  brandForm.name = 'gvos'
  brandForm.color = ''
  brandForm.logo = ''
  brandForm.domain = ''
  persistBrand({ ...brandForm })
  window.location.reload()
}

onMounted(load)
</script>

<style scoped>
.section {
  margin: 0 0 12px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-2);
}
.hint {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}
</style>