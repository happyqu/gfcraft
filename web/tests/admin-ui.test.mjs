import assert from 'node:assert/strict'
import test from 'node:test'
import { createApp } from 'vue'
import { Document } from '@element-plus/icons-vue'
import { installAdminUI } from '../src/app/admin-ui.js'

test('延迟安装后台 UI 时保留业务同名组件并注册其余图标', () => {
  const app = createApp({})
  const businessMenu = { name: 'BusinessMenu' }
  app.component('Menu', businessMenu)

  installAdminUI(app)

  assert.equal(app.component('Menu'), businessMenu)
  assert.equal(app.component('Document'), Document)
  assert.ok(app.component('ElButton'))
})
