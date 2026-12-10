import { fileURLToPath, URL } from 'node:url'

import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'

// https://vitejs.dev/config/
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), 'DEV_')
  return {
    plugins: [
      vue(),
    ],
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url))
      }
    },
    build: {
      rollupOptions: {
        output: {
          manualChunks(id) {
            // Keep optional Excel/area data out of the shared application entry.
            const moduleId = id.replace(/\\/g, '/')
            if (moduleId.includes('/node_modules/xlsx/')) return 'vendor-excel'
            if (moduleId.includes('/node_modules/china-area-data/')) return 'vendor-area-data'
          }
        }
      }
    },
    server: {
      proxy: {
        '/api': {
          target: env.DEV_API_TARGET || 'http://localhost:8000',
          changeOrigin: true,
          rewrite: (path) => path.replace(/^\/api/, '')
        },
        // Uploads are served by nginx, not the Go HTTP server.
        '/upload': {
          target: env.DEV_UPLOAD_TARGET || 'http://localhost:8080',
          changeOrigin: true
        }
      }
    }
  }
})
