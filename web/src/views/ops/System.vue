<template>
  <div>
    <PageShell title="系统信息" :loading="loading" :error="errorText" @clear-error="errorText = ''">
      <template #extra>
        <a-button @click="load">刷新</a-button>
      </template>

      <a-descriptions :column="1" bordered size="large" style="margin-bottom: 24px">
        <a-descriptions-item label="console 版本">{{ info.console_version || '—' }}</a-descriptions-item>
        <a-descriptions-item label="core 地址">{{ info.core_base_url || '—' }}</a-descriptions-item>
        <a-descriptions-item label="core 健康">
          <a-tag :color="info.core_health === 'ok' ? 'green' : 'red'">
            {{ info.core_health === 'ok' ? '正常' : '不可达' }}
          </a-tag>
        </a-descriptions-item>
        <a-descriptions-item label="OIDC / SSO">
          <a-tag :color="oidc.enabled ? 'arcoblue' : 'gray'">
            {{ oidc.enabled ? `已配置：${oidc.issuer}` : '未启用（密码登录）' }}
          </a-tag>
        </a-descriptions-item>
        <a-descriptions-item label="会话后端">
          <a-tag :color="info.session_backend === 'redis' ? 'green' : 'orangered'">
            {{ info.session_backend || 'memory' }}
          </a-tag>
          <span v-if="info.redis_configured === 'true' || info.redis_configured === true" class="hint">
            （REDIS_URL 已配置）
          </span>
        </a-descriptions-item>
      </a-descriptions>

      <h4 class="section">白标外观</h4>
      <a-form :model="brandForm" layout="vertical" style="max-width: 480px">
        <a-form-item label="品牌名">
          <a-input v-model="brandForm.name" placeholder="gvos" />
        </a-form-item>
        <a-form-item label="主题色">
          <a-input v-model="brandForm.color" placeholder="#0f6e56" allow-clear />
        </a-form-item>
        <a-form-item label="Logo URL">
          <a-input v-model="brandForm.logo" placeholder="https://cdn.example.com/logo.svg" allow-clear />
        </a-form-item>
        <a-form-item label="域名提示">
          <a-input v-model="brandForm.domain" placeholder="console.example.com" allow-clear />
        </a-form-item>
        <a-space>
          <a-button type="primary" @click="saveBrand">保存到本机</a-button>
          <a-button @click="resetBrand">恢复默认</a-button>
        </a-space>
      </a-form>
    </PageShell>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { api, errText } from '@/api/ops'
import http from '@/api/client'
import PageShell from '@/components/PageShell.vue'
import { brand, persistBrand } from '@/config/brand'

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
  Message.success('已保存（刷新侧栏品牌名即时生效）')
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
