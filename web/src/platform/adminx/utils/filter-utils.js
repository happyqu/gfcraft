import { isGenericCascader, normalizeCascaderValue } from './cascader-utils.js'

export const FILTER_SEARCH_PARAM = '_search'
export const FILTER_SCOPE_PARAM = '_scope'
export const hasFilterValue = value => value !== '' && value !== undefined && value !== null && (!Array.isArray(value) || value.length > 0)

export function isRangeFilter(field) {
  return field.operator === 'between' || ['number_range', 'date_range', 'datetime_range', 'time_range'].includes(field.type)
}

function scalarQueryValue(value) { return Array.isArray(value) ? value[0] : value }
function numberValue(value) {
  if (!hasFilterValue(value)) return null
  const number = Number(value)
  return Number.isFinite(number) ? number : null
}

export function initialFilterValue(field, query = {}) {
  if (isGenericCascader(field)) return normalizeCascaderValue(field, query[field.field] ?? field.default)
  const optionValue = value => field.options?.find(option => String(option.value) === String(value))?.value ?? value
  if (isRangeFilter(field)) {
    const range = field.props?.rangeParams || { start: `${field.field}_start`, end: `${field.field}_end` }
    const direct = query[field.field]
    const defaults = Array.isArray(field.default) ? field.default : [null, null]
    const explicitBounds = query[range.start] !== undefined || query[range.end] !== undefined
    const values = explicitBounds
      ? [scalarQueryValue(query[range.start]) ?? null, scalarQueryValue(query[range.end]) ?? null]
      : Array.isArray(direct) ? direct.slice(0, 2) : [...defaults]
    return ['number', 'number_range'].includes(field.type) ? values.map(numberValue) : values
  }
  const value = query[field.field] ?? field.default
  if (field.type === 'number') return numberValue(scalarQueryValue(value))
  if (['multi_select', 'checkbox'].includes(field.type)) {
    if (!hasFilterValue(value)) return []
    return (Array.isArray(value) ? [...value] : String(value).split(',')).map(optionValue)
  }
  if (field.type === 'switch') {
    if (!hasFilterValue(value)) return null
    const active = field.props?.activeValue ?? 1, inactive = field.props?.inactiveValue ?? 0
    return String(scalarQueryValue(value)) === String(active) ? active : inactive
  }
  return optionValue(scalarQueryValue(value)) ?? ''
}

export function serializeFilters(fields, model, schema) {
  const params = {}
  for (const field of fields) {
    const value = model[field.field]
    if (!hasFilterValue(value)) continue
    if (isRangeFilter(field)) {
      if (!Array.isArray(value)) continue
      const range = field.props?.rangeParams || { start: `${field.field}_start`, end: `${field.field}_end` }
      if (hasFilterValue(value[0])) params[range.start] = value[0]
      if (hasFilterValue(value[1])) params[range.end] = value[1]
    } else {
      params[field.field] = value
    }
  }
  if (schema?.grid?.quickSearch?.length && hasFilterValue(model[FILTER_SEARCH_PARAM])) {
    params[FILTER_SEARCH_PARAM] = model[FILTER_SEARCH_PARAM]
  }
  if (schema?.filter?.scopes?.some(scope => scope.name === model[FILTER_SCOPE_PARAM])) {
    params[FILTER_SCOPE_PARAM] = model[FILTER_SCOPE_PARAM]
  }
  return params
}
