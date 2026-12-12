import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Dev proxy points at the BFF (FR-PLAT-001); production is served
// behind nginx/gateway reverse proxy — no CORS needed.
export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  build: {
    rollupOptions: {
      output: {
        // The single 1.43 MB index chunk mixed Arco/vue vendor code
        // with the app: every deploy invalidated the whole cache and
        // nothing downloaded in parallel. Split the (rarely changing)
        // vendors out — Arco alone is the bulk of the bytes.
        manualChunks: {
          // es/icon is imported directly by main.ts (not a dependency
          // of the package entry), so it must be listed explicitly —
          // otherwise ~200KB of icon SVG paths rides in the app chunk.
          'vendor-arco': ['@arco-design/web-vue', '@arco-design/web-vue/es/icon'],
          'vendor-vue': ['vue', 'vue-router', 'pinia'],
          'vendor-i18n': ['vue-i18n'],
          'vendor-misc': ['axios', 'uuid'],
        },
      },
    },
  },
  server: {
    host: '127.0.0.1', // bind IPv4 explicitly: Windows localhost may resolve to ::1 only
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8000',
        changeOrigin: true,
      },
    },
  },
})
