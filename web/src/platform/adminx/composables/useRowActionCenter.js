import { computed, ref, shallowRef, watch } from 'vue'
import { useActionFavorites } from '@/platform/admin-action/composables/useActionFavorites'

export function useRowActionCenter(props) {
  const selected = shallowRef(null)
  const open = ref(false)
  const pageKey = computed(() => props.schema?.key)
  const limit = ref(2)
  const catalog = computed(() => {
    const flags = props.schema?.actions || {}
    const builtin = (kind, label, type, handler) => ({
      name: 'builtin:' + kind, kind, label, type, handler,
      group: kind === 'delete' ? '危险操作' : '基础操作'
    })
    const items = []
    if (flags.edit) items.push(builtin('edit', '编辑', 'primary', props.handleEdit))
    if (flags.detail) items.push(builtin('detail', '详情', 'info', props.handleDetail))
    if (flags.delete) items.push(builtin('delete', '删除', 'danger', props.handleDelete))
    for (const action of props.schema?.grid?.rowActions || []) {
      items.push({
        name: 'row:' + action.name, kind: 'row', action, label: action.label,
        type: action.type || 'primary', group: action.group, favorite: action.favorite
      })
    }
    return items
  })
  const { favorites, toggle } = useActionFavorites('row', pageKey, catalog, limit, item => item.type !== 'danger')

  function visible(row) {
    const allowed = new Set(props.getVisibleRowActions(row).map(action => action.name))
    return catalog.value.filter(item => !item.action || allowed.has(item.action.name))
  }

  function layout(row) {
    const items = visible(row)
    if (items.length <= (props.isMobile ? 1 : 3) &&
      !favorites.value.some(item => !items.includes(item))) return { inline: items, more: false }
    const inline = props.isMobile ? [] : favorites.value.filter(item => items.includes(item))
    return { inline, more: true }
  }

  const actions = computed(() => selected.value ? visible(selected.value) : [])
  const context = computed(() => {
    const row = selected.value
    if (!row) return ''
    const label = [row.name, row.title, row.username].find(value => typeof value === 'string' && value)
    return [label, 'ID ' + row.id].filter(Boolean).join(' · ')
  })

  watch([pageKey, () => props.tableData, () => props.loading], () => {
    open.value = false
    selected.value = null
  })

  function show(row) {
    selected.value = row
    open.value = true
  }

  function busy(item, row = selected.value) {
    return !!row && props.isActionLoading(item.kind, item.action || null, row)
  }

  function execute(item, row = selected.value) {
    if (!row || !props.tableData.includes(row) || !visible(row).includes(item) || busy(item, row)) return
    if (item.action) return props.handleRowAction(item.action, row)
    return item.handler(row)
  }

  return { open, layout, actions, context, favorites, limit, toggle, show, busy, execute }
}

