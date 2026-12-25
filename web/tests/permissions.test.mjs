import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'
import vm from 'node:vm'

// 隔离网络依赖，执行真实权限函数和请求封装。
async function loadModule(path, dependencies, globals = {}) {
  const context = vm.createContext(globals)
  const source = await readFile(new URL(path, import.meta.url), 'utf8')
  const module = new vm.SourceTextModule(source, { context })
  await module.link(() => new vm.SyntheticModule(Object.keys(dependencies), function () {
    for (const [name, value] of Object.entries(dependencies)) this.setExport(name, value)
  }, { context }))
  await module.evaluate()
  return module.namespace
}

test('用户管理请求使用与后端一致的方法', async () => {
  const requests = []
  const api = await loadModule('../src/modules/user/api/user.js', { default: request => requests.push(request) })
  api.updateUser({ id: 1 })
  api.deleteUser(1)
  api.changeUserPassword({ id: 1, newPassword: 'new-password' })
  api.changeCurrentUserPassword({ newPassword: 'own-password' })
  api.changeUserStatus({ id: 1, status: 0 })
  assert.deepEqual(requests.map(({ url, method }) => [url, method]), [
    ['/admin/user/update', 'put'],
    ['/admin/user/delete', 'delete'],
    ['/admin/user/change-password', 'put'],
    ['/admin/user/current/password', 'put'],
    ['/admin/user/status', 'put']
  ])
})

test('前端通配权限限定业务边界并按后台 scope 生成完整码', async () => {
  let permissions = []
  const api = await loadModule('../src/platform/auth/permission.js', { getCurrentUserPermissions() {} }, {
    localStorage: { getItem: () => JSON.stringify({ permissions }) }
  })
  permissions = ['admin:sys:user:*']
  assert.equal(api.hasPerm('sys:user:update'), true)
  assert.equal(api.hasPerm('admin:sys:user'), true)
  assert.equal(api.hasPerm('sys:role:update'), false)
  permissions = ['admin:*']
  assert.equal(api.hasPerm('sys:user:delete'), true)
  assert.equal(api.permissionMatches('member:coupon:use', 'admin:*'), false)
  permissions = []
  assert.equal(api.hasPerm('sys:user:query'), false)
  permissions = ['*']
  assert.equal(api.hasPerm('sys:user:query'), false)
  permissions = ['sys:user:query']
  assert.equal(api.hasPerm('sys:user:query'), false)
})

test('批量禁用调用实际接口并如实报告部分失败', async () => {
  const source = await readFile(new URL('../src/modules/user/views/RoleManagement.vue', import.meta.url), 'utf8')
  const body = source.slice(source.indexOf('const handleBatchDisable ='), source.indexOf('const handleEdit ='))
  const selectedRows = { value: [{ id: 1, name: '角色一', code: 'admin:one' }, { id: 2, name: '角色二', code: 'admin:two' }] }
  const requests = []
  const messages = []
  let refreshed = 0
  const context = vm.createContext({
    selectedRows,
    ElMessageBox: { confirm: async () => {} },
    ElMessage: { success: message => messages.push(message), warning: message => messages.push(message) },
    changeRoleStatus: async request => {
      requests.push(request)
      if (request.id === 2) throw new Error('无权限')
    },
    loadData: async () => { refreshed++ }
  })
  const module = new vm.SourceTextModule(`${body}\nexport { handleBatchDisable }`, { context })
  await module.link(() => {})
  await module.evaluate()
  await module.namespace.handleBatchDisable()
  assert.deepEqual(requests.map(request => [request.id, request.status]), [[1, 0], [2, 0]])
  for (const request of requests) assert.deepEqual(Object.keys(request).sort(), ['id', 'status'])
  assert.match(messages[0], /已禁用 1 个角色，1 个失败/)
  assert.equal(selectedRows.value.length, 0)
  assert.equal(refreshed, 1)
})

test('批量禁用用户只提交标识和状态', async () => {
  const source = await readFile(new URL('../src/modules/user/views/UserList.vue', import.meta.url), 'utf8')
  const body = source.slice(source.indexOf('const handleBatchDisable ='), source.indexOf('const handleEdit ='))
  const requests = []
  const messages = []
  const context = vm.createContext({
    selectedRows: { value: [{ id: 8 }] },
    ElMessageBox: { confirm: async () => {} },
    ElMessage: { success: message => messages.push(message), warning: message => messages.push(message) },
    changeUserStatus: async request => requests.push(request),
    loadData: async () => {}
  })
  const module = new vm.SourceTextModule(`${body}\nexport { handleBatchDisable }`, { context })
  await module.link(() => {})
  await module.evaluate()
  await module.namespace.handleBatchDisable()
  assert.equal(requests[0].id, 8)
  assert.equal(requests[0].status, 0)
  assert.deepEqual(Object.keys(requests[0]).sort(), ['id', 'status'])
  assert.match(messages[0], /成功禁用 1 个用户/)
})

test('角色状态请求独立于资料更新', async () => {
  const requests = []
  const api = await loadModule('../src/modules/user/api/role.js', { default: request => requests.push(request) })
  api.changeRoleStatus({ id: 3, status: 0 })
  assert.equal(requests[0].url, '/admin/role/status')
  assert.equal(requests[0].method, 'put')
  assert.deepEqual(Object.keys(requests[0].data).sort(), ['id', 'status'])
})

test('角色权限可全选或清空所有菜单及标准权限', async () => {
  const source = await readFile(new URL('../src/modules/user/views/RoleManagement.vue', import.meta.url), 'utf8')
  assert.match(source, /@change="setAllMenuSelection"/)
  const permissionActions = ['query', 'create', 'update', 'delete', 'export']
  const body = [
    source.slice(source.indexOf('const setMenuPermissions ='), source.indexOf('const clearMenuPermissions =')),
    source.slice(source.indexOf('const setChildrenChecked ='), source.indexOf('const setMenuPermissions =')),
    source.slice(source.indexOf('const setAllMenuSelection ='), source.indexOf('const expandPermissionTree ='))
  ].join('\n')
  const child = { id: 2, perms: 'sys:role', checked: false, indeterminate: false, permissions: {} }
  const parent = { id: 1, perms: 'sys:role', checked: false, indeterminate: true, permissions: {}, children: [child] }
  const menuList = { value: [parent] }
  const context = vm.createContext({ menuList, permissionActions })
  const module = new vm.SourceTextModule(`${body}\nexport { setAllMenuSelection, clearPermissionSelection }`, { context })
  await module.link(() => {})
  await module.evaluate()

  await module.namespace.setAllMenuSelection(true)
  for (const menu of [parent, child]) {
    assert.equal(menu.checked, true)
    assert.equal(menu.indeterminate, false)
    for (const action of permissionActions) assert.equal(menu.permissions[action], true)
  }

  await module.namespace.clearPermissionSelection()
  for (const menu of [parent, child]) {
    assert.equal(menu.checked, false)
    for (const action of permissionActions) assert.equal(menu.permissions[action], false)
  }
})

test('切换账号后丢弃旧权限响应', async () => {
  const data = { token: 'a', userInfo: '{}' }
  const api = await loadModule('../src/platform/auth/permission.js', {
    getCurrentUserPermissions: async () => ({ permissions: ['admin:*'] })
  }, { localStorage: {
    getItem: key => data[key],
    setItem: (key, value) => { data[key] = value }
  } })
  const pending = api.refreshPermissions()
  data.token = 'b'
  await pending
  assert.equal(data.userInfo, '{}')
})
