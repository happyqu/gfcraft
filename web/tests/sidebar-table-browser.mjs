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

  browser = await chromium.launch()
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
  assert.deepEqual(errors, [])
} finally {
  await browser?.close()
  server.kill()
}
