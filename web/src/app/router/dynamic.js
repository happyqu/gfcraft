import { getUserMenu } from '@/modules/system/api/menu'
import { externalFrameRoutePath, isExternalIframeMenu } from '@/platform/navigation/externalMenu'
import { resolveMenuView } from './menu-components'

// 登录及嵌入页面无需预加载后台布局和菜单图标。
const Layout = () => import('@/app/layout/Layout.vue')

const views = import.meta.glob([
  '/src/modules/**/views/**/*.vue',
  '/src/platform/**/views/**/*.vue'
])
const registeredRoutePaths = new Set()
let disabledModules = new Set()
let loaded = false
let loadingPromise = null

const adminResourceComponent = () => import('@/platform/adminx/views/AdminResource.vue')
const adminFormResourceComponent = () => import('@/platform/adminx/views/AdminFormResource.vue')
const externalFrameComponent = () => import('@/platform/navigation/views/ExternalFrameView.vue')

export async function ensureDynamicRoutes(router, options = {}) {
  if (loaded) {
    return false
  }

  if (loadingPromise) {
    return loadingPromise
  }

  loadingPromise = loadDynamicRoutes(router, options).finally(() => {
    loadingPromise = null
  })

  return loadingPromise
}

export function resetDynamicRoutes() {
  loaded = false
  registeredRoutePaths.clear()
  disabledModules.clear()
}

export function isModuleDisabled(key) {
  return disabledModules.has(key)
}

async function loadDynamicRoutes(router, options = {}) {
  const response = await getUserMenu(options)
  const menus = response.list || []
  disabledModules = new Set(response.disabledModules || [])
  let added = false

  ensureRootRoute(router)
  collectMenuRoutes(menus).forEach(route => {
    if (router.hasRoute(route.name) || hasRoutePath(router, route.path) || registeredRoutePaths.has(route.path)) {
      return
    }

    router.addRoute('root', route)
    registeredRoutePaths.add(route.path)
    added = true
  })

  loaded = true
  return added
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
