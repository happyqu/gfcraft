import assert from 'node:assert/strict'
import test from 'node:test'
import { resolveMenuView } from '../src/app/router/menu-components.js'
test('new module and platform menu paths resolve without legacy aliases', () => {
  for (const path of ['modules/example/views/ExamplePage', 'platform/adminx/views/AdminResource']) {
    const loader = () => Promise.resolve()
    const views = { [`/src/${path}.vue`]: loader }
    for (const name of [path, `${path}.vue`, `@/${path}.vue`, `/src/${path}.vue`]) {
      assert.equal(resolveMenuView(name, views), loader)
    }
  }
})

test('empty and unknown menu components do not register a page', () => {
  for (const path of [undefined, null, '', 123, 'example/MissingPage']) {
    assert.equal(resolveMenuView(path, {}), undefined)
  }
})

test('retired menu components are not resolved through aliases', () => {
  const views = { '/src/modules/example/views/ExamplePage.vue': () => Promise.resolve() }
  for (const component of ['example/ExamplePage', 'views/example/ExamplePage', '@/views/example/ExamplePage.vue']) {
    assert.equal(resolveMenuView(component, views), undefined)
  }
})

