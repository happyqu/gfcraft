import { createRouter, createWebHistory } from 'vue-router'
import { refreshPermissions } from '@/platform/auth/permission'
import { ensureDynamicRoutes, isModuleDisabled, configureDynamicViews } from './dynamic'
import { getAdminConfig, getCachedAdminConfig } from '@/platform/config/api/config'
import { loadLoginTheme } from '@/common/styles/theme'
import systemRoutes from '../../modules/system/routes'
import userRoutes from '../../modules/user/routes'

// 登录及嵌入页面无需预加载后台布局和菜单图标。
const Layout = () => import('@/app/layout/Layout.vue')
const Login = async () => {
  const [component] = await Promise.all([
    import('@/platform/auth/views/Login.vue'),
    loadLoginTheme()
  ])
  return component
}

// 每个后台应用在挂载前创建路由并注册自己的业务页面。
// loginComponent 允许业务项目用自定义登录页替换内置登录页，
// 例如需要邮箱验证码等多步登录流程时传入自己的组件。
export function createAdminRouter({ routes = [], views = {}, dashboard, loginComponent, base = import.meta.env.BASE_URL } = {}) {
  configureDynamicViews(views)
  const router = createRouter({
    history: createWebHistory(base),
    routes: [
      {
        path: '/login',
        name: 'login',
        component: loginComponent || Login,
        meta: { title: '登录' }
      },
      {
        path: '/embed/user/role-permission',
        name: 'rolePermissionEmbed',
        component: () => import('@/modules/user/views/RoleManagement.vue'),
        meta: { title: '角色权限' }
      },
      {
        path: '/',
        name: 'root',
        component: Layout,
        redirect: '/dashboard',
        children: [
          {
            path: '/dashboard',
            name: 'dashboard',
            component: dashboard || (() => import('@/modules/dashboard/views/Dashboard.vue')),
            meta: { title: '仪表盘', affix: true }
          },
          ...userRoutes,
          ...systemRoutes,
          ...routes,
          {
            path: '/adminx/:resource(.*)*',
            name: 'adminResource',
            component: () => import('@/platform/adminx/views/AdminResource.vue'),
            meta: { title: '配置页' }
          },
          {
            path: '/adminx-form/:resource(.*)*',
            name: 'adminFormResource',
            component: () => import('@/platform/adminx/views/AdminFormResource.vue'),
            meta: { title: '配置表单' }
          }
        ]
      }
    ],
  })

  let permissionRefreshPromise = null

  router.beforeEach(async (to, from, next) => {
    const token = localStorage.getItem('token')
    
    if (to.path === '/login') {
      if (token) {
        next('/dashboard')
      } else {
        next()
      }
    } else {
      if (token) {
        try {
          const silentAuthExpired = from.matched.length === 0 || from.path === '/login'
          permissionRefreshPromise ||= refreshPermissions({ silentAuthExpired }).finally(() => {
            permissionRefreshPromise = null
          })
          await permissionRefreshPromise
          await ensureDynamicRoutes(router, { silentAuthExpired })
          if (isModuleDisabled(to.meta.moduleKey)) {
            next('/dashboard')
            return
          }
          if (router.resolve(to.fullPath).matched.at(-1) !== to.matched.at(-1)) {
            next({ path: to.path, query: to.query, hash: to.hash, replace: true })
            return
          }
          next()
        } catch (error) {
          if (error?.authExpired && from.matched.length > 0) {
            next(false)
            return
          }
          localStorage.removeItem('token')
          localStorage.removeItem('userInfo')
          next('/login')
        }
      } else {
        next('/login')
      }
    }
  })

  router.afterEach((to) => {
    getAdminConfig()
      .catch(() => getCachedAdminConfig())
      .then(config => {
        const siteTitle = config?.title || '管理系统'
        const pageTitle = to.meta?.title
        document.title = pageTitle ? `${pageTitle} - ${siteTitle}` : siteTitle
      })
  })

  return router
}
