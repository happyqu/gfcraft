import 'element-plus/es/components/message/style/css'

import { createApp, defineAsyncComponent } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import { createAdminRouter } from './app/router'
import { loadAdminTheme } from './common/styles/theme'
import { configureRequest } from './common/http/request'

// 每个页面只挂载一个 GFCraft 管理后台。
export function createAdminApp(options = {}) {
  configureRequest(options.apiBaseURL)
  const app = createApp(App)
  const pinia = createPinia()
  // 路由校验期间只预取模块，守卫通过后再应用样式和注册组件。
  const preloadAdmin = () => {
    import('./app/admin-ui').catch(() => {})
    import('./common/styles/admin-theme.css?inline').catch(() => {})
  }
  const router = createAdminRouter({ ...options, preloadAdmin })
  let adminUIReady

  // 内置登录页只用局部组件，业务登录页和后台仍可使用全局组件。
  const removeGuard = router.beforeEach(to => {
    if (to.name === 'login' && !options.loginComponent) return
    return adminUIReady ||= Promise.all([
      import('./app/admin-ui'),
      loadAdminTheme()
    ]).then(([{ installAdminUI }]) => {
      installAdminUI(app)
      removeGuard()
    }).catch(error => {
      adminUIReady = undefined
      throw error
    })
  })
  app.use(pinia)
  app.use(router)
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
