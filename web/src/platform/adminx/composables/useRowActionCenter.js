import { computed, shallowRef, watch } from 'vue'

const MAX_WIDTH = 180
const MIN_WIDTH = 80
const MAX_LINES = 2
const MAX_PER_LINE = 3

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

  // 每种按钮只测量一次。字体、标签或主题尺寸变化后重新计算，无需逐行测量。
  const measureRef = shallowRef(null)
  const sizes = shallowRef(null)
  watch([measureRef, catalog, showTrash, () => props.schema?.grid?.trash?.restore, () => props.schema?.grid?.trash?.forceDelete], ([element], _, onCleanup) => {
    if (!element) return
    const measure = () => {
      if (!element.offsetWidth) return
      const style = getComputedStyle(element)
      const widths = new Map(Array.from(element.children, child => [
        child.dataset.action, Math.ceil(child.getBoundingClientRect().width)
      ]))
      sizes.value = {
        gap: parseFloat(style.columnGap),
        padding: parseFloat(style.paddingLeft) + parseFloat(style.paddingRight),
        widths
      }
    }
    measure()
    if (typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(measure)
    observer.observe(element)
    onCleanup(() => observer.disconnect())
  }, { flush: 'post' })

  const widthLimit = computed(() => {
    if (!showTrash.value || !sizes.value) return MAX_WIDTH
    const { widths, gap, padding } = sizes.value
    const buttons = catalog.value.filter(item => !item.action)
    const total = buttons.reduce((sum, item) => sum + widths.get(item.name), 0)
    return Math.max(MAX_WIDTH, total + gap * (buttons.length - 1) + padding)
  })

  function layout(row) {
    const items = visible(row)
    if (!items.length) return []
    if (props.isMobile) {
      return items.length > 1 ? [{ inline: [], more: items }] : [{ inline: items, more: [] }]
    }
    const lines = []
    const { gap, padding, widths } = sizes.value || { gap: 0, padding: 0, widths: new Map() }
    const available = widthLimit.value - padding
    let start = 0
    while (start < items.length && lines.length < MAX_LINES) {
      let end = start
      let width = 0
      while (end < items.length && end - start < MAX_PER_LINE) {
        const next = width + (end > start ? gap : 0) + (widths.get(items[end].name) || 0)
        const reserve = lines.length === MAX_LINES - 1 && end + 1 < items.length
        if (reserve && (end - start === MAX_PER_LINE - 1 || next + gap + (widths.get('more') || 0) > available)) break
        if (end > start && next > available) break
        width = next
        end++
      }
      const more = lines.length === MAX_LINES - 1 ? items.slice(end) : []
      lines.push({ inline: items.slice(start, end), more })
      start = end
    }
    return lines
  }

  const rowLayouts = computed(() => new Map(props.tableData.filter(row => !row._deleted).map(row => [row, layout(row)])))
  const operationColumnWidth = computed(() => {
    if (!sizes.value) return MAX_WIDTH
    const { gap, padding, widths } = sizes.value
    let content = 0
    for (const lines of rowLayouts.value.values()) {
      for (const line of lines) {
        const keys = line.inline.map(item => item.name)
        if (line.more.length) keys.push('more')
        const width = keys.reduce((sum, key) => sum + (widths.get(key) ?? MAX_WIDTH), 0) + gap * (keys.length - 1)
        content = Math.max(content, width)
      }
    }
    const regularWidth = Math.min(widthLimit.value, Math.max(MIN_WIDTH, Math.ceil(content + padding)))
    if (!showTrash.value) return regularWidth
    return Math.max(regularWidth, Math.ceil(widths.get('trash') + padding))
  })

  function busy(item, row) {
    return !!row && props.isActionLoading(item.kind, item.action || null, row)
  }

  function execute(item, row) {
    if (!row || !props.tableData.includes(row) || !visible(row).includes(item) || busy(item, row)) return
    if (item.action) return props.handleRowAction(item.action, row)
    return item.handler(row)
  }

  return { layout, busy, execute, catalog, measureRef, rowLayouts, operationColumnWidth, deletedOnly, showTrash }
}
