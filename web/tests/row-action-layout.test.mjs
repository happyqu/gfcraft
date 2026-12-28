import assert from 'node:assert/strict'
import test from 'node:test'
import { useRowActionCenter } from '../src/platform/adminx/composables/useRowActionCenter.js'

function layout(actions, rowActions) {
  const center = useRowActionCenter({
    schema: { actions, grid: { rowActions } },
    getVisibleRowActions: () => rowActions
  })
  return center.visible({}).map(item => item.label)
}

test('角色管理的自定义操作接在内置详情之后', () => {
  assert.deepEqual(layout({ detail: true }, [
    { name: 'edit', label: '编辑' },
    { name: 'permissions', label: '权限' },
    { name: 'copy', label: '复制角色' },
    { name: 'delete', label: '删除', type: 'danger' }
  ]), [
    '详情', '编辑', '权限', '复制角色', '删除'
  ])
})

test('菜单中的库存调整排在内置操作之后', () => {
  assert.deepEqual(layout({ edit: true, detail: true, delete: true }, [
    { name: 'stock', label: '库存调整' }
  ]), [
    '编辑', '详情', '删除', '库存调整'
  ])
})
