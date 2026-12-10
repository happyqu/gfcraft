export function isGenericCascader(field) {
  return field?.type === 'cascader' && field.props?.area !== true
}

// Cascaders use node values rather than paths, matching ordinary ID columns.
export function normalizeCascaderValue(field, value, options = field.options || []) {
  const values = new Map()
  const visit = nodes => {
    for (const node of nodes || []) {
      values.set(String(node.value), node.value)
      visit(node.children)
    }
  }
  visit(options)
  const normalize = item => values.has(String(item)) ? values.get(String(item)) : item
  const hasValue = item => item !== '' && item !== undefined && item !== null
  if (field.props?.multiple) {
    const items = Array.isArray(value) ? value : hasValue(value) ? String(value).split(',') : []
    return items.filter(hasValue).map(normalize)
  }
  const scalar = Array.isArray(value) ? value[0] : value
  return hasValue(scalar) ? normalize(scalar) : ''
}
