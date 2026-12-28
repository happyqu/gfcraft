<template>
  <div class="admin-table-input">
    <div v-if="columns.length" class="admin-table-input__header">
      <div v-for="col in columns" :key="col.name" class="admin-table-input__cell">
        {{ col.label }}
      </div>
      <div class="admin-table-input__cell admin-table-input__action" />
    </div>
    <div v-for="(row, rowIndex) in rows" :key="rowIndex" class="admin-table-input__row">
      <div v-for="col in columns" :key="col.name" class="admin-table-input__cell">
        <!-- text -->
        <el-input
          v-if="col.type === 'text'"
          :model-value="row[col.name]"
          :disabled="disabled"
          @update:model-value="updateCell(rowIndex, col.name, $event)"
        />
        <!-- textarea -->
        <el-input
          v-else-if="col.type === 'textarea'"
          :model-value="row[col.name]"
          type="textarea"
          :rows="1"
          :disabled="disabled"
          @update:model-value="updateCell(rowIndex, col.name, $event)"
        />
        <!-- number -->
        <el-input-number
          v-else-if="col.type === 'number'"
          :model-value="row[col.name]"
          :disabled="disabled"
          controls-position="right"
          @update:model-value="updateCell(rowIndex, col.name, $event)"
        />
        <!-- select -->
        <el-select
          v-else-if="col.type === 'select'"
          :model-value="row[col.name]"
          :disabled="disabled"
          :filterable="isSearchableColumn(col)"
          :remote="isRemoteColumn(col)"
          :remote-method="getRemoteMethod(col)"
          :loading="isColumnLoading(col)"
          @update:model-value="updateCell(rowIndex, col.name, $event)"
        >
          <el-option
            v-for="opt in getColumnOptions(col)"
            :key="opt.value"
            :label="opt.label"
            :value="opt.value"
          />
        </el-select>
        <!-- radio -->
        <el-radio-group
          v-else-if="col.type === 'radio'"
          :model-value="row[col.name]"
          :disabled="disabled"
          @update:model-value="updateCell(rowIndex, col.name, $event)"
        >
          <el-radio
            v-for="opt in (col.options || [])"
            :key="opt.value"
            :value="opt.value"
          >{{ opt.label }}</el-radio>
        </el-radio-group>
        <!-- checkbox -->
        <el-checkbox-group
          v-else-if="col.type === 'checkbox'"
          :model-value="row[col.name] || []"
          :disabled="disabled"
          @update:model-value="updateCell(rowIndex, col.name, $event)"
        >
          <el-checkbox
            v-for="opt in (col.options || [])"
            :key="opt.value"
            :label="opt.label"
            :value="opt.value"
          />
        </el-checkbox-group>
        <!-- switch -->
        <el-switch
          v-else-if="col.type === 'switch'"
          :model-value="row[col.name]"
          :active-value="col.props?.activeValue ?? 1"
          :inactive-value="col.props?.inactiveValue ?? 0"
          :disabled="disabled"
          @update:model-value="updateCell(rowIndex, col.name, $event)"
        />
        <!-- date -->
        <el-date-picker
          v-else-if="col.type === 'date'"
          :model-value="row[col.name]"
          type="date"
          :value-format="col.props?.valueFormat || 'YYYY-MM-DD'"
          :disabled="disabled"
          @update:model-value="updateCell(rowIndex, col.name, $event)"
        />
        <!-- datetime -->
        <el-date-picker
          v-else-if="col.type === 'datetime'"
          :model-value="row[col.name]"
          type="datetime"
          :value-format="col.props?.valueFormat || 'YYYY-MM-DD HH:mm:ss'"
          :disabled="disabled"
          @update:model-value="updateCell(rowIndex, col.name, $event)"
        />
        <el-time-picker
          v-else-if="col.type === 'time'"
          :model-value="row[col.name]"
          v-bind="getTimePickerProps(col)"
          :disabled="disabled"
          @update:model-value="updateCell(rowIndex, col.name, $event)"
        />
        <!-- month -->
        <el-date-picker
          v-else-if="col.type === 'month'"
          :model-value="row[col.name]"
          type="month"
          :format="col.props?.valueFormat || 'YYYY-MM'"
          :value-format="col.props?.valueFormat || 'YYYY-MM'"
          :disabled="disabled"
          @update:model-value="updateCell(rowIndex, col.name, $event)"
        />
        <!-- color -->
        <el-color-picker
          v-else-if="col.type === 'color'"
          :model-value="row[col.name]"
          :disabled="disabled"
          @update:model-value="updateCell(rowIndex, col.name, $event)"
        />
        <!-- image -->
        <template v-else-if="col.type === 'image'">
          <div class="admin-table-input__image">
            <el-image
              v-if="row[col.name]"
              :src="row[col.name]"
              fit="cover"
              class="admin-table-input__image-thumb"
              :preview-src-list="[row[col.name]]"
              preview-teleported
            />
            <div v-else class="admin-table-input__image-placeholder">
              <el-icon><Plus /></el-icon>
            </div>
            <el-button
              v-if="!disabled"
              class="admin-table-input__image-btn"
              size="small"
              link
              type="primary"
              @click="openImageEditor(rowIndex, col)"
            >{{ row[col.name] ? '更换' : '上传' }}</el-button>
          </div>
        </template>
        <!-- fallback -->
        <el-input
          v-else
          :model-value="row[col.name]"
          :disabled="disabled"
          @update:model-value="updateCell(rowIndex, col.name, $event)"
        />
      </div>
      <div class="admin-table-input__cell admin-table-input__action">
        <el-button :disabled="disabled || rows.length <= min" link type="danger" @click="removeRow(rowIndex)">
          <el-icon><Delete /></el-icon>
        </el-button>
      </div>
    </div>
    <el-button :disabled="disabled || (max > 0 && rows.length >= max)" link type="primary" @click="addRow">
      <el-icon><Plus /></el-icon> 添加行
    </el-button>

    <!-- image editor dialog -->
    <el-dialog
      v-model="imageDialogVisible"
      title="上传图片"
      width="400px"
      append-to-body
      @closed="handleImageDialogClosed"
    >
      <AdminImageInput
        v-if="imageDialogVisible"
        v-model="imageDialogValue"
        :action="uploadAction"
        lazy
        :cropper="imageDialogCropper || {}"
        :removable="imageDialogRemovable || false"
      />
    </el-dialog>
  </div>
</template>

<script setup>
import { reactive, ref, watch } from 'vue'
import { Delete, Plus } from '@element-plus/icons-vue'
import { getAdminxOptions } from '@/platform/adminx/api/adminx'
import AdminImageInput from './AdminImageInput.vue'
import { getTimePickerProps } from '../utils/admin-resource-utils'

defineOptions({ name: 'AdminTableInput' })

const props = defineProps({
  uploadAction: { type: String, default: '' },
  modelValue: {
    type: Array,
    default: () => []
  },
  columns: {
    type: Array,
    default: () => []
  },
  min: {
    type: Number,
    default: 0
  },
  max: {
    type: Number,
    default: 0
  },
  disabled: {
    type: Boolean,
    default: false
  },
  fieldName: {
    type: String,
    default: ''
  },
  optionBaseUrl: {
    type: String,
    default: ''
  },
  parentModel: {
    type: Object,
    default: () => ({})
  }
})

const emit = defineEmits(['update:modelValue'])

const rows = ref([])
const columnOptions = reactive({})
const columnLoading = reactive({})
const columnSearchTimers = {}

watch(
  () => props.modelValue,
  value => {
    const arr = Array.isArray(value) ? value : []
    rows.value = arr.map(row => ({ ...buildEmptyRow(), ...row }))
  },
  { immediate: true }
)

watch(
  () => [props.columns, props.optionBaseUrl, props.fieldName],
  () => {
    props.columns.filter(isTableOptionColumn).forEach(col => loadColumnOptions(col))
  },
  { immediate: true, deep: true }
)

function buildEmptyRow() {
  const row = {}
  props.columns.forEach(col => {
    row[col.name] = getColumnDefault(col)
  })
  return row
}

function getColumnDefault(col) {
  switch (col.type) {
    case 'switch': return col.props?.inactiveValue ?? 0
    case 'number': return null
    case 'checkbox': return []
    default: return ''
  }
}

function addRow() {
  rows.value.push(buildEmptyRow())
  syncOutput()
}

function removeRow(index) {
  rows.value.splice(index, 1)
  syncOutput()
}

function updateCell(rowIndex, colName, value) {
  rows.value[rowIndex] = { ...rows.value[rowIndex], [colName]: value }
  syncOutput()
}

function getColumnOptions(col) {
  if (hasParentOptions(col)) {
    return getParentColumnOptions(col)
  }
  if (isTableOptionColumn(col)) {
    return columnOptions[col.name] || []
  }
  return col.options || []
}

function isSearchableColumn(col) {
  return Boolean(col.props?.searchable || col.props?.remote || isTableOptionColumn(col))
}

function isRemoteColumn(col) {
  return Boolean(col.props?.remote || (col.props?.searchable && isTableOptionColumn(col)))
}

function isColumnLoading(col) {
  return Boolean(columnLoading[col.name])
}

function getRemoteMethod(col) {
  if (!isRemoteColumn(col)) {
    return undefined
  }
  return (keyword) => {
    window.clearTimeout(columnSearchTimers[col.name])
    columnSearchTimers[col.name] = window.setTimeout(() => {
      loadColumnOptions(col, keyword)
    }, 300)
  }
}

async function loadColumnOptions(col, keyword = '') {
  if (!isTableOptionColumn(col) || !props.optionBaseUrl || !props.fieldName) {
    return
  }
  columnLoading[col.name] = true
  try {
    const params = {}
    if (keyword) {
      params.keyword = keyword
    }
    if (col.props?.limit) {
      params.limit = col.props.limit
    }
    const response = await getAdminxOptions(props.optionBaseUrl, `${props.fieldName}.${col.name}`, { ...params, _adminxOptionScope: 'form' })
    columnOptions[col.name] = response.options || []
  } catch (error) {
    console.error('加载表格列选项失败:', error)
    columnOptions[col.name] = []
  } finally {
    columnLoading[col.name] = false
  }
}

function isTableOptionColumn(col) {
  return col.props?.source?.type === 'table'
}

function hasParentOptions(col) {
  return Boolean(col.props?.parentOptions?.field)
}

function getParentColumnOptions(col) {
  const config = col.props?.parentOptions || {}
  const source = normalizeParentSource(props.parentModel?.[config.field])
  const valueField = config.valueField || 'value'
  const labelField = config.labelField || 'label'
  return source
    .map(item => ({
      value: item?.[valueField],
      label: item?.[labelField] || item?.[valueField] || ''
    }))
    .filter(option => option.value !== undefined && option.value !== null && option.value !== '')
}

function normalizeParentSource(value) {
  if (Array.isArray(value)) return value
  if (typeof value === 'string') {
    try {
      const parsed = JSON.parse(value)
      return Array.isArray(parsed) ? parsed : []
    } catch {
      return []
    }
  }
  return []
}

function syncOutput() {
  emit('update:modelValue', rows.value.map(row => ({ ...row })))
}

// ---- image editor dialog ----

const imageDialogVisible = ref(false)
const imageDialogValue = ref('')
const imageDialogCropper = ref(null)
const imageDialogRemovable = ref(false)
let imageDialogRowIndex = -1
let imageDialogColName = ''

function openImageEditor(rowIndex, col) {
  imageDialogRowIndex = rowIndex
  imageDialogColName = col.name
  imageDialogValue.value = rows.value[rowIndex]?.[col.name] || ''
  imageDialogCropper.value = col.props?.cropper || null
  imageDialogRemovable.value = col.props?.removable || false
  imageDialogVisible.value = true
}

function handleImageDialogClosed() {
  const value = imageDialogValue.value
  if (imageDialogRowIndex >= 0 && imageDialogColName) {
    updateCell(imageDialogRowIndex, imageDialogColName, value)
  }
  imageDialogRowIndex = -1
  imageDialogColName = ''
  imageDialogValue.value = ''
}
</script>

<style scoped lang="less">
.admin-table-input {
  width: 100%;
  padding: 12px;
  background: #fafafa !important;
  border: 1px solid #f0f0f0;
  border-radius: 8px;
  // 行内控件统一高度，与 Element Plus 默认组件高度（32px）保持一致。
  --admin-table-input-control-height: var(--el-component-size, 32px);

  &__header {
    display: flex;
    gap: 8px;
    padding: 8px 0;
    font-weight: 500;
    font-size: 13px;
    color: rgba(0, 0, 0, .55);
    border-bottom: 1px solid #f0f0f0;
  }

  &__row {
    display: flex;
    gap: 8px;
    padding: 8px 0;
    border-bottom: 1px solid #f0f0f0;
    align-items: center;
  }

  &__cell {
    flex: 1;
    min-width: 0;
    // 同一行内所有控件保持统一高度（默认 32px），避免数字框、开关、图片与其他控件参差不齐。
    display: flex;
    align-items: center;

    :deep(.el-input),
    :deep(.el-select),
    :deep(.el-input-number),
    :deep(.el-date-editor),
    :deep(.el-color-picker) {
      width: 100%;
    }

    :deep(.el-input__wrapper),
    :deep(.el-select__wrapper),
    :deep(.el-textarea__inner),
    :deep(.el-input-number .el-input__wrapper),
    :deep(.el-date-editor.el-input__wrapper) {
      // Element Plus 的包装层是 content-box，直接设 min-height 会因内边距额外撑高 2px，
      // 统一声明为 border-box 后各控件高度才能严格对齐。
      box-sizing: border-box;
      min-height: var(--admin-table-input-control-height);
      border-radius: 6px;
      box-shadow: 0 0 0 1px #d9d9d9 inset;

      &:hover,
      &.is-focus,
      &.is-focused {
        box-shadow: 0 0 0 1px #1677ff inset;
      }
    }

    :deep(.el-input__wrapper),
    :deep(.el-select__wrapper) {
      height: var(--admin-table-input-control-height);
    }

    :deep(.el-input-number .el-input__inner),
    :deep(.el-input__inner) {
      line-height: calc(var(--admin-table-input-control-height) - 2px);
    }

    :deep(.el-color-picker) {
      height: var(--admin-table-input-control-height);
    }

    :deep(.el-switch) {
      height: var(--admin-table-input-control-height);
    }

    &.admin-table-input__action {
      flex: 0 0 32px;
      text-align: center;
      justify-content: center;
    }
  }

  &__image {
    display: flex;
    align-items: center;
    gap: 8px;
    min-height: var(--admin-table-input-control-height);
    line-height: 1;
    // 缩略图与占位框固定 32px，清除行盒带来的额外高度，使其与同行其他控件等齐。
    height: var(--admin-table-input-control-height);
  }

  &__image-thumb {
    width: 32px;
    height: 32px;
    border-radius: 4px;
    border: 1px solid #f0f0f0;
    flex-shrink: 0;
    cursor: pointer;
  }

  &__image-placeholder {
    width: 32px;
    height: 32px;
    border-radius: 4px;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    border: 1px dashed #d9d9d9;
    color: rgba(0, 0, 0, .38);
    font-size: 14px;
    cursor: pointer;
  }

  &__image-btn {
    flex-shrink: 0;
  }
}
</style>
