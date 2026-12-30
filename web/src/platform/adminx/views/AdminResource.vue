<template>
  <!-- 保留缓存表格的布局，避免 KeepAlive 移走 DOM 后表格宽度归零。 -->
  <!-- 直接打开列表时，Layout 的目标容器也在本轮挂载。 -->
  <Teleport defer to="#admin-resource-pages" :disabled="embedded || !resourceRoute">
  <AdminListLoading v-if="waitingForList" class="tab-loading" />
  <div class="resource-surface" :inert="!active">
  <div class="admin-resource" :class="{ 'admin-resource--embedded': embedded, 'admin-resource--loading': initialLoading }">
    <AdminResourceListPanel
      v-model:visible-column-fields="visibleColumnFields"
      :is-mobile="isMobile"
      :schema="schema"
      :search-visible="searchVisible"
      :is-search-expanded="isSearchExpanded"
      :all-grid-columns="allGridColumns"
      :search-form="searchForm"
      :filter-fields="filterFields"
      :load-error="loadError"
      :grid-header="gridHeader"
      :grid-footer="gridFooter"
      :batch-delete-visible="batchDeleteVisible"
      :selected-rows="selectedRows"
      :loading="listLoading"
      :initial-loading="initialLoading"
      :is-action-loading="isActionLoading"
      :table-data="tableData"
      :default-table-sort="defaultTableSort"
      :grid-columns="gridColumns"
      :operation-visible="operationVisible"
      :operation-fixed="operationFixed"
      :pagination="pagination"
      :pagination-layout="paginationLayout"
      :inline-edit="inlineEdit"
      :toggle-search-form="toggleSearchForm"
      :handle-export="handleExport"
      :handle-export-selected-rows="handleExportSelectedRows"
      :handle-create="runCreate"
      :header-actions="headerActions"
      :batch-actions="batchActions"
      :handle-header-action="runHeaderAction"
      :handle-batch-action="runBatchAction"
      :reset-column-visibility="resetColumnVisibility"
      :save-column-visibility="saveColumnVisibility"
      :get-filter-component="getFilterComponent"
      :get-field-props="getFieldProps"
      :get-remote-method="getRemoteMethod"
      :is-select-loading="isSelectLoading"
      :is-area-field="isAreaField"
      :is-option-field="isOptionField"
      :get-field-options="getFieldOptions"
      :handle-search="handleSearch"
      :handle-reset="handleReset"
      :handle-batch-delete="handleBatchDelete"
      :handle-selection-change="handleSelectionChange"
      :handle-sort-change="handleSortChange"
      :is-inline-editing="isInlineEditing"
      :start-inline-edit="startInlineEdit"
      :get-form-component="getFormComponent"
      :get-form-field-props="getFormFieldProps"
      :get-inline-model="getInlineModel"
      :handle-inline-value-change="handleInlineValueChange"
      :submit-inline-edit="submitInlineEdit"
      :cancel-inline-edit="cancelInlineEdit"
      :handle-detail="runDetail"
      :handle-edit="runEdit"
      :handle-delete="handleDelete"
      :handle-force-delete="runForceDelete"
      :handle-restore="runRestore"
      :get-visible-row-actions="getVisibleRowActions"
      :is-blank-link-action="isBlankLinkAction"
      :handle-row-action="runRowAction"
      :build-external-link-url="buildExternalLinkUrl"
      :handle-size-change="handleSizeChange"
      :handle-current-change="handleCurrentChange"
    />

    <AdminActionResultDialog
      v-if="actionResultDialogVisible || actionResultDialog"
      v-model:visible="actionResultDialogVisible"
      :dialog="actionResultDialog"
      :dialog-width="dialogWidth"
      :is-mobile="isMobile"
      @closed="handleActionResultClosed"
    />

    <AdminResourceDialogs
      v-if="dialogsOpened"
      v-model:dialog-visible="dialogVisible"
      v-model:detail-visible="detailVisible"
      v-model:action-dialog-visible="actionDialogVisible"
      v-model:linked-dialog-visible="linkedDialogVisible"
      v-model:external-frame-visible="externalFrameVisible"
      :dialog-title="dialogTitle"
      :dialog-width="dialogWidth"
      :linked-dialog-width="linkedDialogWidth"
      :is-mobile="isMobile"
      :form-label-position="formLabelPosition"
      :submitting="submitting"
      :form-loading="formLoading"
      :action-submitting="actionSubmitting"
      :schema="schema"
      :form-refs="formRefs"
      :resource-route="resourceRoute"
      :form-model="formModel"
      :form-rules="formRules"
      :visible-form-fields="visibleFormFields"
      :detail-model="detailModel"
      :detail-fields="detailFields"
      :current-action="currentAction"
      :action-form-model="actionFormModel"
      :action-form-rules="actionFormRules"
      :visible-action-form-fields="visibleActionFormFields"
      :linked-resource="linkedResource"
      :external-frame="externalFrame"
      :set-external-frame-element="setExternalFrameElement"
      :external-frame-width="externalFrameWidth"
      :handle-dialog-close="handleDialogClose"
      :handle-submit="handleSubmit"
      :handle-action-dialog-close="handleActionDialogClose"
      :handle-action-dialog-closed="handleActionDialogClosed"
      :handle-action-submit="handleActionSubmit"
      @clear-external-frame="clearExternalFrame"
      :get-upload-action="getUploadAction"
      :get-form-field-props="getFormFieldProps"
      :get-form-component="getFormComponent"
      :get-remote-method="getRemoteMethod"
      :is-select-loading="isSelectLoading"
      :is-area-field="isAreaField"
      :is-option-field="isOptionField"
      :get-field-options="getFieldOptions"
      :option-base-url="baseUrl"
      @clear-linked-resource="linkedResource = null"
    />
  </div>
  </div>
  </Teleport>
</template>

<script setup>
import { defineAsyncComponent, onActivated, onBeforeUnmount, onDeactivated, reactive, ref, watch } from 'vue'
import AdminListLoading from '../components/AdminListLoading.vue'
import AdminResourceListPanel from '../components/AdminResourceListPanel.vue'
import { useAdminResource } from '../composables/useAdminResource'

let dialogsModule
const loadDialogs = () => {
  dialogsModule ??= import('../components/AdminResourceDialogs.vue').catch(error => {
    dialogsModule = undefined
    throw error
  })
  return dialogsModule
}
const AdminResourceDialogs = defineAsyncComponent(loadDialogs)
const AdminActionResultDialog = defineAsyncComponent(() => import('../components/AdminActionResultDialog.vue'))

defineOptions({
  name: 'AdminResource'
})

const props = defineProps({
  resourceRoute: Object,
  embedded: {
    type: Boolean,
    default: false
  },
  embeddedPath: {
    type: String,
    default: ''
  },
  embeddedQuery: {
    type: Object,
    default: () => ({})
  }
})

const {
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
  formModel,
  detailModel,
  actionFormModel,
  actionSubmitting,
  inlineEdit,
  pagination,
  allGridColumns,
  gridColumns,
  filterFields,
  visibleFormFields,
  detailFields,
  visibleActionFormFields,
  linkedDialogWidth,
  externalFrameWidth,
  searchVisible,
  operationVisible,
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
  handleForceDelete,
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
  getFormFieldProps,
  baseUrl
} = useAdminResource(props)

defineExpose({ refreshList })

const dialogsOpened = ref(false)
const dialogVisibility = [dialogVisible, detailVisible, actionDialogVisible, linkedDialogVisible, externalFrameVisible]
// 首次打开弹窗时才加载表单控件，之后保留弹窗实例以完成关闭和表单清理。
watch(dialogVisibility, () => {
  dialogsOpened.value = true
}, { once: true })

// 表单 ref 由弹窗组件赋值，但校验和提交逻辑仍集中在 useAdminResource。
const formRefs = {
  formRef,
  actionFormRef
}

// 保持传给列表的函数引用稳定，避免激活缓存页时重绘所有单元格。
const runCreate = () => runListAction('create', handleCreate)
const runHeaderAction = action => runListAction('header', handleHeaderAction, action)
const runBatchAction = action => runListAction('batch', handleBatchAction, action)
const runDetail = row => runListAction('detail', () => handleDetail(row), null, row)
const runEdit = row => runListAction('edit', () => handleEdit(row), null, row)
const runForceDelete = row => runListAction('forceDelete', () => handleForceDelete(row), null, row)
const runRestore = row => runListAction('restore', () => handleRestore(row), null, row)
const runRowAction = (action, row) => runListAction('row', handleRowAction, action, row)

const pendingListActions = reactive(new Map())
const listActionKey = (scope, action, row) => JSON.stringify([scope, action?.name, row?.id])
const isActionLoading = (scope, action, row) => pendingListActions.size > 0 && pendingListActions.has(listActionKey(scope, action, row))
const active = ref(true)
const waitingForList = ref(false)
let revealFrame
function cancelReveal() {
  if (revealFrame != null) cancelAnimationFrame(revealFrame)
  revealFrame = undefined
  waitingForList.value = false
}
onActivated(() => {
  // 常规分页直接展示缓存。大列表先让浏览器绘制标签和加载提示。
  if (props.embedded || tableData.value.length <= 20) {
    active.value = true
    return
  }
  waitingForList.value = true
  revealFrame = requestAnimationFrame(() => {
    revealFrame = requestAnimationFrame(() => {
      revealFrame = undefined
      waitingForList.value = false
      active.value = true
    })
  })
})
onBeforeUnmount(cancelReveal)
onDeactivated(() => {
  cancelReveal()
  active.value = false
  pendingListActions.clear()
})
watch(schema, value => {
  if (!value) pendingListActions.clear()
}, { flush: 'sync' })

const runListAction = async (scope, handler, action, row) => {
  const key = listActionKey(scope, action, row)
  if (pendingListActions.has(key)) return
  const request = Symbol()
  pendingListActions.set(key, request)
  try {
    await handler(action, row)
    if (pendingListActions.get(key) === request && dialogVisibility.some(visible => visible.value)) {
      // 首次打开还要等异步组件，组件加载错误由 Vue 处理。
      await loadDialogs().catch(() => {})
    }
  } finally {
    if (pendingListActions.get(key) === request) pendingListActions.delete(key)
  }
}

</script>

<style scoped lang="less">
.tab-loading {
  min-height: calc(100vh - 84px);
  align-content: center;
  box-sizing: border-box;
}

.resource-surface[inert] {
  height: 0;
  overflow: clip;
  opacity: 0;
}

.admin-resource {
  min-height: calc(100vh - 84px);
  background: #f0f2f5;
  color: rgba(0, 0, 0, .72);
}

.admin-resource--embedded {
  min-height: auto;
}

.admin-resource--loading {
  display: grid;
  place-items: center;
  background: transparent;

  &.admin-resource--embedded {
    min-height: 180px;
  }
}
</style>
