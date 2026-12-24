import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig(({ mode }) => ({
  plugins: [vue()],
  build: {
    rollupOptions: {
      output: { experimentalMinChunkSize: 4000 }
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
