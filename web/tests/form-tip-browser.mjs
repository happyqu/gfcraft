import assert from 'node:assert/strict'
import { chromium } from 'playwright'
import { spawn } from 'node:child_process'
import { fileURLToPath } from 'node:url'

const webDir = fileURLToPath(new URL('..', import.meta.url))
const server = spawn(process.execPath, ['node_modules/vite/bin/vite.js', '--host=127.0.0.1', '--port=0'], {
  cwd: webDir, windowsHide: true, stdio: ['ignore', 'pipe', 'pipe'], env: {...process.env, NO_COLOR: '1'}
})
let browser
try {
  const baseUrl = await new Promise((resolve, reject) => {
    let output = ''
    const timer = setTimeout(() => reject(new Error('Vite failed to start: ' + output)), 15000)
    server.on('error', error => { clearTimeout(timer); reject(error) })
    server.on('exit', code => { clearTimeout(timer); reject(new Error('Vite exited: ' + code + ' ' + output)) })
    const read = chunk => {
      output += chunk.toString()
      const match = output.match(/http:\/\/127\.0\.0\.1:\d+/)
      if (match) { clearTimeout(timer); resolve(match[0]) }
    }
    server.stdout.on('data', read)
    server.stderr.on('data', read)
  })
  browser = await chromium.launch()
  const page = await browser.newPage({viewport:{width:1280,height:800}})
  page.setDefaultTimeout(7000)
  const errors = []
  page.on('pageerror', error => errors.push(error.message))
  await page.goto(baseUrl + '/tests/fixtures/form-tip.html')
  const alert = text => page.locator('.el-alert').filter({hasText:text})
  const a = alert('Conditional A'), b = alert('Always B'), before = alert('Before detail'), after = alert('After detail')
  const member = page.locator('.el-form-item').filter({has:page.getByText('会员编号',{exact:true})}).locator('input')
  const detail = page.locator('.el-form-item').filter({has:page.getByText('号码',{exact:true})})
  const checkOrder = async () => {
    await before.waitFor({state:'visible'})
    await after.waitFor({state:'visible'})
    assert.deepEqual(await detail.evaluate(node => [
      node.previousElementSibling.textContent.trim(), node.nextElementSibling.textContent.trim()
    ]), ['Before detail','After detail'])
  }

  await a.waitFor({state:'visible'})
  await b.waitFor({state:'visible'})
  await checkOrder()
  assert.equal(await alert('Missing anchor').count(),0)
  await alert('Member: 00123 / 138 / admin / 0').waitFor({state:'visible'})
  await member.fill('00999')
  await alert('Member: 00999 / 138 / admin / 0').waitFor({state:'visible'})
  await page.evaluate(()=>{window.tipModel.profile.mobile_number='139';window.tipModel.roles=['editor']})
  await alert('Member: 00999 / 139 / editor / 0').waitFor({state:'visible'})
  await alert('Admin selected').waitFor({state:'detached'})
  await member.fill('<img src=x onerror=alert(1)>')
  await alert('<img src=x onerror=alert(1)>').waitFor({state:'visible'})
  assert.equal(await page.locator('.admin-resource-form-tip img').count(),0)

  await a.locator('.el-alert__close-btn').click()
  await a.waitFor({state:'detached'})
  await after.locator('.el-alert__close-btn').click()
  await after.waitFor({state:'detached'})
  await page.evaluate(()=>{window.tipModel.mode='hide'})
  await before.waitFor({state:'detached'})
  await b.waitFor({state:'visible'})
  await page.evaluate(()=>{window.tipModel.mode='show'})
  await before.waitFor({state:'visible'})
  assert.equal(await a.count(),0)
  assert.equal(await after.count(),0)
  await page.evaluate(()=>window.newTipSession())
  await a.waitFor({state:'visible'})
  await after.waitFor({state:'visible'})
  await alert('Member: 00456 / 139 / editor / 0').waitFor({state:'visible'})

  await page.evaluate(()=>window.setTipLayout({type:'default',columnGroups:[
    {span:12,fields:['mode','member_pin']},{span:12,fields:['detail','status']}
  ]}))
  await page.locator('.admin-resource-form-column').nth(1).waitFor({state:'visible'})
  await checkOrder()
  assert.equal(await page.locator('.admin-resource-form-column').nth(1).locator('.el-alert').count(),2)

  const groups=[{key:'basic',title:'Basic',fields:['mode','member_pin']},{key:'more',title:'More',fields:['detail','status']}]
  await page.evaluate(groups=>window.setTipLayout({type:'tabs',groups}),groups)
  await page.getByRole('tab',{name:'More'}).click()
  await checkOrder()
  await page.getByRole('tab',{name:'Basic'}).click()
  await before.waitFor({state:'hidden'})

  await page.evaluate(groups=>window.setTipLayout({type:'steps',groups}),groups)
  await page.locator('.admin-resource-form-steps').waitFor({state:'visible'})
  await before.waitFor({state:'hidden'})
  await page.evaluate(()=>window.nextTipStep())
  await checkOrder()
  await page.setViewportSize({width:375,height:800})
  await page.evaluate(()=>window.setTipMobile(true))
  await checkOrder()
  assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth),true)
  const payload=await page.evaluate(()=>window.tipPayload())
  assert.deepEqual(Object.keys(payload).sort(),['detail','member_pin','mode','status'])
  assert.deepEqual(errors,[])
  console.log('PASS: Form Tip identity, dismissal, interpolation, conditions, placement, layouts and mobile')
} finally {
  await browser?.close()
  server.kill()
}
