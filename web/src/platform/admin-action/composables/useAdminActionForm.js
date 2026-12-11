import { computed, reactive, ref, watch } from 'vue'

export function useAdminActionForm(options = {}) {
  const actionFormRef = ref(null)
  const currentAction = ref(null)
  const actionFormVisible = ref(false)
  const actionFormModel = reactive({})
  const selectOptions = reactive({})

  const actionFormFields = computed(() => currentAction.value?.form?.fields || [])
  const visibleActionFormFields = computed(() => actionFormFields.value.filter(field => isFieldVisible(field, actionFormModel)))
  const actionFormRules = computed(() => buildRules(visibleActionFormFields.value))

  const openActionForm = (action) => {
    currentAction.value = action
    resetActionFormModel(action)
    actionFormVisible.value = true
  }

  const resetActionFormModel = (action) => {
    Object.keys(actionFormModel).forEach(key => {
      delete actionFormModel[key]
    })
    ;(action?.form?.fields || []).forEach(field => {
      if (isDisplayOnlyField(field)) {
        return
      }
      if (isAreaField(field)) {
        initAreaModel(field, actionFormModel)
        return
      }
      actionFormModel[field.field] = normalizeFormFieldValue(field, field.default ?? getEmptyFormValue(field))
    })
    syncStaticDependentOptions(action?.form?.fields || [])
  }

  const handleActionFormClosed = () => {
    if (actionFormVisible.value) return
    actionFormRef.value?.clearValidate()
    currentAction.value = null
  }

  const buildActionPayload = () => buildSubmitPayload(actionFormFields.value, actionFormModel)

  const getFieldOptions = (field, model) => {
    const dependsOptions = field.props?.dependsOptions
    if (dependsOptions) {
      const parentValue = model?.[getDependsOnField(field)]
      return dependsOptions[String(parentValue)] || []
    }
    return selectOptions[field.field] || field.options || []
  }

  const getRemoteMethod = () => undefined
  const isSelectLoading = () => false

  const getUploadAction = (field) => {
    return field.props?.action || field.props?.uploadUrl || options.uploadAction || ''
  }

  const syncStaticDependentOptions = (fields) => {
    fields
      .filter(field => getDependsOnField(field) && field.props?.dependsOptions)
      .forEach(field => {
        const nextOptions = getFieldOptions(field, actionFormModel)
        selectOptions[field.field] = nextOptions
        if (hasValue(actionFormModel[field.field])) {
          normalizeSelectedValue(field, actionFormModel, nextOptions)
        }
      })
  }

  watch(
    () => dependencySignature(actionFormFields.value, actionFormModel),
    () => {
      syncStaticDependentOptions(actionFormFields.value)
    }
  )

  return {
    actionFormRef,
    currentAction,
    actionFormVisible,
    actionFormModel,
    actionFormFields,
    visibleActionFormFields,
    actionFormRules,
    openActionForm,
    handleActionFormClosed,
    buildActionPayload,
    getFieldOptions,
    getRemoteMethod,
    isSelectLoading,
    getUploadAction,
    isAreaField,
    isOptionField,
    getFormComponent,
    getFormFieldProps
  }
}

function buildRules(fields) {
  const rules = {}
  fields.forEach(field => {
    if (isSubmitIgnoredField(field)) {
      return
    }
    if (field.required) {
      rules[field.field] = [{ required: true, message: `${field.label}不能为空`, trigger: getRuleTrigger(field) }]
    }
  })
  return rules
}

function getEmptyFormValue(field) {
  if (['multi_select', 'checkbox', 'tag', 'transfer', 'date_range', 'datetime_range', 'cascader'].includes(field.type)) {
    return []
  }
  if (field.type === 'switch') {
    return getSwitchInactiveValue(field)
  }
  return ''
}

function normalizeFormFieldValue(field, value) {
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
      getAreaTargetFields(field).forEach(targetField => {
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
  return ['divider', 'display'].includes(field?.type)
}

function normalizeSubmitValue(field, value) {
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

function getRuleTrigger(field) {
  if (isOptionField(field) || ['date', 'datetime', 'date_range', 'datetime_range', 'switch', 'cascader'].includes(field.type)) {
    return 'change'
  }
  return 'blur'
}

function isOptionField(field) {
  return ['select', 'multi_select', 'radio', 'checkbox', 'tag', 'transfer'].includes(field.type)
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
      return 'el-date-picker'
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
  return props
}

function isAreaField(field) {
  return field?.type === 'cascader' && field?.props?.area === true && Array.isArray(field?.props?.targetFields)
}

function getAreaTargetFields(field) {
  return field?.props?.targetFields || [field.field]
}

function initAreaModel(field, model) {
  const targetFields = getAreaTargetFields(field)
  targetFields.forEach((targetField, index) => {
    const defaultValue = Array.isArray(field.default) ? field.default[index] : ''
    model[targetField] = defaultValue ?? ''
  })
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

function dependencySignature(fields, model) {
  return fields
    .filter(field => getDependsOnField(field))
    .map(field => `${field.field}:${model[getDependsOnField(field)] ?? ''}`)
    .join('|')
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
