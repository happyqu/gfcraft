import { ElMessage, ElMessageBox } from 'element-plus'
import { batchDeleteAdminxRecords, deleteAdminxRecord, forceDeleteAdminxRecord, restoreAdminxRecord, runAdminxAction } from '@/platform/adminx/api/adminx'

export function useAdminResourceActions({
  actionContext,
  actionSubmitting,
  actionDialogVisible,
  actionFormModel,
  baseUrl,
  currentAction,
  currentActionRow,
  externalFrame,
  externalFrameElement,
  externalFrameVisible,
  linkedDialogVisible,
  linkedResource,
  loadList,
  loadSelectOptionFields,
  resetActionFormModel,
  resetActionResultDialog,
  route,
  searchForm,
  selectedRows,
  showActionResultDialog,
  tabsStore
}) {
  let actionGeneration = 0
  const invalidateActions = () => {
    actionGeneration++
    actionContext.value = null
    actionDialogVisible.value = false
    resetActionResultDialog?.()
    currentAction.value = null
    currentActionRow.value = null
    actionSubmitting.value = false
  }
  const beginAction = () => {
    invalidateActions()
    const generation = actionGeneration
    const url = baseUrl.value
    return { url, isCurrent: () => generation === actionGeneration && url === baseUrl.value }
  }

  const handleRowAction = async (action, row) => {
    const context = beginAction()
    const id = row.id
    if (action.link?.path) {
      try {
        if (action.confirm) {
          await confirmAction(action.confirm)
        }
        if (context.isCurrent()) openActionLink(action, row)
      } catch (error) {
        if (error !== 'cancel') {
          console.error('加载关联页面失败:', error)
        }
      }
      return
    }

    if (action.form?.fields?.length) {
      await openActionForm(action, row, context)
      return
    }

    try {
      if (action.confirm) {
        await confirmAction(action.confirm)
      }
      if (!context.isCurrent()) return
      const response = await runAdminxAction(context.url, action.name, {
        scope: action.scope || 'row',
        id
      })
      if (context.isCurrent()) handleActionResponse(response)
    } catch (error) {
      if (error !== 'cancel') {
        console.error('操作失败:', error)
      }
    }
  }

  const handleHeaderAction = async (action) => {
    const context = beginAction()
    const filters = JSON.parse(JSON.stringify(searchForm))
    if (action.link?.path) {
      openActionLink(action, { ...searchForm })
      return
    }

    if (action.form?.fields?.length) {
      await openActionForm(action, null, context)
      return
    }

    try {
      if (action.confirm) {
        await confirmAction(action.confirm)
      }
      if (!context.isCurrent()) return
      const response = await runAdminxAction(context.url, action.name, {
        scope: action.scope || 'header',
        filters
      })
      if (context.isCurrent()) handleActionResponse(response)
    } catch (error) {
      if (error !== 'cancel') {
        console.error('操作失败:', error)
      }
    }
  }

  const confirmDelete = async (target) => {
    const context = beginAction()
    const batch = Array.isArray(target)
    try {
      await confirmAction(batch ? `确认删除选中的 ${target.length} 条记录？` : '确认删除该记录？')
      if (!context.isCurrent()) return
      if (batch) await batchDeleteAdminxRecords(context.url, target)
      else await deleteAdminxRecord(context.url, target)
      if (!context.isCurrent()) return
      ElMessage.success('删除成功')
      if (batch) selectedRows.value = []
      loadList()
    } catch (error) {
      if (error !== 'cancel') {
        console.error('删除失败:', error)
      }
    }
  }

  const handleForceDelete = async row => {
    if (!row?._deleted) return
    const { id } = row
    const context = beginAction()
    try {
      await ElMessageBox.confirm(`确定彻底删除记录 #${id} 吗？删除后无法恢复。`, '彻底删除', {
        type: 'warning',
        confirmButtonText: '彻底删除',
        confirmButtonClass: 'el-button--danger',
        cancelButtonText: '取消',
        autofocus: false
      })
      if (!context.isCurrent()) return
      await forceDeleteAdminxRecord(context.url, id)
      if (!context.isCurrent()) return
      ElMessage.success('已彻底删除')
      await loadList()
    } catch (error) {
      if (error !== 'cancel' && error !== 'close') console.error('彻底删除失败:', error)
    }
  }

  const handleRestore = async ({ id }) => {
    const context = beginAction()
    try {
      await confirmAction('确认恢复该记录？')
      if (!context.isCurrent()) return
      await restoreAdminxRecord(context.url, id)
      if (!context.isCurrent()) return
      ElMessage.success('恢复成功')
      await loadList()
    } catch (error) {
      if (error !== 'cancel' && error !== 'close') console.error('恢复失败:', error)
    }
  }

  const handleDelete = row => confirmDelete(row.id)

  const handleBatchDelete = () => {
    if (!selectedRows.value.length) {
      ElMessage.warning('请选择要删除的记录')
      return
    }
    return confirmDelete(selectedRows.value.map(row => row.id))
  }

  const handleBatchAction = async (action) => {
    if (!selectedRows.value.length) {
      ElMessage.warning('请先选择数据')
      return
    }
    const context = beginAction()
    const ids = selectedRows.value.map(row => row.id).filter(Boolean)
    const filters = JSON.parse(JSON.stringify(searchForm))

    if (action.link?.path) {
      openActionLink(action, {
        ...searchForm,
        ids: selectedRows.value.map(row => row.id).filter(Boolean).join(',')
      })
      return
    }

    if (action.form?.fields?.length) {
      await openActionForm(action, null, context)
      return
    }

    try {
      if (action.confirm) {
        await confirmAction(action.confirm)
      }
      if (!context.isCurrent()) return
      const response = await runAdminxAction(context.url, action.name, {
        scope: action.scope || 'batch',
        ids,
        filters
      })
      if (context.isCurrent()) handleActionResponse(response)
    } catch (error) {
      if (error !== 'cancel') {
        console.error('批量操作失败:', error)
      }
    }
  }

  const isExternalLinkAction = (action) => /^https?:\/\//i.test(action?.link?.path || '')

  const isBlankLinkAction = (action) => {
    if (!action?.link?.path) {
      return false
    }
    return action.link.target === 'blank' || (!action.link.target && isExternalLinkAction(action))
  }

  const buildExternalLinkUrl = (action, row) => {
    return buildUrl(action?.link?.path || '', action?.link?.query || {}, row)
  }

  const openExternalView = (view, data = {}, title = '') => {
    const target = view?.target || 'iframe'
    const url = buildUrl(view?.path || '', view?.query || {}, data)
    if (!url) {
      return
    }
    if (target === 'blank') {
      window.open(url, '_blank', 'noopener,noreferrer')
      return
    }
    externalFrame.value = {
      title,
      url,
      width: view.width,
      height: view.height,
      sandbox: view.sandbox,
      referrerPolicy: view.referrerPolicy
    }
    externalFrameVisible.value = true
  }

  const closeExternalFrame = () => {
    externalFrameVisible.value = false
  }

  const clearExternalFrame = () => {
    // 暂留 iframe 和尺寸直到关闭动画结束，避免弹窗在淡出时收缩。
    if (!externalFrameVisible.value) externalFrame.value = null
  }

  const handleExternalFrameMessage = (event) => {
    if (!isTrustedExternalFrameMessage(event)) {
      return
    }
    const payload = normalizeExternalFrameMessage(event.data)
    if (!payload) {
      return
    }

    switch (payload.action) {
      case 'close':
        closeExternalFrame()
        break
      case 'refreshList':
        loadList()
        break
      case 'refreshTab':
        refreshCurrentTab()
        break
      case 'closeAndRefreshList':
        closeExternalFrame()
        loadList()
        break
      case 'closeAndRefreshTab':
        closeExternalFrame()
        refreshCurrentTab()
        break
      default:
        return
    }

    sendExternalFrameAck(event, payload.action)
  }

  return {
    invalidateActions,
    buildExternalLinkUrl,
    clearExternalFrame,
    handleBatchAction,
    handleBatchDelete,
    handleDelete,
    handleForceDelete,
    handleRestore,
    handleExternalFrameMessage,
    handleHeaderAction,
    handleRowAction,
    isBlankLinkAction,
    isExternalLinkAction,
    openExternalView
  }

  async function openActionForm(action, row, context) {
    actionContext.value = null
    actionDialogVisible.value = false
    resetActionFormModel(action, row)
    const nextModel = JSON.parse(JSON.stringify(actionFormModel))
    const ids = selectedRows.value.map(item => item.id).filter(Boolean)
    const filters = JSON.parse(JSON.stringify(searchForm))
    await loadSelectOptionFields(action.form.fields, nextModel, 'action', { preserveValue: true, isCurrent: context.isCurrent })
    if (!context.isCurrent()) return
    Object.assign(actionFormModel, nextModel)
    currentAction.value = action
    currentActionRow.value = row
    actionContext.value = { ...context, ids, filters }
    actionDialogVisible.value = true
  }

  function confirmAction(message) {
    return ElMessageBox.confirm(message, '提示', {
      type: 'warning',
      confirmButtonText: '确认',
      cancelButtonText: '取消'
    })
  }

  function handleActionResponse(response) {
    if (response?.redirect) {
      window.location.href = response.redirect
      return
    }
    if (showActionResultDialog?.(response)) {
      return
    }
    if (response?.message) {
      ElMessage.success(response.message)
    }
    if (response?.refreshGrid !== false) {
      loadList()
    }
  }

  function buildLinkedResource(action, row) {
    return {
      path: action.link.path,
      query: buildActionLinkQuery(action, row),
      title: action.label,
      width: action.link.width,
      height: action.link.height
    }
  }

  function buildActionLinkQuery(action, row) {
    const query = {}
    Object.entries(action.link?.query || {}).forEach(([queryName, rowField]) => {
      const value = row?.[rowField]
      if (value !== undefined && value !== null && value !== '') {
        query[queryName] = value
      }
    })
    return query
  }

  function openActionLink(action, row) {
    const link = action.link || {}
    const target = link.target || (isExternalLinkAction(action) ? 'blank' : 'dialog')
    if (target === 'blank') {
      window.open(buildExternalLinkUrl(action, row), '_blank', 'noopener,noreferrer')
      return
    }
    if (target === 'iframe' || isExternalLinkAction(action)) {
      openExternalView(link, row, action.label)
      return
    }
    linkedResource.value = buildLinkedResource(action, row)
    linkedDialogVisible.value = true
  }

  function refreshCurrentTab() {
    tabsStore.refreshPage(route.path)
  }

  function isTrustedExternalFrameMessage(event) {
    const frameWindow = externalFrameElement?.value?.contentWindow
    if (!externalFrameVisible.value || !externalFrame.value?.url || !frameWindow || event.source !== frameWindow) {
      return false
    }
    const frameOrigin = getUrlOrigin(externalFrame.value.url)
    return Boolean(frameOrigin) && event.origin === frameOrigin
  }

  function normalizeExternalFrameMessage(data) {
    const message = typeof data === 'string' ? parseJsonMessage(data) : data
    if (!message || typeof message !== 'object') {
      return null
    }
    if (message.type === 'adminx:closeIframe') {
      return { action: 'close' }
    }
    if (message.type === 'adminx:refreshList') {
      return { action: 'refreshList' }
    }
    if (message.type === 'adminx:refreshTab') {
      return { action: 'refreshTab' }
    }
    if (message.type === 'adminx:closeIframeAndRefreshList') {
      return { action: 'closeAndRefreshList' }
    }
    if (message.type === 'adminx:closeIframeAndRefreshTab') {
      return { action: 'closeAndRefreshTab' }
    }
    if (message.type === 'adminx:iframe' && typeof message.action === 'string') {
      return { action: message.action }
    }
    return null
  }

  function parseJsonMessage(data) {
    try {
      return JSON.parse(data)
    } catch {
      return null
    }
  }

  function getUrlOrigin(url) {
    try {
      return new URL(url, window.location.origin).origin
    } catch {
      return ''
    }
  }

  function sendExternalFrameAck(event, action) {
    try {
      event.source?.postMessage({
        type: 'adminx:iframeAck',
        action
      }, event.origin)
    } catch {
      // ack 只是方便第三方页面调试，失败不影响主流程。
    }
  }

  function buildUrl(path, queryMap, data = {}) {
    if (!path) {
      return ''
    }
    const query = {}
    Object.entries(queryMap || {}).forEach(([queryName, dataField]) => {
      const value = data?.[dataField]
      if (value !== undefined && value !== null && value !== '') {
        query[queryName] = value
      }
    })
    if (/^https?:\/\//i.test(path)) {
      const url = new URL(path)
      Object.entries(query).forEach(([key, value]) => {
        url.searchParams.set(key, value)
      })
      return url.toString()
    }
    const params = new URLSearchParams(query)
    const separator = path.includes('?') ? '&' : '?'
    return params.toString() ? `${path}${separator}${params.toString()}` : path
  }
}
