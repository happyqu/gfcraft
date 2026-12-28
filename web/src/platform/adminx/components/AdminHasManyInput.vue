<template>
  <div class="admin-has-many-input">
    <div
      v-for="(item, index) in items"
      :key="index"
      class="admin-has-many-input__item"
    >
      <div v-if="!disabled" class="admin-has-many-input__item-header">
        <el-button
          class="admin-has-many-input__item-delete"
          :disabled="items.length <= min"
          link
          type="danger"
          size="small"
          @click="removeItem(index)"
        >
          <el-icon><Delete /></el-icon>
        </el-button>
      </div>
      <div class="admin-has-many-input__item-fields">
        <div
          v-for="subField in fields"
          :key="subField.name"
          class="admin-has-many-input__field"
        >
          <label class="admin-has-many-input__label">
            <span v-if="subField.required" class="admin-has-many-input__required">*</span>
            {{ subField.label }}
          </label>
          <div class="admin-has-many-input__control">
            <!-- select / radio / checkbox -->
            <el-select
              v-if="isOptionType(subField.type)"
              :model-value="item[subField.name]"
              :disabled="disabled"
              :multiple="subField.type === 'multi_select'"
              :clearable="true"
              value-on-clear=""
              :placeholder="'请选择' + subField.label"
              @update:model-value="updateField(index, subField.name, $event)"
            >
              <el-option
                v-for="opt in (subField.options || [])"
                :key="opt.value"
                :label="opt.label"
                :value="opt.value"
              />
            </el-select>
            <!-- switch -->
            <el-switch
              v-else-if="subField.type === 'switch'"
              :model-value="item[subField.name]"
              :active-value="subField.props?.activeValue ?? 1"
              :inactive-value="subField.props?.inactiveValue ?? 0"
              :disabled="disabled"
              @update:model-value="updateField(index, subField.name, $event)"
            />
            <!-- date -->
            <el-date-picker
              v-else-if="subField.type === 'date'"
              :model-value="item[subField.name]"
              type="date"
              :value-format="subField.props?.valueFormat || 'YYYY-MM-DD'"
              :disabled="disabled"
              @update:model-value="updateField(index, subField.name, $event)"
            />
            <!-- datetime -->
            <el-date-picker
              v-else-if="subField.type === 'datetime'"
              :model-value="item[subField.name]"
              type="datetime"
              :value-format="subField.props?.valueFormat || 'YYYY-MM-DD HH:mm:ss'"
              :disabled="disabled"
              @update:model-value="updateField(index, subField.name, $event)"
            />
            <el-time-picker
              v-else-if="subField.type === 'time'"
              :model-value="item[subField.name]"
              v-bind="getTimePickerProps(subField)"
              :disabled="disabled"
              @update:model-value="updateField(index, subField.name, $event)"
            />
            <!-- month -->
            <el-date-picker
              v-else-if="subField.type === 'month'"
              :model-value="item[subField.name]"
              type="month"
              :format="subField.props?.valueFormat || 'YYYY-MM'"
              :value-format="subField.props?.valueFormat || 'YYYY-MM'"
              :disabled="disabled"
              @update:model-value="updateField(index, subField.name, $event)"
            />
            <!-- color -->
            <el-color-picker
              v-else-if="subField.type === 'color'"
              :model-value="item[subField.name]"
              :disabled="disabled"
              @update:model-value="updateField(index, subField.name, $event)"
            />
            <!-- image (lazy) -->
            <AdminImageInput
              v-else-if="subField.type === 'image'"
              :model-value="item[subField.name]"
              :action="uploadAction"
              lazy
              :cropper="subField.props?.cropper || {}"
              :removable="subField.props?.removable || false"
              :disabled="disabled"
              @update:model-value="updateField(index, subField.name, $event)"
            />
            <!-- table -->
            <AdminTableInput
              v-else-if="subField.type === 'table'"
              :model-value="item[subField.name]"
              :field-name="`${fieldName}.${subField.name}`"
              :option-base-url="optionBaseUrl"
              :upload-action="uploadAction"
              :parent-model="parentModel"
              :columns="subField.props?.columns || []"
              :min="subField.props?.min || 0"
              :max="subField.props?.max || 0"
              :disabled="disabled"
              @update:model-value="updateField(index, subField.name, $event)"
            />
            <!-- number -->
            <el-input-number
              v-else-if="subField.type === 'number'"
              :model-value="item[subField.name]"
              :disabled="disabled"
              @update:model-value="updateField(index, subField.name, $event)"
            />
            <!-- textarea -->
            <el-input
              v-else-if="subField.type === 'textarea'"
              :model-value="item[subField.name]"
              type="textarea"
              :rows="subField.props?.rows || 3"
              :disabled="disabled"
              @update:model-value="updateField(index, subField.name, $event)"
            />
            <!-- fallback text -->
            <el-input
              v-else
              :model-value="item[subField.name]"
              :disabled="disabled"
              @update:model-value="updateField(index, subField.name, $event)"
            />
          </div>
        </div>
      </div>
    </div>
    <el-button
      v-if="!disabled && (max === 0 || items.length < max)"
      class="admin-has-many-input__add"
      link
      type="primary"
      @click="addItem"
    >
      <el-icon><Plus /></el-icon> 添加
    </el-button>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { Delete, Plus } from '@element-plus/icons-vue'
import AdminImageInput from './AdminImageInput.vue'
import { getTimePickerProps } from '../utils/admin-resource-utils'
import AdminTableInput from './AdminTableInput.vue'

defineOptions({ name: 'AdminHasManyInput' })

const props = defineProps({
  uploadAction: { type: String, default: '' },
  modelValue: {
    type: Array,
    default: () => []
  },
  fields: {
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
  table: {
    type: String,
    default: ''
  },
  foreignKey: {
    type: String,
    default: ''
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

const items = ref([])

const isRelational = computed(() => Boolean(props.table && props.foreignKey))

watch(
  () => props.modelValue,
  value => {
    const arr = Array.isArray(value) ? value : []
    items.value = arr.map(item => normalizeItem({ ...buildEmptyItem(), ...item }))
  },
  { immediate: true }
)

function buildEmptyItem() {
  const item = {}
  if (isRelational.value) {
    item.id = 0
  }
  props.fields.forEach(subField => {
    item[subField.name] = getFieldDefault(subField)
  })
  return item
}

function getFieldDefault(subField) {
  if (subField.default !== undefined && subField.default !== null) return subField.default
  switch (subField.type) {
    case 'switch': return subField.props?.inactiveValue ?? 0
    case 'number': return null
    case 'checkbox': return []
    case 'table': return []
    default: return ''
  }
}

function normalizeItem(item) {
  const next = { ...item }
  props.fields.forEach(subField => {
    next[subField.name] = normalizeFieldValue(subField, next[subField.name])
  })
  return next
}

function normalizeFieldValue(subField, value) {
  if (subField.type === 'table') {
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
  return value
}

function addItem() {
  items.value = [...items.value, buildEmptyItem()]
  emit('update:modelValue', [...items.value.map(({ ...item }) => item)])
}

function removeItem(index) {
  items.value = items.value.filter((_, i) => i !== index)
  emit('update:modelValue', [...items.value.map(({ ...item }) => item)])
}

function updateField(index, name, value) {
  items.value[index] = { ...items.value[index], [name]: value }
  emit('update:modelValue', [...items.value.map(({ ...item }) => item)])
}

function isOptionType(type) {
  return ['select', 'multi_select', 'radio', 'checkbox', 'tag'].includes(type)
}
</script>

<style scoped lang="less">
.admin-has-many-input {
  width: 100%;
}

.admin-has-many-input__item {
  margin-bottom: 12px;
  padding: 12px;
  background: #fafafa;
  border: 1px solid #f0f0f0;
  border-radius: 8px;
}

.admin-has-many-input__item-header {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  margin-bottom: 10px;
}

.admin-has-many-input__field {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-bottom: 8px;

  &:last-child {
    margin-bottom: 0;
  }
}

.admin-has-many-input__label {
  flex-shrink: 0;
  width: 80px;
  padding-top: 6px;
  font-size: 13px;
  color: rgba(0, 0, 0, .55);
  text-align: right;
  line-height: 1.4;
}

.admin-has-many-input__required {
  color: #ff4d4f;
  margin-right: 2px;
}

.admin-has-many-input__control {
  flex: 1;
  min-width: 0;

  :deep(.el-input),
  :deep(.el-select),
  :deep(.el-input-number),
  :deep(.el-date-editor) {
    width: 100%;
  }

  :deep(.el-input__wrapper),
  :deep(.el-select__wrapper),
  :deep(.el-textarea__inner),
  :deep(.el-input-number .el-input__wrapper),
  :deep(.el-date-editor.el-input__wrapper) {
    border-radius: 6px;
    box-shadow: 0 0 0 1px #d9d9d9 inset;

    &:hover,
    &.is-focus,
    &.is-focused {
      box-shadow: 0 0 0 1px #1677ff inset;
    }
  }
}

.admin-has-many-input__add {
  margin-top: 4px;
}
</style>
