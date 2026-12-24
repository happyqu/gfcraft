import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'
import vm from 'node:vm'

// 隔离网络与 Vue 运行时依赖，只验证路由表构造逻辑。
async function loadRouterModule(dependencies) {
  const context = vm.createContext({ process: { env: {} } })
  let source = await readFile(new URL('../src/app/router/index.js', import.meta.url), 'utf8')
  // vm 模块中没有 Vite 注入的 import.meta.env，替换为固定值。
  source = source.replaceAll('import.meta.env.BASE_URL', "'/'")
  const module = new vm.SourceTextModule(source, { context })
  await module.link((specifier) => {
    const exports = dependencies[specifier]
    if (!exports) throw new Error(`unexpected import: ${specifier}`)
    return new vm.SyntheticModule(Object.keys(exports), function () {
      for (const [name, value] of Object.entries(exports)) this.setExport(name, value)
    }, { context })
  })
  await module.evaluate()
  return module.namespace
}

function createDeps(capture) {
  return {
    'vue-router': {
      createRouter: options => {
        capture.routes = options.routes
        return {
          addRoute() {},
          removeRoute() {},
          beforeEach() {},
          afterEach() {},
          isReady: async () => {}
        }
      },
      createWebHistory: () => ({})
    },
    '@/platform/auth/permission': { refreshPermissions: async () => {} },
    './dynamic': {
      ensureDynamicRoutes: async () => {},
      isModuleDisabled: () => false,
      configureDynamicViews: () => {}
    },
    '@/platform/config/api/config': {
      getAdminConfig: async () => ({}),
      getCachedAdminConfig: () => ({})
    },
    '@/common/styles/theme': { loadLoginTheme: async () => {} },
    '../../modules/system/routes': { default: [] },
    '../../modules/user/routes': { default: [] }
  }
}

function loginRoute(routes) {
  return routes.find(route => route.path === '/login')
}

test('未传入 loginComponent 时使用内置登录页', async () => {
  const capture = {}
  const api = await loadRouterModule(createDeps(capture))
  api.createAdminRouter({})

  const route = loginRoute(capture.routes)
  assert.ok(route, '路由表应包含 /login')
  assert.equal(route.name, 'login')
  assert.equal(typeof route.component, 'function', '内置登录页应为异步加载函数')
})

test('传入 loginComponent 时使用业务自定义登录页', async () => {
  const capture = {}
  const api = await loadRouterModule(createDeps(capture))
  const customLogin = { name: 'CustomLogin' }
  api.createAdminRouter({ loginComponent: customLogin })

  const route = loginRoute(capture.routes)
  assert.equal(route.component, customLogin, '应直接使用业务传入的组件')
})

test('loginComponent 不影响其它可选参数', async () => {
  const capture = {}
  const api = await loadRouterModule(createDeps(capture))
  const customLogin = { name: 'CustomLogin' }
  const dashboard = { name: 'MyDashboard' }
  api.createAdminRouter({ loginComponent: customLogin, dashboard })

  assert.equal(loginRoute(capture.routes).component, customLogin)
  const layout = capture.routes.find(route => route.path === '/')
  const dashboardRoute = layout.children.find(child => child.path === '/dashboard')
  assert.equal(dashboardRoute.component, dashboard)
})
