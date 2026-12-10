import { ElMessage, ElMessageBox } from 'element-plus'
import { batchDeleteAdminxRecords, getAdminxList } from '@/platform/adminx/api/adminx'
import { isAuthExpiredError } from '@/common/http/request'
import { createRequestState } from '../utils/request-state'
import { serializeFilters } from '../utils/filter-utils'

let latestRefreshMessage

export function useAdminResourceList({
  baseUrl,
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

    Object.assign(params, serializeFilters(filterFields.value, searchForm, schema.value))

    return params
  }

  const buildQueryParamsWithoutPage = () => {
    const params = buildQueryParams()
    delete params.page
    delete params.pageSize
    return params
  }

  const loadList = async ({ notifyOnSuccess = false, reuseQuery = false } = {}) => {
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
      tableData.value = response.list || []
      gridHeader.value = response.header || schema.value?.grid?.header || null
      gridFooter.value = response.footer || schema.value?.grid?.footer || null
      selectedRows.value = []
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
      if (activeController === controller) activeController = undefined
      requests.finish(token)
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
    selectedRows.value = rows || []
  }

  const handleBatchDelete = async () => {
    if (!selectedRows.value.length) {
      ElMessage.warning('请选择要删除的记录')
      return
    }
    try {
      await ElMessageBox.confirm(`确认删除选中的 ${selectedRows.value.length} 条记录？`, '提示', {
        type: 'warning',
        confirmButtonText: '确认',
        cancelButtonText: '取消'
      })
      await batchDeleteAdminxRecords(baseUrl.value, selectedRows.value.map(row => row.id))
      ElMessage.success('删除成功')
      selectedRows.value = []
      loadList()
    } catch (error) {
      if (error !== 'cancel') {
        console.error('批量删除失败:', error)
      }
    }
  }

  return {
    buildQueryParams,
    buildQueryParamsWithoutPage,
    handleBatchDelete,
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
