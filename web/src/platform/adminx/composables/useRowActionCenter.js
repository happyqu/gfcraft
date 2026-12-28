import { computed, shallowRef, watch } from 'vue'

const MIN_WIDTH = 80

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

  const deletedOnly = computed(() => props.schema?.grid?.trash?.enabled && props.searchForm?.trashMode === 'deleted')
  const showTrash = computed(() => deletedOnly.value || (props.schema?.grid?.trash?.enabled && props.searchForm?.trashMode === 'all'))

  const rowActions = computed(() => new Map(
    props.tableData.filter(row => !row._deleted).map(row => [row, visible(row)])
  ))

  // 仅回收站需要根据恢复和彻底删除按钮的实际宽度扩展操作列。
  const measureRef = shallowRef(null)
  const trashWidth = shallowRef(0)
  watch(measureRef, (element, _, onCleanup) => {
    if (!element) return
    const measure = () => { trashWidth.value = Math.ceil(element.getBoundingClientRect().width) }
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(element)
    onCleanup(() => observer.disconnect())
  }, { flush: 'post' })
  const operationColumnWidth = computed(() => showTrash.value ? Math.max(MIN_WIDTH, trashWidth.value) : MIN_WIDTH)

  function busy(item, row) {
    return !!row && props.isActionLoading(item.kind, item.action || null, row)
  }

  function execute(item, row) {
    if (!row || !props.tableData.includes(row) || !visible(row).includes(item) || busy(item, row)) return
    if (item.action) return props.handleRowAction(item.action, row)
    return item.handler(row)
  }

  return { visible, busy, execute, measureRef, rowActions, operationColumnWidth, deletedOnly, showTrash }
}
