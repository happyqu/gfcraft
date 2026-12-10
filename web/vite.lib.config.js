import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// 共享运行时依赖由业务项目统一安装，避免多个 Vue/Router/Pinia 实例。
const shared = ['vue', 'vue-router', 'pinia', 'element-plus', '@element-plus/icons-vue', 'axios']

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    }
  },
  build: {
    outDir: 'dist-lib',
    emptyOutDir: true,
    cssCodeSplit: false,
    lib: {
      entry: fileURLToPath(new URL('./src/index.js', import.meta.url)),
      formats: ['es'],
      fileName: 'index',
      cssFileName: 'style'
    },
    rollupOptions: {
      external(id) {
        return !id.endsWith('.css') && shared.some(name => id === name || id.startsWith(name + '/'))
      },
      output: {
        manualChunks(id) {
          const path = id.replace(/\\/g, '/')
          if (path.includes('/node_modules/xlsx/')) return 'vendor-excel'
          if (path.includes('/node_modules/china-area-data/')) return 'vendor-area-data'
        }
      }
    }
  }
})
