import { computed, nextTick, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  createAdminxRecord,
  getAdminxDetail,
  runAdminxAction,
  updateAdminxRecord
} from '@/platform/adminx/api/adminx'
import { isAuthExpiredError } from '@/common/http/request'
import { isDateRangeField, initDateRangeModel, resolveBase64Images } from '../utils/admin-form-utils'
import { initialFilterValue, FILTER_SEARCH_PARAM, FILTER_SCOPE_PARAM } from '../utils/filter-utils'
import { isGenericCascader } from '../utils/cascader-utils'
import {
  buildSubmitPayload,
  buildEditPayload,
  buildEditPatch,
  snapshotEditPayload,
  projectStorageSubmitValue,
  getEmptyFormValue,
  getRuleTrigger,
  initAreaModel,
  isAreaField,
  isDisplayOnlyField,
  isFieldVisible,
  isSubmitIgnoredField,
  normalizeFormFieldValue,
  unwrapDetail
} from '../utils/admin-resource-utils'

export function useAdminResourceForm({
  actionContext = ref(null),
  actionDialogVisible,
  actionFormFields,
  actionFormModel,
  actionFormRef,
  actionSubmitting,
  activeQuery,
  baseUrl,
  currentAction,
  currentActionRow,
  detailFields,
  detailModel,
  detailVisible,
  dialogMode,
  dialogVisible,
  editingId,
  formFields,
  formModel,
  formRef,
  loadList,
  loadSelectOptionFields,
  openExternalView,
  schema,
  searchForm,
  selectedRows,
  showActionResultDialog,
  submitting,
  visibleActionFormFields,
  visibleFormFields
}) {
  const formRules = computed(() => buildRules(visibleFormFields.value))
  const actionFormRules = computed(() => buildRules(visibleActionFormFields.value))
  const formLoading = ref(false)
  let formGeneration = 0
  let detailGeneration = 0
  let formReady = false
  let editBaseline = {}
  const invalidateFormRequests = () => {
    formGeneration++
    formReady = false
    editBaseline = {}
    formLoading.value = false
  }
  const beginFormRequest = () => {
    const generation = ++formGeneration
    formReady = false
    editBaseline = {}
    const url = baseUrl.value, pageSchema = schema.value
    formLoading.value = true
    return () => generation === formGeneration && baseUrl.value === url && schema.value === pageSchema
  }

  const resetSearchForm = (filterFields) => {
    Object.keys(searchForm).forEach(key => {
      delete searchForm[key]
    })
    filterFields.forEach(field => {
      searchForm[field.field] = initialFilterValue(field, activeQuery.value)
    })
    searchForm[FILTER_SEARCH_PARAM] = activeQuery.value[FILTER_SEARCH_PARAM] || ''
    searchForm[FILTER_SCOPE_PARAM] = activeQuery.value[FILTER_SCOPE_PARAM] || ''
  }

  const resetFormModel = () => {
    formRef.value?.resetTips?.()
    Object.keys(formModel).forEach(key => {
      delete formModel[key]
    })
    formFields.value.forEach(field => {
      if (isDisplayOnlyField(field)) {
        return
      }
      if (isAreaField(field)) {
        initAreaModel(field, formModel, activeQuery.value)
        return
      }
      if (isDateRangeField(field)) {
        initDateRangeModel(field, formModel, activeQuery.value)
        return
      }
      formModel[field.field] = getFormDefaultValue(field)
    })
  }

  const resetDetailModel = () => {
    Object.keys(detailModel).forEach(key => {
      delete detailModel[key]
    })
  }

  const initialActionValue = (field, row) =>
    normalizeFormFieldValue(field, field.default ?? row?.[field.field] ?? getEmptyFormValue(field))

  const resetActionFormModel = (action, row) => {
    actionFormRef.value?.resetTips?.()
    Object.keys(actionFormModel).forEach(key => {
      delete actionFormModel[key]
    })
    ;(action?.form?.fields || []).forEach(field => {
      if (isAreaField(field)) {
        initAreaModel(field, actionFormModel, row)
        return
      }
      if (isDateRangeField(field)) {
        initDateRangeModel(field, actionFormModel, row)
        return
      }
      actionFormModel[field.field] = initialActionValue(field, row)
    })
  }

  const handleCreate = async () => {
    const isCurrent = beginFormRequest()
    dialogMode.value = 'create'
    editingId.value = null
    resetFormModel()
    if (schema.value?.form?.view?.path) {
      formLoading.value = false
      openExternalView(schema.value.form.view, formModel, `新增${schema.value?.title || ''}`)
      return
    }
    try {
      const nextModel = { ...formModel }
      await loadSelectOptionFields(formFields.value, nextModel, 'form', { isCurrent })
      if (!isCurrent()) return
      Object.assign(formModel, nextModel)
      formReady = true
      dialogVisible.value = true
    } finally {
      await nextTick()
      if (isCurrent()) formLoading.value = false
    }
  }

  const handleEdit = async (row) => {
    const isCurrent = beginFormRequest()
    dialogMode.value = 'edit'
    editingId.value = row.id
    resetFormModel()
    try {
      const response = await getAdminxDetail(baseUrl.value, row.id, true)
      if (!isCurrent()) return
      const detail = unwrapDetail(response)
      const nextModel = { ...formModel }
      formFields.value.forEach(field => {
        if (isDisplayOnlyField(field)) {
          return
        }
        if (isAreaField(field)) {
          initAreaModel(field, nextModel, detail, row)
          return
        }
        if (isDateRangeField(field)) {
          initDateRangeModel(field, nextModel, detail, row)
          return
        }
        const value = Object.hasOwn(detail, field.field) ? detail[field.field] : row[field.field]
        nextModel[field.field] = normalizeFormFieldValue(field, value ?? getEmptyFormValue(field))
      })
      if (schema.value?.form?.view?.path) {
        openExternalView(schema.value.form.view, { ...row, ...detail, ...nextModel }, `编辑${schema.value?.title || ''}`)
        return
      }
      await loadSelectOptionFields(formFields.value, nextModel, 'form', { preserveValue: true, isCurrent })
      if (!isCurrent()) return
      Object.assign(formModel, nextModel)
      // Keep dependency watchers paused until Vue has flushed initialization.
      await nextTick()
      if (!isCurrent()) return
      editBaseline = snapshotEditPayload(buildEditPayload(formFields.value, formModel))
      formReady = true
      dialogVisible.value = true
    } catch (error) {
      if (!isCurrent()) return
      if (isAuthExpiredError(error)) {
        return
      }
      console.error('加载详情失败:', error)
      ElMessage.error('加载详情失败')
    } finally {
      await nextTick()
      if (isCurrent()) formLoading.value = false
    }
  }

  const handleDetail = async (row) => {
    const generation = ++detailGeneration
    resetDetailModel()
    try {
      const response = await getAdminxDetail(baseUrl.value, row.id)
      if (generation !== detailGeneration) return
      const detail = { ...row, ...unwrapDetail(response) }
      detailFields.value.forEach(field => {
        if (isDisplayOnlyField(field)) {
          return
        }
        if (isAreaField(field)) {
          initAreaModel(field, detailModel, detail)
          return
        }
        if (isDateRangeField(field)) {
          const [start, end] = field.props.rangeFields.map(key => detail[key] ?? '')
          if (start === '') detailModel[field.field] = end === '' ? '' : `截至 ${end}`
          else detailModel[field.field] = end === '' ? `${start} 起` : `${start} 至 ${end}`
          return
        }
        detailModel[field.field] = detail[field.field] ?? ''
      })
      if (schema.value?.detail?.view?.path) {
        openExternalView(schema.value.detail.view, { ...detail, ...detailModel }, `查看${schema.value?.title || ''}`)
        return
      }
      detailVisible.value = true
    } catch (error) {
      if (generation !== detailGeneration) return
      if (isAuthExpiredError(error)) {
        return
      }
      console.error('加载详情失败:', error)
      ElMessage.error('加载详情失败')
    }
  }

  const handleActionSubmit = async () => {
    const context = actionContext.value
    if (!currentAction.value || !context?.isCurrent() || actionSubmitting.value) {
      return
    }
    const action = currentAction.value
    const row = currentActionRow.value
    const id = row?.id
    const fields = actionFormFields.value
    const model = JSON.parse(JSON.stringify(actionFormModel))
    const isCurrent = () => actionContext.value === context && context.isCurrent() && currentAction.value === action
    actionSubmitting.value = true
    try {
      await actionFormRef.value?.validate()
    } catch {
      if (isCurrent()) actionSubmitting.value = false
      return
    }

    if (!isCurrent()) return
    try {
      if (action.confirm) {
        await ElMessageBox.confirm(action.confirm, '提示', {
          type: 'warning',
          confirmButtonText: '确认',
          cancelButtonText: '取消'
        })
      }
      if (!isCurrent()) return
      const resolved = await resolveBase64Images(model, `${context.url}/action/${action.name}/upload`)
      if (!isCurrent()) return
      const submitFields = fields.filter(field =>
        !row || !field.props?.submitOnChange || (model[field.field] ?? '') !== initialActionValue(field, row)
      )
      const actionReq = {
        scope: action.scope || (row ? 'row' : 'header'),
        payload: buildSubmitPayload(submitFields, resolved)
      }
      if (id) {
        actionReq.id = id
      }
      if (!row && action.scope === 'batch') {
        actionReq.ids = context.ids
        actionReq.filters = context.filters
      }
      if (!row && action.scope !== 'batch') {
        actionReq.filters = context.filters
      }
      const response = await runAdminxAction(context.url, action.name, actionReq)
      if (!isCurrent()) return
      if (response?.redirect) {
        window.location.href = response.redirect
        return
      }
      actionDialogVisible.value = false
      if (showActionResultDialog?.(response)) {
        return
      }
      if (response?.message) {
        ElMessage.success(response.message)
      }
      if (response?.refreshGrid !== false) {
        loadList()
      }
    } catch (error) {
      if (error !== 'cancel') {
        console.error('操作失败:', error)
      }
    } finally {
      if (isCurrent()) actionSubmitting.value = false
    }
  }

  const handleActionDialogClose = () => {
    actionContext.value = null
    actionSubmitting.value = false
  }

  const handleActionDialogClosed = () => {
    if (actionContext.value) return
    actionFormRef.value?.clearValidate()
    currentAction.value = null
    currentActionRow.value = null
  }

  const handleSubmit = async () => {
    if (!formReady || formLoading.value || submitting.value) return
    const generation = formGeneration
    const url = baseUrl.value, id = editingId.value, mode = dialogMode.value
    if (!formRef.value) {
      return
    }

    submitting.value = true
    try {
      try {
        await formRef.value.validate()
      } catch {
        return
      }
      if (generation !== formGeneration) return

      let response
      let successMessage
      if (mode === 'create') {
        const resolvedModel = await resolveBase64Images(formModel, `${url}/upload`)
        if (generation !== formGeneration) return
        response = await createAdminxRecord(url, buildSubmitPayload(formFields.value, resolvedModel))
        successMessage = '创建成功'
      } else {
        const payload = buildEditPayload(formFields.value, formModel)
        const patch = buildEditPatch(formFields.value, payload, editBaseline)
        if (!Object.keys(patch).length) {
          ElMessage.success('没有需要更新的内容')
          dialogVisible.value = false
          return
        }
        const resolved = await resolveBase64Images(patch, `${url}/upload`)
        if (generation !== formGeneration) return
        response = await updateAdminxRecord(url, id, projectStorageSubmitValue(resolved))
        if (generation !== formGeneration) return
        successMessage = '更新成功'
      }
      if (generation !== formGeneration) return
      ElMessage.success(response?.message || successMessage)
      if (response?.redirect) {
        window.location.href = response.redirect
        return
      }
      if (response?.closeModal !== false) {
        dialogVisible.value = false
      } else if (mode === 'edit') {
        // Hooks and optimistic lock values may differ from the submitted payload.
        // A failed refresh leaves the form unready rather than using a stale token.
        await handleEdit({ id })
      }
      if (response?.refreshGrid !== false && baseUrl.value === url && editingId.value === id) {
        loadList()
      }
    } catch (error) {
      console.error('保存失败:', error)
    } finally {
      submitting.value = false
    }
  }

  const handleDialogClose = () => {
    invalidateFormRequests()
    formRef.value?.clearValidate()
  }

  return {
    actionFormRules,
    handleActionDialogClose,
    handleActionDialogClosed,
    handleActionSubmit,
    handleCreate,
    handleDetail,
    handleDialogClose,
    handleEdit,
    handleSubmit,
    formRules,
    formLoading,
    invalidateDetailRequests: () => { detailGeneration++ },
    invalidateFormRequests,
    resetActionFormModel,
    resetFormModel,
    resetSearchForm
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
      ;(field.rules || []).forEach(rule => {
        if (rule.name !== 'regex' || !rule.value) {
          return
        }
        if (!rules[field.field]) {
          rules[field.field] = []
        }
        rules[field.field].push({
          validator: createRegexValidator(rule.value, rule.message || `${field.label}格式不正确`),
          trigger: getRuleTrigger(field)
        })
      })
    })
    return rules
  }

  function createRegexValidator(pattern, message) {
    return (_rule, value, callback) => {
      if (value === '' || value === undefined || value === null || (Array.isArray(value) && value.length === 0)) {
        callback()
        return
      }
      let regex
      try {
        regex = new RegExp(pattern)
      } catch {
        callback(new Error('校验规则无效'))
        return
      }
      if (!regex.test(String(value))) {
        callback(new Error(message))
        return
      }
      callback()
    }
  }

  function getFormDefaultValue(field) {
    const queryValue = activeQuery.value[field.field]
    if (queryValue !== undefined) {
      return normalizeFormFieldValue(field, normalizeQueryFieldValue(field, queryValue))
    }
    return normalizeFormFieldValue(field, field.default ?? getEmptyFormValue(field))
  }

  function normalizeQueryFieldValue(field, value) {
    if (isGenericCascader(field)) return value
    const rawValue = Array.isArray(value) ? value[0] : value
    if (field.type === 'number' && rawValue !== '') {
      return Number(rawValue)
    }
    return rawValue
  }
}
