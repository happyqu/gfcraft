import assert from 'node:assert/strict'
import test from 'node:test'
import { externalBlankMenuIndex } from '../src/platform/navigation/externalMenu.js'
import { filterMenuTree, findMenuParentIndexes } from '../src/platform/navigation/menuSearch.js'

const menus = [
  {
    id: 1,
    name: '商品管理',
    path: '/shop',
    children: [
      { id: 11, name: '商品列表', path: '/shop/goods', icon: 'Goods' },
      {
        id: 12,
        name: '商品分类',
        path: '/shop/category',
        children: [
          { id: 121, name: '分类属性', path: '/shop/category/attributes' }
        ]
      }
    ]
  },
  { id: 2, name: '外部官网', type: 3, path: 'https://example.com' },
  { id: 3, name: '嵌入页', type: 4, path: 'https://example.com/frame' },
  { id: 4, name: '空目录', children: [] }
]

test('menu search keeps ancestors and nested levels for matching leaves', () => {
  const result = filterMenuTree(menus, '分类属性')

  assert.equal(result.length, 1)
  assert.equal(result[0].name, '商品管理')
  assert.equal(result[0].children.length, 1)
  assert.equal(result[0].children[0].name, '商品分类')
  assert.equal(result[0].children[0].children.length, 1)
  assert.equal(result[0].children[0].children[0].name, '分类属性')
})

test('matching a parent keeps its complete child hierarchy', () => {
  const result = filterMenuTree(menus, '商品管理')

  assert.deepEqual(result[0].children.map(menu => menu.name), ['商品列表', '商品分类'])
  assert.deepEqual(result[0].children[1].children.map(menu => menu.name), ['分类属性'])
})

test('menu search matches route paths and multiple terms inside the tree', () => {
  const result = filterMenuTree(menus, 'SHOP CATEGORY')

  assert.deepEqual(result[0].children.map(menu => menu.name), ['商品分类'])
  assert.deepEqual(result[0].children[0].children.map(menu => menu.name), ['分类属性'])
})

test('menu search combines ancestor titles with descendant terms', () => {
  const result = filterMenuTree(menus, '商品 分类属性')

  assert.equal(result.length, 1)
  assert.equal(result[0].name, '商品管理')
  assert.equal(result[0].children.length, 1)
  assert.equal(result[0].children[0].name, '商品分类')
  assert.equal(result[0].children[0].children[0].name, '分类属性')
})

test('external menus keep their type and path when matched', () => {
  const result = filterMenuTree(menus, '官网')

  assert.equal(result.length, 1)
  assert.equal(result[0].type, 3)
  assert.equal(result[0].path, 'https://example.com')
  assert.equal(findMenuParentIndexes(menus, externalBlankMenuIndex(menus[1])).length, 0)
})

test('menu search handles empty keywords and no matches', () => {
  assert.equal(filterMenuTree(menus, ''), menus)
  assert.deepEqual(filterMenuTree(menus, '不存在'), [])
  assert.deepEqual(filterMenuTree(null, '商品'), [])
})

test('menu parent indexes follow the rendered submenu hierarchy', () => {
  assert.deepEqual(findMenuParentIndexes(menus, '/shop/goods'), ['menu-1'])
  assert.deepEqual(
    findMenuParentIndexes(menus, '/shop/category/attributes'),
    ['menu-1', 'menu-1-12']
  )
  assert.equal(findMenuParentIndexes(menus, '/missing'), null)
})
