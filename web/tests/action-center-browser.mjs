import assert from 'node:assert/strict'
import { chromium } from 'playwright'
import { createServer } from 'vite'

const server = await createServer({ server: { host: '127.0.0.1', port: 0 } })
let browser
try {
  await server.listen()
  browser = await chromium.launch({ channel: process.env.BROWSER_CHANNEL || undefined })
  const page = await browser.newPage()
  page.setDefaultTimeout(8000)
  page.on('pageerror', console.error)
  await page.addInitScript(() => localStorage.setItem('userInfo', JSON.stringify({id: 7})))
  await page.goto(server.resolvedUrls.local[0] + 'tests/fixtures/action-center.html')
  await page.getByRole('button', {name: '全部操作', exact:true}).click()
  const groups = page.locator('.action-groups')
  await groups.waitFor()
  assert(await groups.evaluate(el => el.scrollHeight > el.clientHeight && el.clientHeight > 100))
  await page.getByPlaceholder('搜索操作或分组').fill('商品')
  assert.equal(await page.locator('.action-card').count(), 6)
  await page.getByRole('button', {name: '收藏操作1', exact:true}).click()
  await page.reload()
  await page.getByText('操作1', {exact:true}).waitFor()
  await page.getByRole('button', {name: '全局操作', exact:true}).click()
  await page.getByText('常用 1/3').waitFor()
  await page.getByText('操作2', {exact:true}).click()
  assert.equal(await page.locator('output').textContent(), '2')
  await page.setViewportSize({width:390,height:800})
  await page.reload()
  await page.getByRole('button', {name: '全局操作', exact:true}).click()
  await page.locator('.is-fullscreen .action-grid').first().waitFor()
  assert.equal(await page.locator('.action-grid').first().evaluate(el => getComputedStyle(el).gridTemplateColumns.split(' ').length), 1)
} finally {
  await browser?.close()
  await server.close()
}
