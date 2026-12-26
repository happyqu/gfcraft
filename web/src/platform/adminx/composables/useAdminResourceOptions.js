import { getAdminxOptions } from '@/platform/adminx/api/adminx'
import { getEmptyFormValue } from '../utils/admin-resource-utils'

export function useAdminResourceOptions({ baseUrl, selectOptions, selectLoading, selectSearchTimers }) {
  const loadedOptionSignatures = {}
  const requestGenerations = {}

  const invalidateOptions = () => {
    Object.keys(requestGenerations).forEach(key => { requestGenerations[key]++ })
    Object.keys(loadedOptionSignatures).forEach(key => { delete loadedOptionSignatures[key] })
    Object.keys(selectOptions).forEach(key => { delete selectOptions[key] })
    Object.keys(selectLoading).forEach(key => { selectLoading[key] = false })
    Object.keys(selectSearchTimers).forEach(key => {
      window.clearTimeout(selectSearchTimers[key])
      delete selectSearchTimers[key]
    })
  }

  const loadSelectOptionFields = async (fields, model, scope, options = {}) => {
    syncStaticDependentOptions(fields, model, options.preserveValue)
    await Promise.all(fields.filter(isTableOptionField).map(field => loadSelectOptions(field, model, scope, '', options)))
  }

  const loadSelectOptions = async (field, model, scope, keyword = '', options = {}) => {
    if (!isTableOptionField(field)) {
      return
    }
    const key = optionCacheKey(scope, field)
    const url = baseUrl.value
    const token = (requestGenerations[key] || 0) + 1
    requestGenerations[key] = token
    const isCurrent = () => requestGenerations[key] === token && baseUrl.value === url && (!options.isCurrent || options.isCurrent())
    if (!isDependencyReady(field, model)) {
      selectOptions[key] = []
      selectLoading[key] = false
      if (!options.preserveValue) {
        model[field.field] = getEmptyFormValue(field)
      }
      return
    }
    const params = buildOptionParams(field, model, keyword)
    const signature = JSON.stringify(params)
    if (!options.force && !keyword && loadedOptionSignatures[key] === signature) {
      if (hasValue(model[field.field])) {
        normalizeSelectedValue(field, model, selectOptions[key] || [], options.preserveValue)
      }
      selectLoading[key] = false
      return
    }
    selectLoading[key] = true
    try {
      const response = await getAdminxOptions(url, field.field, { ...params, _adminxOptionScope: scope })
      if (!isCurrent()) return
      const nextOptions = response.options || []
      selectOptions[key] = nextOptions
      loadedOptionSignatures[key] = signature
      if (hasValue(model[field.field])) {
        normalizeSelectedValue(field, model, nextOptions, options.preserveValue)
      }
    } catch (error) {
      if (!isCurrent()) return
      console.error('加载选项失败:', error)
      selectOptions[key] = []
    } finally {
      if (requestGenerations[key] === token) selectLoading[key] = false
    }
  }

  const getFieldOptions = (field, model, scope) => {
    const dependsOptions = field.props?.dependsOptions
    if (dependsOptions) {
      const parentValue = model?.[getDependsOnField(field)]
      return dependsOptions[String(parentValue)] || []
    }
    if (isTableOptionField(field)) {
      return selectOptions[optionCacheKey(scope, field)] || []
    }
    return field.options || []
  }

  const getRemoteMethod = (field, model, scope) => {
    if (!shouldRemoteSearch(field)) {
      return undefined
    }
    return (keyword) => {
      const key = optionCacheKey(scope, field)
      window.clearTimeout(selectSearchTimers[key])
      selectSearchTimers[key] = window.setTimeout(() => {
        loadSelectOptions(field, model, scope, keyword, { preserveValue: true })
      }, 300)
    }
  }

  const isSelectLoading = (field, scope) => Boolean(selectLoading[optionCacheKey(scope, field)])

  const dependencySignature = (fields, model) => fields
    .filter(field => getDependsOnField(field))
    .map(field => `${field.field}:${model[getDependsOnField(field)] ?? ''}`)
    .join('|')

  const refreshDependentOptions = async (fields, model, scope, options = {}) => {
    const dependentFields = fields.filter(field => getDependsOnField(field))
    await loadSelectOptionFields(dependentFields, model, scope, options)
  }

  const syncStaticDependentOptions = (fields, model, preserveValue = false) => {
    fields
      .filter(field => field.props?.dependsOptions)
      .forEach(field => {
        const options = getFieldOptions(field, model, 'static')
        if (hasValue(model[field.field])) {
          normalizeSelectedValue(field, model, options, preserveValue)
        }
      })
  }

  return {
    dependencySignature,
    getFieldOptions,
    getRemoteMethod,
    isSelectLoading,
    invalidateOptions,
    loadSelectOptionFields,
    refreshDependentOptions
  }
}

function buildOptionParams(field, model, keyword = '') {
  const params = {}
  const dependsOn = getDependsOnField(field)
  if (dependsOn) {
    params[dependsOn] = model[dependsOn]
  }
  if (keyword) {
    params.keyword = keyword
  }
  if (field.props?.limit) {
    params.limit = field.props.limit
  }
  return params
}

function isTableOptionField(field) {
  return field.props?.source?.type === 'table'
}

function isDependencyReady(field, model) {
  const dependsOn = getDependsOnField(field)
  return !dependsOn || hasValue(model[dependsOn])
}

function optionCacheKey(scope, field) {
  return `${scope}:${field.field}`
}

function getDependsOnField(field) {
  return field.props?.dependsOn?.field || ''
}

function hasValue(value) {
  if (Array.isArray(value)) {
    return value.length > 0
  }
  return value !== '' && value !== undefined && value !== null
}

function normalizeSelectedValue(field, model, options, preserveValue = false) {
  const optionValues = new Map(options.map(option => [String(option.value), option.value]))
  const value = model[field.field]
  if (Array.isArray(value)) {
    model[field.field] = value
      .filter(item => preserveValue || optionValues.has(String(item)))
      .map(item => optionValues.has(String(item)) ? optionValues.get(String(item)) : item)
    return
  }
  if (optionValues.has(String(value))) {
    model[field.field] = optionValues.get(String(value))
  } else if (!preserveValue) {
    model[field.field] = getEmptyFormValue(field)
  }
}

function shouldRemoteSearch(field) {
  return isTableOptionField(field) && Boolean(field.props?.searchable || field.props?.remote)
}
