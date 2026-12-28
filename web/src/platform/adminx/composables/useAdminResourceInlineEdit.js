import { ElMessage } from 'element-plus'
import { updateAdminxInlineCell } from '@/platform/adminx/api/adminx'
import {
  getEmptyFormValue,
  normalizeFormFieldValue,
  normalizeSubmitValue
} from '../utils/admin-resource-utils'

export function useAdminResourceInlineEdit({
  baseUrl,
  formFields,
  inlineEdit,
  loadList,
  loadSelectOptionFields
}) {
  let onLeaveEditor
  let generation = 0

  const startInlineEdit = async (row, column, onLeave) => {
    if (!column.editable || !row?.id || inlineEdit.saving || isInlineEditing(row, column)) {
      return
    }
    if (inlineEdit.error) {
      cancelInlineEdit()
    } else if (onLeaveEditor) {
      onLeaveEditor()
      if (inlineEdit.rowId != null) return
    }
    onLeaveEditor = onLeave
    inlineEdit.rowId = row.id
    inlineEdit.field = column.field
    inlineEdit.value = normalizeFormFieldValue(column, row[column.field] ?? getEmptyFormValue(column))
    inlineEdit.error = ''
    await loadSelectOptionFields([column], { ...row, [column.field]: inlineEdit.value }, 'inline', { preserveValue: true })
  }

  const cancelInlineEdit = () => {
    generation++
    inlineEdit.saving = false
    resetEditor()
  }

  const resetEditor = () => {
    onLeaveEditor = undefined
    inlineEdit.rowId = null
    inlineEdit.field = ''
    inlineEdit.value = ''
    inlineEdit.error = ''
  }

  const handleInlineOutsideClick = (event) => {
    if (!inlineEdit.rowId || inlineEdit.saving) {
      return
    }
    const target = event.target
    if (!(target instanceof Element)) {
      return
    }
    if (target.closest('.admin-resource-inline-popover, .admin-resource-inline-picker, .inline-cell')) {
      return
    }
    if (onLeaveEditor) {
      onLeaveEditor()
    } else {
      cancelInlineEdit()
    }
  }

  const isInlineEditing = (row, column) => {
    return inlineEdit.rowId === row?.id && inlineEdit.field === column?.field
  }

  const getInlineModel = (column) => ({
    [column.field]: inlineEdit.value
  })

  const handleInlineValueChange = async (row, column, value, immediate = false) => {
    if (!isInlineEditing(row, column) || inlineEdit.saving) return
    inlineEdit.value = value
    inlineEdit.error = ''
    if (immediate) {
      await submitInlineEdit(row, column, true)
    }
  }

  const submitInlineEdit = async (row, column, immediate = false) => {
    if (!isInlineEditing(row, column) || inlineEdit.saving) {
      return
    }
    const request = generation
    inlineEdit.saving = true
    inlineEdit.error = ''
    try {
      const value = normalizeSubmitValue(column, inlineEdit.value)
      const locks = Object.fromEntries((formFields.value || [])
        .filter(field => field.optimisticLock)
        .map(field => [field.field, row[field.field]]))
      const response = await updateAdminxInlineCell(baseUrl.value, row.id, {
        field: column.field,
        value,
        locks
      })
      if (request !== generation) return
      row[column.field] = value
      for (const key of Object.keys(locks)) {
        if (response?.locks?.[key] != null) row[key] = response.locks[key]
      }
      ElMessage.success(response?.message || '保存成功')
      resetEditor()
      if (response?.redirect) {
        window.location.href = response.redirect
        return
      }
      if (response?.refreshGrid !== false) await loadList()
      return request === generation
    } catch (error) {
      if (request === generation && isInlineEditing(row, column)) {
        inlineEdit.error = error?.response?.data?.message ||
          (!error?.isAxiosError && error?.message) || '保存失败，请重试'
        if (immediate) {
          // 即时提交失败时恢复已保存的值，方便重新选择。
          inlineEdit.value = normalizeFormFieldValue(column, row[column.field] ?? getEmptyFormValue(column))
        }
      }
    } finally {
      if (request === generation) inlineEdit.saving = false
    }
  }

  return {
    cancelInlineEdit,
    getInlineModel,
    handleInlineOutsideClick,
    handleInlineValueChange,
    isInlineEditing,
    startInlineEdit,
    submitInlineEdit
  }
}
