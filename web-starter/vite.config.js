import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig(({ mode }) => ({
  plugins: [vue()],
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          'vue-runtime': ['vue', 'vue-router', 'pinia'],
          'ui-icons': ['@element-plus/icons-vue'],
          'ui-login': ['button', 'dialog', 'form', 'input', 'message', 'card']
            .map(name => `element-plus/es/components/${name}/index`),
          'ui-data': ['table', 'date-picker', 'tree-select', 'cascader']
            .map(name => `element-plus/es/components/${name}/index`)
        }
      }
    }
  },
  server: {
    proxy: {
      '/api/admin': {
        target: loadEnv(mode, process.cwd(), 'DEV_').DEV_API_TARGET || 'http://127.0.0.1:8000',
        changeOrigin: true,
        rewrite: path => path.replace(/^\/api/, '')
      }
    }
  }
}))
