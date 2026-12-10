import { getAdminxSchema } from '@/platform/adminx/api/adminx'
import { isAuthExpiredError } from '@/common/http/request'
import { createRequestState } from '../utils/request-state'

export function useAdminResourceSchema({
  filterFields,
  formFields,
  initColumnVisibility,
  isSearchExpanded,
  loadError,
  loading,
  loadList,
  invalidateList,
  loadSelectOptionFields,
  pagination,
  resetSearchForm,
  schema,
  schemaUrl,
  searchForm,
  sortState,
  formModel
}) {
  const requests = createRequestState(loading)
  const loadSchema = async () => {
    invalidateList()
    const token = requests.begin()
    const url = schemaUrl.value
    const isCurrent = () => requests.isCurrent(token) && url === schemaUrl.value
    if (!url) {
      loadError.value = '缺少 schemaUrl'
      requests.finish(token)
      return
    }

    loadError.value = ''
    try {
      const response = await getAdminxSchema(url)
      if (!isCurrent()) return
      schema.value = response.schema || response
      pagination.page = 1
      pagination.pageSize = schema.value?.grid?.pageSize || pagination.pageSize
      sortState.sortBy = schema.value?.grid?.defaultSortBy || ''
      sortState.sortDir = schema.value?.grid?.defaultSortDir || ''
      initColumnVisibility()
      resetSearchForm()
      if (isSearchExpanded) {
        isSearchExpanded.value = Boolean(schema.value?.filter?.expanded || filterFields.value.some(field => {
          const value = searchForm[field.field]
          return Array.isArray(value) ? value.some(item => item !== '' && item != null) : value !== '' && value != null
        }) || searchForm._scope)
      }
      await loadSelectOptionFields(filterFields.value, searchForm, 'filter', { isCurrent })
      if (!isCurrent()) return
      await loadSelectOptionFields(formFields.value, formModel, 'form', { isCurrent })
      if (!isCurrent()) return
      await loadList()
    } catch (error) {
      if (!isCurrent()) return
      if (isAuthExpiredError(error)) {
        return
      }
      console.error('加载配置型页面失败:', error)
      loadError.value = '加载页面配置失败'
    } finally {
      requests.finish(token)
    }
  }

  return {
    invalidateSchema: requests.invalidate,
    loadSchema
  }
}
