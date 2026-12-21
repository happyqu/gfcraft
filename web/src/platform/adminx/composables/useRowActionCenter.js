import { computed } from 'vue'

export function useRowActionCenter(props) {
  const catalog = computed(() => {
    const flags = props.schema?.actions || {}
    const builtin = (kind, label, type, handler) => ({
      name: 'builtin:' + kind, kind, label, type, handler
    })
    const items = []
    if (flags.edit) items.push(builtin('edit', '编辑', 'primary', props.handleEdit))
    if (flags.detail) items.push(builtin('detail', '详情', 'info', props.handleDetail))
    if (flags.delete) items.push(builtin('delete', '删除', 'danger', props.handleDelete))
    for (const action of props.schema?.grid?.rowActions || []) {
      items.push({
        name: 'row:' + action.name, kind: 'row', action, label: action.label,
        type: action.type || 'primary'
      })
    }
    return items
  })

  function visible(row) {
    const allowed = new Set(props.getVisibleRowActions(row).map(action => action.name))
    return catalog.value.filter(item => !item.action || allowed.has(item.action.name))
  }

  function layout(row) {
    const items = visible(row)
    const normal = items.filter(item => item.type !== 'danger')
    const danger = items.filter(item => item.type === 'danger')
    const ordered = [...normal, ...danger]
    if (items.length <= (props.isMobile ? 1 : 6)) return { inline: ordered, more: [] }
    const count = props.isMobile ? 0 : Math.min(2, normal.length)
    return { inline: ordered.slice(0, count), more: ordered.slice(count) }
  }

  function busy(item, row) {
    return !!row && props.isActionLoading(item.kind, item.action || null, row)
  }

  function execute(item, row) {
    if (!row || !props.tableData.includes(row) || !visible(row).includes(item) || busy(item, row)) return
    if (item.action) return props.handleRowAction(item.action, row)
    return item.handler(row)
  }

  return { layout, busy, execute }
}
