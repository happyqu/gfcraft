import './common/styles/main.css'
import 'element-plus/dist/index.css'

import { createApp, defineAsyncComponent } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import App from './App.vue'
import { createAdminRouter } from './app/router'

// 每个页面只挂载一个 GFCraft 管理后台。
export function createAdminApp(options = {}) {
  const app = createApp(App)
  const pinia = createPinia()
  const router = createAdminRouter(options)

  for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
    app.component(key, component)
  }
  app.use(pinia)
  app.use(router)
  app.use(ElementPlus)
  return { app, router, pinia }
}

export function mountAdmin(target = '#app', options = {}) {
  const instance = createAdminApp(options)
  instance.app.mount(target)
  return instance
}

export const AdminResource = defineAsyncComponent(() => import('./platform/adminx/views/AdminResource.vue'))
export const AdminFormResource = defineAsyncComponent(() => import('./platform/adminx/views/AdminFormResource.vue'))
export { default as request } from './common/http/request'
export { hasPerm, getPermissions, refreshPermissions } from './platform/auth/permission'
export { getAdminConfig } from './platform/config/api/config'
// 业务项目自定义登录页时可直接复用登录接口。
export { login, logout } from './platform/auth/api/auth'
