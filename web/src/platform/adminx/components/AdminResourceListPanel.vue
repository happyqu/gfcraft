<template>
  <AdminListLoading v-if="initialLoading" />
  <el-card v-else class="admin-resource-list-card">
    <div ref="pageHeader" class="page-header">
      <div class="page-header-left" :class="{ 'has-batch-actions': batchMenuAvailable }">
        <el-dropdown v-if="batchMenuAvailable && selectedRows.length" trigger="click" popper-class="gf-action-menu">
          <el-button class="batch-trigger">
            已选择 {{ selectedRows.length }} 项
            <el-icon class="el-icon--right"><ArrowDown /></el-icon>
          </el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item v-if="exportSelectedRowsVisible" :icon="Download" @click="handleExportSelectedRows()">
                导出选中
              </el-dropdown-item>
              <el-dropdown-item
                v-for="action in batchActions"
                :key="action.name"
                :disabled="isActionLoading('batch', action)"
                @click="handleBatchAction(action)"
              >
                <el-icon v-if="isActionLoading('batch', action)" class="is-loading"><Loading /></el-icon>
                <span :class="{ 'batch-danger': action.type === 'danger' }">{{ action.label }}</span>
              </el-dropdown-item>
              <el-dropdown-item
                v-if="batchDeleteVisible"
                :divided="exportSelectedRowsVisible || batchActions.length > 0"
                @click="handleBatchDelete()"
              >
                <span class="batch-danger"><el-icon><Delete /></el-icon>批量删除</span>
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        <el-button
          v-if="searchVisible"
          size="default"
          class="filter-btn"
          aria-label="筛选"
          :aria-expanded="isSearchExpanded"
          :aria-controls="filterPanelId"
          @click="toggleSearchForm"
        >
          <el-icon><Filter /></el-icon>
          <span v-if="!isMobile">筛选</span>
        </el-button>
        <el-input
          v-if="schema?.grid?.quickSearch?.length && schema?.actions?.search !== false"
          v-model="searchForm._search"
          class="quick-search"
          :placeholder="isMobile ? '快速搜索' : '输入关键词，按回车搜索'"
          aria-label="快速搜索"
          clearable
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
      </div>
      <div class="page-header-right">
        <el-button v-if="schema?.actions?.create && !deletedOnly" type="primary" :icon="Plus" :loading="isActionLoading('create')" aria-label="新增" @click="handleCreate">
          <span v-if="!isMobile">新增</span>
        </el-button>
        <ActionToolbar :actions="headerActions" :page-key="schema?.key" :toolbar-width="toolbarWidth" :mobile="isMobile"
          :loading="action => isActionLoading('header', action)" @execute="handleHeaderAction" v-slot="{ action }">
          <el-button
            :type="action.type || 'primary'"
            :loading="isActionLoading('header', action)"
            @click="handleHeaderAction(action)"
          >
            {{ action.label }}
          </el-button>
        </ActionToolbar>
        <el-button v-if="schema?.export?.enabled" type="success" aria-label="导出" @click="handleExport">
          <el-icon><Download /></el-icon>
          <span v-if="!isMobile">导出</span>
        </el-button>
        <el-popover
          v-if="allGridColumns.length"
          placement="bottom-end"
          :width="220"
          trigger="click"
          :persistent="false"
          popper-class="admin-resource-column-popover"
        >
          <template #reference>
            <el-button class="column-settings-trigger" aria-label="显示列">
              <el-icon><Grid /></el-icon>
              <span v-if="!isMobile">列</span>
            </el-button>
          </template>
          <div class="column-settings">
            <div class="column-settings-header">
              <span>显示列</span>
              <el-button link type="primary" @click="resetColumnVisibility">重置</el-button>
            </div>
            <el-checkbox-group
              v-model="columnFieldsModel"
              class="column-settings-list"
              @change="saveColumnVisibility"
            >
              <el-checkbox
                v-for="column in allGridColumns"
                :key="column.field"
                :value="column.field"
                class="column-settings-item"
              >
                {{ column.label }}
              </el-checkbox>
            </el-checkbox-group>
          </div>
        </el-popover>
      </div>
    </div>

    <div v-if="searchVisible" v-show="isSearchExpanded" :id="filterPanelId" class="search-bar">
      <div v-if="filtersOpened" class="search-form-container">
        <el-radio-group v-if="schema?.filter?.scopes?.length" v-model="searchForm._scope" class="filter-scopes" aria-label="预设筛选" @change="handleSearch">
          <el-radio-button value="">全部</el-radio-button>
          <el-radio-button v-for="scope in schema.filter.scopes" :key="scope.name" :value="scope.name">{{ scope.label }}</el-radio-button>
        </el-radio-group>
        <el-form :model="searchForm" class="search-form" :style="{ '--filter-columns': schema?.filter?.columns || 3 }" @submit.prevent="handleSearch">
          <el-form-item
            v-for="field in filterFields"
            :key="field.field"
            :label="field.label"
          >
            <AdminFilterInput
              :field="field"
              v-model="searchForm[field.field]"
              :model="searchForm"
              :get-remote-method="getRemoteMethod"
              :is-select-loading="isSelectLoading"
              :get-field-options="getFieldOptions"
            />
            <div v-if="field.help" class="filter-help">{{ field.help }}</div>
          </el-form-item>
          <el-form-item v-if="schema?.grid?.trash?.enabled" label="删除状态">
            <el-select v-model="searchForm.trashMode" aria-label="删除状态" @change="handleSearch">
              <el-option label="未删除" value="normal" />
              <el-option label="已删除" value="deleted" />
              <el-option label="全部" value="all" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" native-type="submit">搜索</el-button>
            <el-button @click="handleReset">重置</el-button>
          </el-form-item>
        </el-form>
      </div>
    </div>

    <el-alert
      v-if="loadError"
      type="error"
      :title="loadError"
      show-icon
      :closable="false"
    />

    <div v-if="gridHeader?.content && !loadError" class="grid-section grid-section--header">
      <div v-if="gridHeader.html" class="grid-section-content" v-html="gridHeader.content" />
      <div v-else class="grid-section-content">{{ gridHeader.content }}</div>
    </div>

    <div v-if="showTrash" class="operation-measure" aria-hidden="true" inert>
      <div ref="measureRef" class="operation-actions">
        <span class="operation-line trash-line">
          <el-button v-if="schema?.grid?.trash?.restore" plain size="small" type="primary">恢复</el-button>
          <el-button v-if="schema?.grid?.trash?.forceDelete" plain size="small" type="danger">彻底删除</el-button>
        </span>
      </div>
    </div>

    <el-table
      v-if="schema && !loadError"
      ref="tableRef"
      v-loading="loading"
      class="admin-resource-table"
      :class="{
        'admin-resource-table--refreshing': loading,
        'admin-resource-table--large': tableData.length * visibleGridColumns.length >= 400
      }"
      :aria-busy="loading"
      :data="tableData"
      :row-key="rowKey"
      :row-class-name="rowClassName"
      border
      style="width: 100%"
      :table-layout="visibleGridColumns.some(column => column.autoWidth) ? 'auto' : 'fixed'"
      stripe
      :scrollbar-always-on="isWideGrid"
      :default-sort="defaultTableSort"
      @selection-change="handleSelectionChange"
      @sort-change="handleSortChange"
    >
      <el-table-column
        v-if="selectionColumnVisible && !deletedOnly"
        :selectable="isRowSelectable"
        type="selection"
        :width="SELECTION_COLUMN_WIDTH"
        :fixed="selectionColumnFixed"
      />
      <el-table-column
        v-for="(column, index) in visibleGridColumns"
        :key="column.field"
        :prop="column.field"
        :label="column.label"
        :min-width="column.width || column.minWidth || (column.editable ? 112 : 96)"
        :class-name="column.autoWidth ? 'admin-resource-auto-width' : undefined"
        :fixed="column.fixed || undefined"
        :sortable="column.sortable ? 'custom' : false"
      >
        <template v-if="column.editable && usesInlinePicker(column)" #header>
          <span
            class="inline-column-label"
            :title="column.type === 'time' ? '点击单元格打开时间选择器' : isInlineDate(column) ? '点击单元格打开日期选择器' : '点击单元格打开选项'"
          >
            {{ column.label }}
            <el-icon aria-hidden="true">
              <Clock v-if="column.type === 'time'" />
              <Calendar v-else-if="isInlineDate(column)" />
              <ArrowDown v-else />
            </el-icon>
          </span>
        </template>
        <template #default="{ row }">
          <div v-if="column.editable && !row._deleted" class="inline-cell" :data-inline-row="row.id" :data-inline-field="column.field">
            <template v-if="column.type === 'switch'">
              <el-switch
                class="inline-cell-switch"
                v-bind="getInlineEditorProps(row, column)"
                :aria-label="column.label"
                :model-value="inlineCellValue(row, column)"
                :loading="isInlineEditing(row, column) && inlineEdit.saving"
                @update:model-value="value => toggleInlineSwitch(row, column, value)"
              />
              <span v-if="isInlineEditing(row, column) && inlineEdit.error" class="inline-cell-error" role="alert">
                {{ inlineEdit.error }}
              </span>
            </template>
            <template v-else-if="usesInlinePicker(column) || usesInlineInput(column)">
              <div
                v-if="isInlineEditing(row, column)"
                v-focus-inline-editor
                class="inline-cell-control"
                :class="{ 'inline-cell-control--text': usesInlineInput(column), 'has-error': inlineEdit.error || invalidInlineNumber }"
                :data-sizing-text="needsTextMeasure && usesInlineInput(column) && column.type !== 'password' ? (inlineCellValue(row, column) ?? '') : undefined"
                :aria-busy="inlineEdit.saving"
                :title="inlineEdit.error || (invalidInlineNumber ? '请输入有效数字' : undefined)"
                @keydown.esc.capture="handleInlineEscape($event, column)"
                @keydown.esc="closeInlineEditor"
                @input.capture="trackInlineNumber($event, column)"
              >
                <component
                  :is="getFormComponent(column)"
                  :class="{ 'inline-cell-input': usesInlineInput(column) }"
                  :model-value="inlineCellValue(row, column)"
                  v-bind="getInlineEditorProps(row, column)"
                  size="small"
                  :aria-label="column.label"
                  :popper-class="isInlineDate(column) ? `admin-resource-inline-picker ${inlineDatePopperClass}` : 'admin-resource-inline-picker'"
                  @update:model-value="value => changeInlineControl(row, column, value)"
                  @visible-change="visible => handlePickerVisibility(row, column, visible)"
                  @blur="handleInlineBlur($event, row, column)"
                  @keyup.enter="handleInlineEnter($event, row, column)"
                />
                <el-icon v-if="inlineEdit.saving" class="inline-cell-spinner list-loading-icon" aria-hidden="true"><Loading /></el-icon>
                <span v-if="inlineEdit.error || invalidInlineNumber" class="inline-cell-error" role="alert">
                  {{ inlineEdit.error || '请输入有效数字' }}
                </span>
              </div>
              <button
                v-if="usesInlineInput(column) || !isInlineEditing(row, column)"
                type="button"
                class="inline-cell-trigger"
                :class="{
                  'inline-cell-trigger--hidden': isInlineEditing(row, column),
                  'inline-cell-trigger--text': usesInlineInput(column),
                  'inline-cell-trigger--date': isInlineDate(column)
                }"
                :aria-label="inlineTriggerLabel(row, column)"
                :disabled="inlineEdit.saving && !blurSave"
                data-inline-trigger
                @click.stop="openInlineEditor($event, row, column)"
              >
                <span class="inline-cell-value">
                  <span v-if="row[column.field] == null || row[column.field] === ''" class="inline-cell-empty">未设置</span>
                  <span v-else-if="plainTextFields.has(column.field)">{{ String(row[column.field]) }}</span>
                  <AdminFieldDisplay v-else :row="row" :column="column" :value="row[column.field]" />
                </span>
              </button>
            </template>
            <el-popover
              v-else
              :visible="isInlineEditing(row, column)"
              :width="column.type === 'textarea' ? 360 : 304"
              :persistent="false"
              :popper-options="inlinePopoverOptions"
              placement="top-start"
              trigger="manual"
              popper-class="admin-resource-inline-popover"
            >
              <template #reference>
                <div class="inline-cell-inner" :class="{ 'is-editing': isInlineEditing(row, column) }">
                  <div class="inline-cell-value" @click.stop="openInlineEditor($event, row, column)">
                    <span v-if="column.type === 'checkbox'">{{ checkboxSummary(row, column) || '未设置' }}</span>
                    <span v-else-if="row[column.field] == null || row[column.field] === ''" class="inline-cell-empty">未设置</span>
                    <span v-else-if="plainTextFields.has(column.field)">{{ String(row[column.field]) }}</span>
                    <AdminFieldDisplay
                      v-else
                      :row="row"
                      :column="column"
                      :value="row[column.field]"
                    />
                  </div>
                  <button
                    type="button"
                    class="inline-cell-edit-button"
                    :aria-label="`编辑${column.label}`"
                    :aria-expanded="isInlineEditing(row, column)"
                    aria-haspopup="dialog"
                    :disabled="inlineEdit.saving && !blurSave"
                    @click.stop="openInlineEditor($event, row, column)"
                  >
                    <el-icon aria-hidden="true"><List v-if="column.type === 'checkbox'" /><Edit v-else /></el-icon>
                  </button>
                </div>
              </template>
              <div
                v-if="isInlineEditing(row, column)"
                v-focus-inline-editor
                class="inline-popover-editor"
                role="dialog"
                :aria-label="`编辑${column.label}`"
                :aria-busy="inlineEdit.saving"
                @keydown.esc="closeInlineEditor"
              >
                <div class="inline-popover-label">{{ column.label }}</div>
                <el-checkbox-group
                  v-if="column.type === 'checkbox'"
                  class="inline-popover-options"
                  :aria-label="column.label"
                  :model-value="inlineEdit.value"
                  :disabled="inlineEdit.saving"
                  @update:model-value="value => handleInlineValueChange(row, column, value)"
                >
                  <el-checkbox
                    v-for="option in getFieldOptions(column, getInlineModel(column), 'inline')"
                    :key="String(option.value)"
                    :value="option.value"
                    :disabled="option.disabled"
                  >{{ option.label }}</el-checkbox>
                </el-checkbox-group>
                <component
                  v-else
                  :is="getFormComponent(column)"
                  class="inline-cell-editor"
                  :model-value="inlineEdit.value"
                  v-bind="getInlineEditorProps(row, column)"
                  :aria-label="column.label"
                  popper-class="admin-resource-inline-picker"
                  :remote-method="getRemoteMethod(column, getInlineModel(column), 'inline')"
                  :loading="isSelectLoading(column, 'inline')"
                  @update:model-value="value => handleInlineValueChange(row, column, value)"
                  @keyup.enter="handleInlineEnter($event, row, column)"
                >
                  <template v-if="isOptionField(column)">
                    <el-option
                      v-for="option in getFieldOptions(column, getInlineModel(column), 'inline')"
                      :key="String(option.value)"
                      :label="option.label"
                      :value="option.value"
                      :disabled="option.disabled"
                    />
                  </template>
                </component>
                <p v-if="inlineEdit.error" class="inline-popover-error" role="alert">{{ inlineEdit.error }}</p>
                <div class="inline-cell-actions">
                  <el-button size="small" :disabled="inlineEdit.saving" @click="closeInlineEditor">
                    取消
                  </el-button>
                  <el-button
                    size="small"
                    type="primary"
                    :disabled="!hasInlineChanges(row, column)"
                    :loading="inlineEdit.saving"
                    @click="saveInlineEditor(row, column)"
                  >
                    保存
                  </el-button>
                </div>
              </div>
            </el-popover>
          </div>
          <span v-else-if="plainTextFields.has(column.field)" class="admin-resource-cell-text">{{ String(row[column.field] ?? '') }}</span>
          <el-tag v-else-if="tagOptions.has(column.field)" disable-transitions
            :type="tagOption(column, row[column.field])?.disabled ? 'info' : 'primary'">
            {{ String(tagOption(column, row[column.field])?.label ?? column.props?.optionDefault ?? row[column.field] ?? '') }}
          </el-tag>
          <AdminFieldDisplay
            v-else
            :row="row"
            :column="column"
            :value="row[column.field]"
          />
        </template>
      </el-table-column>
      <el-table-column
        v-if="showTrash && !visibleGridColumns.some(column => column.field === 'deletedAt')"
        label="删除时间"
        width="180"
      >
        <template #default="{ row }">{{ row._deletedAt }}</template>
      </el-table-column>
      <el-table-column
        v-if="operationVisible || showTrash"
        label="操作"
        align="center"
        :width="operationColumnWidth"
        :fixed="effectiveOperationFixed"
        class-name="admin-resource-operation-cell"
      >
        <template #default="{ row, $index }">
          <div v-if="row._deleted" class="operation-actions operation-line trash-line">
            <el-button
              v-if="schema?.grid?.trash?.restore"
              plain size="small" type="primary"
              :loading="isActionLoading('restore', null, row)"
              @click.stop="handleRestore(row)"
            >恢复</el-button>
            <el-button
              v-if="schema?.grid?.trash?.forceDelete"
              plain size="small" type="danger"
              :loading="isActionLoading('forceDelete', null, row)"
              @click.stop="handleForceDelete(row)"
            >彻底删除</el-button>
          </div>
          <div v-else class="operation-actions">
            <button
              v-if="rowActions.get(row)?.length"
              :id="`${menuId}-${$index}`"
              type="button"
              class="el-button el-button--small row-more"
              :class="{ 'is-mobile': isMobile }"
              :title="isMobile ? undefined : '更多操作'"
              aria-label="更多操作"
              aria-haspopup="menu"
              aria-expanded="false"
              @click="openRowMenu($event, row)"
              @keydown.down.prevent="openRowMenu($event, row)"
              @keydown.esc="rowMenu?.handleClose()"
            >
              <el-icon><MoreFilled /></el-icon>
            </button>
            <span v-else>—</span>
          </div>
        </template>
      </el-table-column>
    </el-table>

    <el-dropdown
      v-if="menuTarget"
      :id="menuTarget.button.id"
      :key="menuTarget.button.id"
      ref="rowMenu"
      virtual-triggering
      :virtual-ref="menuTarget.button"
      class="row-menu-anchor"
      popper-class="gf-action-menu"
      trigger="click"
      placement="bottom-end"
      :max-height="360"
      @visible-change="onRowMenuVisibility"
    >
      <template #dropdown>
        <el-dropdown-menu class="row-action-menu">
          <el-dropdown-item v-for="item in rowActions.get(menuTarget.row)" :key="item.name"
            :disabled="rowBusy(item, menuTarget.row)" @click="executeRow(item, menuTarget.row)">
            <span :class="{ 'row-danger': item.type === 'danger' }">{{ item.label }}</span>
            <el-icon v-if="rowBusy(item, menuTarget.row)" class="list-loading-icon"><Loading /></el-icon>
          </el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>

    <div v-if="gridFooter?.content && !loadError" class="grid-section grid-section--footer">
      <div v-if="gridFooter.html" class="grid-section-content" v-html="gridFooter.content" />
      <div v-else class="grid-section-content">{{ gridFooter.content }}</div>
    </div>

    <div v-if="!loadError" class="pagination" :class="{ 'pagination-mobile': isMobile }">
      <span v-if="isMobile" class="pagination-total">共 {{ pagination.total }} 条</span>
      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :page-sizes="schema?.grid?.pageSizes || [10, 20, 50, 100]"
        :total="pagination.total"
        :layout="isMobile ? 'prev, slot, next' : paginationLayout"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      >
        <span v-if="isMobile" aria-live="polite">
          {{ pagination.page }} / {{ Math.max(1, Math.ceil(pagination.total / pagination.pageSize)) }}
        </span>
      </el-pagination>
    </div>
  </el-card>
</template>

<script setup>
import { useRowActionCenter } from '../composables/useRowActionCenter'
import ActionToolbar from '@/platform/admin-action/components/ActionToolbar.vue'
import { computed, nextTick, onBeforeUnmount, onDeactivated, onMounted, ref, shallowRef, useId, watch } from 'vue'
import { ArrowDown, Calendar, Clock, Delete, Download, Edit, Filter, Grid, List, Loading, MoreFilled, Plus } from '@element-plus/icons-vue'
import AdminListLoading from './AdminListLoading.vue'
import AdminFieldDisplay from './AdminFieldDisplay.vue'
import AdminFilterInput from './AdminFilterInput.vue'
import {
  getEmptyFormValue,
  getSwitchActiveValue,
  getSwitchInactiveValue,
  normalizeFormFieldValue,
  normalizeSubmitValue
} from '../utils/admin-resource-utils'

const filterPanelId = useId()
const pageHeader = ref(null)
const toolbarWidth = ref(0)
watch(pageHeader, (element, _, onCleanup) => {
  if (!element || typeof ResizeObserver === 'undefined') return
  const observer = new ResizeObserver(([entry]) => { toolbarWidth.value = entry.contentRect.width })
  observer.observe(element)
  onCleanup(() => observer.disconnect())
})

const props = defineProps({
  isMobile: Boolean,
  schema: Object,
  searchVisible: Boolean,
  isSearchExpanded: Boolean,
  allGridColumns: {
    type: Array,
    default: () => []
  },
  visibleColumnFields: {
    type: Array,
    default: () => []
  },
  searchForm: {
    type: Object,
    default: () => ({})
  },
  filterFields: {
    type: Array,
    default: () => []
  },
  loadError: String,
  gridHeader: Object,
  gridFooter: Object,
  batchDeleteVisible: Boolean,
  selectedRows: {
    type: Array,
    default: () => []
  },
  loading: Boolean,
  initialLoading: Boolean,
  isActionLoading: {
    type: Function,
    default: () => false
  },
  tableData: {
    type: Array,
    default: () => []
  },
  defaultTableSort: Object,
  gridColumns: {
    type: Array,
    default: () => []
  },
  operationVisible: Boolean,
  operationFixed: {
    type: [String, Boolean],
    default: 'right'
  },
  pagination: {
    type: Object,
    required: true
  },
  paginationLayout: String,
  inlineEdit: {
    type: Object,
    required: true
  },
  toggleSearchForm: Function,
  handleExport: Function,
  handleExportSelectedRows: Function,
  handleCreate: Function,
  headerActions: {
    type: Array,
    default: () => []
  },
  batchActions: {
    type: Array,
    default: () => []
  },
  handleHeaderAction: Function,
  handleBatchAction: Function,
  resetColumnVisibility: Function,
  saveColumnVisibility: Function,
  getFilterComponent: Function,
  getFieldProps: Function,
  getRemoteMethod: Function,
  isSelectLoading: Function,
  isOptionField: Function,
  getFieldOptions: Function,
  handleSearch: Function,
  handleReset: Function,
  handleBatchDelete: Function,
  handleSelectionChange: Function,
  handleSortChange: Function,
  isInlineEditing: Function,
  startInlineEdit: Function,
  getFormComponent: Function,
  getFormFieldProps: Function,
  getInlineModel: Function,
  handleInlineValueChange: Function,
  submitInlineEdit: Function,
  cancelInlineEdit: Function,
  handleDetail: Function,
  handleEdit: Function,
  handleDelete: Function,
  handleRestore: Function,
  handleForceDelete: Function,
  getVisibleRowActions: Function,
  isBlankLinkAction: Function,
  handleRowAction: Function,
  buildExternalLinkUrl: Function,
  handleSizeChange: Function,
  handleCurrentChange: Function
})

const emit = defineEmits(['update:visibleColumnFields'])
// 日期、下拉等筛选控件首次展开时创建，收起后保留输入状态。
const filtersOpened = ref(props.isSearchExpanded)
watch(() => props.isSearchExpanded, expanded => {
  if (expanded) filtersOpened.value = true
})

const rowKey = row => JSON.stringify([row.id, !!row._deleted])
const rowClassName = ({ row }) => row._deleted ? 'is-deleted' : ''
const isRowSelectable = row => !row._deleted

const {
  busy: rowBusy, execute: executeRow, measureRef, rowActions, operationColumnWidth, deletedOnly, showTrash
} = useRowActionCenter(props)
// 所有行只挂载一个菜单，按钮位置和执行对象始终取自同一次点击。
const menuId = useId()
const rowMenu = ref(null)
const menuTarget = shallowRef(null)
async function openRowMenu(event, row) {
  const button = event.currentTarget
  if (menuTarget.value?.button === button) return
  clearRowMenu()
  const target = { button, row }
  menuTarget.value = target
  await nextTick()
  if (menuTarget.value === target) rowMenu.value?.handleOpen()
}
function clearRowMenu() {
  if (!menuTarget.value) return
  const { button } = menuTarget.value
  button.setAttribute('aria-expanded', 'false')
  button.removeAttribute('aria-controls')
  menuTarget.value = null
}
function onRowMenuVisibility(visible) {
  if (!visible) clearRowMenu()
}
watch(rowActions, actions => {
  if (menuTarget.value && !actions.get(menuTarget.value.row)?.length) clearRowMenu()
})
watch(() => props.tableData, clearRowMenu)
onDeactivated(clearRowMenu)

let inlineCell
const blurSave = shallowRef(null)
const invalidInlineNumber = ref(false)
const inlineDatePopperClass = `admin-resource-inline-date-${useId()}`
const inlineInputTypes = ['text', 'number', 'money', 'percent', 'password', 'email', 'url', 'mobile']
const inlinePopoverOptions = {
  modifiers: [{ name: 'preventOverflow', options: { padding: 12, tether: false } }]
}
const needsTextMeasure = !globalThis.CSS?.supports?.('field-sizing', 'content')
const vFocusInlineEditor = {
  async mounted(editor) {
    await nextTick()
    editor.querySelector('input:not([disabled]), textarea:not([disabled]), button:not([disabled])')
      ?.focus({ preventScroll: true })
  }
}

function openInlineEditor(event, row, column) {
  const interactive = event.target.closest('a, button')
  if (interactive && interactive !== event.currentTarget) return
  runInlineAction(row, column, event.currentTarget.closest('.inline-cell'))
}

function findInlineCell(rowId, field) {
  const rowSelector = CSS.escape(String(rowId))
  const fieldSelector = CSS.escape(field)
  return tableRef.value?.$el.querySelector(`[data-inline-row="${rowSelector}"][data-inline-field="${fieldSelector}"]`)
}

function runInlineAction(row, column, cell, switchValue) {
  const isSwitch = column.type === 'switch'
  if (isSwitch ? switchValue === originalInlineValue(row, column) : props.isInlineEditing(row, column)) return
  if (blurSave.value) {
    blurSave.value.next = { rowId: row.id, field: column.field, switchValue }
    return
  }
  if (props.inlineEdit.saving) return
  const onLeave = savesOnBlur(column) ? () => {
    if (!props.inlineEdit.error) finishInlineEditor(row, column)
  } : undefined
  props.startInlineEdit(row, column, onLeave)
  if (blurSave.value) {
    blurSave.value.next = { rowId: row.id, field: column.field, switchValue }
  } else if (props.isInlineEditing(row, column)) {
    invalidInlineNumber.value = false
    inlineCell = cell
    if (isSwitch) saveInlineSwitch(row, column, switchValue)
  }
}

function trackInlineNumber(event, column) {
  if (column.type === 'number' && event.target instanceof HTMLInputElement) {
    invalidInlineNumber.value = event.target.validity.badInput
  }
}

function isInlineDate(column) {
  return ['date', 'datetime', 'time'].includes(column.type)
}

function isInlineChoice(column) {
  return ['select', 'radio'].includes(column.type) && !column.props?.multiple
}

function usesInlinePicker(column) {
  return isInlineDate(column) || isInlineChoice(column)
}

function usesInlineInput(column) {
  return inlineInputTypes.includes(column.type || 'text') && !column.props?.copyable
}

function savesOnBlur(column) {
  return usesInlineInput(column) || isInlineDate(column)
}

function originalInlineValue(row, column) {
  const value = normalizeFormFieldValue(column, row[column.field] ?? getEmptyFormValue(column))
  if (isInlineChoice(column)) {
    const options = props.getFieldOptions(column, row, 'inline')
    return options.find(option => String(option.value) === String(value))?.value ?? value
  }
  if (column.type === 'number') {
    if (value === '') return null
    if (typeof value === 'string' && value.trim() && Number.isFinite(Number(value))) return Number(value)
  }
  return value
}

function inlineCellValue(row, column) {
  if (!props.isInlineEditing(row, column)) return originalInlineValue(row, column)
  const value = props.inlineEdit.value
  if (value === row[column.field]) return originalInlineValue(row, column)
  return column.type === 'number' && value === '' ? null : value
}

function checkboxSummary(row, column) {
  const options = props.getFieldOptions(column, row, 'inline')
  return originalInlineValue(row, column).map(value =>
    options.find(option => String(option.value) === String(value))?.label ?? value
  ).join('、')
}

function inlineTriggerLabel(row, column) {
  const value = originalInlineValue(row, column)
  const option = isInlineChoice(column)
    ? props.getFieldOptions(column, row, 'inline').find(item => item.value === value)
    : undefined
  const label = option?.label ?? value
  return `编辑${column.label}：${label == null || label === '' ? '未设置' : label}`
}

function getInlineEditorProps(row, column) {
  const fieldProps = props.getFormFieldProps(column)
  if (column.type === 'switch') {
    fieldProps.activeValue = getSwitchActiveValue(column)
    fieldProps.inactiveValue = getSwitchInactiveValue(column)
  }
  if (usesInlinePicker(column)) fieldProps.automaticDropdown = true
  if (isInlineChoice(column)) {
    fieldProps.options = props.getFieldOptions(column, row, 'inline')
    fieldProps.remoteMethod = props.getRemoteMethod(column, row, 'inline')
    fieldProps.loading = props.isSelectLoading(column, 'inline')
  }
  if (usesInlineInput(column)) {
    fieldProps.clearable = false
    fieldProps.enterkeyhint = 'done'
    if (column.type === 'number') fieldProps.controls = false
  }
  return {
    ...fieldProps,
    disabled: fieldProps.disabled || (props.inlineEdit.saving && (column.type !== 'switch' || !blurSave.value))
  }
}

function hasInlineChanges(row, column) {
  const original = originalInlineValue(row, column)
  return JSON.stringify(normalizeSubmitValue(column, original)) !==
    JSON.stringify(normalizeSubmitValue(column, inlineCellValue(row, column)))
}

async function restoreInlineFocus(cell, previousControl) {
  await nextTick()
  if (cell === inlineCell && document.activeElement === document.body) {
    const target = props.inlineEdit.rowId == null
      ? cell?.querySelector('[data-inline-trigger], .inline-cell-edit-button')
      : previousControl
    target?.focus({ preventScroll: true })
  }
}

function closeInlineEditor(event) {
  if (props.inlineEdit.saving || event.defaultPrevented) return
  event.stopPropagation()
  props.cancelInlineEdit()
  restoreInlineFocus(inlineCell)
}

function handleInlineEscape(event, column) {
  if (!savesOnBlur(column)) return
  closeInlineEditor(event)
  event.preventDefault()
}

function handleDatePopupEscape(event) {
  if (event.key !== 'Escape' || event.defaultPrevented || props.inlineEdit.saving || !props.inlineEdit.rowId) return
  const popup = event.target instanceof Element && event.target.closest('.admin-resource-inline-picker')
  if (!popup || !popup.classList.contains(inlineDatePopperClass)) return
  closeInlineEditor(event)
  event.preventDefault()
}

// 日期面板挂载在单元格外，须在组件自己的键盘处理前取消编辑。
onMounted(() => document.addEventListener('keydown', handleDatePopupEscape, true))
onBeforeUnmount(() => document.removeEventListener('keydown', handleDatePopupEscape, true))

async function finishInlineEditor(row, column) {
  if (!props.isInlineEditing(row, column) || props.inlineEdit.saving || invalidInlineNumber.value) return
  if (!hasInlineChanges(row, column)) {
    props.cancelInlineEdit()
    return
  }
  const schema = props.schema
  const request = { next: null }
  blurSave.value = request
  const saved = await props.submitInlineEdit(row, column)
  await nextTick()
  blurSave.value = null
  if (!saved || !request.next || props.schema !== schema) return
  // 刷新可能替换行对象及乐观锁值，下一格从当前列表重新定位。
  const { rowId, field, switchValue } = request.next
  const nextRow = props.tableData.find(item => item.id === rowId)
  const nextColumn = props.gridColumns.find(item => item.field === field && item.editable)
  const nextCell = findInlineCell(rowId, field)
  if (nextRow && nextColumn && nextCell) runInlineAction(nextRow, nextColumn, nextCell, switchValue)
}

async function saveInlineEditor(row, column) {
  if (invalidInlineNumber.value || !hasInlineChanges(row, column)) return
  const cell = inlineCell
  const control = document.activeElement
  await props.submitInlineEdit(row, column)
  restoreInlineFocus(cell, control)
}

async function changeInlineControl(row, column, value) {
  const cell = inlineCell
  const control = document.activeElement
  const immediate = isInlineChoice(column)
  if (immediate && (value ?? '') === (originalInlineValue(row, column) ?? '')) return
  await props.handleInlineValueChange(row, column, value, immediate)
  if (immediate) restoreInlineFocus(cell, control)
}

function toggleInlineSwitch(row, column, value) {
  runInlineAction(row, column, findInlineCell(row.id, column.field), value)
}

async function saveInlineSwitch(row, column, value) {
  const schema = props.schema
  const control = inlineCell?.querySelector('input[role="switch"]')
  const hadFocus = control && control === document.activeElement
  await props.handleInlineValueChange(row, column, value, true)
  await nextTick()
  if (hadFocus && props.schema === schema && document.activeElement === document.body) {
    findInlineCell(row.id, column.field)?.querySelector('input[role="switch"]')?.focus({ preventScroll: true })
  }
}

function handlePickerVisibility(row, column, visible) {
  if (isInlineChoice(column) && !visible && props.isInlineEditing(row, column) &&
    !props.inlineEdit.saving && !props.inlineEdit.error) {
    props.cancelInlineEdit()
    restoreInlineFocus(inlineCell)
  }
}

async function handleInlineBlur(event, row, column) {
  if (!savesOnBlur(column) || props.inlineEdit.saving || props.inlineEdit.error) return
  if (event.relatedTarget instanceof Element && event.relatedTarget.closest('.admin-resource-inline-picker')) return
  // 等日期选择器处理手动输入，再读取最终值。
  await nextTick()
  finishInlineEditor(row, column)
}

function handleInlineEnter(event, row, column) {
  if (event.isComposing || event.keyCode === 229 || !inlineInputTypes.includes(column.type || 'text')) return
  saveInlineEditor(row, column)
}

// 列显隐是列表工具栏唯一的双向状态，单独收口，避免主组件关心控件细节。
const columnFieldsModel = computed({
  get: () => props.visibleColumnFields,
  set: value => emit('update:visibleColumnFields', value)
})

const WIDE_GRID_COLUMN_THRESHOLD = 8
const SELECTION_COLUMN_WIDTH = 40
const isWideGrid = computed(() => props.gridColumns.length >= WIDE_GRID_COLUMN_THRESHOLD)
const exportSelectedRowsVisible = computed(() => Boolean(props.schema?.export?.enabled && props.schema?.export?.selectedRows))
const selectionActionsVisible = computed(() => Boolean(exportSelectedRowsVisible.value || props.batchDeleteVisible || props.batchActions.length))
const selectionColumnVisible = computed(() => Boolean(exportSelectedRowsVisible.value || props.schema?.actions?.batchDelete || props.batchActions.length))
const batchMenuAvailable = computed(() => !props.loadError && !deletedOnly.value && selectionColumnVisible.value && selectionActionsVisible.value)
const selectionColumnFixed = computed(() => (isWideGrid.value ? false : 'left'))
const effectiveOperationFixed = computed(() => props.operationFixed)
// 只把无需格式化的标量直接输出，带选项、截断或自定义展示的列仍走 AdminFieldDisplay。
const textTypes = new Set(['text', 'textarea', 'number', 'date', 'datetime', 'time'])
const plainTextFields = computed(() => new Set(props.gridColumns
  .filter(column => {
    const { html, dot, copyable, limit } = column.props || {}
    return textTypes.has(column.type || 'text') && !column.options?.length &&
      !html && !dot && !copyable && !(Number(limit) > 0)
  })
  .map(column => column.field)))
// 普通标签按列索引选项，带 HTML 或截断提示的列交给完整的字段组件。
const tagOptions = computed(() => {
  const fields = new Map()
  for (const column of props.gridColumns) {
    if (column.type !== 'tag' || !column.options?.length || column.props?.html || Number(column.props?.limit) > 0) continue
    const options = new Map()
    for (const option of column.options || []) {
      const key = String(option.value)
      if (!options.has(key)) options.set(key, option)
    }
    fields.set(column.field, options)
  }
  return fields
})
function tagOption(column, value) {
  return tagOptions.value.get(column.field).get(String(value === undefined ? '' : value))
}
const visibleGridColumns = computed(() => (
  isWideGrid.value
    ? props.gridColumns.map(column => ({ ...column, fixed: false }))
    : props.gridColumns
))
const tableRef = ref(null)
</script>

<style scoped lang="less">
@primary: #1677ff;
@primary-light: #e6f4ff;
@bg-card: #ffffff;
@border: #d9d9d9;
@border-light: #f0f0f0;
@text-title: rgba(0, 0, 0, .88);
@text-body: rgba(0, 0, 0, .72);
@text-label: rgba(0, 0, 0, .55);
@shadow-sm: 0 1px 2px rgba(0, 0, 0, .03);
@radius: 8px;
@radius-sm: 6px;
@radius-xs: 4px;

:deep(.el-card) {
  border: 1px solid @border-light;
  border-radius: @radius;
  box-shadow: @shadow-sm;
}

:deep(.el-card__body) {
  padding: 16px 20px;
}

.page-header {
  display: flex;
  min-height: 32px;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  gap: 12px;
}

.page-header-right { flex-wrap: wrap; max-width: 100%; margin-left: auto; }
.page-header-left:not(.has-batch-actions):empty { display: none; }
.page-header-left:has(.quick-search) { flex: 1 1 200px; min-width: 0; }
/* Keep the header wrap point stable when the selection menu appears. */
.page-header-left.has-batch-actions { flex: 1 1 240px; min-width: 0; }
.page-header-left.has-batch-actions:has(.quick-search) { flex-basis: 340px; }
.quick-search { max-width: 280px; min-width: 0; }
.batch-danger { display: inline-flex; align-items: center; color: var(--el-color-danger); }
.filter-scopes { margin-bottom: 16px; display: flex; flex-wrap: wrap; gap: 6px; }
.filter-help { width: 100%; color: @text-label; font-size: 12px; line-height: 1.5; }

.page-header-left,
.page-header-right {
  display: flex;
  align-items: center;
  gap: 6px;

  :deep(.el-button + .el-button) {
    margin-left: 0;
  }

  :deep(.el-button) {
    border-radius: @radius-sm;
  }

  :deep(.el-button--primary) {
    background: @primary;
    border-color: @primary;
    box-shadow: 0 2px 0 rgba(5, 145, 255, .1);

    &:hover {
      background: #4096ff;
      border-color: #4096ff;
    }
  }
}

.search-bar {
  margin-bottom: 16px;
  padding: 18px 20px;
  background: #fafafa;
  border: 1px solid @border-light;
  border-radius: @radius;
}

.grid-section {
  margin-bottom: 12px;
  padding: 10px 12px;
  color: @text-body;
  font-size: 13px;
  line-height: 1.6;
  background: #fff;
  border: 1px solid @border-light;
  border-radius: @radius-sm;
}

.grid-section--footer {
  margin-top: 12px;
  margin-bottom: 0;
}

.grid-section-content {
  min-width: 0;
  overflow-wrap: anywhere;
}

.search-form {
  display: grid;
  grid-template-columns: repeat(var(--filter-columns, 3), minmax(0, 1fr));
  gap: 12px 16px;

  :deep(.el-form-item) {
    display: flex;
    align-items: center;
    margin-bottom: 0;
    min-width: 0;
  }

  :deep(.el-form-item__label) {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    flex: none;
    min-height: 32px;
    height: auto;
    color: @text-label;
    font-weight: 500;
    line-height: 1.2;
    white-space: normal;
    word-break: break-word;
  }

  :deep(.el-form-item__content) {
    align-items: center;
    flex: 1;
    min-width: 0;
    flex-wrap: wrap;
  }

  :deep(.el-input-number) {
    width: 100%;
    min-width: 0;
  }

  :deep(.el-input__wrapper),
  :deep(.el-select__wrapper),
  :deep(.el-date-editor.el-input__wrapper),
  :deep(.el-cascader .el-input__wrapper) {
    border-radius: @radius-sm;
    box-shadow: 0 0 0 1px @border inset;
    transition: box-shadow .2s;

    &:hover,
    &.is-focus,
    &.is-focused {
      box-shadow: 0 0 0 1px @primary inset;
    }
  }

  :deep(.el-button) {
    border-radius: @radius-sm;
  }
}

@media (max-width: 1180px) {
  .search-form {
    grid-template-columns: repeat(min(var(--filter-columns, 3), 2), minmax(0, 1fr));
  }
}

@media (max-width: 720px) {
  .search-form {
    grid-template-columns: 1fr;
  }
}

:deep(.el-select),
:deep(.el-date-editor) {
  width: 100%;
}

:deep(.el-table) {
  color: @text-body;
  font-size: 13px;
  border-radius: @radius;
  overflow: hidden;
}

.list-loading-icon {
  font-size: 14px;
  animation: list-loading-spin 900ms linear infinite;
}

@keyframes list-loading-spin {
  to { transform: rotate(360deg); }
}

.admin-resource-table--refreshing :deep(.el-loading-mask:not(.el-loading-fade-leave-active)) {
  // 短请求期间仍拦截旧行的点击，等候稍久才显示遮罩。
  animation: admin-resource-refresh-mask 120ms ease-out 180ms both;
}

.admin-resource-table :deep(.el-loading-fade-leave-active) {
  opacity: 0;
  transition: none;
  pointer-events: none;
}

@keyframes admin-resource-refresh-mask {
  from { opacity: 0; }
  to { opacity: 1; }
}

@media (prefers-reduced-motion: reduce) {
  .list-loading-icon {
    animation: none;
  }

  .admin-resource-table--refreshing :deep(.el-loading-mask) {
    animation-duration: 0ms;
  }
}

:deep(.el-table th.el-table__cell) {
  background: #fafafa;
  color: @text-label;
  font-size: 12px;
  font-weight: 600;
}

:deep(.el-table .el-table__cell) {
  border-color: @border-light;
}

:deep(.el-table .el-table__cell .cell) {
  overflow: visible;
  white-space: normal;
  overflow-wrap: anywhere;
  word-break: break-word;
  line-height: 1.55;
}

.admin-resource-table :deep(.admin-resource-auto-width .cell) {
  white-space: nowrap;
  overflow-wrap: normal;
  word-break: normal;
}

// 用同一条圆角边框包住表头和表体，避免分段描边在圆角处断开。
.admin-resource-table {
  box-sizing: border-box;
  border: 1px solid var(--admin-border, var(--el-table-border-color));

  // 首行插入新记录会翻转整页斑马纹，避免每个单元格都启动背景色动画。
  :deep(.el-table__body .el-table__row),
  :deep(.el-table__body td.el-table__cell) {
    transition: none;
  }

  &::before,
  :deep(> .el-table__inner-wrapper::before) {
    display: none;
  }

  // 横向滚动条是绝对定位的，仅在溢出时为它留出独立区域。
  &.el-table--scrollable-x {
    --scroll-thumb-height: 6px;
    --scroll-track-gap: 4px;
  }

  &.el-table--scrollable-x :deep(.el-table__body-wrapper .el-scrollbar__view) {
    padding-bottom: calc(var(--scroll-thumb-height) + 2 * var(--scroll-track-gap));
    background: var(--el-fill-color-lighter);
  }

  &.el-table--scrollable-x :deep(.el-table__body-wrapper .el-scrollbar__bar.is-horizontal) {
    height: var(--scroll-thumb-height);
    bottom: var(--scroll-track-gap);
  }

  &:not(.el-table--scrollable-x) :deep(.el-table__body > tbody > tr:last-child > td.el-table__cell) {
    border-bottom: 0 !important;
  }
}

.inline-cell {
  width: 100%;
}

.inline-column-label .el-icon {
  margin-inline-start: 3px;
  color: #697587;
  vertical-align: -2px;
}

.inline-cell-trigger {
  display: inline-flex;
  align-items: center;
  border: 0;
  border-radius: @radius-xs;
  background: transparent;
  color: inherit;
  font: inherit;
  cursor: pointer;

  &:focus-visible {
    outline: 2px solid @primary;
    outline-offset: -2px;
  }

  &:disabled {
    cursor: default;
  }
}

.inline-cell-trigger {
  min-height: 26px;
  max-width: calc(100% + 8px);
  padding: 1px 4px;
  margin: 0 -4px;
  text-align: start;

  &:not(:disabled):hover,
  &:focus-visible {
    background: @primary-light;
    color: #0958d9;
  }
}

.inline-cell-trigger--date .inline-cell-value {
  overflow-wrap: normal;
  word-break: normal;
}

.inline-cell-trigger--text .inline-cell-value {
  text-decoration: underline dotted #8593a6;
  text-underline-offset: 3px;
}

/* Preserve the original text's intrinsic width in auto-layout tables. */
.inline-cell:has(.inline-cell-control--text) {
  position: relative;
}

.inline-cell-trigger--hidden {
  visibility: hidden;
}

.inline-cell-control--text {
  position: absolute;
  inset-inline-start: 0;
  top: 50%;
  transform: translateY(-50%);
  width: fit-content;
  max-width: 100%;
}

.inline-cell-control {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: 3px;
  min-height: 26px;

  &[data-sizing-text] {
    &::before,
    .inline-cell-input {
      grid-area: 1 / 1;
    }

    &::before {
      content: attr(data-sizing-text);
      visibility: hidden;
      white-space: pre;
      padding-inline: 1em;
    }

    .inline-cell-input.el-input {
      width: 0;
      min-width: 100%;
    }
  }

  :deep(.el-input),
  :deep(.el-input-number),
  :deep(.el-select),
  :deep(.el-date-editor) {
    width: 100%;
    min-width: 0;
  }

  .inline-cell-input :deep(.el-input__wrapper) {
    min-width: 0;
    padding-inline: 4px;
  }

  .inline-cell-input :deep(.el-input__inner) {
    text-align: start;
  }

  @supports (field-sizing: content) {
    .inline-cell-input.el-input :deep(.el-input__inner) {
      field-sizing: content;
      width: auto;
      min-width: 0;
      padding-inline-end: 1em;
    }
  }

  &.has-error :deep(.el-input__wrapper),
  &.has-error :deep(.el-select__wrapper) {
    box-shadow: inset 0 0 0 1px #b42318;
  }
}

.inline-cell-spinner {
  grid-column: 2;
  grid-row: 1;
  justify-content: center;
  width: 22px;
  height: 24px;
  padding: 0;
  color: #0958d9;
}

.inline-cell-error {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}

.inline-cell-inner {
  display: flex;
  align-items: center;
  margin: 0 -4px;
  padding: 0 4px;
  gap: 4px;
  border-radius: @radius-sm;

  &:hover,
  &:focus-within,
  &.is-editing {
    background: @primary-light;

    .inline-cell-edit-button {
      color: @primary;
    }
  }

  &.is-editing {
    box-shadow: inset 0 0 0 1px #91caff;
  }
}

.inline-cell-value {
  flex: 1;
  min-width: 0;
  cursor: pointer;
}

.inline-cell-empty {
  color: @text-label;
}

.inline-cell-edit-button {
  display: grid;
  place-items: center;
  flex: none;
  width: 24px;
  height: 26px;
  padding: 0;
  border: 0;
  border-radius: @radius-xs;
  background: transparent;
  color: #727b89;
  font-size: 13px;
  cursor: pointer;

  &:hover {
    background: #d6eaff;
  }

  &:focus-visible {
    outline: 2px solid @primary;
    outline-offset: -2px;
  }

  &:disabled {
    cursor: default;
  }
}

@media (pointer: coarse) {
  .inline-cell-trigger {
    min-height: 40px;
  }

  .inline-cell-edit-button {
    width: 40px;
    height: 40px;
  }
}

.admin-resource-list-card {
  --action-gap: 6px;
  --action-padding: 12px;
}

.operation-measure {
  position: absolute;
  width: 0;
  height: 0;
  overflow: hidden;
  visibility: hidden;

  .operation-actions {
    width: max-content;
    flex-wrap: nowrap;
    padding-inline: var(--action-padding);
  }

  .operation-line { width: max-content; }
}

.row-menu-anchor {
  position: absolute;
}

.operation-actions {
  justify-content: center;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--action-gap);
  width: 100%;

  :deep(.el-button) {
    flex: 0 1 auto;
    margin-left: 0;
    max-width: 100%;
    min-width: 0;
    height: auto;
    min-height: 26px;
    padding: 4px 7px;
    line-height: 16px;
    white-space: normal;
    overflow-wrap: anywhere;

    @media (max-width: 767px) { min-height: 40px; }

    &.row-more {
      width: 32px;
      height: 32px;
      min-height: 0;
      padding: 0;
      border: 0;
      border-radius: 8px;
      background: transparent;
      font-size: 18px;

      &.is-mobile {
        width: 40px;
        height: 40px;
        font-size: 20px;
      }

      &:hover, &:focus-visible, &:active, &[aria-expanded="true"] {
        color: var(--el-color-primary);
        background: var(--el-color-primary-light-9);
      }
    }

    > span { display: block; min-width: 0; }
  }
}

.operation-line {
  display: flex;
  align-items: center;
  gap: var(--action-gap);
  width: 100%;
  min-width: 0;

  :deep(.el-button > span) {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.trash-line :deep(.el-button) {
  flex: none;
  box-sizing: border-box;
  width: calc(4em + 12px);
  height: 26px;
  padding: 0 5px;
  font-size: 12px;
  border-radius: 4px;
  white-space: nowrap;

  @media (max-width: 767px) {
    font-size: 13px;
    height: 40px;
  }
}

.admin-resource-table :deep(.el-table__body tr.is-deleted > td.el-table__cell) {
  background-color: #fef2f2;
}

.admin-resource-table :deep(tr.is-deleted) {
  --admin-hover-bg: #fee2e2;
}

.admin-resource-table :deep(.el-table__body tr.is-deleted.hover-row > td.el-table__cell) {
  background-color: var(--admin-hover-bg);
}

.trash-line {
  flex-wrap: nowrap;
  justify-content: flex-start;

  :deep(.el-button) {
    position: relative;

    &.is-loading {
      .el-icon { position: absolute; }
      > span { margin-left: 0; visibility: hidden; }
    }
  }
}

:deep(.admin-resource-operation-cell .cell) {
  padding-inline: var(--action-padding);
  overflow: visible;
  white-space: normal;
}

.pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
  padding: 14px 0 0;

  &.pagination-mobile {
    align-items: center;
    justify-content: space-between;
    margin-top: 12px;
    padding-top: 0;
    font-size: 13px;
    color: @text-label;

    :deep(.el-pagination) {
      flex-wrap: nowrap;
      white-space: nowrap;
    }
  }

  :deep(.el-pagination.is-background .el-pager li:not(.is-disabled).is-active) {
    background-color: @primary-light;
    border-color: #91caff;
    color: #0958d9;
    font-weight: 500;
  }

  :deep(.el-pagination.is-background .btn-prev),
  :deep(.el-pagination.is-background .btn-next),
  :deep(.el-pagination.is-background .el-pager li) {
    background-color: #fff;
    border: 1px solid @border-light;
    border-radius: @radius-xs;
  }

  :deep(.el-pagination__sizes) {
    .el-select {
      width: 110px;
    }

    .el-input,
    .el-select__wrapper {
      width: 110px;
    }

    .el-input__wrapper {
      padding-right: 8px;
    }

    .el-select__selected-item,
    .el-select-selected-item {
      min-width: 0;
      font-size: 13px;
    }
  }
}
@media (max-width: 767px) {
  .page-header {
    gap: 8px;
    margin-bottom: 12px;
  }

  .batch-trigger {
    padding-inline: 10px;
  }

  .filter-btn {
    width: 40px;
    padding: 0;
    font-size: 16px;
  }

  .page-header-right {
    gap: 8px;
    justify-content: flex-end;
  }

  .search-form :deep(.el-form-item:last-child .el-form-item__content) {
    justify-content: flex-end;
  }

  .admin-resource-list-card :deep(.el-table) {
    font-size: 14px;
  }

  .admin-resource-list-card :deep(.el-table th.el-table__cell) {
    font-size: 13px;
  }

  .pagination-mobile :deep(.el-pagination) {
    gap: 8px;
    font-variant-numeric: tabular-nums;
  }
}
</style>

<style lang="less">
.row-action-menu {
  min-width: 180px;
  max-width: min(240px, 90vw);

  .el-dropdown-menu__item {
    min-height: 36px;
    white-space: normal;
    overflow-wrap: anywhere;
  }

  .row-danger { color: var(--el-color-danger); }
}

.el-table__row:has(.row-more[aria-expanded="true"]) > td.el-table__cell {
  background: var(--el-color-primary-light-9);
}

.admin-resource-column-popover {
  border-radius: 8px;

  .column-settings {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .column-settings-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 13px;
    color: rgba(0, 0, 0, .88);
  }

  .column-settings-list {
    display: flex;
    flex-direction: column;
    align-items: stretch;
    gap: 6px;
    max-height: 280px;
    overflow: auto;
  }

  .column-settings-item {
    display: flex;
    width: 100%;
    height: 26px;
    margin-right: 0;
  }

  .el-checkbox-group {
    display: flex;
    flex-direction: column;
  }

  .el-checkbox {
    display: flex;
    width: 100%;
    margin-right: 0;
  }
}

.el-popover.admin-resource-inline-popover {
  box-sizing: border-box;
  min-width: 0;
  max-width: calc(100vw - 24px);
  padding: 14px;
  border-color: #e4e8ef;
  border-radius: 10px;
  box-shadow: 0 8px 24px rgba(20, 36, 64, .14), 0 2px 6px rgba(20, 36, 64, .06);

  .inline-popover-editor {
    display: flex;
    flex-direction: column;
    gap: 10px;
    text-align: start;
  }

  .inline-popover-label {
    font-size: 13px;
    font-weight: 600;
    color: rgba(0, 0, 0, .88);
  }

  .inline-cell-editor {
    width: 100%;
  }

  .inline-popover-options {
    display: flex;
    flex-wrap: wrap;
    gap: 2px 12px;
    max-height: 176px;
    overflow: auto;
    padding: 2px;

    .el-checkbox {
      min-height: 30px;
      height: auto;
      margin-right: 0;
      white-space: normal;
    }
  }

  .inline-popover-error {
    margin: 0;
    font-size: 12px;
    line-height: 1.5;
    color: #b42318;
    overflow-wrap: anywhere;
  }

  .inline-cell-actions {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 6px;
    padding-top: 10px;
    border-top: 1px solid #ebeef5;

    .el-button + .el-button {
      margin-left: 0;
    }
  }

  .el-select,
  .el-date-editor,
  .el-input-number {
    width: 100%;
  }

  .el-button {
    min-height: 28px;
    border-radius: 6px;
  }

  .el-button--primary {
    --el-button-bg-color: #1677ff;
    --el-button-border-color: #1677ff;
    --el-button-hover-bg-color: #0958d9;
    --el-button-hover-border-color: #0958d9;
  }
}

.admin-resource-list-card {
  .el-table {
    .el-tag,
    .el-tag *,
    .el-tag.el-zoom-in-center-enter-active,
    .el-tag.el-zoom-in-center-leave-active,
    .el-tag.el-zoom-in-center-enter-from,
    .el-tag.el-zoom-in-center-leave-active {
      animation: none !important;
      transition: none !important;
    }

    .el-tag.el-zoom-in-center-enter-from,
    .el-tag.el-zoom-in-center-leave-active {
      opacity: 1 !important;
      transform: none !important;
    }
  }
}
</style>
