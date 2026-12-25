import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'
import vm from 'node:vm'

// 隔离网络与 Vue 运行时依赖，只验证路由表构造逻辑。
async function loadRouterModule(dependencies, globals = {}) {
  const context = vm.createContext({ AbortController, ...globals, process: { env: {} } })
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
          beforeEach(fn) { capture.navigate = fn },
          resolve: () => ({ matched: [] }),
          afterEach() {},
          isReady: async () => {}
        }
      },
      createWebHistory: () => ({})
    },
    '@/platform/auth/permission': { refreshPermissions: async () => {} },
    './dynamic': {
      resetDynamicRoutes() {},
      fetchUserMenus: async () => {},
      registerDynamicRoutes() {},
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

async function guardFixture(options = {}) {
  const state = { now: 1, storage: { token: 'a' }, requests: 0, resets: 0 }
  const deps = createDeps(state)
  deps['@/platform/auth/permission'].refreshPermissions = async ({ signal }) => {
    state.requests++
    state.signal = signal
    await state.wait
  }
  state.commits = 0
  deps['./dynamic'].registerDynamicRoutes = () => state.commits++
  deps['./dynamic'].fetchUserMenus = async () => {
    state.menuStarted = true
    if (state.error) throw state.error
    await state.menuWait
    return { list: [] }
  }
  deps['./dynamic'].resetDynamicRoutes = () => state.resets++
  const api = await loadRouterModule(deps, {
    Date: { now: () => state.now },
    localStorage: {
      getItem: key => state.storage[key],
      removeItem: key => delete state.storage[key]
    }
  })
  api.createAdminRouter(options)
  state.go = (path = '/dashboard') => state.navigate({ path, fullPath: path, meta: {}, matched: [] }, { matched: [] })
  return state
}

test('权限与菜单并行加载，并发导航共享请求，30 秒后重新校验', async () => {
  const state = await guardFixture()
  let release
  state.wait = new Promise(resolve => { release = resolve })
  const first = state.go()
  const second = state.go()
  assert.ok(state.menuStarted)
  assert.equal(state.requests, 1)
  release()
  await Promise.all([first, second])
  state.now += 29999
  await state.go()
  assert.equal(state.requests, 1)
  state.now++
  await state.go()
  assert.equal(state.requests, 2)
})

test('禁用权限缓存时每次导航都刷新', async () => {
  const state = await guardFixture({ permissionCacheMs: 0 })
  await state.go()
  await state.go()
  assert.equal(state.requests, 2)
})

test('退出后终止旧会话，旧请求晚到不能覆盖新会话', async () => {
  const state = await guardFixture()
  let release
  state.wait = new Promise(resolve => { release = resolve })
  const pending = state.go()
  const signal = state.signal
  delete state.storage.token
  await state.go('/login')
  assert.ok(signal.aborted)
  assert.equal(state.resets, 1)
  state.storage.token = 'b'
  state.wait = null
  await state.go()
  release()
  assert.equal(await pending, false)
  assert.equal(state.requests, 2)
})

test('菜单异常保留登录信息，首屏认证过期才跳登录', async () => {
  const state = await guardFixture()
  state.storage.userInfo = 'fixture'
  state.error = new Error('503')
  await assert.rejects(state.go(), /503/)
  assert.equal(state.storage.token, 'a')
  assert.equal(state.storage.userInfo, 'fixture')
  state.error = Object.assign(new Error('401'), { authExpired: true })
  assert.equal(await state.go(), '/login')
  assert.deepEqual(state.storage, {})
})

test('菜单先返回但权限失败时不注册路由，重试成功后才提交', async () => {
  const state = await guardFixture()
  let reject
  state.wait = new Promise((_, fail) => { reject = fail })
  const first = state.go()
  await new Promise(resolve => setImmediate(resolve))
  assert.equal(state.commits, 0)
  reject(new Error('403'))
  await assert.rejects(first, /403/)
  assert.equal(state.commits, 0)
  state.wait = null
  await state.go()
  assert.equal(state.commits, 1)
})

test('其他标签页切换账号后，当前导航丢弃旧菜单', async () => {
  const state = await guardFixture()
  let release
  state.menuWait = new Promise(resolve => { release = resolve })
  const pending = state.go()
  state.storage.token = 'b'
  release()
  assert.equal(await pending, false)
  assert.equal(state.commits, 0)
})
