import assert from 'node:assert/strict'
import {chromium} from 'playwright'
import {spawn} from 'node:child_process'
import {fileURLToPath} from 'node:url'
const webDir=fileURLToPath(new URL('..',import.meta.url))
const server=spawn(process.execPath,['node_modules/vite/bin/vite.js','--host=127.0.0.1','--port=0'],{
 cwd:webDir,windowsHide:true,stdio:['ignore','pipe','pipe'],env:{...process.env,NO_COLOR:'1'}
})
let browser
try{
 const baseUrl=await new Promise((resolve,reject)=>{
  let output=''
  const timer=setTimeout(()=>reject(new Error(`Vite failed to start: ${output}`)),15000)
  server.on('error',error=>{clearTimeout(timer);reject(error)})
  server.on('exit',code=>{clearTimeout(timer);reject(new Error(`Vite exited: ${code} ${output}`))})
  const read=chunk=>{
   output+=chunk.toString()
   const match=output.match(/http:\/\/127\.0\.0\.1:\d+/)
   if(match){clearTimeout(timer);resolve(match[0])}
  }
  server.stdout.on('data',read)
  server.stderr.on('data',read)
 })
 browser=await chromium.launch()
 const page=await browser.newPage()
 const errors=[]
 page.on('pageerror',e=>errors.push(e.message))
 await page.goto(`${baseUrl}/tests/fixtures/admin-table-height.html`)
 await page.locator('.admin-table-input__row').first().waitFor()
 const heights=await page.locator('.admin-table-input__row').evaluateAll(rows=>rows.map(row=>{
  return [...row.querySelectorAll('.admin-table-input__cell:not(.admin-table-input__action)')].map(cell=>{
   const box=(cell.querySelector('.el-input__wrapper,.el-select__wrapper,.el-color-picker,.el-switch,.admin-table-input__image,.el-input-number')||cell).getBoundingClientRect()
   return {top:Math.round(box.top*10)/10,bottom:Math.round(box.bottom*10)/10,height:Math.round(box.height*10)/10}
  })
 }))
 console.log(JSON.stringify(heights,null,0))
 for(const row of heights){
  const first=row[0]
  for(const cell of row){
   assert.equal(cell.height,first.height,`控件高度不一致: ${JSON.stringify(row)}`)
   assert.equal(cell.top,first.top,'控件顶部未对齐')
  }
 }
 // 数字框的步进按钮应完整落在 32px 控件高度内（上下各留 1px 边框）。
 const stepper=await page.locator('.admin-table-input__row').first().locator('.el-input-number').evaluate(el=>{
  const wrap=el.querySelector('.el-input__wrapper').getBoundingClientRect()
  const up=el.querySelector('.el-input-number__increase').getBoundingClientRect()
  const down=el.querySelector('.el-input-number__decrease').getBoundingClientRect()
  return {wrap:wrap.height,up:up.top,down:down.bottom}
 })
 assert.ok(Math.abs(stepper.down-stepper.up-(stepper.wrap-2))<=1,'步进按钮未铺满控件高度')
 await page.screenshot({path:fileURLToPath(new URL('./fixtures/admin-table-height.png',import.meta.url)),fullPage:true})
 assert.deepEqual(errors,[])
 console.log('PASS: table row controls share one height and align')
}finally{
 await browser?.close()
 server.kill()
}
