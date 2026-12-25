import assert from 'node:assert/strict'
import test from 'node:test'
import { useRowActionCenter } from '../src/platform/adminx/composables/useRowActionCenter.js'

function layout(actions, rowActions) {
  const center = useRowActionCenter({
    schema: { actions, grid: { rowActions } },
    getVisibleRowActions: () => rowActions
  })
  return center.layout({}).map(line => ({
    inline: line.inline.map(item => item.label),
    more: line.more.map(item => item.label)
  }))
}

test('角色管理的自定义操作接在内置详情之后', () => {
  assert.deepEqual(layout({ detail: true }, [
    { name: 'edit', label: '编辑' },
    { name: 'permissions', label: '权限' },
    { name: 'copy', label: '复制角色' },
    { name: 'delete', label: '删除', type: 'danger' }
  ]), [
    { inline: ['详情', '编辑', '权限'], more: [] },
    { inline: ['复制角色', '删除'], more: [] }
  ])
})

test('三个内置操作占满首行后库存调整换行', () => {
  assert.deepEqual(layout({ edit: true, detail: true, delete: true }, [
    { name: 'stock', label: '库存调整' }
  ]), [
    { inline: ['编辑', '详情', '删除'], more: [] },
    { inline: ['库存调整'], more: [] }
  ])
})
