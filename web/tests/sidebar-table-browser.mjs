import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright'

const webDir = fileURLToPath(new URL('..', import.meta.url))
const server = spawn(process.execPath, ['node_modules/vite/bin/vite.js', '--host=127.0.0.1', '--port=0'], {
  cwd: webDir, windowsHide: true, stdio: ['ignore', 'pipe', 'inherit'], env: { ...process.env, NO_COLOR: '1' }
})
const rowCount = Number(process.env.SIDEBAR_TEST_ROWS || 200)
const baseline = process.env.SIDEBAR_MEASURE_BASELINE === '1'
let browser

try {
  const baseUrl = await new Promise((resolve, reject) => {
    let output = ''
    const timeout = setTimeout(() => reject(new Error(`Vite did not start: ${output}`)), 15000)
    const fail = error => {
      clearTimeout(timeout)
      reject(error)
    }
    server.once('error', fail)
    server.once('exit', code => fail(new Error(`Vite exited (${code}): ${output}`)))
    server.stdout.on('data', chunk => {
      output += chunk.toString()
      const match = output.match(/http:\/\/127\.0\.0\.1:\d+/)
      if (match) {
        clearTimeout(timeout)
        resolve(match[0])
      }
    })
  })

  browser = await chromium.launch({ ignoreDefaultArgs: ['--hide-scrollbars'] })
  const page = await browser.newPage({ viewport: { width: 1360, height: 800 } })
  const errors = []
  page.on('pageerror', error => errors.push(error.message))
  await page.route(url => url.pathname.startsWith('/api/'), route =>
    route.fulfill({ json: { code: 0, data: { list: [] } } }))
  await page.goto(`${baseUrl}/tests/fixtures/sidebar-table.html?rows=${rowCount}`)
  const rows = page.locator('.main-content .el-table__body tr')
  await rows.first().waitFor()
  assert.ok(await page.locator('.header-left .tab-item.is-active').isVisible())
  const right = await page.locator('.header-right').boundingBox()
  assert.ok(right && right.x + right.width >= page.viewportSize().width - 16)
  assert.equal(await rows.count(), rowCount)

  const first = rows.first()
  const containment = td => td.locator('.cell').evaluate(element => getComputedStyle(element).contain)
  assert.equal(await containment(first.locator('td').nth(1)), baseline ? 'none' : 'layout style')
  assert.equal(await containment(first.locator('td').nth(7)), baseline ? 'none' : 'layout style')
  assert.equal(await containment(first.locator('td').first()), 'none', 'checkbox cell is not contained')
  await first.locator('.el-checkbox').click()
  assert.equal(await page.locator('#selected').textContent(), '1')

  const cdp = await page.context().newCDPSession(page)
  await cdp.send('Performance.enable')
  const measure = async () => {
    const { metrics } = await cdp.send('Performance.getMetrics')
    return Object.fromEntries(metrics.map(({ name, value }) => [name, value]))
  }
  const start = await measure()
  for (let i = 0; i < 6; i++) {
    await page.evaluate(async () => {
      document.querySelector('.collapse-btn').click()
      await new Promise(requestAnimationFrame)
      await Promise.all(document.querySelector('.layout-main').getAnimations().map(animation => animation.finished))
    })
  }
  const end = await measure()
  console.log(JSON.stringify({ rows: rowCount, toggles: 6, layoutMs: Math.round((end.LayoutDuration - start.LayoutDuration) * 1000) }))

  // Seek to exact animation times so the width checks don't depend on runner frame rate.
  const geometry = await page.evaluate(async () => {
    const sidebar = document.querySelector('.sidebar')
    const main = document.querySelector('.layout-main')
    const table = main.querySelector('.el-table')
    const header = table.querySelector('.el-table__header th:nth-child(3)')
    const textCell = table.querySelector('.el-table__body tr td:nth-child(3)')
    const getWidths = () => [sidebar.offsetWidth, table.offsetWidth, header.offsetWidth, textCell.offsetWidth]
    const initial = getWidths()
    document.querySelector('.collapse-btn').click()
    await new Promise(requestAnimationFrame)
    const sidebarAnimation = sidebar.getAnimations().find(animation => animation.transitionProperty === 'width')
    const duration = sidebarAnimation.effect.getTiming().duration
    const easing = getComputedStyle(sidebar).transitionTimingFunction
    const animations = [sidebarAnimation, ...main.getAnimations()]
    for (const animation of animations) animation.pause()
    const samples = [initial]
    for (const time of [60, 120, duration]) {
      for (const animation of animations) animation.currentTime = time
      await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))
      samples.push(getWidths())
    }
    for (const animation of animations) animation.finish()
    return { duration, easing, samples }
  })
  assert.equal(geometry.duration, 240)
  assert.equal(geometry.easing, 'cubic-bezier(0.2, 0, 0, 1)')
  assert.equal(geometry.samples[0][0], 220)
  assert.equal(geometry.samples.at(-1)[0], 54)
  for (let i = 1; i < geometry.samples.length; i++) {
    const [sidebar, table, header, body] = geometry.samples[i]
    assert.ok(sidebar < geometry.samples[i - 1][0] && table > geometry.samples[i - 1][1])
    assert.ok(header > geometry.samples[i - 1][2], `column widths must follow the animation: ${JSON.stringify(geometry.samples)}`)
    assert.equal(header, body, 'header and body columns remain aligned')
  }
  assert.ok((await first.textContent()).includes('保持内容完整'))
  assert.equal(await page.locator('#selected').textContent(), '1')
  const actions = Array.from({ length: 6 }, (_, i) => ({
    name: 'pinned' + i, label: '固定操作' + i, pinned: true
  }))
  await page.route('**/admin/global-action/schema', route =>
    route.fulfill({ json: { code: 0, data: { actions } } }))
  await page.setViewportSize({ width: 375, height: 750 })
  await page.addInitScript(() => {
    window.sidebarTransitions = []
    document.addEventListener('transitionrun', event => {
      if (event.target.matches('.sidebar')) window.sidebarTransitions.push(event.propertyName)
    }, true)
  })
  await page.reload()
  const globalMenu = page.getByRole('button', { name: '全局操作', exact: true })
  await globalMenu.waitFor({ timeout: 8000 })
  const drawer = page.locator('.sidebar-mobile')
  await drawer.waitFor({ state: 'attached' })
  assert.ok(await drawer.evaluate(el => el.getBoundingClientRect().right <= 0))
  assert.deepEqual(await page.evaluate(() => window.sidebarTransitions), [])
  await page.evaluate(async () => {
    const { userMenus } = await import('/src/app/router/dynamic.js')
    userMenus.value = [{ id: 1, name: '测试列表', path: '/list' }]
  })
  await page.locator('.collapse-btn').click()
  await page.locator('.sidebar-mobile-open .el-menu-item').getByText('测试列表').click({ timeout: 5000 })
  await page.locator('.sidebar-mobile-open').waitFor({ state: 'detached', timeout: 5000 })
  assert.ok((await page.locator('.tabs-view').boundingBox()).width > 200)
  await globalMenu.click()
  await page.locator('.gf-action-center .run').first().waitFor()
  assert.equal(await page.locator('.gf-action-center .fixed').count(), actions.length)
  await page.keyboard.press('Escape')
  await page.setViewportSize({ width: 1360, height: 800 })
  await page.locator('.header-right [aria-label="固定操作5"]').waitFor()
  assert.equal(await globalMenu.count(), 0)
  // 展开第二组触发滚动条，第一组的箭头应始终保持在同一列。
  await page.evaluate(async () => {
    const { userMenus } = await import('/src/app/router/dynamic.js')
    userMenus.value = [
      { id: 1, name: '常用', children: [{ id: 3, name: '概览', path: '/summary' }] },
      { id: 2, name: '系统', children: Array.from({ length: 24 }, (_, i) => ({
        id: i + 4, name: '菜单' + i, path: '/item-' + i
      })) }
    ]
  })
  const menu = page.locator('.sidebar > .menu')
  if (await menu.isHidden()) await page.locator('.collapse-btn').click()
  await menu.waitFor()
  const titles = menu.locator('.el-sub-menu__title')
  const arrow = titles.first().locator('.el-sub-menu__icon-arrow')
  const arrowLeft = () => arrow.evaluate(el => el.getBoundingClientRect().left)
  const overflows = () => menu.evaluate(el => el.scrollHeight > el.clientHeight)
  assert.equal(await overflows(), false)
  const left = await arrowLeft()
  for (const expanded of [true, false]) {
    await titles.nth(1).click()
    await menu.evaluate(async el => {
      await new Promise(requestAnimationFrame)
      await new Promise(requestAnimationFrame)
      await Promise.allSettled(el.getAnimations({ subtree: true }).map(animation => animation.finished))
    })
    assert.equal(await overflows(), expanded)
    assert.equal(await arrowLeft(), left, '菜单滚动条显隐时箭头发生横移')
  }

  await page.evaluate(() => window.openSummary())
  const tabs = page.locator('.tab-item')
  const positions = () => tabs.evaluateAll(items => items.map(item => [item.offsetLeft, item.offsetWidth]))
  const before = await positions()
  await tabs.first().click()
  await rows.first().waitFor()
  assert.deepEqual(await positions(), before)
  await tabs.last().click()
  const checkIndicator = () => page.waitForFunction(() => {
    const active = document.querySelector('.tab-item.is-active')
    const line = document.querySelector('.tab-indicator').getBoundingClientRect()
    const tab = active.getBoundingClientRect()
    return active.textContent.trim() === 'Summary' && Math.abs(line.left - tab.left - 8) < 1 &&
      Math.abs(line.right - tab.right + 8) < 1
  })
  await checkIndicator()
  await tabs.first().locator('.tab-close-icon').click()
  await checkIndicator()
  await page.route('**/admin/orders/schema*', route => route.fulfill({ json: {
    code: 0, data: { grid: { columns: [{ field: 'name', label: '名称' }] } }
  } }))
  let requests = 0
  let resume
  const blocked = new Promise(resolve => { resume = resolve })
  await page.route('**/admin/orders/list*', async route => {
    if (++requests > 1) await blocked
    await route.fulfill({ json: { code: 0, data: { list: [{ id: 1, name: 'Order-' + requests }], total: 1 } } })
  })
  await page.evaluate(() => window.openOrders())
  await page.getByText('Order-1').first().waitFor({ timeout: 10000 })
  const orderTable = page.locator('#admin-resource-pages .el-table').first()
  const width = await orderTable.evaluate(table => table.offsetWidth)
  await tabs.first().click()
  await checkIndicator()
  const hiddenPage = page.locator('#admin-resource-pages .resource-surface[inert]')
  assert.equal(await hiddenPage.evaluate(el => el.offsetHeight), 0)
  assert.equal(await orderTable.evaluate(table => table.offsetWidth), width)
  const refreshing = page.waitForRequest('**/admin/orders/list*', { timeout: 5000 })
  await tabs.last().click()
  await refreshing
  assert.equal(await hiddenPage.count(), 0)
  assert.ok(await page.getByText('Order-1').first().isVisible())
  assert.equal(await page.locator('.admin-resource-table .el-loading-mask:visible').count(), 0)
  resume()
  await page.getByText('Order-2').first().waitFor({ timeout: 5000 })
  await tabs.first().click()
  await checkIndicator()
  await tabs.last().locator('.tab-close-icon').click()
  await orderTable.waitFor({ state: 'detached', timeout: 3000 })
  // 从列表地址直接加载时，布局和首个列表在同一轮挂载。
  page.on('console', message => {
    if (/Teleport|Unhandled error during execution|label act as value|prop "stripe"|Could not establish connection/.test(message.text())) {
      errors.push(message.text())
    }
  })
  await page.route('**/admin/adminx/operation-log/schema*', route => route.fulfill({ json: {
    code: 0, data: { grid: { columns: [
      { field: 'name', label: '名称' },
      { field: 'request_data', label: '请求数据', hidden: true, onDemand: true }
    ] } }
  } }))
  const logs = Array.from({ length: 100 }, (_, id) => ({ id, name: 'Operation log ' + id }))
  const logQueries = []
  await page.route('**/admin/adminx/operation-log/list*', route => {
    const columns = new URL(route.request().url()).searchParams.get('columns')
    logQueries.push(columns)
    const list = columns?.split(',').includes('request_data')
      ? logs.map(log => ({ ...log, request_data: 'Payload ' + log.id }))
      : logs
    return route.fulfill({ json: { code: 0, data: { list, total: list.length } } })
  })
  await page.goto(`${baseUrl}/tests/fixtures/sidebar-table.html?direct`)
  const activePage = page.locator('#admin-resource-pages .resource-surface:not([inert])')
  await activePage.getByText('Operation log').first().waitFor({ timeout: 5000 }).catch(error => {
    assert.deepEqual(errors, [])
    throw error
  })
  const columnTrigger = activePage.getByRole('button', { name: '显示列' })
  await columnTrigger.click()
  const column = page.locator('.column-settings-item:visible input').first()
  assert.equal(await column.inputValue(), 'name')
  assert.ok(await column.isChecked())
  assert.deepEqual(logQueries, ['id,name'])
  const payloadToggle = page.locator('.column-settings-item:visible').filter({ hasText: '请求数据' })
  await payloadToggle.click()
  await activePage.getByText('Payload 0', { exact: true }).waitFor({ timeout: 5000 })
  assert.equal(logQueries.at(-1), 'id,name,request_data')
  await payloadToggle.click()
  await columnTrigger.click()
  await page.evaluate(() => localStorage.removeItem('admin-resource-columns:/adminx/operation-log'))
  let releaseOrders
  const pendingOrders = new Promise(resolve => { releaseOrders = resolve })
  await page.route('**/admin/orders/list*', async route => {
    await pendingOrders
    await route.fallback()
  }, { times: 1 })
  await page.evaluate(() => window.openOrders())
  await activePage.locator('.list-loading-status').waitFor({ timeout: 5000 })
  assert.equal(await hiddenPage.evaluate(el => el.offsetHeight), 0)
  assert.equal(await activePage.locator('.el-table').count(), 0)
  releaseOrders()
  await activePage.getByText(/^Order-/).first().waitFor({ timeout: 5000 })
  // 首帧已选中日志标签，但大表格还未激活。立即切回，旧回调不能覆盖新页面。
  const firstFrame = await page.evaluate(async () => {
    const items = document.querySelectorAll('.tab-item')
    items[0].click()
    await new Promise(resolve => requestAnimationFrame(resolve))
    const state = [
      items[0].classList.contains('is-active'),
      Boolean(document.querySelector('.tab-loading[role="status"]')?.offsetHeight),
      document.querySelectorAll('#admin-resource-pages .resource-surface:not([inert])').length
    ]
    items[1].click()
    return state
  })
  assert.deepEqual(firstFrame, [true, true, 0])
  await activePage.getByText(/^Order-/).first().waitFor({ timeout: 5000 })
  for (let i = 0; i < 6; i++) {
    await tabs.nth(i % 2).click()
    await activePage.getByText(i % 2 ? /^Order-/ : 'Operation log').first().waitFor({ timeout: 3000 })
    assert.equal(await activePage.count(), 1)
  }
  // 快速切换会取消延迟刷新，停留在日志页后检查实际发出的请求。
  const logRefresh = page.waitForRequest('**/admin/adminx/operation-log/list*', { timeout: 5000 })
  await tabs.first().click()
  assert.equal(new URL((await logRefresh).url()).searchParams.get('columns'), 'id,name')
  await page.evaluate(() => localStorage.setItem('userInfo', JSON.stringify({ permissions: ['admin:*'] })))
  await page.route('**/admin/adminx/operation-log/schema*', route => route.fulfill({ json: {
    code: 0, data: { actions: { edit: true, batchDelete: true }, grid: { columns: [
      { field: 'id', type: 'number', label: 'ID' },
      { field: 'name', type: 'text', label: '名称', editable: true },
      { field: 'status', type: 'tag', label: '状态', props: { optionDefault: '未知' },
        options: [{ value: '1', label: '启用' }, { value: 0, label: '停用', disabled: true }] },
      { field: 'note', type: 'text', label: '备注', props: { limit: 2 } }
    ] } }
  } }))
  const regularPage = Array.from({ length: 20 }, (_, index) => ({
    id: 7 + index, name: 'Original ' + index, status: [1, 0, 2][index % 3], note: 'abcdef'
  }))
  await page.route('**/admin/adminx/operation-log/list*', route => route.fulfill({ json: {
    code: 0, data: { list: regularPage, total: regularPage.length }
  } }))
  await page.route('**/admin/adminx/operation-log/7/inline', route => route.fulfill({ json: {
    code: 0, data: { refreshGrid: false }
  } }))
  await page.reload()
  const row = activePage.locator('.el-table__body tr').first()
  await row.waitFor({ timeout: 5000 })
  assert.equal(await row.locator('.admin-resource-cell-text').innerText(), '7')
  assert.equal(await row.locator('.el-tag').innerText(), '启用')
  const statuses = activePage.locator('.el-table__body .el-tag')
  assert.equal(await statuses.nth(1).innerText(), '停用')
  assert.ok(await statuses.nth(1).evaluate(tag => tag.classList.contains('el-tag--info')))
  assert.equal(await statuses.nth(2).innerText(), '未知')
  assert.equal(await row.locator('.admin-field-limited').innerText(), 'ab...')
  await row.locator('.el-checkbox').click()
  await row.getByRole('button', { name: '更多操作' }).click()
  await page.locator('.row-action-menu').waitFor({ timeout: 3000 })
  await page.evaluate(() => window.openOrders())
  await activePage.getByText(/^Order-/).first().waitFor({ timeout: 5000 })
  assert.equal(await page.locator('.row-action-menu').count(), 0)
  const refreshed = page.waitForResponse('**/admin/adminx/operation-log/list*', { timeout: 5000 })
  const cachedRows = await tabs.first().evaluate(async tab => {
    tab.click()
    await new Promise(resolve => requestAnimationFrame(resolve))
    return document.querySelectorAll('.resource-surface:not([inert]) .el-table__body tr').length
  })
  assert.equal(cachedRows, 20)
  await refreshed
  await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))))
  assert.ok(await row.locator('input[type=checkbox]').isChecked())
  await row.locator('[data-inline-trigger]').click({ timeout: 3000 })
  const editor = row.locator('.inline-cell-control input')
  await editor.fill('Changed', { timeout: 3000 })
  await editor.press('Enter')
  await row.getByText('Changed', { exact: true }).waitFor({ timeout: 3000 })
  assert.deepEqual(errors, [])
} finally {
  await browser?.close()
  server.kill()
}
