import { computed, onActivated, onBeforeUnmount, onDeactivated, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useResponsive } from '@/common/composables/useResponsive'
import { hasPerm } from '@/platform/auth/permission'
import { useTabsStore } from '@/platform/navigation/stores/tabs'
import {
  getFieldProps,
  getFilterComponent,
  getFormComponent,
  getFormFieldProps,
  isAreaField,
  isFieldVisible,
  isOptionField,
  isVisibleByConditions
} from '../utils/admin-resource-utils'
import { useAdminResourceActions } from './useAdminResourceActions'
import { useAdminActionResult } from './useAdminActionResult'
import { useAdminResourceExport } from './useAdminResourceExport'
import { useAdminResourceForm } from './useAdminResourceForm'
import { useAdminResourceInlineEdit } from './useAdminResourceInlineEdit'
import { useAdminResourceList } from './useAdminResourceList'
import { useAdminResourceOptions } from './useAdminResourceOptions'
import { useAdminResourceSchema } from './useAdminResourceSchema'
import { applyResourcePermissions } from '../utils/resource-permissions'

export function useAdminResource(props) {
  const currentRoute = useRoute()
  // 缓存中的列表仍使用所属标签的路由，切换时不会按其他标签的地址查询。
  const route = computed(() => props.resourceRoute || currentRoute)
  const tabsStore = useTabsStore()
  const { isMobile, dialogWidthLg: dialogWidth, formLabelPosition, paginationLayout } = useResponsive()

  const listLoading = ref(false)
  const schemaLoading = ref(true)
  const loading = computed(() => listLoading.value || schemaLoading.value)
  const hasLoadedList = ref(false)
  const initialLoading = computed(() => loading.value && !hasLoadedList.value)
  const submitting = ref(false)
  const loadError = ref('')
  const rawSchema = ref(null)
  const schema = computed({
    get: () => applyResourcePermissions(rawSchema.value, hasPerm),
    set: value => { rawSchema.value = value }
  })
  const tableData = ref([])
  const gridHeader = ref(null)
  const gridFooter = ref(null)
  const selectedRows = ref([])
  const isSearchExpanded = ref(false)
  const dialogVisible = ref(false)
  const detailVisible = ref(false)
  const actionDialogVisible = ref(false)
  const dialogMode = ref('create')
  const editingId = ref(null)
  const formRef = ref(null)
  const actionFormRef = ref(null)
  const currentAction = ref(null)
  const currentActionRow = ref(null)
  const actionContext = ref(null)
  const linkedResource = ref(null)
  const linkedDialogVisible = ref(false)
  const externalFrame = ref(null)
  const externalFrameElement = ref(null)
  const setExternalFrameElement = element => { externalFrameElement.value = element }
  const externalFrameVisible = ref(false)
  const visibleColumnFields = ref([])
  const searchForm = reactive({})
  const selectOptions = reactive({})
  const selectLoading = reactive({})
  const selectSearchTimers = {}
  const formModel = reactive({})
  const detailModel = reactive({})
  const actionFormModel = reactive({})
  const actionSubmitting = ref(false)
  const inlineEdit = reactive({
    rowId: null,
    field: '',
    value: '',
    saving: false,
    error: ''
  })
  const pagination = reactive({
    page: 1,
    pageSize: 20,
    total: 0
  })

  const activeResourcePath = computed(() => props.embeddedPath || route.value.path)
  const adminResourceBaseUrl = computed(() => `/admin${activeResourcePath.value}`)
  const schemaUrl = computed(() => {
    if (props.embeddedPath) {
      return `${adminResourceBaseUrl.value}/schema`
    }
    return route.value.meta.schemaUrl || route.value.query.schemaUrl || `${adminResourceBaseUrl.value}/schema`
  })
  const listUrl = computed(() => {
    if (!schemaUrl.value) {
      return ''
    }
    return String(schemaUrl.value).replace(/\/schema$/, '/list')
  })
  const baseUrl = computed(() => {
    if (!schemaUrl.value) {
      return ''
    }
    return String(schemaUrl.value).replace(/\/schema$/, '')
  })
  const {
    dependencySignature,
    getFieldOptions,
    getRemoteMethod,
    isSelectLoading,
    invalidateOptions,
    loadSelectOptionFields,
    refreshDependentOptions
  } = useAdminResourceOptions({
    baseUrl,
    selectOptions,
    selectLoading,
    selectSearchTimers
  })
  const allGridColumns = computed(() => schema.value?.grid?.columns || [])
  const columnStorageKey = computed(() => `admin-resource-columns:${activeResourcePath.value}`)
  const gridColumns = computed(() => {
    const visibleFields = new Set(visibleColumnFields.value)
    return allGridColumns.value.filter(column => visibleFields.has(column.field))
  })
  const schemaFilterFields = computed(() => schema.value?.filter?.fields || [])
  const embeddedQueryFields = computed(() => new Set(props.embedded ? Object.keys(props.embeddedQuery || {}) : []))
  const filterFields = computed(() => {
    if (!embeddedQueryFields.value.size) {
      return schemaFilterFields.value
    }
    return schemaFilterFields.value.filter(field => !embeddedQueryFields.value.has(field.field))
  })
  const formFields = computed(() => schema.value?.form?.fields || [])
  const visibleFormFields = computed(() => formFields.value.filter(field => isFieldVisible(field, formModel)))
  const detailFields = computed(() => schema.value?.detail?.fields || [])
  const actionFormFields = computed(() => currentAction.value?.form?.fields || [])
  const visibleActionFormFields = computed(() => actionFormFields.value.filter(field => isFieldVisible(field, actionFormModel)))
  const schemaHeaderActions = computed(() => schema.value?.grid?.headerActions || [])
  const rowActions = computed(() => schema.value?.grid?.rowActions || [])
  const schemaBatchActions = computed(() => schema.value?.grid?.batchActions || [])
  const headerActions = computed(() => schemaHeaderActions.value.filter(action => {
    return isVisibleByConditions(action.visibleWhen || [], {})
  }))
  const batchActions = computed(() => schemaBatchActions.value.filter(action => {
    return isVisibleByConditions(action.visibleWhen || [], {})
  }))
  const linkedDialogWidth = computed(() => linkedResource.value?.width || (isMobile.value ? 'calc(100vw - 16px)' : '92vw'))
  const externalFrameWidth = computed(() => externalFrame.value?.width || (isMobile.value ? 'calc(100vw - 16px)' : '92vw'))
  const searchVisible = computed(() => schema.value?.grid?.trash?.enabled || (filterFields.value.length > 0 || schema.value?.filter?.scopes?.length > 0) && schema.value?.actions?.search !== false)
  const operationVisible = computed(() => Boolean(schema.value?.actions?.detail || schema.value?.actions?.edit || schema.value?.actions?.delete || rowActions.value.length > 0))
  const operationColumnWidth = computed(() => {
    const builtinActionCount = [
      schema.value?.actions?.detail,
      schema.value?.actions?.edit,
      schema.value?.actions?.delete
    ].filter(Boolean).length
    const rowActionCount = rowActions.value.length
    const visibleActionCount = builtinActionCount + rowActionCount
    if (isMobile.value && visibleActionCount > 1) return 100
    const maxColumnWidth = 240
    const inlineActionCount = visibleActionCount > 6 ? 3 : Math.max(1, visibleActionCount)
    const buttonWidth = 72
    const buttonGap = 6
    const cellPadding = 24

    return Math.min(maxColumnWidth, inlineActionCount * buttonWidth + (inlineActionCount - 1) * buttonGap + cellPadding)
  })
  const operationFixed = computed(() => {
    if (isMobile.value) return false
    // 默认 true（冻结右侧），可显式设为 false 关闭
    return schema.value?.grid?.operationFixed !== false ? 'right' : false
  })
  const batchDeleteVisible = computed(() => Boolean(schema.value?.actions?.batchDelete))
  const dialogTitle = computed(() => dialogMode.value === 'create' ? `新增${schema.value?.title || ''}` : `编辑${schema.value?.title || ''}`)
  const sortState = reactive({
    sortBy: '',
    sortDir: ''
  })
  const defaultTableSort = computed(() => {
    const sortBy = schema.value?.grid?.defaultSortBy
    const sortDir = schema.value?.grid?.defaultSortDir
    if (!sortBy || !sortDir) {
      return {}
    }
    return {
      prop: sortBy,
      order: sortDir === 'asc' ? 'ascending' : 'descending'
    }
  })
  const activeQuery = computed(() => props.embedded ? props.embeddedQuery : route.value.query)

  const initColumnVisibility = () => {
    const columns = allGridColumns.value
    const availableFields = columns.map(column => column.field)
    const defaultFields = columns.filter(column => !column.hidden).map(column => column.field)
    let nextFields = defaultFields

    try {
      const saved = JSON.parse(localStorage.getItem(columnStorageKey.value) || 'null')
      if (Array.isArray(saved)) {
        nextFields = saved.filter(field => availableFields.includes(field))
      }
    } catch {
      nextFields = defaultFields
    }

    visibleColumnFields.value = nextFields.length ? nextFields : defaultFields
  }

  const saveColumnVisibility = () => {
    localStorage.setItem(columnStorageKey.value, JSON.stringify(visibleColumnFields.value))
  }

  const resetColumnVisibility = () => {
    visibleColumnFields.value = allGridColumns.value
      .filter(column => !column.hidden)
      .map(column => column.field)
    saveColumnVisibility()
  }

  const getUploadAction = (field) => {
    if (field.props?.action || field.props?.uploadUrl) {
      return field.props.action || field.props.uploadUrl
    }
    if (actionDialogVisible.value && currentAction.value?.name) {
      return `${baseUrl.value}/action/${currentAction.value.name}/upload`
    }
    return `${baseUrl.value}/upload`
  }

  let openExternalViewImpl = () => {}
  const openExternalViewBridge = (...args) => openExternalViewImpl(...args)
  let resetSearchFormImpl = () => {}
  const resetSearchForm = () => {
    resetSearchFormImpl(filterFields.value)
    if (schema.value?.grid?.trash?.enabled) searchForm.trashMode = 'normal'
  }

  const {
    buildQueryParamsWithoutPage,
    handleCurrentChange,
    handleReset,
    handleSearch,
    handleSelectionChange,
    handleSizeChange,
    handleSortChange,
    invalidateList,
    loadList
  } = useAdminResourceList({
    filterFields,
    gridFooter,
    gridHeader,
    hasLoadedList,
    listUrl,
    loadError,
    loading: listLoading,
    pagination,
    props,
    resetSearchForm,
    schema,
    searchForm,
    selectedRows,
    sortState,
    tableData
  })

  const {
    visible: actionResultDialogVisible,
    dialog: actionResultDialog,
    show: showActionResultDialog,
    reset: resetActionResultDialog,
    handleClosed: handleActionResultClosed
  } = useAdminActionResult(loadList)

  const { handleExport, handleExportSelectedRows } = useAdminResourceExport({
    baseUrl,
    schema,
    gridColumns,
    selectedRows,
    buildQueryParamsWithoutPage
  })

  const {
    actionFormRules,
    formRules,
    formLoading,
    invalidateDetailRequests,
    invalidateFormRequests,
    handleActionDialogClose,
    handleActionDialogClosed,
    handleActionSubmit,
    handleCreate,
    handleDetail,
    handleDialogClose,
    handleEdit,
    handleSubmit,
    resetActionFormModel,
    resetSearchForm: resetSearchFormForFields
  } = useAdminResourceForm({
    actionContext,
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
    openExternalView: openExternalViewBridge,
    schema,
    searchForm,
    selectedRows,
    showActionResultDialog,
    submitting,
    visibleActionFormFields,
    visibleFormFields
  })
  resetSearchFormImpl = resetSearchFormForFields

  const {
    invalidateActions,
    buildExternalLinkUrl,
    clearExternalFrame,
    handleBatchAction,
    handleBatchDelete,
    handleDelete,
    handleRestore,
    handleExternalFrameMessage,
    handleHeaderAction,
    handleRowAction,
    isBlankLinkAction,
    isExternalLinkAction,
    openExternalView
  } = useAdminResourceActions({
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
    route: currentRoute,
    searchForm,
    selectedRows,
    showActionResultDialog,
    tabsStore
  })
  openExternalViewImpl = openExternalView

  const { loadSchema, invalidateSchema } = useAdminResourceSchema({
    filterFields,
    formFields,
    formModel,
    initColumnVisibility,
    isSearchExpanded,
    loadError,
    loading: schemaLoading,
    loadList,
    invalidateList,
    loadSelectOptionFields,
    pagination,
    resetSearchForm,
    schema,
    schemaUrl,
    searchForm,
    sortState
  })

  const {
    cancelInlineEdit,
    getInlineModel,
    handleInlineOutsideClick,
    handleInlineValueChange,
    isInlineEditing,
    startInlineEdit,
    submitInlineEdit
  } = useAdminResourceInlineEdit({
    baseUrl,
    formFields,
    inlineEdit,
    loadList,
    loadSelectOptionFields
  })

  const toggleSearchForm = () => {
    isSearchExpanded.value = !isSearchExpanded.value
  }

  const refreshList = () => {
    if (schemaLoading.value) return true
    if (!schema.value) return false
    return loadList({ notifyOnSuccess: true, reuseQuery: true })
  }

  const getVisibleRowActions = (row) => {
    return rowActions.value.filter(action => {
      return isVisibleByConditions(action.visibleWhen || [], row)
    })
  }

  watch([() => route.value.fullPath, () => props.embeddedPath, () => JSON.stringify(props.embeddedQuery)], async () => {
    invalidateActions()
    invalidateFormRequests()
    invalidateDetailRequests()
    dialogVisible.value = false
    detailVisible.value = false
    invalidateList()
    invalidateSchema()
    invalidateOptions()
    schema.value = null
    hasLoadedList.value = false
    tableData.value = []
    gridHeader.value = null
    gridFooter.value = null
    selectedRows.value = []
    pagination.total = 0
    linkedResource.value = null
    linkedDialogVisible.value = false
    externalFrameVisible.value = false
    await loadSchema()
  }, { flush: 'sync' })
  watch(
    () => dependencySignature(filterFields.value, searchForm),
    async () => {
      await refreshDependentOptions(filterFields.value, searchForm, 'filter')
    }
  )
  watch(
    () => dependencySignature(formFields.value, formModel),
    async () => {
      await refreshDependentOptions(formFields.value, formModel, 'form')
    }
  )
  watch(
    () => dependencySignature(actionFormFields.value, actionFormModel),
    async () => {
      await refreshDependentOptions(actionFormFields.value, actionFormModel, 'action')
    }
  )
  const bindEvents = () => {
    document.addEventListener('click', handleInlineOutsideClick)
    window.addEventListener('message', handleExternalFrameMessage)
  }
  const unbindEvents = () => {
    document.removeEventListener('click', handleInlineOutsideClick)
    window.removeEventListener('message', handleExternalFrameMessage)
  }
  onMounted(() => {
    loadSchema()
    bindEvents()
  })
  onActivated(() => {
    bindEvents()
    if (props.embedded || loading.value) return
    if (schema.value) loadList({ reuseQuery: true })
    else loadSchema()
  })
  onDeactivated(() => {
    unbindEvents()
    invalidateActions()
    invalidateFormRequests()
    invalidateDetailRequests()
    cancelInlineEdit()
    dialogVisible.value = false
    detailVisible.value = false
    linkedDialogVisible.value = false
    externalFrameVisible.value = false
  })
  onBeforeUnmount(() => {
    invalidateActions()
    invalidateFormRequests()
    invalidateDetailRequests()
    invalidateList()
    invalidateSchema()
    invalidateOptions()
    unbindEvents()
  })

  return {
    isMobile,
    dialogWidth,
    formLabelPosition,
    paginationLayout,
    listLoading,
    initialLoading,
    refreshList,
    submitting,
    formLoading,
    loadError,
    schema,
    tableData,
    gridHeader,
    gridFooter,
    selectedRows,
    isSearchExpanded,
    dialogVisible,
    detailVisible,
    actionDialogVisible,
    actionResultDialogVisible,
    actionResultDialog,
    handleActionResultClosed,
    formRef,
    actionFormRef,
    currentAction,
    linkedResource,
    linkedDialogVisible,
    externalFrame,
    externalFrameVisible,
    setExternalFrameElement,
    visibleColumnFields,
    searchForm,
    selectOptions,
    baseUrl,
    formModel,
    detailModel,
    actionFormModel,
    actionSubmitting,
    inlineEdit,
    pagination,
    allGridColumns,
    gridColumns,
    filterFields,
    formFields,
    visibleFormFields,
    detailFields,
    actionFormFields,
    visibleActionFormFields,
    linkedDialogWidth,
    externalFrameWidth,
    searchVisible,
    operationVisible,
    operationColumnWidth,
    operationFixed,
    dialogTitle,
    defaultTableSort,
    batchDeleteVisible,
    formRules,
    actionFormRules,
    saveColumnVisibility,
    resetColumnVisibility,
    handleSearch,
    handleReset,
    handleSizeChange,
    handleCurrentChange,
    handleSortChange,
    handleSelectionChange,
    handleBatchDelete,
    startInlineEdit,
    cancelInlineEdit,
    isInlineEditing,
    getInlineModel,
    handleInlineValueChange,
    submitInlineEdit,
    handleCreate,
    handleEdit,
    handleDetail,
    handleDelete,
    handleRestore,
    handleExport,
    handleExportSelectedRows,
    handleRowAction,
    handleHeaderAction,
    handleBatchAction,
    handleActionSubmit,
    handleActionDialogClose,
    handleActionDialogClosed,
    clearExternalFrame,
    handleSubmit,
    handleDialogClose,
    toggleSearchForm,
    getVisibleRowActions,
    isBlankLinkAction,
    isExternalLinkAction,
    buildExternalLinkUrl,
    headerActions,
    batchActions,
    getFieldOptions,
    getRemoteMethod,
    isSelectLoading,
    getUploadAction,
    isAreaField,
    isOptionField,
    getFilterComponent,
    getFieldProps,
    getFormComponent,
    getFormFieldProps
  }
}
