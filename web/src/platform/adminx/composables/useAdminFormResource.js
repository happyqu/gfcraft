import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  getAdminxFormValue,
  getAdminxOptions,
  getAdminxSchema,
  submitAdminxForm
} from '@/platform/adminx/api/adminx'
import { useResponsive } from '@/common/composables/useResponsive'
import { isAuthExpiredError } from '@/common/http/request'
import { hasPerm } from '@/platform/auth/permission'
import { isDateRangeField, initDateRangeModel, resolveBase64Images } from '../utils/admin-form-utils'
import { getTimePickerProps } from '../utils/admin-resource-utils'
import { isGenericCascader, normalizeCascaderValue } from '../utils/cascader-utils'
import { normalizeAreaValues } from '../utils/area-utils'

export function useAdminFormResource() {
  const route = useRoute()
  const { isMobile, formLabelPosition } = useResponsive()

  const loading = ref(false)
  const submitting = ref(false)
  const loadError = ref('')
  const schema = ref(null)
  const canSubmit = computed(() => Boolean(schema.value && hasPerm(schema.value.permission ? `${schema.value.permission}:update` : 'update')))
  const formRef = ref(null)
  const formModel = reactive({})
  const selectOptions = reactive({})
  const selectLoading = reactive({})
  const selectSearchTimers = {}
  const optionGenerations = {}
  let schemaGeneration = 0

  const activeResourcePath = computed(() => route.path)
  const adminResourceBaseUrl = computed(() => `/admin${normalizeFormResourcePath(activeResourcePath.value)}`)
  const schemaUrl = computed(() => route.meta.schemaUrl || route.query.schemaUrl || `${adminResourceBaseUrl.value}/schema`)
  const baseUrl = computed(() => String(schemaUrl.value || '').replace(/\/schema$/, ''))
  const formFields = computed(() => schema.value?.form?.fields || [])
  const visibleFormFields = computed(() => formFields.value.filter(field => isFieldVisible(field, formModel)))
  const formRules = computed(() => buildRules(visibleFormFields.value))

  const buildRules = (fields) => {
    const rules = {}
    fields.forEach(field => {
      if (isDisplayOnlyField(field)) {
        return
      }
      if (isSubmitIgnoredField(field)) {
        return
      }
      if (field.required) {
        rules[field.field] = [{ required: true, message: `${field.label}不能为空`, trigger: getRuleTrigger(field) }]
      }
    })
    return rules
  }

  const loadSchema = async () => {
    const generation = ++schemaGeneration
    const url = schemaUrl.value
    if (!schemaUrl.value) {
      loadError.value = '缺少 schemaUrl'
      loading.value = false
      return
    }

    loading.value = true
    loadError.value = ''
    try {
      const response = await getAdminxSchema(url)
      if (!isCurrentSchema(generation, url)) return
      schema.value = response.schema || response
      resetFormModel()
      await loadFormValue(generation)
      if (!isCurrentSchema(generation, url)) return
      await loadSelectOptionFields(formFields.value, formModel, 'form', {
        preserveValue: true,
        isCurrent: () => isCurrentSchema(generation, url)
      })
    } catch (error) {
      if (!isCurrentSchema(generation, url) || isAuthExpiredError(error)) {
        return
      }
      console.error('加载配置表单失败:', error)
      loadError.value = '加载表单配置失败'
    } finally {
      if (isCurrentSchema(generation, url)) loading.value = false
    }
  }

  const isCurrentSchema = (generation, url) => generation === schemaGeneration && url === schemaUrl.value

  const loadFormValue = async (generation = schemaGeneration) => {
    const url = baseUrl.value
    const response = await getAdminxFormValue(url)
    if (generation !== schemaGeneration || url !== baseUrl.value) return
    const value = response.value || {}
    formFields.value.forEach(field => {
      if (isDisplayOnlyField(field)) {
        return
      }
      if (isAreaField(field)) {
        initAreaModel(field, formModel, value)
        return
      }
      if (isDateRangeField(field)) {
        initDateRangeModel(field, formModel, value)
        return
      }
      if (value[field.field] !== undefined) {
        formModel[field.field] = normalizeFormFieldValue(field, value[field.field])
      }
    })
  }

  const resetFormModel = () => {
    Object.keys(formModel).forEach(key => {
      delete formModel[key]
    })
    formFields.value.forEach(field => {
      if (isDisplayOnlyField(field)) {
        return
      }
      if (isAreaField(field)) {
        initAreaModel(field, formModel)
        return
      }
      if (isDateRangeField(field)) {
        initDateRangeModel(field, formModel)
        return
      }
      formModel[field.field] = normalizeFormFieldValue(field, field.default ?? getEmptyFormValue(field))
    })
  }

  const handleSubmit = async () => {
    if (!canSubmit.value || submitting.value) return
    const generation = schemaGeneration
    const url = baseUrl.value
    if (!formRef.value) {
      return
    }
    try {
      await formRef.value.validate()
    } catch {
      return
    }
    if (generation !== schemaGeneration || url !== baseUrl.value) return

    try {
      if (schema.value?.form?.confirm) {
        await ElMessageBox.confirm(schema.value.form.confirm, '提示', {
          type: 'warning',
          confirmButtonText: '确认',
          cancelButtonText: '取消'
        })
      }
      if (generation !== schemaGeneration || url !== baseUrl.value) return
      submitting.value = true
      const resolvedModel = await resolveBase64Images(formModel, `${url}/upload`)
      if (generation !== schemaGeneration || url !== baseUrl.value) return
      const response = await submitAdminxForm(url, buildSubmitPayload(formFields.value, resolvedModel))
      if (generation !== schemaGeneration || url !== baseUrl.value) return
      ElMessage.success(response?.message || '保存成功')
      if (response?.redirect) {
        window.location.href = response.redirect
      }
      if (response?.refreshGrid) {
        await loadSchema()
      }
    } catch (error) {
      if (error !== 'cancel') {
        console.error('保存配置表单失败:', error)
      }
    } finally {
      submitting.value = false
    }
  }

  const handleReset = async () => {
    const generation = schemaGeneration
    resetFormModel()
    await loadFormValue(generation)
    if (generation !== schemaGeneration) return
    await loadSelectOptionFields(formFields.value, formModel, 'form', {
      preserveValue: true,
      isCurrent: () => generation === schemaGeneration
    })
    formRef.value?.clearValidate()
  }

  const loadSelectOptionFields = async (fields, model, scope, options = {}) => {
    await Promise.all(fields.filter(isTableOptionField).map(field => loadSelectOptions(field, model, scope, '', options)))
  }

  const loadSelectOptions = async (field, model, scope, keyword = '', options = {}) => {
    if (!isTableOptionField(field)) {
      return
    }
    const key = optionCacheKey(scope, field)
    const url = baseUrl.value
    const generation = (optionGenerations[key] || 0) + 1
    optionGenerations[key] = generation
    const isCurrent = () => optionGenerations[key] === generation && url === baseUrl.value
    if (!isDependencyReady(field, model)) {
      selectOptions[key] = []
      if (!options.preserveValue) {
        model[field.field] = getEmptyFormValue(field)
      }
      return
    }
    selectLoading[key] = true
    try {
      const response = await getAdminxOptions(url, field.field, buildOptionParams(field, model, keyword))
      if (!isCurrent() || (options.isCurrent && !options.isCurrent())) return
      const nextOptions = response.options || []
      selectOptions[key] = nextOptions
      if (!options.preserveValue && hasValue(model[field.field])) {
        normalizeSelectedValue(field, model, nextOptions)
      }
    } catch (error) {
      if (!isCurrent()) return
      console.error('加载选项失败:', error)
      selectOptions[key] = []
    } finally {
      if (isCurrent()) selectLoading[key] = false
    }
  }

  const buildOptionParams = (field, model, keyword = '') => {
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

  const refreshDependentOptions = async (fields, model, scope) => {
    const dependentFields = fields.filter(field => getDependsOnField(field))
    syncStaticDependentOptions(dependentFields, model)
    await loadSelectOptionFields(dependentFields, model, scope)
  }

  const syncStaticDependentOptions = (fields, model) => {
    fields
      .filter(field => field.props?.dependsOptions)
      .forEach(field => {
        const options = getFieldOptions(field, model, 'static')
        if (hasValue(model[field.field])) {
          normalizeSelectedValue(field, model, options)
        }
      })
  }

  const getUploadAction = (field) => field.props?.action || field.props?.uploadUrl || `${baseUrl.value}/upload`

  const dependencySignature = (fields, model) => fields
    .filter(field => getDependsOnField(field))
    .map(field => `${field.field}:${model[getDependsOnField(field)] ?? ''}`)
    .join('|')

  watch(() => route.fullPath, loadSchema)
  watch(
    () => dependencySignature(formFields.value, formModel),
    async () => {
      await refreshDependentOptions(formFields.value, formModel, 'form')
    }
  )

  onMounted(loadSchema)
  onBeforeUnmount(() => {
    schemaGeneration++
    Object.values(selectSearchTimers).forEach(timer => window.clearTimeout(timer))
  })

  return {
    isMobile,
    formLabelPosition,
    loading,
    submitting,
    loadError,
    schema,
    canSubmit,
    formRef,
    formModel,
    visibleFormFields,
    formRules,
    handleSubmit,
    handleReset,
    getUploadAction,
    getFormFieldProps: field => ({ ...getFormFieldProps(field), disabled: !canSubmit.value || field.disabled }),
    getFormComponent,
    getRemoteMethod,
    isSelectLoading,
    isAreaField,
    isOptionField,
    getFieldOptions
  }
}

function normalizeFormResourcePath(path) {
  const value = String(path || '')
  if (value.startsWith('/adminx-form/')) {
    return value.replace(/^\/adminx-form/, '')
  }
  return value
}

function getEmptyFormValue(field) {
  if (isGenericCascader(field)) return field.props?.multiple ? [] : ''
  if (['multi_select', 'checkbox', 'tag', 'transfer', 'date_range', 'datetime_range', 'time_range', 'cascader'].includes(field.type)) {
    return []
  }
  if (['has_many'].includes(field.type)) {
    return []
  }
  if (['has_one', 'key_value', 'embeds'].includes(field.type)) {
    return {}
  }
  if (field.type === 'switch') {
    return getSwitchInactiveValue(field)
  }
  return ''
}

function normalizeFormFieldValue(field, value) {
  if (isGenericCascader(field)) return normalizeCascaderValue(field, value)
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
  if (field.type === 'transfer') {
    if (Array.isArray(value)) return value
    if (typeof value === 'string') {
      try { return JSON.parse(value) } catch { return value.split(',').map(item => item.trim()).filter(Boolean) }
    }
    return []
  }
  if (field.type === 'multi_select') {
    if (Array.isArray(value)) return value
    if (value === undefined || value === null || value === '') return []
    return String(value)
      .split(tagSeparator(field))
      .map(item => item.trim())
      .filter(Boolean)
  }
  if (field.type === 'time_range') {
    if (Array.isArray(value)) return value
    if (typeof value === 'string') {
      try { return JSON.parse(value) } catch { return [] }
    }
    return []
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

function buildSubmitPayload(fields, model) {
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
    payload[field.field] = normalizeSubmitValue(field, model[field.field])
    return payload
  }, {})
}

function isDisplayOnlyField(field) {
  return field?.type === 'divider'
}

function isSubmitIgnoredField(field) {
  return field?.writeDenied || ['divider', 'display'].includes(field?.type)
}

function normalizeSubmitValue(field, value) {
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
  if (field.type === 'transfer' && typeof value === 'string') {
    try { return JSON.parse(value) } catch { return value.split(',').map(item => item.trim()).filter(Boolean) }
  }
  return value
}

function isFieldVisible(field, model) {
  return isVisibleByConditions(field.visibleWhen || [], model)
}

function isVisibleByConditions(conditions, row) {
  return conditions.every(condition => compareCondition(row[condition.field], condition.operator, condition.value))
}

function compareCondition(actual, operator, expected) {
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

function normalizeConditionValue(value) {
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

function getSwitchActiveValue(field) {
  return field.props?.activeValue ?? 1
}

function getSwitchInactiveValue(field) {
  return field.props?.inactiveValue ?? 0
}

function tagSeparator(field) {
  return field.props?.separator || ','
}

function getRuleTrigger(field) {
  if (isOptionField(field) || ['date', 'datetime', 'date_range', 'datetime_range', 'time', 'time_range', 'switch', 'cascader'].includes(field.type)) {
    return 'change'
  }
  return 'blur'
}

function isOptionField(field) {
  return ['select', 'multi_select', 'radio', 'checkbox', 'tag', 'transfer'].includes(field.type)
}

function isTableOptionField(field) {
  return field.props?.source?.type === 'table'
}

function optionCacheKey(scope, field) {
  return `${scope}:${field.field}`
}

function getDependsOnField(field) {
  return field.props?.dependsOn?.field || ''
}

function isDependencyReady(field, model) {
  const dependsOn = getDependsOnField(field)
  return !dependsOn || hasValue(model[dependsOn])
}

function shouldRemoteSearch(field) {
  return isTableOptionField(field) && Boolean(field.props?.searchable || field.props?.remote)
}

function hasValue(value) {
  if (Array.isArray(value)) {
    return value.length > 0
  }
  return value !== '' && value !== undefined && value !== null
}

function normalizeSelectedValue(field, model, options) {
  const optionValues = new Set(options.map(option => String(option.value)))
  const value = model[field.field]
  if (Array.isArray(value)) {
    model[field.field] = value.filter(item => optionValues.has(String(item)))
    return
  }
  if (!optionValues.has(String(value))) {
    model[field.field] = getEmptyFormValue(field)
  }
}

function getFormComponent(field) {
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
    case 'transfer':
      return null
    default:
      return 'el-input'
  }
}

function getFieldProps(field) {
  const props = {
    clearable: true,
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

function getFormFieldProps(field) {
  const props = getFieldProps(field)
  if (field.type === 'textarea') {
    props.type = 'textarea'
    props.rows = field.props?.rows || 3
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

function isAreaField(field) {
  return field?.type === 'cascader' && field?.props?.area === true && Array.isArray(field?.props?.targetFields)
}

function getAreaTargetFields(field) {
  return field?.props?.targetFields || [field.field]
}

function initAreaModel(field, model, ...sources) {
  const targetFields = getAreaTargetFields(field)
  targetFields.forEach((targetField, index) => {
    const sourceValue = sources
      .map(source => source?.[targetField])
      .find(value => value !== undefined && value !== null && value !== '')
    const defaultValue = Array.isArray(field.default) ? field.default[index] : ''
    model[targetField] = sourceValue ?? defaultValue ?? ''
  })
  const values = normalizeAreaValues(targetFields.map(targetField => model[targetField]))
  targetFields.forEach((targetField, index) => { model[targetField] = values[index] })
}
