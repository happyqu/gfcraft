import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// 共享运行时依赖由业务项目统一安装，避免多个 Vue/Router/Pinia 实例。
// 这份列表必须与 package.json 的 peerDependencies 保持一致。
const peerDependencies = [
  '@element-plus/icons-vue',
  'axios',
  'element-plus',
  'pinia',
  'vue',
  'vue-router'
]

// 仅本包内部使用、允许打进产物的依赖。出现此列表之外的裸模块导入说明
// package.json 与构建配置已脱节，构建应当失败而不是产出残缺包。
const bundled = ['china-area-data', 'cropperjs', 'dayjs', 'lodash', 'qrcode', 'vue-draggable-next']

function matches(id, names) {
  return names.some(name => id === name || id.startsWith(name + '/'))
}

function isBareImport(id) {
  return !id.startsWith('.') && !id.startsWith('\0') && !id.startsWith('/') && !/^[A-Za-z]:/.test(id)
}

export default defineConfig({
  // Theme assets must resolve relative to this package when a host bundles it.
  base: './',
  define: { 'import.meta.env.BASE_URL': JSON.stringify('/') },
  plugins: [
    vue(),
    {
      name: 'gfcraft-lib-dependency-check',
      buildEnd(error) {
        if (error) return
        for (const id of this.getModuleIds()) {
          if (!isBareImport(id) || id.endsWith('.css')) continue
          if (matches(id, peerDependencies) || matches(id, bundled)) continue
          this.error(
            `dependency "${id}" is neither external (peerDependencies) nor bundled; ` +
            'add it to one of the lists in vite.lib.config.js and package.json'
          )
        }
      }
    }
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    }
  },
  build: {
    outDir: 'dist',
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
        return !id.endsWith('.css') && matches(id, peerDependencies)
      }
    }
  }
})
