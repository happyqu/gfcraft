import { effectScope, nextTick, ref as vueRef } from 'vue'
import { useLoginCode } from '../src/platform/auth/useLoginCode.js'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'

const source = path => readFile(new URL('../src/' + path, import.meta.url), 'utf8')
const ref = value => ({ value })
const deferred = () => {
  let resolve, reject
  const promise = new Promise((yes, no) => { resolve = yes; reject = no })
  return { promise, resolve, reject }
}
const quiet = { console: { error() {} }, ElMessage: { error() {}, success() {}, warning() {} } }

// Exercise the component handlers while replacing only their DOM/API boundary.
async function viewHandlers(path, names, globals) {
  const script = (await source(path)).split('<script setup>')[1].split('</script>')[0]
  const fragments = names.map(name => {
    const match = script.match(new RegExp(`^(?:const ${name} = |(?:async )?function ${name}\\()[\\s\\S]*?^}`, 'm'))
    assert.ok(match, `missing view handler ${name}`)
    return match[0]
  })
  return new Function(...Object.keys(globals), fragments.join('\n\n') + `\nreturn { ${names.join(', ')} }`)(...Object.values(globals))
}

test('菜单角色数据加载失败、未完成或弹窗关闭时不提交角色关系', async () => {
  const older = deferred(), failed = deferred(), writes = []
  const state = {
    ...quiet, roleRequestId: 0, roleSaving: ref(false), roleLoading: ref(false), roleLoadFailed: ref(false),
    roleList: ref([]), currentRoleMenu: ref(null), roleDialogVisible: ref(false), pendingRoleId: ref(),
    selectedRoleRows: ref([]), getMenuRoles: id => id === 1 ? older.promise : failed.promise,
    assignMenuRoles: data => { writes.push(data) }, initRolePermissionState: () => ({}),
    collectMenuRolePermissions: () => []
  }
  const menu = await viewHandlers('modules/system/views/MenuManagement.vue',
    ['handleRoleEdit', 'handleRoleDialogClose', 'handleRoleSubmit'], state)
  const a = menu.handleRoleEdit({ id: 1 })
  menu.handleRoleDialogClose()
  await menu.handleRoleSubmit()
  const b = menu.handleRoleEdit({ id: 2 })
  older.resolve({ list: [{ id: 11, selected: true }] })
  await a
  assert.equal(state.roleLoading.value, true)
  assert.deepEqual(state.roleList.value, [])
  await menu.handleRoleSubmit()
  failed.reject(new Error('fixture failure'))
  await b
  assert.equal(state.roleLoading.value, false)
  assert.equal(state.roleLoadFailed.value, true)
  await menu.handleRoleSubmit()
  assert.deepEqual(writes, [])
})

test('菜单角色成功加载后仍可保存或主动清空', async () => {
  const writes = []
  const state = {
    ...quiet, roleRequestId: 0, roleSaving: ref(false), roleLoading: ref(false), roleLoadFailed: ref(false),
    roleList: ref([]), currentRoleMenu: ref(null), roleDialogVisible: ref(false), pendingRoleId: ref(),
    selectedRoleRows: ref([]), getMenuRoles: async () => ({ list: [] }),
    assignMenuRoles: data => { writes.push(data) }, initRolePermissionState: () => ({}),
    collectMenuRolePermissions: () => []
  }
  const menu = await viewHandlers('modules/system/views/MenuManagement.vue', ['handleRoleEdit', 'handleRoleSubmit'], state)
  await menu.handleRoleEdit({ id: 2 })
  await menu.handleRoleSubmit()
  assert.deepEqual(writes, [{ id: 2, roleIds: [], rolePermissions: [] }])
})

test('迟到的角色权限不覆盖当前角色，保存取当前角色的权限', async () => {
  const older = deferred(), current = deferred(), writes = []
  const state = {
    ...quiet, permissionRequestId: 0, permissionSaving: ref(false), permissionLoading: ref(false),
    permissionLoadFailed: ref(false), currentRoleId: ref(), currentPermissionRole: ref(),
    permissionDialogVisible: ref(false), customPermissionOptionsLoading: ref(false),
    superPermission: ref(false), menuList: ref([]), expandedPermissionMenuIds: ref([]),
    customPermissions: ref([]), customPermissionOptions: ref([]), permissionOnly: ref(false),
    resetPermissionState() {}, getMenuList: async () => ({ list: [] }),
    getRolePermissions: id => id === 1 ? older.promise : current.promise,
    getRoleCustomPermissionOptions: async () => ({ list: [] }),
    initPermissionMenus: () => [], collectMenuIds: () => [],
    getCustomPermissions: permissions => permissions, normalizeCustomPermissionOptions: () => [],
    refreshAllMenuStatus() {}, resetPermissionTreeScroll() {},
    collectRolePermissions: () => ({ permissions: [], menuIds: [] }),
    assignRolePermissions: data => { writes.push(data) }
  }
  const role = await viewHandlers('modules/user/views/RoleManagement.vue',
    ['handlePermission', 'handlePermissionDialogClose', 'handlePermissionSubmit'], state)
  const a = role.handlePermission({ id: 1 })
  role.handlePermissionDialogClose()
  const b = role.handlePermission({ id: 2 })
  current.resolve({ permissions: ['admin:reports:query'] })
  await b
  older.resolve({ permissions: ['admin:*'] })
  await a
  assert.equal(state.superPermission.value, false)
  await role.handlePermissionSubmit()
  assert.deepEqual(writes, [{ id: 2, permissions: ['admin:reports:query'], menuIds: [] }])
})

for (const [view, remove] of [['UserList', 'deleteUser'], ['RoleManagement', 'deleteRole']]) {
  test(`${view} 批量删除固定原 ID，部分成功也刷新列表`, async () => {
    const confirmation = deferred(), deleted = [], messages = []
    let refreshes = 0
    const selectedRows = ref([{ id: 1 }, { id: 2 }])
    const handler = await viewHandlers(`modules/user/views/${view}.vue`, ['handleBatchDelete'], {
      selectedRows, ElMessageBox: { confirm: () => confirmation.promise },
      ElMessage: { success: assert.fail, warning: message => messages.push(message) },
      [remove]: async id => { deleted.push(id); if (id === 2) throw new Error('fixture failure') },
      loadData: async () => { refreshes++ }
    })
    const pending = handler.handleBatchDelete()
    selectedRows.value = [{ id: 3 }]
    confirmation.resolve()
    await pending
    assert.deepEqual(deleted, [1, 2])
    assert.match(messages[0], /已删除 1 个.+1 个失败/)
    assert.equal(refreshes, 1)
  })
}

for (const [file, formRefName, formName] of [
  ['views/Login.vue', 'loginFormRef', 'loginForm'],
  ['components/ReLoginDialog.vue', 'formRef', 'form']
]) {
  test(`${file} 只会发出一次登录请求，并释放校验失败时的提交锁`, async () => {
    const validation = deferred(), calls = []
    const loading = ref(false)
    let validate = () => validation.promise
    const isDialog = formRefName === 'formRef'
    const state = {
      ...quiet, loading, changeRequired: ref(false), mfaRequired: ref(false), emailCode: ref(''), visible: ref(true), route: { path: '/' }, tabsStore: { refreshPage() {} },
      [formRefName]: ref({ validate: () => validate() }), [formName]: { username: 'test', password: 'fixture' },
      router: { push() {}, replace() {} }, localStorage: { getItem: () => JSON.stringify({ id: 1 }), setItem() {} },
      login: async data => { calls.push(data); return { token: 'fixture', userInfo: { id: 1 } } }
    }
    const { handleLogin } = await viewHandlers('platform/auth/' + file, ['handleLogin'], state)
    const first = handleLogin(), second = handleLogin()
    validation.resolve(true)
    await Promise.all([first, second])
    assert.equal(calls.length, 1)
    assert.equal(loading.value, false)
    if (isDialog) state.visible.value = true
    validate = () => Promise.reject(new Error('fixture validation'))
    await handleLogin()
    assert.equal(calls.length, 1)
    assert.equal(loading.value, false)
  })
}

test('外链页只接收当前 iframe 的同源消息', async () => {
  const frame = {}
  const { isTrustedFrameMessage } = await viewHandlers('platform/navigation/views/ExternalFrameView.vue',
    ['isTrustedFrameMessage'], {
      frameUrl: ref('https://frame.example.test/task'),
      iframe: ref({ contentWindow: frame }),
      getUrlOrigin: url => new URL(url).origin
    })
  const message = { source: frame, origin: 'https://frame.example.test' }
  assert.equal(isTrustedFrameMessage(message), true)
  assert.equal(isTrustedFrameMessage({ ...message, source: {} }), false)
  assert.equal(isTrustedFrameMessage({ ...message, origin: 'https://elsewhere.example.test' }), false)
})

test('切换账号恢复各自的验证码有效期，重发失败保留原状态', async t => {
  t.mock.timers.enable({ apis: ['Date', 'setInterval'] })
  const scope = effectScope()
  t.after(() => scope.stop())
  const username = vueRef('alice')
  const code = scope.run(() => useLoginCode(() => username.value))
  code.codeSent('a***@example.com')
  code.emailCode.value = '123456'
  t.mock.timers.tick(15000)
  username.value = 'bob'
  await nextTick()
  assert.equal(code.mfaRequired.value, false)
  assert.equal(code.emailCode.value, '')
  assert.equal(code.maskedEmail.value, '')
  code.codeSent('b***@example.com')
  t.mock.timers.tick(5000)
  username.value = 'alice'
  await nextTick()
  assert.equal(code.mfaRequired.value, true)
  assert.equal(code.maskedEmail.value, 'a***@example.com')
  assert.equal(code.remaining.value, 40)
  assert.equal(code.emailCode.value, '')

  let calls = 0
  const { resendCode } = await viewHandlers('platform/auth/views/Login.vue', ['resendCode', 'handleLogin'], {
    ...quiet, ...code, loginFormRef: ref({ validate: async () => true }),
    loginForm: { username: 'alice', password: 'fixture' }, changeRequired: ref(false), loading: ref(false),
    login: async () => {
      if (++calls === 1) throw new Error('发送失败')
      return { mfaRequired: true, maskedEmail: 'a***@example.com' }
    }
  })
  await resendCode()
  assert.equal(calls, 0)
  t.mock.timers.tick(40000)
  await resendCode()
  assert.equal(calls, 1)
  assert.equal(code.remaining.value, 0)
  assert.equal(code.mfaRequired.value, true)
  await resendCode()
  assert.equal(code.remaining.value, 60)
  t.mock.timers.tick(250000)
  username.value = 'bob'
  await nextTick()
  assert.equal(code.mfaRequired.value, true)
  assert.equal(code.remaining.value, 0)
  t.mock.timers.tick(6000)
  username.value = 'alice'
  await nextTick()
  username.value = 'bob'
  await nextTick()
  assert.equal(code.mfaRequired.value, false)
})

test('关闭自助找回时登录页不能进入找回密码流程', async () => {
  const state = {
    forgotPasswordEnabled: ref(false), recovering: ref(false), changeRequired: ref(false),
    loginForm: { password: 'fixture' }, resetCode() {}
  }
  const { startRecovery } = await viewHandlers('platform/auth/views/Login.vue', ['startRecovery'], state)
  startRecovery()
  assert.equal(state.recovering.value, false)
  assert.equal(state.loginForm.password, 'fixture')
  state.forgotPasswordEnabled.value = true
  startRecovery()
  assert.equal(state.recovering.value, true)
  assert.equal(state.loginForm.password, '')
})

test('重试带锚点的页面时保留完整目标地址并强制刷新', async () => {
  const href = '/admin/dashboard?tab=1#summary'
  const calls = []
  const { retryNavigation } = await viewHandlers('App.vue', ['retryNavigation'], {
    failure: ref({ href }),
    window: {
      history: { replaceState: (_, title, url) => calls.push(url) },
      location: { reload: () => calls.push('reload') }
    }
  })
  retryNavigation()
  assert.deepEqual(calls, [href, 'reload'])
})

test('同账号重新登录只在导航成功时刷新标签页', async () => {
  const refreshed = []
  let failure = new Error('navigation cancelled')
  const visible = ref(true)
  const { handleLogin } = await viewHandlers('platform/auth/components/ReLoginDialog.vue', ['handleLogin'], {
    ...quiet, visible, formRef: ref({ validate: async () => true }), loading: ref(false),
    changeRequired: ref(false), mfaRequired: ref(false), emailCode: ref(''), form: {},
    localStorage: { getItem: () => '{"id":1}', setItem() {} },
    login: async () => ({ token: 'new', userInfo: { id: 1 } }),
    router: { replace: async () => failure }, route: { path: '/dashboard' },
    tabsStore: { refreshPage: path => refreshed.push(path) }
  })
  await handleLogin()
  assert.deepEqual(refreshed, [])
  visible.value = true
  failure = undefined
  await handleLogin()
  assert.deepEqual(refreshed, ['/dashboard'])
})
