import { shallowRef } from 'vue'
import { getUserMenu } from '@/modules/system/api/menu'
import { externalFrameRoutePath, isExternalIframeMenu } from '@/platform/navigation/externalMenu'
import { resolveMenuView, mergeMenuViews } from './menu-components'

// 登录及嵌入页面无需预加载后台布局和菜单图标。
const Layout = () => import('@/app/layout/Layout.vue')

const frameworkViews = import.meta.glob([
  '/src/modules/**/views/**/*.vue',
  '/src/platform/**/views/**/*.vue'
])
let views = frameworkViews

// 业务项目通过自己的 import.meta.glob 注册页面，内置页面不可被同名覆盖。
export function configureDynamicViews(businessViews = {}) {
  views = mergeMenuViews(frameworkViews, businessViews)
}

export const userMenus = shallowRef([])
const removeRoutes = []
let disabledModules = new Set()
let loaded = false
let loadingPromise = null

const adminResourceComponent = () => import('@/platform/adminx/views/AdminResource.vue')
const adminFormResourceComponent = () => import('@/platform/adminx/views/AdminFormResource.vue')
const externalFrameComponent = () => import('@/platform/navigation/views/ExternalFrameView.vue')

export function fetchUserMenus(options = {}) {
  if (loaded) return null

  if (loadingPromise) {
    return loadingPromise
  }

  const request = getUserMenu(options).finally(() => {
    if (loadingPromise === request) loadingPromise = null
  })

  loadingPromise = request
  return request
}

export function resetDynamicRoutes() {
  loaded = false
  loadingPromise = null
  for (const remove of removeRoutes.splice(0)) remove()
  userMenus.value = []
  disabledModules.clear()
}

export function isModuleDisabled(key) {
  return disabledModules.has(key)
}

export function registerDynamicRoutes(router, response) {
  if (loaded || !response) return
  const menus = response.list || []
  disabledModules = new Set(response.disabledModules || [])

  ensureRootRoute(router)
  collectMenuRoutes(menus).forEach(route => {
    if (router.hasRoute(route.name) || hasRoutePath(router, route.path)) {
      return
    }

    removeRoutes.push(router.addRoute('root', route))
  })

  userMenus.value = menus
  loaded = true
}

function ensureRootRoute(router) {
  if (router.hasRoute('root')) {
    return
  }

  router.addRoute({
    path: '/',
    name: 'root',
    component: Layout,
    redirect: '/dashboard',
    children: []
  })
}

function collectMenuRoutes(menus) {
  const routes = []

  const walk = (items) => {
    items.forEach(menu => {
      if (!menu || !isPageMenu(menu)) {
        return
      }

      if (isExternalIframeMenu(menu)) {
        routes.push({
          path: externalFrameRoutePath(menu),
          name: buildRouteName(menu),
          component: externalFrameComponent,
          meta: {
            title: menu.name,
            perms: menu.perms,
            menuId: menu.id,
            type: menu.type,
            externalUrl: menu.path
          }
        })
      } else if (isRoutePath(menu.path)) {
        const component = resolveMenuComponent(menu)
        if (component) {
          routes.push({
            path: menu.path,
            name: buildRouteName(menu),
            component,
            meta: {
              title: menu.name,
              perms: menu.perms,
              menuId: menu.id,
              type: menu.type
            }
          })
        }
      }

      if (menu.children?.length) {
        walk(menu.children)
      }
    })
  }

  walk(menus)
  return routes
}

function isPageMenu(menu) {
  return menu.type === 0 || menu.type === 1 || menu.type === 2 || menu.type === 4
}

function isRoutePath(path) {
  return typeof path === 'string' && path.startsWith('/')
}

function resolveMenuComponent(menu) {
  if (menu.type === 2) {
    if (String(menu.path || '').startsWith('/adminx-form/')) {
      return adminFormResourceComponent
    }
    return adminResourceComponent
  }

  if (!menu.component) {
    return null
  }

  return resolveMenuView(menu.component, views)
}

function buildRouteName(menu) {
  return menu.name
    ? `menu_${menu.id}_${String(menu.name).replace(/[^\w\u4e00-\u9fa5]/g, '_')}`
    : `menu_${menu.id}`
}

function hasRoutePath(router, path) {
  return router.getRoutes().some(route => route.path === path)
}
