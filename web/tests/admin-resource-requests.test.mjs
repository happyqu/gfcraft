import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'
import { dirname, resolve } from 'node:path'
import { SourceTextModule, SyntheticModule, createContext } from 'node:vm'
import test from 'node:test'
import { shallowReactive, toRaw, isReactive } from 'vue'
import isEqual from 'lodash/isEqual.js'
import { applyResourcePermissions } from '../src/platform/adminx/utils/resource-permissions.js'
import { initialFilterValue, serializeFilters } from '../src/platform/adminx/utils/filter-utils.js'
import { normalizeCascaderValue } from '../src/platform/adminx/utils/cascader-utils.js'
import { buildAreaOptions, normalizeAreaValues } from '../src/platform/adminx/utils/area-utils.js'

const sourceDir = fileURLToPath(new URL('../src/platform/adminx/composables/', import.meta.url))
const ref = value => ({ value })

test('filter ranges retain zero and one-sided bounds in list/export parameters', async () => {
  const fields = [
    { field: 'price', type: 'number_range', operator: 'between', props: { rangeParams: { start: 'min', end: 'max' } } },
    { field: 'created_at', type: 'date_range', operator: 'between', props: { rangeParams: { start: 'from', end: 'to' } } },
    { field: 'status', type: 'radio' }, { field: 'kind', type: 'checkbox' }
  ]
  const schema = { grid: { quickSearch: ['name'] }, filter: { scopes: [{ name: 'pending' }] } }
  const model = { price: [0, null], created_at: [null, '2026-11-03'], status: 0, kind: [0, 2], _search: 'needle', _scope: 'pending', forged: 'ignored' }
  assert.deepEqual(serializeFilters(fields, model, schema), { min: 0, to: '2026-11-03', status: 0, kind: [0, 2], _search: 'needle', _scope: 'pending' })
  const module = await loadComposable('useAdminResourceList.js', { getAdminxList: async () => ({ list: [] }), batchDeleteAdminxRecords() {} })
  const fixture = listFixture()
  fixture.filterFields.value = fields
  fixture.schema.value = schema
  fixture.searchForm = model
  const list = module.useAdminResourceList(fixture)
  const params = list.buildQueryParamsWithoutPage()
  assert.equal(params.min, 0)
  assert.equal(params.to, '2026-11-03')
  assert.equal(params._search, 'needle')
  assert.equal(params._scope, 'pending')
  assert.equal(params.page, undefined)
  assert.equal(params.forged, undefined)
})

test('filter defaults and query initialization support ranges and typed options', () => {
  const range = { field: 'price', type: 'number_range', operator: 'between', default: [0, 100], props: { rangeParams: { start: 'min', end: 'max' } } }
  assert.deepEqual(initialFilterValue(range, { max: '0' }), [null, 0])
  assert.deepEqual(initialFilterValue(range, {}), [0, 100])
  const copy = initialFilterValue(range, {})
  copy[0] = 20
  assert.equal(range.default[0], 0)
  assert.equal(initialFilterValue({ field: 'status', type: 'radio', default: 0 }, {}), 0)
  assert.equal(initialFilterValue({ field: 'status', type: 'radio', options: [{ value: 0, label: '禁用' }] }, { status: '0' }), 0)
  assert.deepEqual(initialFilterValue({ field: 'kind', type: 'checkbox', options: [{ value: 0 }, { value: 2 }] }, { kind: ['0', '2'] }), [0, 2])
  assert.equal(initialFilterValue({ field: 'active', type: 'switch' }, {}), null)
  assert.equal(initialFilterValue({ field: 'active', type: 'switch' }, { active: '0' }), 0)
  assert.deepEqual(serializeFilters([], { _scope: 'forged', _search: 'ignored' }, {}), {})
})

test('form tips switch by model conditions and interpolate selected values', async () => {
  const { getVisibleFormTips } = await loadComposable('../utils/admin-resource-utils.js', {})
  const tips = [
    {
      type: 'info',
      title: '操作后：',
      content: '会员 {{ member_pin }} 的号码将替换为 {{ target.mobile }}',
      visibleWhen: [{ field: 'operation', operator: '=', value: 'replace' }]
    },
    {
      type: 'warning',
      content: '转出后当前会员可能自动注销',
      visibleWhen: [{ field: 'operation', operator: '=', value: 'transferOut' }]
    }
  ]
  const replaceTips = getVisibleFormTips(tips, {
    operation: 'replace',
    member_pin: '2557631049',
    target: { mobile: '' }
  })
  assert.deepEqual(replaceTips.map(tip => ({
    type: tip.type,
    title: tip.resolvedTitle,
    content: tip.resolvedContent
  })), [{
    type: 'info',
    title: '操作后：',
    content: '会员 2557631049 的号码将替换为 '
  }])
  assert.equal(getVisibleFormTips(tips, { operation: 'transferOut' })[0].resolvedContent, '转出后当前会员可能自动注销')
})

test('form tips use stable identities, own-property paths and typed comparisons', async () => {
  const { getVisibleFormTips, getFormTipLayout, resolveFormTipText, compareCondition, isVisibleByConditions } =
    await loadComposable('../utils/admin-resource-utils.js', {})
  const model = {
    kind: 1, member_pin: '00123', profile: { mobile_number: '138' },
    rows: [{ name: 'First' }], roles: ['admin', 'editor'], zero: 0, flag: false,
    'flat.path': 'literal', flat: { path: 'nested' }
  }
  assert.equal(resolveFormTipText('{{member_pin}}/{{profile.mobile_number}}/{{rows.0.name}}/{{roles}}/{{zero}}/{{flag}}/{{flat.path}}/{{missing}}', model),
    '00123/138/First/admin、editor/0/false/literal/')
  assert.equal(resolveFormTipText('{{memberPin}}/{{profile.mobileNumber}}', model), '/')
  assert.equal(resolveFormTipText('{{constructor.name}}/{{__proto__.constructor.name}}', model), '/')
  assert.equal(resolveFormTipText('{{profile}}', model), '{"mobile_number":"138"}')
  const cases = [
    ['00123', '=', '123', false], ['9007199254740992', '=', '9007199254740993', false],
    ['9007199254740993', '>', '9007199254740992', true],
    [1, '=', '1', true], [false, '=', 0, true], [null, '=', null, true],
    [[1], '=', 1, false], [[], '=', '', false], [[1, 2], '=', ['1', 2], true],
    [1, 'in', ['1', 2], true], [[1, 2], 'in', [1, 2], false],
    ['editor', 'notIn', ['admin'], true], [[1, 2], 'has', '2', true],
    [undefined, '!=', 0, false], ['a', 'unknown', 'a', false], ['', '<', 1, false]
  ]
  for (const [actual, operator, expected, result] of cases) {
    assert.equal(compareCondition(actual, operator, expected), result, String(operator) + ' ' + String(actual))
  }
  assert.equal(isVisibleByConditions([
    { field: 'profile.mobile_number', operator: '=', value: '138' },
    { field: 'roles', operator: 'has', value: 'admin' }
  ], model), true)
  assert.equal(isVisibleByConditions([{ field: 'missing', operator: 'notIn', value: [1] }], model), false)

  const tips = [
    { type: 'info', content: 'A', visibleWhen: [{ field: 'kind', operator: '=', value: 1 }] },
    { type: 'info', content: 'B' },
    { id: 'before-member', position: 'before', field: 'member_pin', content: 'Before' },
    { id: 'after-member', position: 'after', field: 'member_pin', content: 'After' },
    { id: 'private', position: 'after', field: 'denied', content: 'Hidden' },
    { id: 'hidden-anchor', position: 'after', field: 'token', content: 'Hidden input' }
  ]
  const fields = [{ field: 'member_pin', type: 'text' }, { field: 'token', type: 'hidden' }]
  const first = getFormTipLayout(getVisibleFormTips(tips, model), fields)
  assert.equal(first.top[0].id, 'tip-0')
  assert.equal(first.top[1].id, 'tip-1')
  model.kind = 2
  const second = getFormTipLayout(getVisibleFormTips(tips, model), fields)
  assert.equal(second.top.length, 1)
  assert.equal(second.top[0].id, 'tip-1')
  assert.equal(second.before.get('member_pin')[0].id, 'before-member')
  assert.equal(second.after.get('member_pin')[0].id, 'after-member')
  assert.equal(second.after.has('denied'), false)
  assert.equal(second.after.has('token'), false)
  assert.equal(getFormTipLayout(getVisibleFormTips(tips, model), []).after.size, 0)
})

test('cascader filters use typed node IDs and serialize multiple values without paths', () => {
  const options = [{ value: 10, label: '商品', children: [{ value: 0, label: '默认' }, { value: 2, label: '数码' }] }]
  const single = { field: 'category_id', type: 'cascader', options }
  const multiple = { field: 'category_ids', type: 'cascader', options, props: { multiple: true } }
  assert.equal(initialFilterValue(single, { category_id: '0' }), 0)
  assert.deepEqual(initialFilterValue(multiple, { category_ids: ['0', '2'] }), [0, 2])
  assert.deepEqual(initialFilterValue({ ...multiple, default: [0] }), [0])
  assert.deepEqual(serializeFilters([single, multiple], { category_id: 0, category_ids: [0, 2] }, {}), { category_id: 0, category_ids: [0, 2] })
  assert.deepEqual(serializeFilters([single, multiple], { category_id: '', category_ids: [] }, {}), {})
  assert.deepEqual(normalizeCascaderValue(multiple, '0,2'), [0, 2])
})

test('clearing a single select includes the empty value in the edit patch', async () => {
  const utils = await loadComposable('../utils/admin-resource-utils.js', {})
  const field = { field: 'category', type: 'select' }
  const baseline = utils.snapshotEditPayload({ category: 'books' })
  const payload = utils.buildEditPayload([field], { category: utils.getFormFieldProps(field).valueOnClear })
  assert.equal(utils.buildEditPatch([field], payload, baseline).category, '')
  for (const valueOnClear of [0, false, null]) {
    const configured = { ...field, props: { valueOnClear } }
    const cleared = utils.getFormFieldProps(configured).valueOnClear
    assert.equal(utils.buildEditPatch([configured], { category: cleared }, baseline).category, valueOnClear)
  }
})

test('cascader forms round-trip single IDs and comma-separated multiple IDs', async () => {
  const utils = await loadComposable('../utils/admin-resource-utils.js', {})
  const options = [{ value: 10, children: [{ value: 0 }, { value: 2 }] }]
  const single = { field: 'category_id', type: 'cascader', options }
  const multiple = { field: 'category_ids', type: 'cascader', options, props: { multiple: true } }
  assert.equal(utils.getEmptyFormValue(single), '')
  assert.deepEqual(Array.from(utils.getEmptyFormValue(multiple)), [])
  assert.equal(utils.normalizeFormFieldValue(single, '0'), 0)
  const values = utils.normalizeFormFieldValue(multiple, '0,2')
  assert.deepEqual(Array.from(values), [0, 2])
  assert.equal(utils.normalizeSubmitValue(single, 0), 0)
  assert.equal(utils.normalizeSubmitValue(multiple, values), '0,2')
  assert.equal(utils.normalizeSubmitValue(single, null), '')
  assert.equal(utils.normalizeSubmitValue(multiple, null), '')
  const area = { type: 'cascader', props: { area: true, targetFields: ['province', 'city', 'district'] } }
  assert.deepEqual(Array.from(utils.getEmptyFormValue(area)), [])
  const areaModel = {}
  utils.initAreaModel(area, areaModel, { province: '11', city: '1101', district: '110101' })
  const areaPayload = utils.buildSubmitPayload([area], areaModel)
  assert.equal(areaPayload.province, '11')
  assert.equal(areaPayload.city, '1101')
  assert.equal(areaPayload.district, '110101')
  assert.equal(Object.keys(areaPayload).length, 3)
})

test('field write restrictions omit scalar and mapped values from form submission', async () => {
  const { buildSubmitPayload } = await loadComposable('../utils/admin-resource-utils.js', {})
  const fields = [
    { field: 'stock', type: 'number', writeDenied: true },
    { field: 'period', type: 'date_range', writeDenied: true, props: { rangeFields: ['start_at', 'end_at'] } },
    { field: 'price', type: 'number' }
  ]
  const payload = buildSubmitPayload(fields, { stock: 17, start_at: '2026-11-25', end_at: '2026-11-26', price: 12 })
  assert.deepEqual({ ...payload }, { price: 12 })
})

test('file objects submit only storage references, including nested media', async () => {
  const { buildSubmitPayload } = await loadComposable('../utils/admin-resource-utils.js', {})
  const fields = [{ field: 'cover', type: 'image' }, { field: 'rows', type: 'table' }]
  const file = { ref: 'local://upload/a.png', url: '/upload/a.png' }
  const payload = buildSubmitPayload(fields, { cover: file, rows: [{ cover: file, link: 'https://example.com' }] })
  assert.equal(payload.cover, 'local://upload/a.png')
  assert.equal(JSON.stringify(payload.rows), JSON.stringify([{ cover: 'local://upload/a.png', link: 'https://example.com' }]))
})

test('every built-in area leaf has a three-column path including Hong Kong and Macau', async () => {
  const data = JSON.parse(await readFile(new URL('../node_modules/china-area-data/data.json', import.meta.url), 'utf8'))
  const options = buildAreaOptions(data)
  const paths = []
  const visit = (nodes, path = []) => nodes.forEach(node => {
    const next = [...path, node.value]
    if (node.children?.length) visit(node.children, next)
    else paths.push(next)
  })
  visit(options)
  assert.ok(paths.length > 3000)
  assert.ok(paths.every(path => path.length === 3))
  const special = paths.filter(path => ['香港特别行政区', '澳门特别行政区'].includes(path[0]))
  assert.equal(special.length, 26)
  assert.ok(special.every(path => path[0] === path[1] && path[2]))
})

test('area initialization and submission preserve the three declared columns', async () => {
  const utils = await loadComposable('../utils/admin-resource-utils.js', {})
  const area = { field: 'province', type: 'cascader', props: { area: true, targetFields: ['province', 'city', 'district'] } }
  for (const [province, district] of [['香港特别行政区', '中西區'], ['澳门特别行政区', '花地瑪堂區']]) {
    const canonical = [province, province, district]
    assert.deepEqual(normalizeAreaValues([province, district]), [province, district, ''])
    assert.deepEqual(normalizeAreaValues(canonical), canonical)
    const model = {}
    utils.initAreaModel(area, model, { province, city: province, district })
    assert.deepEqual([model.province, model.city, model.district], canonical)
    const payload = utils.buildSubmitPayload([area], { province, city: province, district })
    assert.deepEqual([payload.province, payload.city, payload.district], canonical)
  }
  assert.deepEqual(normalizeAreaValues(['北京市', '市辖区', '东城区']), ['北京市', '市辖区', '东城区'])
  assert.deepEqual(normalizeAreaValues(['香港特别行政区', '香港特别行政区', '']), ['香港特别行政区', '香港特别行政区', ''])
  assert.deepEqual(normalizeAreaValues([]), ['', '', ''])
})

test('schema honors the configured expanded filter panel', async () => {
  const module = await loadComposable('useAdminResourceSchema.js', { getAdminxSchema: async () => ({ schema: { filter: { expanded: true } } }) })
  const expanded = ref(false)
  const loader = module.useAdminResourceSchema({
    filterFields: ref([]), formFields: ref([]), formModel: {}, isSearchExpanded: expanded,
    initColumnVisibility() {}, loadError: ref(''), loading: ref(false),
    loadList: async () => {}, invalidateList() {}, loadSelectOptionFields: async () => {},
    pagination: { page: 1, pageSize: 20 }, resetSearchForm() {},
    schema: ref(null), schemaUrl: ref('/schema'), searchForm: {}, sortState: {}
  })
  await loader.loadSchema()
  assert.equal(expanded.value, true)
})

function deferred() {
  let resolve, reject
  const promise = new Promise((yes, no) => { resolve = yes; reject = no })
  return { promise, resolve, reject }
}

// Load the production composables unchanged, substituting only HTTP and UI
// dependencies. No browser, bundler, or live backend is needed.
async function loadComposable(filename, api, globals = {}, overrides = {}) {
  const context = createContext({
    console: { error() {} }, Blob, AbortController,
    window: { clearTimeout, setTimeout, URL: { createObjectURL: () => 'blob:test', revokeObjectURL() {} } },
    document: { createElement: () => ({ click() {} }), body: { appendChild() {}, removeChild() {} } },
    ...globals
  })
  const cache = new Map()
  const mocks = {
    '@/platform/adminx/api/adminx': { batchDeleteAdminxRecords: assert.fail, deleteAdminxRecord: assert.fail, restoreAdminxRecord: assert.fail, forceDeleteAdminxRecord: assert.fail, ...api },
    '@/common/http/request': { isAuthExpiredError: () => false, default() {} },
    'element-plus': { ElMessage: { success() {}, error() {} }, ElMessageBox: {} },
    'vue': { ref, shallowReactive, toRaw, nextTick: async () => {}, computed: getter => ({ get value() { return getter() } }) },
    'lodash/isEqual.js': { default: isEqual },
    ...overrides
  }
  async function load(path) {
    if (cache.has(path)) return cache.get(path)
    const module = new SourceTextModule(await readFile(path, 'utf8'), { context, identifier: path })
    cache.set(path, module)
    await module.link(async (specifier, parent) => {
      if (mocks[specifier]) {
        const exports = mocks[specifier]
        return new SyntheticModule(Object.keys(exports), function () {
          for (const [key, value] of Object.entries(exports)) this.setExport(key, value)
        }, { context })
      }
      return load(resolve(dirname(parent.identifier), specifier.endsWith('.js') ? specifier : `${specifier}.js`))
    })
    return module
  }
  const module = await load(resolve(sourceDir, filename))
  await module.evaluate()
  return module.namespace
}

function listFixture() {
  return {
    baseUrl: ref('/first'), listUrl: ref('/first/list'),
    filterFields: ref([]), gridFooter: ref(null), gridHeader: ref(null),
    loadError: ref(''), loading: ref(false),
    hasLoadedList: ref(false),
    pagination: { page: 1, pageSize: 20, total: 0 }, props: {},
    resetSearchForm() {}, schema: ref(null), searchForm: {},
    selectedRows: ref([]), sortState: {}, tableData: ref([])
  }
}

test('resource buttons and inline editing follow query/update/delete/export permissions', () => {
  const schema = {
    permission: 'admin:shop:goods',
    actions: { create: true, edit: true, delete: true, batchDelete: true, detail: true, export: true },
    export: { enabled: true }, grid: { columns: [{ field: 'name', editable: true }] }
  }
  const readonly = applyResourcePermissions(schema, permission => permission.endsWith(':query'))
  assert.equal(readonly.actions.detail, true)
  for (const action of ['create', 'edit', 'delete', 'batchDelete', 'export']) assert.equal(readonly.actions[action], false)
  assert.equal(readonly.grid.columns[0].editable, false)
  assert.equal(readonly.export.enabled, false)
  const editor = applyResourcePermissions(schema, permission => /:(query|update)$/.test(permission))
  assert.equal(editor.actions.edit, true)
  assert.equal(editor.grid.columns[0].editable, true)
  assert.equal(editor.actions.create, false)
  assert.equal(editor.actions.delete, false)
  const disabled = applyResourcePermissions({ ...schema, actions: { ...schema.actions, edit: false } }, () => true)
  assert.equal(disabled.grid.columns[0].editable, false)
  assert.equal(schema.grid.columns[0].editable, true)
  assert.equal(schema.actions.delete, true)
})

test('inline saves carry client lock tokens and refresh hook-transformed values', async () => {
  let submitted, reloads = 0
  const module = await loadComposable('useAdminResourceInlineEdit.js', {
    updateAdminxInlineCell: async (url, id, input) => {
      submitted = { url, id, input }
      return { message: 'hook result' }
    }
  })
  const inlineEdit = { rowId: 1, field: 'name', value: 'changed', saving: false }
  const editor = module.useAdminResourceInlineEdit({
    baseUrl: ref('/test'), formFields: ref([{ field: 'updated_at', optimisticLock: true }]),
    inlineEdit, loadSelectOptionFields: async () => {}, loadList: async () => { reloads++ }
  })
  await editor.submitInlineEdit({ id: 1, name: 'old', updated_at: 'client-token' }, { field: 'name' })
  assert.equal(submitted.input.locks.updated_at, 'client-token')
  assert.equal(submitted.input.value, 'changed')
  assert.equal(reloads, 1)
  assert.equal(inlineEdit.saving, false)
})

test('consecutive inline saves use the returned lock without reloading the grid', async () => {
  const tokens = []
  const module = await loadComposable('useAdminResourceInlineEdit.js', {
    updateAdminxInlineCell: async (_url, _id, input) => {
      tokens.push(input.locks.updated_at)
      return { refreshGrid: false, locks: { updated_at: 'next' } }
    }
  })
  let reloads = 0
  const editor = module.useAdminResourceInlineEdit({
    baseUrl: ref('/test'), formFields: ref([{ field: 'updated_at', optimisticLock: true }]),
    inlineEdit: {}, loadSelectOptionFields: async () => {}, loadList: () => { reloads++ }
  })
  const row = { id: 1, name: 'old', updated_at: 'initial' }
  const column = { field: 'name', editable: true }
  for (const value of ['first', 'second']) {
    await editor.startInlineEdit(row, column)
    await editor.handleInlineValueChange(row, column, value, true)
  }
  assert.deepEqual(tokens, ['initial', 'next'])
  assert.equal(reloads, 0)
})

test('a late inline save cannot refresh or unlock a new edit of the same cell', async () => {
  const first = deferred(), second = deferred()
  const requests = [first, second]
  const { useAdminResourceInlineEdit } = await loadComposable('useAdminResourceInlineEdit.js', {
    updateAdminxInlineCell: () => requests.shift().promise
  })
  let reloads = 0
  const inlineEdit = {}
  const editor = useAdminResourceInlineEdit({
    baseUrl: ref('/test'), formFields: ref([]), inlineEdit,
    loadSelectOptionFields: async () => {}, loadList: async () => { reloads++ }
  })
  const column = { field: 'name', editable: true }
  const oldRow = { id: 1, name: 'old' }, newRow = { id: 1, name: 'new' }
  await editor.startInlineEdit(oldRow, column)
  const old = editor.handleInlineValueChange(oldRow, column, 'changed', true)
  editor.cancelInlineEdit()
  await editor.startInlineEdit(newRow, column)
  const current = editor.handleInlineValueChange(newRow, column, 'changed', true)
  first.resolve({})
  await old
  assert.equal(reloads, 0)
  assert.equal(inlineEdit.saving, true)
  assert.equal(inlineEdit.rowId, 1)
  second.resolve({})
  await current
  assert.equal(reloads, 1)
  assert.equal(inlineEdit.saving, false)
})

function formFixture() {
  return {
    actionContext: ref(null), actionDialogVisible: ref(false), actionSubmitting: ref(false),
    currentAction: ref(null), currentActionRow: ref(null), actionFormFields: ref([{ field: 'name', type: 'text' }]),
    actionFormModel: {}, actionFormRef: ref({ validate: async () => {}, clearValidate() {} }),
    searchForm: {}, selectedRows: ref([]), visibleFormFields: ref([]), visibleActionFormFields: ref([]),
    baseUrl: ref('/resource'), schema: ref({}), activeQuery: ref({}),
    formFields: ref([{ field: 'name', type: 'text' }]), formModel: {},
    dialogMode: ref(''), dialogVisible: ref(false), editingId: ref(null),
    formRef: ref({ validate: async () => {}, clearValidate() {} }),
    submitting: ref(false), loadList() {}, loadSelectOptionFields: async () => {},
    showActionResultDialog: () => false
  }
}

function actionFixture() {
  const fixture = formFixture()
  return Object.assign(fixture, {
    resetActionResultDialog() {},
    resetActionFormModel(action, row) {
      Object.keys(fixture.actionFormModel).forEach(key => { delete fixture.actionFormModel[key] })
      fixture.actionFormModel.name = row?.name || 'default'
      fixture.actionFormFields.value = action.form.fields
    }
  })
}

const actionApi = {
  getAdminxDetail() {}, createAdminxRecord() {}, updateAdminxRecord() {}, deleteAdminxRecord() {}, runAdminxAction() {}
}

test('resource invalidation stops pending row, header and batch confirmations', async () => {
  for (const scope of ['row', 'header', 'batch']) {
    const confirmation = deferred(), calls = []
    const module = await loadComposable('useAdminResourceActions.js', { runAdminxAction: (...args) => { calls.push(args); return {} } }, {}, {
      'element-plus': { ElMessage: {}, ElMessageBox: { confirm: () => confirmation.promise } }
    })
    const fixture = actionFixture(), actions = module.useAdminResourceActions(fixture)
    fixture.selectedRows.value = [{ id: 7 }]
    const action = { name: 'approve', scope, confirm: 'confirm?' }
    const pending = scope === 'row' ? actions.handleRowAction(action, { id: 7 })
      : scope === 'batch' ? actions.handleBatchAction(action) : actions.handleHeaderAction(action)
    actions.invalidateActions() // Same URL can also represent a new query/resource instance.
    confirmation.resolve()
    await pending
    assert.equal(calls.length, 0)
  }
})

test('trash mode is shared by list and export only when enabled', async () => {
  const module = await loadComposable('useAdminResourceList.js', { getAdminxList() {} })
  const fixture = listFixture()
  const list = module.useAdminResourceList(fixture)
  fixture.searchForm.trashMode = 'all'
  assert.equal(list.buildQueryParams().trashMode, undefined)
  fixture.schema.value = { grid: { trash: { enabled: true } } }
  for (const mode of ['normal', 'deleted', 'all']) {
    fixture.searchForm.trashMode = mode
    assert.equal(list.buildQueryParams().trashMode, mode)
    assert.equal(list.buildQueryParamsWithoutPage().trashMode, mode)
  }
})

test('deleted list returns to the last available page and excludes deleted selections', async () => {
  const pages = []
  const module = await loadComposable('useAdminResourceList.js', {
    getAdminxList: async (_, params) => {
      pages.push(params.page)
      return { total: 20, list: params.page === 1 ? [{ id: 7, _deleted: true }] : [] }
    }
  })
  const fixture = listFixture()
  fixture.schema.value = { grid: { trash: { enabled: true } } }
  fixture.searchForm.trashMode = 'deleted'
  fixture.pagination.page = 2
  const list = module.useAdminResourceList(fixture)
  await list.loadList()
  assert.deepEqual(pages, [2, 1])
  assert.equal(fixture.pagination.page, 1)
  assert.equal(fixture.tableData.value[0].id, 7)
  list.handleSelectionChange([...fixture.tableData.value, { id: 8 }])
  assert.deepEqual(fixture.selectedRows.value, [{ id: 8 }])
})

for (const operation of ['forceDelete', 'restore', 'delete', 'batchDelete']) {
  const batch = operation === 'batchDelete'
  test(`${operation} binds its original target and ignores stale confirmations and responses`, async () => {
    for (const stage of ['confirm', 'response', 'success']) {
      const confirmation = deferred(), response = deferred(), calls = []
      let loads = 0
      const module = await loadComposable('useAdminResourceActions.js', {
        runAdminxAction() {},
        [batch ? 'batchDeleteAdminxRecords' : operation + 'AdminxRecord']: (...args) => { calls.push(args); return response.promise }
      }, {}, { 'element-plus': { ElMessage: { success() {} }, ElMessageBox: { confirm: () => confirmation.promise } } })
      const fixture = actionFixture()
      fixture.loadList = () => { loads++ }
      const actions = module.useAdminResourceActions(fixture)
      const row = { id: 7, _deleted: operation === 'forceDelete' }
      fixture.selectedRows.value = [row]
      const pending = batch ? actions.handleBatchDelete() : operation === 'forceDelete' ? actions.handleForceDelete(row) : operation === 'restore' ? actions.handleRestore(row) : actions.handleDelete(row)
      row.id = 8
      fixture.selectedRows.value = [{ id: 9 }]
      if (stage === 'confirm') actions.invalidateActions()
      confirmation.resolve()
      await new Promise(resolve => setImmediate(resolve))
      assert.equal(calls.length, stage === 'confirm' ? 0 : 1)
      if (calls.length) {
        assert.equal(calls[0][0], '/resource')
        assert.deepEqual(batch ? Array.from(calls[0][1]) : calls[0][1], batch ? [7] : 7)
      }
      if (stage === 'response') actions.invalidateActions()
      response.resolve()
      await pending
      assert.equal(loads, stage === 'success' ? 1 : 0)
      if (stage !== 'success') assert.equal(fixture.selectedRows.value[0].id, 9)
    }
  })
}

test('batch confirmation retains the original selection and ignores stale responses', async () => {
  const confirmation = deferred(), response = deferred(), calls = []
  let loads = 0
  const module = await loadComposable('useAdminResourceActions.js', { runAdminxAction: (...args) => { calls.push(args); return response.promise } }, {}, {
    'element-plus': { ElMessage: { success() {} }, ElMessageBox: { confirm: () => confirmation.promise } }
  })
  const fixture = actionFixture()
  fixture.loadList = () => { loads++ }
  const boundActions = module.useAdminResourceActions(fixture)
  fixture.selectedRows.value = [{ id: 7 }]
  fixture.searchForm.status = [0, 1]
  const pending = boundActions.handleBatchAction({ name: 'approve', scope: 'batch', confirm: 'confirm?' })
  fixture.selectedRows.value = [{ id: 9 }]
  fixture.searchForm.status.push(2)
  confirmation.resolve()
  await new Promise(resolve => setImmediate(resolve))
  assert.deepEqual(Array.from(calls[0][2].ids), [7])
  assert.deepEqual(Array.from(calls[0][2].filters.status), [0, 1])
  assert.equal(calls[0][0], '/resource')
  boundActions.invalidateActions()
  response.resolve({ message: 'old action' })
  await pending
  assert.equal(loads, 0)
})

test('action dialog result takes precedence over message and immediate refresh', async () => {
  const dialog = {
    title: '查询有效余额',
    summary: [
      { label: '账面余额', value: '30' },
      { label: '有效余额', value: '20' }
    ]
  }
  const toasts = []
  let loads = 0, resets = 0
  const module = await loadComposable('useAdminResourceActions.js', {
    runAdminxAction: async () => ({ dialog, message: '不应显示', refreshGrid: true })
  }, {}, {
    'element-plus': { ElMessage: { success: message => { toasts.push(message) } }, ElMessageBox: {} }
  })
  const fixture = actionFixture()
  fixture.loadList = () => { loads++ }
  fixture.resetActionResultDialog = () => { resets++ }
  fixture.showActionResultDialog = response => {
    fixture.presentedDialog = response?.dialog
    return Boolean(response?.dialog)
  }
  const actions = module.useAdminResourceActions(fixture)
  await actions.handleRowAction({ name: 'queryValidBalance', scope: 'row' }, { id: 7 })
  assert.equal(fixture.presentedDialog, dialog)
  assert.equal(toasts.length, 0)
  assert.equal(loads, 0)
  actions.invalidateActions()
  assert.equal(resets, 2)
})

test('action result dialog refreshes once only when closed by the user', async () => {
  let loads = 0
  const module = await loadComposable('useAdminActionResult.js', {})
  const result = module.useAdminActionResult(() => { loads++ })
  const refreshDialog = { title: '导入完成', refreshOnClose: true, summary: [] }

  assert.equal(result.show({ dialog: refreshDialog }), true)
  assert.equal(result.visible.value, true)
  result.visible.value = false
  result.handleClosed(refreshDialog)
  assert.equal(loads, 1)
  assert.equal(result.dialog.value, null)

  const quietDialog = { title: '查询结果', refreshOnClose: false, summary: [] }
  result.show({ dialog: quietDialog })
  result.visible.value = false
  result.handleClosed(quietDialog)
  assert.equal(loads, 1)

  const staleDialog = { title: '旧结果', refreshOnClose: true, summary: [] }
  result.show({ dialog: staleDialog })
  result.reset()
  result.handleClosed(staleDialog)
  assert.equal(loads, 1)
  assert.equal(result.visible.value, false)
  assert.equal(result.dialog.value, null)
})

test('late action options cannot overwrite a new dialog or reopen after invalidation', async () => {
  const options = deferred()
  const module = await loadComposable('useAdminResourceActions.js', { runAdminxAction() {} })
  const fixture = actionFixture()
  fixture.loadSelectOptionFields = async (_fields, model) => {
    if (model.name === 'old') { await options.promise; model.name = 'stale' }
  }
  const actions = module.useAdminResourceActions(fixture)
  const action = { name: 'approve', form: { fields: [{ field: 'name', type: 'text' }] } }
  const pending = actions.handleRowAction(action, { id: 1, name: 'old' })
  await actions.handleRowAction(action, { id: 2, name: 'new' })
  options.resolve()
  await pending
  assert.equal(fixture.actionFormModel.name, 'new')
  assert.equal(fixture.currentActionRow.value.id, 2)
  actions.invalidateActions()
  assert.equal(fixture.actionDialogVisible.value, false)
  assert.equal(fixture.currentAction.value, null)
})

test('action submit stops after resource switches during validation, confirmation or upload', async () => {
  for (const phase of ['validation', 'confirmation', 'upload']) {
    const gate = deferred(), calls = [], uploads = []
    const fixture = actionFixture()
    const overrides = {
      'element-plus': { ElMessage: { success() {} }, ElMessageBox: { confirm: () => gate.promise } },
      '@/common/http/request': { isAuthExpiredError: () => false, default: request => { uploads.push(request); return gate.promise } }
    }
    const formModule = await loadComposable('useAdminResourceForm.js', { ...actionApi, runAdminxAction: (...args) => { calls.push(args); return {} } }, {}, overrides)
    const actionsModule = await loadComposable('useAdminResourceActions.js', { runAdminxAction() {} })
    const actions = actionsModule.useAdminResourceActions(fixture)
    const action = { name: 'approve', form: { fields: fixture.actionFormFields.value }, ...(phase === 'confirmation' ? { confirm: 'confirm?' } : {}) }
    await actions.handleRowAction(action, { id: 7, name: phase === 'upload' ? 'data:image/png;base64,dGVzdA==' : 'original' })
    if (phase === 'validation') fixture.actionFormRef.value.validate = () => gate.promise
    const form = formModule.useAdminResourceForm(fixture)
    const pending = form.handleActionSubmit()
    await new Promise(resolve => setImmediate(resolve))
    actions.invalidateActions()
    fixture.baseUrl.value = '/other-resource'
    gate.resolve({ url: '/uploaded.png' })
    await pending
    assert.equal(calls.length, 0, phase)
    assert.equal(fixture.actionSubmitting.value, false)
    if (phase === 'upload') assert.equal(uploads[0].url, '/resource/action/approve/upload')
  }
})

test('row edits omit unchanged fields but preserve unfreezing and clearing a date', async () => {
  const calls = []
  const { useAdminResourceForm } = await loadComposable('useAdminResourceForm.js', {
    ...actionApi,
    runAdminxAction: async (_, name, req) => { calls.push(JSON.parse(JSON.stringify(req.payload))) }
  })
  const fixture = formFixture()
  const fields = [
    { field: 'nickname', type: 'text' },
    { field: 'is_frozen', type: 'switch', props: { submitOnChange: true } },
    { field: 'password_changed_at', type: 'datetime', props: { submitOnChange: true } }
  ]
  const action = { name: 'edit', form: { fields } }
  const row = { id: 7, nickname: 'A', is_frozen: '1', password_changed_at: '2026-01-01 12:00:00' }
  fixture.actionFormFields.value = fields
  fixture.currentAction.value = action
  fixture.currentActionRow.value = row
  fixture.actionContext.value = { isCurrent: () => true }
  const form = useAdminResourceForm(fixture)
  form.resetActionFormModel(action, row)
  fixture.actionFormModel.nickname = 'B'
  await form.handleActionSubmit()
  assert.deepEqual(calls[0], { nickname: 'B' })
  Object.assign(fixture.actionFormModel, { is_frozen: 0, password_changed_at: null })
  await form.handleActionSubmit()
  assert.deepEqual(calls[1], { nickname: 'B', is_frozen: 0, password_changed_at: null })
})

test('closing an action dialog stops submission and keeps the form until the animation ends', async () => {
  const validation = deferred()
  let submissions = 0
  let cleared = 0
  const module = await loadComposable('useAdminResourceForm.js', {
    ...actionApi,
    runAdminxAction: async () => { submissions++ }
  })
  const fixture = actionFixture()
  const action = { name: 'edit', form: { fields: fixture.actionFormFields.value } }
  const row = { id: 7 }
  fixture.currentAction.value = action
  fixture.currentActionRow.value = row
  fixture.actionContext.value = { isCurrent: () => true }
  fixture.actionFormRef.value = { validate: () => validation.promise, clearValidate: () => { cleared++ } }
  const form = module.useAdminResourceForm(fixture)

  const pending = form.handleActionSubmit()
  form.handleActionDialogClose()
  validation.resolve()
  await pending
  assert.equal(submissions, 0)
  assert.equal(fixture.currentAction.value, action)
  assert.equal(fixture.currentActionRow.value, row)
  assert.equal(cleared, 0)

  form.handleActionDialogClosed()
  assert.equal(fixture.currentAction.value, null)
  assert.equal(fixture.currentActionRow.value, null)
  assert.equal(cleared, 1)
})

test('old action completion cannot close or unlock a newer action dialog', async () => {
  const response = deferred(), calls = []
  let loads = 0
  const fixture = actionFixture()
  fixture.loadList = () => { loads++ }
  const actionsModule = await loadComposable('useAdminResourceActions.js', { runAdminxAction() {} })
  const formModule = await loadComposable('useAdminResourceForm.js', {
    ...actionApi, runAdminxAction: (...args) => { calls.push(args); return response.promise }
  })
  const actions = actionsModule.useAdminResourceActions(fixture), form = formModule.useAdminResourceForm(fixture)
  const action = { name: 'approve', form: { fields: fixture.actionFormFields.value } }
  await actions.handleRowAction(action, { id: 7, name: 'original' })
  const pending = form.handleActionSubmit()
  await new Promise(resolve => setImmediate(resolve))
  assert.equal(calls[0][2].id, 7)
  assert.equal(calls[0][2].payload.name, 'original')
  actions.invalidateActions()
  await actions.handleRowAction(action, { id: 9, name: 'new' })
  fixture.actionSubmitting.value = true
  response.resolve({ message: 'old response' })
  await pending
  assert.equal(fixture.actionDialogVisible.value, true)
  assert.equal(fixture.actionSubmitting.value, true)
  assert.equal(fixture.currentActionRow.value.id, 9)
  assert.equal(loads, 0)
})

test('current action form submits once and closes normally after success', async () => {
  const fixture = actionFixture(), calls = []
  let loads = 0
  fixture.loadList = () => { loads++ }
  fixture.selectedRows.value = [{ id: 7 }, { id: 8 }]
  const actionsModule = await loadComposable('useAdminResourceActions.js', { runAdminxAction() {} })
  const formModule = await loadComposable('useAdminResourceForm.js', {
    ...actionApi, runAdminxAction: async (...args) => { calls.push(args); return {} }
  })
  const actions = actionsModule.useAdminResourceActions(fixture), form = formModule.useAdminResourceForm(fixture)
  await actions.handleBatchAction({ name: 'approve', scope: 'batch', form: { fields: fixture.actionFormFields.value } })
  fixture.selectedRows.value = [{ id: 9 }]
  fixture.actionFormModel.name = 'reason'
  const submit = form.handleActionSubmit()
  await form.handleActionSubmit()
  await submit
  assert.equal(calls.length, 1)
  assert.deepEqual(Array.from(calls[0][2].ids), [7, 8])
  assert.equal(calls[0][2].payload.name, 'reason')
  assert.equal(fixture.actionDialogVisible.value, false)
  assert.equal(fixture.actionSubmitting.value, false)
  assert.equal(loads, 1)
})

test('form action result dialog closes the form and defers refresh until dialog close', async () => {
  const fixture = actionFixture()
  const dialog = { title: '导入完成', refreshOnClose: true, summary: [] }
  let loads = 0, presented
  fixture.loadList = () => { loads++ }
  fixture.showActionResultDialog = response => {
    if (!response?.dialog) return false
    presented = response.dialog
    return true
  }
  const actionsModule = await loadComposable('useAdminResourceActions.js', { runAdminxAction() {} })
  const formModule = await loadComposable('useAdminResourceForm.js', {
    ...actionApi,
    runAdminxAction: async () => ({ dialog, message: '不应显示', refreshGrid: true })
  })
  const actions = actionsModule.useAdminResourceActions(fixture), form = formModule.useAdminResourceForm(fixture)
  await actions.handleRowAction({
    name: 'import',
    form: { fields: [{ field: 'name', type: 'text' }] }
  }, { id: 7, name: 'file.xlsx' })
  await form.handleActionSubmit()
  assert.equal(fixture.actionDialogVisible.value, false)
  assert.equal(presented, dialog)
  assert.equal(loads, 0)
})

test('late edit details cannot overwrite a newer row or its save payload', async () => {
  const first = deferred(), second = deferred(), saved = []
  const module = await loadComposable('useAdminResourceForm.js', {
    getAdminxDetail: (_url, id) => id === 1 ? first.promise : second.promise,
    updateAdminxRecord: async (_url, id, payload) => { saved.push({ id, payload }); return {} },
    createAdminxRecord() {}, deleteAdminxRecord() {}, runAdminxAction() {}
  })
  const fixture = formFixture(), form = module.useAdminResourceForm(fixture)
  const a = form.handleEdit({ id: 1 }), b = form.handleEdit({ id: 2 })
  await form.handleSubmit()
  assert.equal(saved.length, 0)
  second.resolve({ name: 'row B' })
  await b
  first.resolve({ name: 'row A' })
  await a
  assert.equal(fixture.formModel.name, 'row B')
  fixture.formModel.name = 'edited B'
  await form.handleSubmit()
  assert.equal(saved[0].id, 2)
  assert.equal(saved[0].payload.name, 'edited B')
})

test('late edit option initialization uses an isolated model', async () => {
  const options = deferred()
  const module = await loadComposable('useAdminResourceForm.js', {
    getAdminxDetail: async (_url, id) => ({ name: `row ${id}` }),
    updateAdminxRecord() {}, createAdminxRecord() {}, deleteAdminxRecord() {}, runAdminxAction() {}
  })
  const fixture = formFixture()
  fixture.loadSelectOptionFields = async (_fields, model) => {
    if (model.name === 'row 1') { await options.promise; model.name = 'stale options' }
  }
  const form = module.useAdminResourceForm(fixture)
  const a = form.handleEdit({ id: 1 })
  await new Promise(resolve => setImmediate(resolve))
  await form.handleEdit({ id: 2 })
  options.resolve()
  await a
  assert.equal(fixture.formModel.name, 'row 2')
  assert.equal(fixture.editingId.value, 2)
  assert.equal(form.formLoading.value, false)
})

test('detail respects explicit nulls and displays mapped ranges from their endpoints', async () => {
  const record = { name: null, start_at: '09:00', end_at: '18:00' }
  const { useAdminResourceForm } = await loadComposable('useAdminResourceForm.js', {
    ...actionApi,
    getAdminxDetail: async () => ({ record })
  })
  const fixture = Object.assign(formFixture(), {
    detailFields: ref([
      { field: 'name', type: 'text' }, { field: 'note', type: 'text' },
      { field: 'hours', type: 'time_range', props: { rangeFields: ['start_at', 'end_at'] } }
    ]),
    detailModel: {}, detailVisible: ref(false)
  })
  const form = useAdminResourceForm(fixture)
  await form.handleDetail({ id: 1, name: 'old', note: 'list only' })
  assert.deepEqual(fixture.detailModel, { name: '', note: 'list only', hours: '09:00 至 18:00' })
  for (const [start_at, end_at, expected] of [
    ['09:00', null, '09:00 起'], ['', '09:00', '截至 09:00'], [null, '', '']
  ]) {
    Object.assign(record, { start_at, end_at })
    await form.handleDetail({ id: 1 })
    assert.equal(fixture.detailModel.hours, expected)
  }
})

test('late detail responses cannot replace a newer detail or reopen an invalidated dialog', async () => {
  const first = deferred(), invalidated = deferred()
  const module = await loadComposable('useAdminResourceForm.js', {
    ...actionApi,
    getAdminxDetail: (_url, id) => ({ 1: first.promise, 2: { name: 'row B' }, 3: invalidated.promise })[id]
  })
  const fixture = Object.assign(formFixture(), {
    detailFields: ref([{ field: 'name', type: 'text' }]), detailModel: {}, detailVisible: ref(false)
  })
  const form = module.useAdminResourceForm(fixture)
  const a = form.handleDetail({ id: 1 })
  await form.handleDetail({ id: 2 })
  first.resolve({ name: 'row A' })
  await a
  assert.equal(fixture.detailModel.name, 'row B')

  fixture.detailVisible.value = false
  const c = form.handleDetail({ id: 3 })
  form.invalidateDetailRequests()
  invalidated.resolve({ name: 'row C' })
  await c
  assert.equal(fixture.detailVisible.value, false)
})

test('closing a form invalidates pending details and pending submit validation', async () => {
  const first = deferred(), validation = deferred()
  let writes = 0
  const module = await loadComposable('useAdminResourceForm.js', {
    getAdminxDetail: (_url, id) => id === 1 ? first.promise : Promise.resolve({ name: 'row B' }),
    updateAdminxRecord: async () => { writes++; return {} },
    createAdminxRecord() {}, deleteAdminxRecord() {}, runAdminxAction() {}
  })
  const fixture = formFixture(), form = module.useAdminResourceForm(fixture)
  const a = form.handleEdit({ id: 1 })
  form.handleDialogClose()
  first.resolve({ name: 'row A' })
  await a
  assert.equal(fixture.dialogVisible.value, false)
  await form.handleEdit({ id: 2 })
  fixture.formRef.value.validate = () => validation.promise
  const submit = form.handleSubmit()
  form.invalidateFormRequests()
  validation.resolve()
  await submit
  assert.equal(writes, 0)
})

test('mapped date ranges initialize validation values and submit only target fields', async () => {
  const utils = await loadComposable('../utils/admin-resource-utils.js', {})
  const rangeUtils = await loadComposable('../utils/admin-form-utils.js', {})
  const field = { field: 'active_time', type: 'datetime_range', required: true, props: { rangeFields: ['start_at', 'end_at'] } }
  const model = {}
  rangeUtils.initDateRangeModel(field, model, { start_at: '2026-11-01', end_at: '2026-11-03' })
  assert.deepEqual(Array.from(model.active_time), ['2026-11-01', '2026-11-03'])
  const payload = utils.buildSubmitPayload([field], model)
  assert.equal(payload.start_at, '2026-11-01')
  assert.equal(payload.end_at, '2026-11-03')
  assert.equal(payload.active_time, undefined)
  rangeUtils.initDateRangeModel(field, model, {})
  assert.equal(model.active_time.length, 0)
})

test('background refresh reuses equal rows, updates metadata and detects nested changes', async () => {
  let value = 'first', total = 1
  const module = await loadComposable('useAdminResourceList.js', {
    getAdminxList: async () => ({
      list: [{ id: 1, info: { value } }], total, header: { title: 'test' }, footer: { total }
    })
  })
  const fixture = listFixture()
  const loader = module.useAdminResourceList(fixture)
  const refresh = () => loader.loadList({ reuseQuery: true, background: true })
  await loader.loadList()
  const rows = fixture.tableData.value
  const header = fixture.gridHeader.value
  assert.ok(isReactive(rows[0]))
  assert.ok(!isReactive(rows[0].info))
  loader.handleSelectionChange(rows)
  total = 2
  await refresh()
  assert.equal(fixture.tableData.value, rows)
  assert.equal(fixture.selectedRows.value[0], rows[0])
  assert.equal(fixture.gridHeader.value, header)
  assert.equal(fixture.gridFooter.value.total, total)
  assert.equal(fixture.pagination.total, total)
  value = 'changed'
  await refresh()
  assert.equal(fixture.tableData.value[0].info.value, value)
  assert.equal(fixture.selectedRows.value.length, 0)
  loader.handleSelectionChange(fixture.tableData.value)
  await loader.loadList()
  assert.equal(fixture.selectedRows.value.length, 0)
})

test('后台刷新插入新日志后，按 ID 复用移位的记录并更新内容有变化的记录', async () => {
  const fixture = listFixture()
  let list = [{ id: 3 }, { id: 2, status: 0 }, { id: 1 }]
  const module = await loadComposable('useAdminResourceList.js', {
    getAdminxList: async () => ({ list, total: list.length })
  })
  const loader = module.useAdminResourceList(fixture)
  await loader.loadList()
  const previous = fixture.tableData.value
  loader.handleSelectionChange(previous)
  list = [{ id: 4 }, { id: 3 }, { id: 2, status: 1 }]
  await loader.loadList({ reuseQuery: true, background: true })
  const current = fixture.tableData.value
  assert.equal(current[0].id, 4)
  assert.equal(current[1], previous[0])
  assert.notEqual(current[2], previous[1])
  assert.equal(current[2].status, 1)
  assert.equal(fixture.selectedRows.value.length, 0)
})

test('显示大字段时替换进行中的查询，沿用已提交的筛选和页码', async () => {
  const fixture = listFixture()
  fixture.listColumns = ref('id,name')
  fixture.pagination.page = 3
  fixture.filterFields.value = [{ field: 'name', type: 'text' }]
  fixture.searchForm.name = 'saved'
  const pending = deferred()
  const calls = []
  const module = await loadComposable('useAdminResourceList.js', {
    getAdminxList: async (_, params, signal) => {
      calls.push({ params, signal })
      if (calls.length === 1) return pending.promise
      return { list: [{ id: 1, request_data: 'payload' }] }
    }
  })
  const loader = module.useAdminResourceList(fixture)
  const first = loader.loadList()
  fixture.searchForm.name = 'draft'
  fixture.listColumns.value = 'id,name,request_data'
  await loader.loadList({ reuseQuery: true })
  assert.equal(calls[0].signal.aborted, true)
  assert.equal(calls[0].params.columns, 'id,name')
  assert.equal(calls[1].params.name, 'saved')
  assert.equal(calls[1].params.page, 3)
  assert.equal(calls[1].params.columns, 'id,name,request_data')
  pending.resolve({ list: [{ id: 1 }] })
  await first
  assert.equal(fixture.tableData.value[0].request_data, 'payload')
  assert.equal(loader.buildQueryParamsWithoutPage().columns, undefined)
})

test('superseded and invalidated list requests abort their network signal', async () => {
  const pending = [deferred(), deferred()]
  const signals = []
  const module = await loadComposable('useAdminResourceList.js', {
    getAdminxList: (_url, _params, signal) => {
      signals.push(signal)
      return pending[signals.length - 1].promise
    },
    batchDeleteAdminxRecords() {}
  })
  const fixture = listFixture()
  const loader = module.useAdminResourceList(fixture)
  const first = loader.loadList()
  const second = loader.loadList()
  assert.equal(signals[0].aborted, true)
  assert.equal(signals[1].aborted, false)
  loader.invalidateList()
  assert.equal(signals[1].aborted, true)
  pending[0].reject(new Error('canceled'))
  pending[1].reject(new Error('canceled'))
  await Promise.all([first, second])
  assert.equal(fixture.loading.value, false)
  assert.equal(fixture.loadError.value, '')
})

test('old list completion cannot overwrite results or end the current loading state', async () => {
  const first = deferred(), second = deferred()
  const queue = [first, second]
  const module = await loadComposable('useAdminResourceList.js', {
    getAdminxList: () => queue.shift().promise, batchDeleteAdminxRecords() {}
  })
  const fixture = listFixture()
  const loader = module.useAdminResourceList(fixture)
  const a = loader.loadList(), b = loader.loadList()
  first.resolve({ list: [{ id: 1 }], total: 1 })
  await a
  assert.equal(fixture.tableData.value.length, 0)
  assert.equal(fixture.loading.value, true)
  second.resolve({ list: [{ id: 2 }], total: 2 })
  await b
  assert.equal(fixture.tableData.value[0].id, 2)
  assert.equal(fixture.pagination.total, 2)
  assert.equal(fixture.loading.value, false)
})

test('old list errors do not replace a newer successful result', async () => {
  const first = deferred(), second = deferred()
  const queue = [first, second]
  const module = await loadComposable('useAdminResourceList.js', {
    getAdminxList: () => queue.shift().promise, batchDeleteAdminxRecords() {}
  })
  const fixture = listFixture()
  const loader = module.useAdminResourceList(fixture)
  const a = loader.loadList(), b = loader.loadList()
  second.resolve({ list: [{ id: 2 }] })
  await b
  first.reject(new Error('old error'))
  await a
  assert.equal(fixture.loadError.value, '')
  assert.equal(fixture.tableData.value[0].id, 2)
})

test('manual list refresh replaces the previous success message without a repeat count', async () => {
  const messages = []
  const module = await loadComposable('useAdminResourceList.js', {
    getAdminxList: async () => ({ list: [] }), batchDeleteAdminxRecords() {}
  }, {}, {
    'element-plus': {
      ElMessage: {
        success(message) {
          const entry = { message, closed: false }
          messages.push(entry)
          return { close: () => { entry.closed = true } }
        },
        warning() {},
        error() {}
      },
      ElMessageBox: {}
    }
  })
  const fixture = listFixture()
  const loader = module.useAdminResourceList(fixture)

  await loader.loadList({ notifyOnSuccess: true })
  await loader.loadList({ notifyOnSuccess: true })

  assert.deepEqual(messages.map(message => message.message), ['列表已刷新', '列表已刷新'])
  assert.equal(messages[0].closed, true)
  assert.equal(messages[1].closed, false)
})

test('resource invalidation rejects late responses even when the URL is unchanged', async () => {
  const pending = deferred()
  const module = await loadComposable('useAdminResourceList.js', {
    getAdminxList: () => pending.promise, batchDeleteAdminxRecords() {}
  })
  const fixture = listFixture()
  const loader = module.useAdminResourceList(fixture)
  const request = loader.loadList()
  loader.invalidateList()
  pending.resolve({ list: [{ id: 1 }] })
  await request
  assert.equal(fixture.tableData.value.length, 0)
  assert.equal(fixture.loading.value, false)
})

test('schema loading only initializes and loads the latest resource', async () => {
  const first = deferred(), second = deferred()
  const queue = [first, second]
  const module = await loadComposable('useAdminResourceSchema.js', { getAdminxSchema: () => queue.shift().promise })
  let listLoads = 0, invalidations = 0
  const fixture = {
    filterFields: ref([]), formFields: ref([]), formModel: {},
    initColumnVisibility() {}, loadError: ref(''), loading: ref(false),
    loadList: async () => { listLoads++ }, invalidateList: () => { invalidations++ },
    loadSelectOptionFields: async () => {}, pagination: { page: 5, pageSize: 20 },
    resetSearchForm() {}, schema: ref(null), schemaUrl: ref('/schema'), searchForm: {}, sortState: {}
  }
  const loader = module.useAdminResourceSchema(fixture)
  const a = loader.loadSchema(), b = loader.loadSchema()
  second.resolve({ schema: { key: 'new', grid: { pageSize: 50 } } })
  await b
  first.resolve({ schema: { key: 'old' } })
  await a
  assert.equal(fixture.schema.value.key, 'new')
  assert.equal(fixture.pagination.page, 1)
  assert.equal(fixture.pagination.pageSize, 50)
  assert.equal(listLoads, 1)
  assert.equal(invalidations, 2)
  assert.equal(fixture.loading.value, false)
})

test('a superseded schema stops after pending option initialization', async () => {
  const options = deferred()
  const module = await loadComposable('useAdminResourceSchema.js', {
    getAdminxSchema: async () => ({ schema: { key: 'first' } })
  })
  let listLoads = 0, optionLoads = 0
  const fixture = {
    filterFields: ref([]), formFields: ref([]), formModel: {},
    initColumnVisibility() {}, loadError: ref(''), loading: ref(false),
    loadList: async () => { listLoads++ }, invalidateList() {},
    loadSelectOptionFields: () => { optionLoads++; return options.promise },
    pagination: {}, resetSearchForm() {}, schema: ref(null), schemaUrl: ref('/schema'), searchForm: {}, sortState: {}
  }
  const loader = module.useAdminResourceSchema(fixture)
  const pending = loader.loadSchema()
  await new Promise(resolve => setImmediate(resolve))
  loader.invalidateSchema()
  options.resolve()
  await pending
  assert.equal(optionLoads, 1)
  assert.equal(listLoads, 0)
})

test('remote options ignore stale responses and reset caches across resources', async () => {
  const first = deferred(), second = deferred()
  const queue = [first, second]
  let requests = 0
  const module = await loadComposable('useAdminResourceOptions.js', {
    getAdminxOptions: () => { requests++; return queue.shift().promise }
  })
  const fixture = { baseUrl: ref('/first'), selectOptions: {}, selectLoading: {}, selectSearchTimers: {} }
  const loader = module.useAdminResourceOptions(fixture)
  const fields = [{ field: 'category', props: { source: { type: 'table' } } }]
  const model = { category: 2 }
  const a = loader.loadSelectOptionFields(fields, model, 'form', { preserveValue: true })
  loader.invalidateOptions()
  fixture.baseUrl.value = '/second'
  const b = loader.loadSelectOptionFields(fields, model, 'form', { preserveValue: true })
  second.resolve({ options: [{ value: 2, label: 'new' }] })
  await b
  first.resolve({ options: [{ value: 1, label: 'old' }] })
  await a
  assert.equal(fixture.selectOptions['form:category'][0].label, 'new')
  assert.equal(fixture.selectLoading['form:category'], false)
  assert.equal(model.category, 2)
  assert.equal(requests, 2)
})

test('async filter options normalize URL values and cached reset values to option types', async () => {
  let requests = 0
  const module = await loadComposable('useAdminResourceOptions.js', {
    getAdminxOptions: async () => {
      requests++
      return { options: [{ value: 0, label: '禁用' }, { value: 1, label: '启用' }] }
    }
  })
  const loader = module.useAdminResourceOptions({ baseUrl: ref('/resource'), selectOptions: {}, selectLoading: {}, selectSearchTimers: {} })
  const fields = [
    { field: 'status', type: 'radio', props: { source: { type: 'table' } } },
    { field: 'kinds', type: 'checkbox', props: { source: { type: 'table' } } }
  ]
  const query = { status: '0', kinds: ['0', '1'] }
  const model = Object.fromEntries(fields.map(field => [field.field, initialFilterValue(field, query)]))
  await loader.loadSelectOptionFields(fields, model, 'filter')
  assert.equal(model.status, 0)
  assert.deepEqual(Array.from(model.kinds), [0, 1])
  assert.deepEqual(serializeFilters(fields, model, {}), { status: 0, kinds: model.kinds })

  // Reset restores URL strings; cached options must normalize them again.
  fields.forEach(field => { model[field.field] = initialFilterValue(field, query) })
  await loader.loadSelectOptionFields(fields, model, 'filter')
  assert.equal(requests, 2)
  assert.equal(model.status, 0)
  assert.deepEqual(Array.from(model.kinds), [0, 1])
})

test('partial option responses normalize matches while preserving other selected values', async () => {
  const module = await loadComposable('useAdminResourceOptions.js', {
    getAdminxOptions: async () => ({ options: [{ value: 0, label: '禁用' }] })
  })
  const loader = module.useAdminResourceOptions({ baseUrl: ref('/resource'), selectOptions: {}, selectLoading: {}, selectSearchTimers: {} })
  const fields = [
    { field: 'status', type: 'radio', props: { source: { type: 'table' } } },
    { field: 'kinds', type: 'checkbox', props: { source: { type: 'table' } } },
    { field: 'missing', type: 'radio', props: { source: { type: 'table' } } }
  ]
  const model = { status: '0', kinds: ['0', '2'], missing: '2' }
  await loader.loadSelectOptionFields(fields, model, 'filter', { preserveValue: true })
  assert.equal(model.status, 0)
  assert.deepEqual(Array.from(model.kinds), [0, '2'])
  assert.equal(model.missing, '2')

  await loader.loadSelectOptionFields(fields, model, 'filter')
  assert.deepEqual(Array.from(model.kinds), [0])
  assert.equal(model.missing, '')
})

test('file exports retain visible columns, filters and selected IDs', async () => {
  const requests = []
  const module = await loadComposable('useAdminResourceExport.js', {
    exportAdminxRecords: async (url, params) => { requests.push({ url, params }); return new Blob(['CSV']) }
  })
  const loader = module.useAdminResourceExport({
    baseUrl: ref('/resource'), schema: ref({ title: 'test' }),
    gridColumns: ref([{ field: 'id' }, { field: 'name' }]),
    selectedRows: ref([{ id: 1 }, { id: 3 }]),
    buildQueryParamsWithoutPage: () => ({ status: 1, sortBy: 'name', sortDir: 'asc' })
  })
  await loader.handleExport()
  await loader.handleExportSelectedRows()
  assert.equal(requests.length, 2)
  assert.equal(requests[0].params.columns, 'id,name')
  assert.equal(requests[0].params.status, 1)
  assert.equal(requests[1].params.ids, '1,3')
  assert.equal(requests[1].params.sortBy, 'name')
})


test('CSV exports omit forbidden columns and escape formulas and header punctuation', async () => {
  const blobs = [], links = []
  const module = await loadComposable('useAdminResourceExport.js', {
    exportAdminxRecords: async () => ({ list: [{ name: '=1+1', secret: 'private' }] })
  }, {
    window: { URL: { createObjectURL: blob => { blobs.push(blob); return 'blob:test' }, revokeObjectURL() {} } },
    document: { createElement: () => { const link = { click() {} }; links.push(link); return link }, body: { appendChild() {}, removeChild() {} } }
  })
  const columns = [{ field: 'name', label: 'Name, label' }, { field: 'secret', label: 'Secret', exportable: false }]
  const exporter = module.useAdminResourceExport({ baseUrl: ref('/resource'), schema: ref({ title: 'report' }), gridColumns: ref(columns), selectedRows: ref([]), buildQueryParamsWithoutPage: () => ({}) })
  await exporter.handleExport()
  assert.equal(await blobs[0].text(), `"Name, label"\n'=1+1`)
  assert.equal(links[0].download, 'report.csv')
})

test('download filenames preserve UTF-8 names and custom Excel extensions', async () => {
  const { downloadFilename } = await import('../src/platform/adminx/utils/download-filename.js')
  assert.equal(downloadFilename("attachment; filename=report.xlsx; filename*=UTF-8''%E6%8A%A5%E8%A1%A8.xlsx"), '报表.xlsx')
  assert.equal(downloadFilename('attachment; filename="report.xlsx"'), 'report.xlsx')
  assert.equal(downloadFilename("attachment; filename=report.xlsx; filename*=UTF-8''%xx"), 'report.xlsx')
  const links = []
  const module = await loadComposable('useAdminResourceExport.js', {
    exportAdminxRecords: async () => ({ blob: new Blob(['excel']), disposition: 'attachment; filename="report.xlsx"' })
  }, { document: { createElement: () => { const link = { click() {} }; links.push(link); return link }, body: { appendChild() {}, removeChild() {} } } })
  const exporter = module.useAdminResourceExport({ baseUrl: ref('/resource'), schema: ref({}), gridColumns: ref([]), selectedRows: ref([{ id: 1 }]), buildQueryParamsWithoutPage: () => ({}) })
  await exporter.handleExport()
  await exporter.handleExportSelectedRows()
  assert.deepEqual(links.map(link => link.download), ['report.xlsx', 'report.xlsx'])
})

test('checkbox editors normalize stored values and CSV retains negative numbers', async () => {
  const utils = await loadComposable('../utils/admin-resource-utils.js', {})
  const column = { type: 'checkbox', options: [{ value: 0 }, { value: 2 }] }
  for (const stored of ['[0,2]', '0,2', ['0', '2']]) {
    assert.deepEqual(Array.from(utils.normalizeFormFieldValue(column, stored)), [0, 2])
  }
  assert.equal(utils.formatCsvCell(-12.5), '-12.5')
  assert.equal(utils.formatCsvCell('@SUM(A1)'), "'@SUM(A1)")
})

test('standalone form cannot save defaults after a failed value load and submits only once after retry', async () => {
  const writes = []
  const category = { field: 'category', type: 'select' }
  const values = { quota: 42, category: 'books', tags: '["a","b"]', children: [{ id: 7, name: 'child' }] }
  const validation = deferred()
  const route = { path: '/adminx-form/settings', meta: {}, query: {} }
  let fetchFails = true
  let onMount
  const module = await loadComposable('useAdminFormResource.js', {
    getAdminxSchema: async () => ({ form: { fields: [
      { field: 'quota', type: 'number', default: 0 }, category,
      { field: 'tags', type: 'list', props: { max: 3 } },
      { field: 'aliases', type: 'list', props: { max: 3 } },
      { field: 'rows', type: 'table' }, { field: 'children', type: 'has_many' },
      { field: 'attrs', type: 'key_value' }, { field: 'settings', type: 'embeds' }, { field: 'profile', type: 'has_one' }
    ] } }),
    getAdminxOptions: async () => ({ options: [] }),
    getAdminxFormValue: async () => {
      if (fetchFails) throw new Error('fixture load failed')
      return { value: values }
    },
    submitAdminxForm: async (url, model) => { writes.push([url, model]); return {} }
  }, {}, {
    vue: {
      computed: getter => ({ get value() { return getter() } }), ref, reactive: value => value,
      onMounted: fn => { onMount = fn }, onBeforeUnmount() {}, watch() {}
    },
    'vue-router': { useRoute: () => route },
    '@/platform/auth/permission': { hasPerm: () => true },
    '@/common/composables/useResponsive': { useResponsive: () => ({}) }
  })
  const form = module.useAdminFormResource()
  form.formRef.value = { validate: () => validation.promise, clearValidate() {} }
  await onMount()
  assert.equal(form.canSubmit.value, false)
  await form.handleSubmit()
  assert.equal(writes.length, 0)

  fetchFails = false
  for (const invalid of ['["broken"', '{"wrong":"shape"}']) {
    values.tags = invalid
    await form.handleReset()
    assert.equal(form.canSubmit.value, false)
    assert.equal(form.loadError.value.length > 0, true)
  }
  values.tags = '["a","b"]'
  values.attrs = '[]'
  await form.handleReset()
  assert.equal(form.canSubmit.value, false)
  values.attrs = '{"color":"blue"}'
  values.settings = { title: 'sample' }
  values.profile = '{"id":7}'
  await form.handleReset()
  assert.equal(form.canSubmit.value, true)
  assert.equal(form.formModel.category, 'books')
  assert.equal(form.getFormFieldProps({ ...category, props: { valueOnClear: 0 } }).valueOnClear, 0)
  assert.deepEqual(JSON.parse(JSON.stringify(form.formModel.tags)), ['a', 'b'])
  form.formModel.category = form.getFormFieldProps(category).valueOnClear
  const first = form.handleSubmit(), duplicate = form.handleSubmit()
  validation.resolve()
  await Promise.all([first, duplicate])
  assert.equal(writes.length, 1)
  assert.equal(writes[0][1].quota, 42)
  assert.equal(JSON.parse(JSON.stringify(writes[0][1])).category, '')
  assert.deepEqual(JSON.parse(JSON.stringify(writes[0][1].tags)), ['a', 'b'])
  assert.deepEqual(JSON.parse(JSON.stringify(writes[0][1].aliases)), [])
  assert.deepEqual(JSON.parse(JSON.stringify(writes[0][1].rows)), [])
  assert.deepEqual(JSON.parse(JSON.stringify(writes[0][1].children)), values.children)
  const saved = JSON.parse(JSON.stringify(writes[0][1]))
  assert.deepEqual(saved.attrs, { color: 'blue' })
  assert.deepEqual(saved.settings, values.settings)
  assert.deepEqual(saved.profile, { id: 7 })
})

test('AdminX iframe actions require the currently displayed frame and matching origin', async () => {
  const trustedFrame = { postMessage() {} }
  let refreshes = 0
  const module = await loadComposable('useAdminResourceActions.js', { runAdminxAction() {} }, {
    URL, window: { location: { origin: 'https://admin.example.test' } }
  })
  const fixture = actionFixture()
  Object.assign(fixture, {
    externalFrame: ref({ url: 'https://frame.example.test/task' }), externalFrameVisible: ref(true),
    externalFrameElement: ref({ contentWindow: trustedFrame }), loadList: () => { refreshes++ }
  })
  const actions = module.useAdminResourceActions(fixture)
  const base = { origin: 'https://frame.example.test', source: trustedFrame, data: { type: 'adminx:refreshList' } }
  actions.handleExternalFrameMessage({ ...base, source: {} })
  actions.handleExternalFrameMessage({ ...base, origin: 'https://elsewhere.example.test' })
  assert.equal(refreshes, 0)
  actions.handleExternalFrameMessage(base)
  assert.equal(refreshes, 1)
  fixture.externalFrameVisible.value = false
  actions.handleExternalFrameMessage(base)
  assert.equal(refreshes, 1)
})

test('CRUD edit loads form-only fields and respects cleared values without field permissions', async () => {
  const { useAdminResourceForm } = await loadComposable('useAdminResourceForm.js', {
    getAdminxDetail: async (_url, _id, edit) => edit
      ? { record: { name: null, note: 'saved note' } }
      : { record: { name: 'summary' } },
    createAdminxRecord() {}, updateAdminxRecord() {}, runAdminxAction() {}
  })
  const fixture = formFixture()
  fixture.formFields.value.push({ field: 'note', type: 'text' })
  await useAdminResourceForm(fixture).handleEdit({ id: 1, name: 'old list value' })
  assert.equal(fixture.formModel.note, 'saved note')
  assert.equal(fixture.formModel.name, '')
})

test('edit keeps cleared range and area values while falling back for missing fields', async () => {
  const { useAdminResourceForm } = await loadComposable('useAdminResourceForm.js', {
    getAdminxDetail: async () => ({ record: { start_at: null, end_at: '', city: '', district: null } }),
    createAdminxRecord() {}, updateAdminxRecord() {}, runAdminxAction() {}
  })
  const fixture = formFixture()
  fixture.formFields.value = [
    { field: 'period', type: 'date_range', props: { rangeFields: ['start_at', 'end_at'] }, default: ['2025-01-01', '2025-01-02'] },
    { field: 'area', type: 'cascader', props: { area: true, targetFields: ['province', 'city', 'district'] }, default: ['', '杭州市', '西湖区'] }
  ]
  await useAdminResourceForm(fixture).handleEdit({
    id: 1, start_at: '2026-01-01', end_at: '2026-01-02', province: '浙江省', city: '宁波市', district: '海曙区'
  })
  const model = fixture.formModel
  assert.deepEqual([model.start_at, model.end_at, model.period.length], ['', '', 0])
  assert.deepEqual([model.province, model.city, model.district], ['浙江省', '', ''])
})

test('clearing and re-adding a HasOne before saving keeps the original child ID', async () => {
  const { buildEditPatch, snapshotEditPayload } = await loadComposable('../utils/admin-resource-utils.js', {})
  const fields = [{ field: 'profile', type: 'has_one', props: { table: 'profiles', foreignKey: 'parent_id' } }]
  const baseline = snapshotEditPayload({ profile: { id: 7, name: 'old' } })
  const cleared = buildEditPatch(fields, { profile: {} }, baseline)
  assert.deepEqual(cleared.profile, {})
  const replaced = buildEditPatch(fields, { profile: { name: 'new' } }, baseline)
  assert.deepEqual({ ...replaced.profile }, { id: 7, name: 'new' })
  const added = buildEditPatch(fields, { profile: { name: 'new' } }, snapshotEditPayload({ profile: {} }))
  assert.deepEqual(added.profile, { name: 'new' })
  const embedded = buildEditPatch([{ field: 'profile', type: 'has_one' }], { profile: { name: 'new' } }, baseline)
  assert.deepEqual(embedded.profile, { name: 'new' })
})

test('CRUD edit submits only normalized changed values and original optimistic lock', async () => {
  const calls = []
  let record = {
    name: 'saved', status: 1, updated_at: 'token', quota: 5,
    cover: { ref: 'local://a.png', url: '/a.png' },
    items: [{ id: 1, title: 'child' }], metadata: { a: 1, b: 2 },
    start_at: '2026-12-01', end_at: '2026-12-03'
  }
  const { useAdminResourceForm } = await loadComposable('useAdminResourceForm.js', {
    getAdminxDetail: async () => JSON.parse(JSON.stringify(record)),
    updateAdminxRecord: async (_url, id, payload) => {
      calls.push({ id, payload: JSON.parse(JSON.stringify(payload)) })
      record = { ...record, ...payload, name: payload.name.toUpperCase(), updated_at: 'token-' + calls.length }
      return { closeModal: false, refreshGrid: false }
    },
    createAdminxRecord() {}, runAdminxAction() {}
  })
  const fixture = formFixture()
  fixture.formFields.value = [
    { field: 'name', type: 'text' },
    { field: 'status', type: 'switch' },
    { field: 'updated_at', type: 'hidden', optimisticLock: true, readonly: true },
    { field: 'quota', type: 'number', writeDenied: true },
    { field: 'cover', type: 'image' },
    { field: 'items', type: 'has_many' },
    { field: 'metadata', type: 'key_value' },
    { field: 'period', type: 'date_range', props: { rangeFields: ['start_at', 'end_at'] } }
  ]
  const form = useAdminResourceForm(fixture)
  await form.handleEdit({ id: 1 })
  // New signed URL and different key order are not changes to stored values.
  fixture.formModel.cover = { ref: 'local://a.png', url: '/new-url.png' }
  fixture.formModel.metadata = { b: 2, a: 1 }
  fixture.formModel.quota = 999
  await form.handleSubmit()
  assert.equal(calls.length, 0)
  assert.equal(fixture.dialogVisible.value, false)

  await form.handleEdit({ id: 1 })
  fixture.formModel.name = 'changed'
  fixture.formModel.status = 0
  fixture.formModel.items[0].title = ''
  fixture.formModel.end_at = ''
  await form.handleSubmit()
  assert.deepEqual(calls, [{
    id: 1, payload: { name: 'changed', status: 0, items: [{ id: 1, title: '' }], end_at: '', updated_at: 'token' }
  }])
  assert.equal(fixture.formModel.name, 'CHANGED')
  assert.equal(fixture.formModel.updated_at, 'token-1')
  fixture.formModel.name = 'again'
  await form.handleSubmit()
  assert.deepEqual(calls[1], { id: 1, payload: { name: 'again', updated_at: 'token-1' } })
  await form.handleSubmit()
  assert.equal(calls.length, 2)
})

test('edit option initialization preserves a saved dependent value', async () => {
  const { useAdminResourceOptions } = await loadComposable('useAdminResourceOptions.js', { getAdminxOptions: assert.fail })
  const options = useAdminResourceOptions({ baseUrl: ref('/resource'), selectOptions: {}, selectLoading: {}, selectSearchTimers: {} })
  const fields = [{ field: 'child', type: 'select', props: { dependsOn: { field: 'parent' }, dependsOptions: { 1: [{ value: 2 }] } } }]
  const model = { parent: 1, child: 3 }
  await options.loadSelectOptionFields(fields, model, 'form', { preserveValue: true })
  assert.equal(model.child, 3)
  model.child = '2'
  await options.loadSelectOptionFields(fields, model, 'form', { preserveValue: true })
  assert.equal(model.child, 2)
  model.parent = 4
  await options.refreshDependentOptions(fields, model, 'form')
  assert.equal(model.child, '')
})

test('CRUD create ignores a second submit during validation and allows retry after failure', async () => {
  const calls = []
  const { useAdminResourceForm } = await loadComposable('useAdminResourceForm.js', {
    getAdminxDetail() {}, updateAdminxRecord() {}, runAdminxAction() {},
    createAdminxRecord: async (_url, payload) => { calls.push(payload); return {} }
  })
  const fixture = formFixture()
  const form = useAdminResourceForm(fixture)
  await form.handleCreate()
  fixture.formRef.value.validate = async () => { throw new Error('invalid') }
  await form.handleSubmit()
  assert.equal(fixture.submitting.value, false)
  const validation = deferred()
  fixture.formRef.value.validate = () => validation.promise
  const first = form.handleSubmit()
  const second = form.handleSubmit()
  validation.resolve()
  await Promise.all([first, second])
  assert.equal(calls.length, 1)
  assert.equal(fixture.submitting.value, false)
})

test('new CRUD and row-action form sessions reset only tip dismissal state', async () => {
  const { useAdminResourceForm } = await loadComposable('useAdminResourceForm.js', {
    getAdminxDetail: async () => ({ record: { name: 'another record' } }),
    createAdminxRecord() {}, updateAdminxRecord() {}, runAdminxAction() {}
  })
  const fixture = formFixture()
  let crudResets = 0, actionResets = 0
  fixture.formRef.value.resetTips = () => crudResets++
  fixture.actionFormRef.value.resetTips = () => actionResets++
  const form = useAdminResourceForm(fixture)
  await form.handleCreate()
  await form.handleEdit({ id: 7 })
  assert.equal(crudResets, 2)
  form.resetActionFormModel({ form: { fields: [{ field: 'name', type: 'text' }] } }, { name: 'row' })
  assert.equal(actionResets, 1)
  assert.equal(fixture.actionFormModel.name, 'row')
})

test('CRUD create still sends the complete form', async () => {
  const calls = []
  const { useAdminResourceForm } = await loadComposable('useAdminResourceForm.js', {
    getAdminxDetail() {}, updateAdminxRecord() {}, runAdminxAction() {},
    createAdminxRecord: async (_url, payload) => { calls.push(JSON.parse(JSON.stringify(payload))); return {} }
  })
  const fixture = formFixture()
  fixture.formFields.value = [{ field: 'name', type: 'text' }, { field: 'status', type: 'switch', default: 0 }]
  const form = useAdminResourceForm(fixture)
  await form.handleCreate()
  fixture.formModel.name = 'new'
  await form.handleSubmit()
  assert.deepEqual(calls, [{ name: 'new', status: 0 }])
})
