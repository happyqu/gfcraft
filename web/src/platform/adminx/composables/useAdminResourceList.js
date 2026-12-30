import { ElMessage } from 'element-plus'
import { shallowReactive, toRaw } from 'vue'
import isEqual from 'lodash/isEqual.js'
import { getAdminxList } from '@/platform/adminx/api/adminx'
import { isAuthExpiredError } from '@/common/http/request'
import { createRequestState } from '../utils/request-state'
import { serializeFilters } from '../utils/filter-utils'

let latestRefreshMessage

export function useAdminResourceList({
  backgroundRefresh = { value: false },
  filterFields,
  gridFooter,
  gridHeader,
  hasLoadedList,
  listUrl,
  loadError,
  loading,
  pagination,
  props,
  resetSearchForm,
  schema,
  searchForm,
  selectedRows,
  sortState,
  tableData
}) {
  const requests = createRequestState(loading)
  let lastQueryParams
  let notifyCurrentRequest = false
  let activeController
  const invalidateList = () => {
    requests.invalidate()
    backgroundRefresh.value = false
    activeController?.abort()
    activeController = undefined
  }
  const buildQueryParams = () => {
    const params = {
      ...getEmbeddedQueryParams(),
      page: pagination.page,
      pageSize: pagination.pageSize
    }
    if (sortState.sortBy && sortState.sortDir) {
      params.sortBy = sortState.sortBy
      params.sortDir = sortState.sortDir
    }

    if (schema.value?.grid?.trash?.enabled) params.trashMode = searchForm.trashMode || 'normal'
    Object.assign(params, serializeFilters(filterFields.value, searchForm, schema.value))

    return params
  }

  const buildQueryParamsWithoutPage = () => {
    const params = buildQueryParams()
    delete params.page
    delete params.pageSize
    return params
  }

  const loadList = async ({ notifyOnSuccess = false, reuseQuery = false, background = false } = {}) => {
    const url = listUrl.value
    if (!url) {
      invalidateList()
      return
    }

    if (reuseQuery && loading.value && lastQueryParams) {
      // 从右键菜单切回列表时，手动刷新复用刚开始的列表请求。
      notifyCurrentRequest ||= notifyOnSuccess
      return
    }

    backgroundRefresh.value = background && hasLoadedList.value
    const token = requests.begin()
    activeController?.abort()
    const controller = new AbortController()
    activeController = controller
    notifyCurrentRequest = notifyOnSuccess
    const isCurrent = () => requests.isCurrent(token) && url === listUrl.value
    loadError.value = ''
    try {
      // 切回标签时重新执行已经提交的查询，保留筛选框里未提交的修改。
      const params = reuseQuery && lastQueryParams ? lastQueryParams : buildQueryParams()
      lastQueryParams = params
      const response = await getAdminxList(url, params, controller.signal)
      if (!isCurrent()) return
      if (params.trashMode === 'deleted' && params.page > 1 && !response.list?.length) {
        const lastPage = Math.max(1, Math.ceil((response.total || 0) / params.pageSize))
        if (lastPage < params.page) {
          pagination.page = lastPage
          return loadList({ notifyOnSuccess: notifyCurrentRequest })
        }
      }
      const rows = response.list || []
      const header = response.header || schema.value?.grid?.header || null
      const footer = response.footer || schema.value?.grid?.footer || null
      // 只在切回标签的后台查询中复用相同结果。主动搜索仍清空选择。
      const reuse = background && hasLoadedList.value
      if (!reuse || rows.length !== tableData.value.length ||
          rows.some((row, index) => !isEqual(row, toRaw(tableData.value[index])))) {
        // 行内编辑会写入字段和乐观锁，嵌套展示数据无需深层代理。
        tableData.value = rows.map(row => shallowReactive(row))
        selectedRows.value = []
      }
      if (!reuse || !isEqual(header, gridHeader.value)) gridHeader.value = header
      if (!reuse || !isEqual(footer, gridFooter.value)) gridFooter.value = footer
      pagination.total = response.total || 0
      hasLoadedList.value = true
      if (notifyCurrentRequest) {
        latestRefreshMessage?.close()
        latestRefreshMessage = ElMessage.success('列表已刷新')
      }
    } catch (error) {
      if (!isCurrent()) return
      if (controller.signal.aborted || isAuthExpiredError(error)) {
        return
      }
      console.error('加载配置型列表失败:', error)
      loadError.value = '加载列表数据失败'
    } finally {
      requests.finish(token)
      if (activeController === controller) {
        activeController = undefined
        backgroundRefresh.value = false
      }
    }
  }

  const handleSearch = () => {
    pagination.page = 1
    loadList()
  }

  const handleReset = () => {
    resetSearchForm()
    pagination.page = 1
    loadList()
  }

  const handleSizeChange = (value) => {
    pagination.pageSize = value
    pagination.page = 1
    loadList()
  }

  const handleCurrentChange = (value) => {
    pagination.page = value
    loadList()
  }

  const handleSortChange = ({ prop, order }) => {
    sortState.sortBy = prop || ''
    sortState.sortDir = order === 'ascending' ? 'asc' : order === 'descending' ? 'desc' : ''
    pagination.page = 1
    loadList()
  }

  const handleSelectionChange = (rows) => {
    selectedRows.value = (rows || []).filter(row => !row._deleted)
  }

  return {
    buildQueryParams,
    buildQueryParamsWithoutPage,
    handleCurrentChange,
    handleReset,
    handleSearch,
    handleSelectionChange,
    handleSizeChange,
    handleSortChange,
    invalidateList,
    loadList
  }

  function getEmbeddedQueryParams() {
    if (!props.embedded) {
      return {}
    }
    return Object.entries(props.embeddedQuery || {}).reduce((params, [key, value]) => {
      if (value !== undefined && value !== null && value !== '') {
        params[key] = value
      }
      return params
    }, {})
  }
}
