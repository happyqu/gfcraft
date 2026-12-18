import test from 'node:test'
import assert from 'node:assert/strict'
import { groupActions, favoriteActions } from '../src/platform/admin-action/composables/actionCenter.js'

const actions = [
  { name: 'a', label: '导出' },
  { name: 'b', label: '更新SKU', group: '商品', favorite: true },
  { name: 'c', label: '盘点', group: '库存', pinned: true },
  { name: 'd', label: '改价', group: '商品' }
]

test('groups preserve registration order, search by group or label', () => {
  assert.deepEqual(groupActions(actions, '').map(([key]) => key), ['商品', '库存', '其他操作'])
  assert.deepEqual(groupActions(actions, '商品'), [['商品', [actions[1], actions[3]]]])
  assert.deepEqual(groupActions(actions, ' sku '), [['商品', [actions[1]]]])
})

test('empty preferences override defaults, hidden and pinned actions consume no slots', () => {
  const danger = [{ name: 'delete', type: 'danger' }]
  assert.deepEqual(favoriteActions(danger, null, 2, item => item.type !== 'danger'), [])
  assert.deepEqual(favoriteActions(actions, null, 2), [actions[1]])
  assert.deepEqual(favoriteActions(actions, [], 2), [])
  assert.deepEqual(favoriteActions(actions, ['missing','c','d','d','a','b'], 2), [actions[3], actions[0]])
})
