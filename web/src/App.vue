<template>
  <a-config-provider :locale="arcoLocale">
    <router-view />
  </a-config-provider>
</template>

<script setup lang="ts">
// Root shell: wraps everything in Arco's locale provider so built-in
// component texts (pagination, empty, modal buttons) follow i18n.
import { computed } from 'vue'
import zhCN from '@arco-design/web-vue/es/locale/lang/zh-cn'
import enUS from '@arco-design/web-vue/es/locale/lang/en-us'
import { i18n } from '@/i18n'

const arcoLocale = computed(() => (i18n.global.locale.value === 'en-US' ? enUS : zhCN))
</script>

<style>
html,
body,
#app {
  height: 100%;
  margin: 0;
}
</style>
