import { isDateRangeField, mappedFieldValue } from './admin-form-utils'
import { isGenericCascader, normalizeCascaderValue } from './cascader-utils'
import { normalizeAreaValues } from './area-utils'

export function getEmptyFormValue(field) {
  if (isGenericCascader(field)) return field.props?.multiple ? [] : ''
  if (['multi_select', 'checkbox', 'tag', 'transfer', 'date_range', 'datetime_range', 'time_range', 'cascader', 'files', 'list', 'table', 'has_many'].includes(field.type)) {
    return []
  }
  if (['key_value', 'embeds', 'has_one'].includes(field.type)) {
    return {}
  }
  if (field.type === 'switch') {
    return getSwitchInactiveValue(field)
  }
  return ''
}

export function normalizeFormFieldValue(field, value) {
  if (isGenericCascader(field)) return normalizeCascaderValue(field, value)
  if (field.type === 'checkbox') {
    let values = value
    if (typeof values === 'string') {
      try { values = JSON.parse(values) } catch { values = values.split(',').filter(Boolean) }
    }
    if (!Array.isArray(values)) values = values === '' || values == null ? [] : [values]
    return values.map(item => findOption(field, item)?.value ?? item)
  }
  if (field.type === 'switch') {
    const activeValue = getSwitchActiveValue(field)
    const inactiveValue = getSwitchInactiveValue(field)
    if (value === activeValue || value === inactiveValue) {
      return value
    }
    if (typeof value === 'boolean') {
      return value ? activeValue : inactiveValue
    }
    if (String(value) === String(activeValue)) {
      return activeValue
    }
    if (String(value) === String(inactiveValue)) {
      return inactiveValue
    }
    return value ? activeValue : inactiveValue
  }

  if (field.type === 'key_value') {
    if (value && typeof value === 'object' && !Array.isArray(value)) {
      return value
    }
    if (typeof value === 'string') {
      try { return JSON.parse(value) } catch { return {} }
    }
    return {}
  }

  if (field.type === 'embeds') {
    if (value && typeof value === 'object' && !Array.isArray(value)) {
      return fillEmbedDefaults(value, field.props?.fields || [])
    }
    if (typeof value === 'string') {
      try { return fillEmbedDefaults(JSON.parse(value), field.props?.fields || []) } catch { return buildEmbedDefaults(field.props?.fields || []) }
    }
    return buildEmbedDefaults(field.props?.fields || [])
  }

  if (field.type === 'multi_select') {
    if (Array.isArray(value)) return value
    if (value === undefined || value === null || value === '') return []
    return String(value)
      .split(tagSeparator(field))
      .map(item => item.trim())
      .filter(Boolean)
  }

  if (['list', 'files', 'transfer', 'time_range'].includes(field.type)) {
    if (Array.isArray(value)) return value
    if (typeof value === 'string') {
      try { return JSON.parse(value) } catch { return [] }
    }
    return []
  }

  if (field.type === 'table') {
    if (Array.isArray(value)) return value
    if (typeof value === 'string') {
      try { return JSON.parse(value) } catch { return [] }
    }
    return []
  }

  if (field.type === 'has_many') {
    if (Array.isArray(value)) return value
    if (typeof value === 'string') {
      try { return JSON.parse(value) } catch { return [] }
    }
    return []
  }

  if (field.type === 'has_one') {
    if (value && typeof value === 'object' && !Array.isArray(value)) return value
    if (typeof value === 'string') {
      try { return JSON.parse(value) } catch { return {} }
    }
    return {}
  }

  if (field.type !== 'tag') {
    return value
  }
  if (Array.isArray(value)) {
    return value
  }
  if (value === undefined || value === null || value === '') {
    return []
  }
  return String(value)
    .split(tagSeparator(field))
    .map(item => item.trim())
    .filter(Boolean)
}

export function buildSubmitPayload(fields, model) {
  return fields.reduce((payload, field) => {
    if (isSubmitIgnoredField(field)) {
      return payload
    }
    if (isAreaField(field)) {
      const targets = getAreaTargetFields(field)
      const values = normalizeAreaValues(targets.map(targetField => model[targetField]))
      targets.forEach((targetField, index) => {
        payload[targetField] = values[index]
      })
      return payload
    }
    if (isDateRangeField(field) && field.props?.rangeFields) {
      field.props.rangeFields.forEach(targetField => {
        payload[targetField] = model[targetField] ?? ''
      })
      return payload
    }
    payload[field.field] = projectStorageSubmitValue(normalizeSubmitValue(field, model[field.field]))
    return payload
  }, {})
}

// Compare the same values that are sent over the wire, not component state.
export function buildEditPayload(fields, model) {
  return buildSubmitPayload(fields.filter(field => field.optimisticLock || (!field.disabled && !field.readonly)), model)
}

export function snapshotEditPayload(payload) {
  return Object.fromEntries(Object.entries(payload).map(([key, value]) => [
    key, JSON.stringify(value, (_key, item) =>
      item && typeof item === 'object' && !Array.isArray(item)
        ? Object.fromEntries(Object.keys(item).sort().map(name => [name, item[name]]))
        : item)
  ]))
}

export function buildEditPatch(fields, payload, baseline) {
  const locks = new Set(fields.filter(field => field.optimisticLock).map(field => field.field))
  const current = snapshotEditPayload(payload)
  const patch = Object.fromEntries(Object.entries(payload).filter(([key, value]) =>
    !locks.has(key) && value !== undefined && current[key] !== baseline[key]
  ))
  if (Object.keys(patch).length) {
    // 清除后在同一次编辑中重新添加时，原关联记录仍在数据库中。
    for (const { field, type, props } of fields) {
      if (type !== 'has_one' || !props?.table || !props.foreignKey) continue
      const child = patch[field]
      if (!child || child.id != null || !Object.keys(child).length || !baseline[field]) continue
      const id = JSON.parse(baseline[field])?.id
      if (id != null) patch[field] = { ...child, id }
    }
    for (const key of locks) {
      if (baseline[key] !== undefined) patch[key] = JSON.parse(baseline[key])
    }
  }
  return patch
}

export function projectStorageSubmitValue(value) {
  if (Array.isArray(value)) return value.map(projectStorageSubmitValue)
  if (!value || typeof value !== 'object') return value
  if (Object.hasOwn(value, 'ref')) return value.ref || ''
  return Object.fromEntries(Object.entries(value).map(([key, item]) => [key, projectStorageSubmitValue(item)]))
}

export function isDisplayOnlyField(field) {
  return field?.type === 'divider'
}

export function isSubmitIgnoredField(field) {
  return field?.writeDenied || ['divider', 'display'].includes(field?.type)
}

export function isFieldVisible(field, model) {
  return isVisibleByConditions(field.visibleWhen || [], model)
}

export function normalizeSubmitValue(field, value) {
  if (isGenericCascader(field)) {
    const normalized = normalizeCascaderValue(field, value)
    return field.props?.multiple ? normalized.join(',') : normalized
  }
  if (field.type === 'switch') {
    const activeValue = getSwitchActiveValue(field)
    const inactiveValue = getSwitchInactiveValue(field)
    return String(value) === String(activeValue) || value === true ? activeValue : inactiveValue
  }
  if (field.type === 'tag') {
    return Array.isArray(value) ? value.join(tagSeparator(field)) : value
  }
  if (field.type === 'multi_select') {
    return Array.isArray(value) ? value.join(tagSeparator(field)) : value
  }
  if (['key_value', 'embeds', 'has_one', 'files', 'transfer', 'list', 'table'].includes(field.type)) {
    if (typeof value === 'string') {
      try { return JSON.parse(value) } catch { return value }
    }
    return value
  }
  return value
}

export function getSwitchActiveValue(field) {
  return field.props?.activeValue ?? 1
}

export function getSwitchInactiveValue(field) {
  return field.props?.inactiveValue ?? 0
}

export function tagSeparator(field) {
  return field.props?.separator || ','
}

export function getEmptySearchValue(field) {
  if (['multi_select', 'checkbox', 'tag', 'date_range', 'datetime_range', 'cascader'].includes(field.type)) {
    return []
  }
  if (['number', 'switch'].includes(field.type)) {
    return null
  }
  return ''
}

export function getRuleTrigger(field) {
  if (isOptionField(field) || ['date', 'datetime', 'date_range', 'datetime_range', 'time', 'time_range', 'switch', 'cascader', 'file', 'files', 'transfer', 'key_value', 'embeds', 'list', 'table'].includes(field.type)) {
    return 'change'
  }
  return 'blur'
}

export function isVisibleByConditions(conditions, row) {
  return conditions.every(condition => compareCondition(row[condition.field], condition.operator, condition.value))
}

export function resolveFormTipText(template, model = {}) {
  return String(template ?? '').replace(/\{\{\s*([\w.-]+)\s*\}\}/g, (_match, path) => {
    const value = path.split('.').reduce((current, key) => current == null ? undefined : current[key], model)
    return value == null ? '' : String(value)
  })
}

export function getVisibleFormTips(tips, model = {}) {
  return (tips || [])
    .filter(tip => tip && isVisibleByConditions(tip.visibleWhen || [], model))
    .map(tip => ({
      ...tip,
      resolvedTitle: resolveFormTipText(tip.title, model),
      resolvedContent: resolveFormTipText(tip.content, model)
    }))
}

export function compareCondition(actual, operator, expected) {
  const actualValue = normalizeConditionValue(actual)
  const expectedValue = normalizeConditionValue(expected)
  switch (operator) {
    case '=':
    case '==':
    case 'eq':
      return String(actualValue) === String(expectedValue)
    case '!=':
    case '<>':
    case 'ne':
      return String(actualValue) !== String(expectedValue)
    case '>':
      return Number(actualValue) > Number(expectedValue)
    case '>=':
      return Number(actualValue) >= Number(expectedValue)
    case '<':
      return Number(actualValue) < Number(expectedValue)
    case '<=':
      return Number(actualValue) <= Number(expectedValue)
    case 'in':
      return Array.isArray(expectedValue) && expectedValue.map(item => String(normalizeConditionValue(item))).includes(String(actualValue))
    default:
      return true
  }
}

export function normalizeConditionValue(value) {
  if (value && typeof value === 'object') {
    if ('value' in value) {
      return value.value
    }
    if ('Val' in value) {
      return value.Val
    }
  }
  if (typeof value === 'boolean') {
    return value ? 1 : 0
  }
  if (typeof value === 'string' && value.trim() !== '' && !Number.isNaN(Number(value))) {
    return Number(value)
  }
  return value
}

export function unwrapDetail(response) {
  if (!response || typeof response !== 'object') {
    return {}
  }
  const keys = Object.keys(response)
  if (keys.length === 1 && response[keys[0]] && typeof response[keys[0]] === 'object') {
    return response[keys[0]]
  }
  return response
}

export function isOptionField(field) {
  return ['select', 'multi_select', 'radio', 'checkbox', 'tag', 'transfer'].includes(field.type)
}

export function getFilterComponent(field) {
  switch (field.type) {
    case 'select':
    case 'multi_select':
    case 'tag':
      return 'el-select'
    case 'date':
    case 'datetime':
    case 'date_range':
    case 'datetime_range':
    case 'month':
      return 'el-date-picker'
    case 'time':
    case 'time_range':
      return 'el-time-picker'
    case 'number':
      return 'el-input-number'
    case 'switch':
      return 'el-switch'
    default:
      return 'el-input'
  }
}

export function getTimePickerProps(field) {
  const valueFormat = field.props?.valueFormat || 'HH:mm:ss'
  const props = {
    format: field.props?.format || valueFormat,
    valueFormat
  }
  if (field.type === 'time_range') {
    props.isRange = true
    props.rangeSeparator = '至'
    props.startPlaceholder = '开始时间'
    props.endPlaceholder = '结束时间'
  }
  return props
}

export function getFieldProps(field) {
  const props = {
    clearable: field.type !== 'textarea',
    placeholder: field.placeholder || `请输入${field.label}`
  }

  if (field.type === 'multi_select') {
    props.multiple = true
    props.placeholder = field.placeholder || `请选择${field.label}`
  }
  if (field.type === 'tag') {
    props.multiple = true
    props.filterable = true
    props.allowCreate = true
    props.defaultFirstOption = true
    props.placeholder = field.placeholder || `请输入${field.label}`
  }
  if (field.type === 'select') {
    props.placeholder = field.placeholder || `请选择${field.label}`
  }
  if (field.type === 'cascader') {
    props.placeholder = field.placeholder || `请选择${field.label}`
  }
  if (field.props?.searchable || field.props?.remote) {
    props.filterable = true
  }
  if (field.props?.remote || (field.props?.searchable && field.props?.source?.type === 'table')) {
    props.remote = true
    props.reserveKeyword = true
  }
  if (field.props?.clearable !== undefined) {
    props.clearable = field.props.clearable
  }
  if (field.type === 'date') {
    props.type = 'date'
    props.valueFormat = 'YYYY-MM-DD'
  }
  if (field.type === 'datetime') {
    props.type = 'datetime'
    props.valueFormat = 'YYYY-MM-DD HH:mm:ss'
  }
  if (field.type === 'date_range') {
    props.type = 'daterange'
    props.rangeSeparator = '至'
    props.startPlaceholder = '开始日期'
    props.endPlaceholder = '结束日期'
    props.valueFormat = 'YYYY-MM-DD'
  }
  if (field.type === 'datetime_range') {
    props.type = 'datetimerange'
    props.rangeSeparator = '至'
    props.startPlaceholder = '开始时间'
    props.endPlaceholder = '结束时间'
    props.valueFormat = 'YYYY-MM-DD HH:mm:ss'
  }
  if (field.type === 'month') {
    props.type = 'month'
    props.valueFormat = 'YYYY-MM'
  }
  if (field.type === 'time' || field.type === 'time_range') {
    Object.assign(props, getTimePickerProps(field))
    props.placeholder = field.placeholder || `请选择${field.label}`
  }

  return {
    ...props,
    ...(field.props || {})
  }
}

export function getFormComponent(field) {
  switch (field.type) {
    case 'select':
    case 'multi_select':
    case 'tag':
    case 'radio':
      return 'el-select'
    case 'date':
    case 'datetime':
    case 'date_range':
    case 'datetime_range':
    case 'month':
      return 'el-date-picker'
    case 'time':
    case 'time_range':
      return 'el-time-picker'
    case 'cascader':
      return 'el-cascader'
    case 'number':
      return 'el-input-number'
    case 'switch':
      return 'el-switch'
    case 'textarea':
      return 'el-input'
    case 'display':
    case 'checkbox':
    case 'key_value':
    case 'embeds':
    case 'file':
    case 'files':
    case 'transfer':
    case 'list':
    case 'table':
    case 'has_many':
    case 'has_one':
      return null
    default:
      return 'el-input'
  }
}

export function isAreaField(field) {
  return field?.type === 'cascader' && field?.props?.area === true && Array.isArray(field?.props?.targetFields)
}

export function getAreaTargetFields(field) {
  return field?.props?.targetFields || [field.field]
}

export function initAreaModel(field, model, ...sources) {
  const targetFields = getAreaTargetFields(field)
  targetFields.forEach((targetField, index) => {
    model[targetField] = mappedFieldValue(sources, targetField, field.default, index)
  })
  const values = normalizeAreaValues(targetFields.map(targetField => model[targetField]))
  targetFields.forEach((targetField, index) => { model[targetField] = values[index] })
}

export function getFormFieldProps(field) {
  const props = getFieldProps(field)
  if (field.type === 'select' && props.valueOnClear === undefined) {
    props.valueOnClear = getEmptyFormValue(field)
  }
  if (field.type === 'password') {
    props.type = 'password'
    props.showPassword = true
    props.autocomplete = 'new-password'
  }
  if (field.type === 'textarea') {
    props.type = 'textarea'
    props.rows = field.props?.rows || 3
  }
  if (field.type === 'key_value') {
    props.keyLabel = field.props?.keyLabel || '键'
    props.valueLabel = field.props?.valueLabel || '值'
  }
  if (field.type === 'embeds') {
    props.fields = field.props?.fields || []
  }
  if (field.type === 'list') {
    props.min = field.props?.min || 0
    props.max = field.props?.max || 0
  }
  if (field.type === 'table') {
    props.columns = field.props?.columns || []
    props.min = field.props?.min || 0
    props.max = field.props?.max || 0
  }
  if (field.type === 'file' || field.type === 'files') {
    props.multiple = field.type === 'files' || field.props?.multiple === true
    props.limit = Number(field.props?.limit || (field.type === 'file' ? 1 : 0))
    props.maxSize = Number(field.props?.maxSize || 0)
    props.accept = field.props?.accept || ''
    props.buttonText = field.props?.buttonText || ''
    props.tip = field.props?.tip || ''
  }
  if (field.type === 'has_many') {
    props.fields = field.props?.fields || []
    props.min = field.props?.min || 0
    props.max = field.props?.max || 0
    props.table = field.props?.table || ''
    props.foreignKey = field.props?.foreignKey || ''
    props.parentKey = field.props?.parentKey || ''
    props.childKey = field.props?.childKey || []
  }
  if (field.type === 'has_one') {
    props.fields = field.props?.fields || []
    props.table = field.props?.table || ''
    props.foreignKey = field.props?.foreignKey || ''
    props.parentKey = field.props?.parentKey || ''
  }
  if (field.readonly) {
    props.readonly = true
  }
  if (field.disabled) {
    props.disabled = true
  }
  if (field.type === 'month') {
    props.format = props.valueFormat
  }
  return props
}

export function findOption(column, value) {
  return (column.options || []).find(option => String(option.value) === String(value))
}

export function formatCsvCell(value) {
  let text = String(value ?? '')
  if (/^[=+@\t\r-]/.test(text) && (text.trim() === '' || !Number.isFinite(Number(text)))) {
    text = `'${text}`
  }
  if (/[",\n\r]/.test(text)) {
    return `"${text.replace(/"/g, '""')}"`
  }
  return text
}

function buildEmbedDefaults(subFields) {
  const defaults = {}
  subFields.forEach(f => {
    if (f.default !== undefined && f.default !== null) {
      defaults[f.name] = f.default
    } else if (f.type === 'switch') {
      defaults[f.name] = f.props?.inactiveValue ?? 0
    } else if (f.type === 'number') {
      defaults[f.name] = null
    } else if (f.type === 'checkbox') {
      defaults[f.name] = []
    } else {
      defaults[f.name] = ''
    }
  })
  return defaults
}

function fillEmbedDefaults(value, subFields) {
  const defaults = buildEmbedDefaults(subFields)
  return { ...defaults, ...value }
}
