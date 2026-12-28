<template>
  <div class="admin-has-one-input">
    <div v-if="hasData" class="admin-has-one-input__fields">
      <div
        v-for="subField in fields"
        :key="subField.name"
        class="admin-has-one-input__field"
      >
        <label class="admin-has-one-input__label">
          <span v-if="subField.required" class="admin-has-one-input__required">*</span>
          {{ subField.label }}
        </label>
        <div class="admin-has-one-input__control">
          <el-select
            v-if="isOptionType(subField.type)"
            :model-value="item[subField.name]"
            :disabled="disabled"
            :multiple="subField.type === 'multi_select'"
            clearable
            value-on-clear=""
            :placeholder="'请选择' + subField.label"
            @update:model-value="updateField(subField.name, $event)"
          >
            <el-option
              v-for="opt in (subField.options || [])"
              :key="opt.value"
              :label="opt.label"
              :value="opt.value"
            />
          </el-select>
          <el-switch
            v-else-if="subField.type === 'switch'"
            :model-value="item[subField.name]"
            :active-value="subField.props?.activeValue ?? 1"
            :inactive-value="subField.props?.inactiveValue ?? 0"
            :disabled="disabled"
            @update:model-value="updateField(subField.name, $event)"
          />
          <el-date-picker
            v-else-if="subField.type === 'date'"
            :model-value="item[subField.name]"
            type="date"
            :value-format="subField.props?.valueFormat || 'YYYY-MM-DD'"
            :disabled="disabled"
            @update:model-value="updateField(subField.name, $event)"
          />
          <el-date-picker
            v-else-if="subField.type === 'datetime'"
            :model-value="item[subField.name]"
            type="datetime"
            :value-format="subField.props?.valueFormat || 'YYYY-MM-DD HH:mm:ss'"
            :disabled="disabled"
            @update:model-value="updateField(subField.name, $event)"
          />
          <el-time-picker
            v-else-if="subField.type === 'time'"
            :model-value="item[subField.name]"
            v-bind="getTimePickerProps(subField)"
            :disabled="disabled"
            @update:model-value="updateField(subField.name, $event)"
          />
          <el-date-picker
            v-else-if="subField.type === 'month'"
            :model-value="item[subField.name]"
            type="month"
            :format="subField.props?.valueFormat || 'YYYY-MM'"
            :value-format="subField.props?.valueFormat || 'YYYY-MM'"
            :disabled="disabled"
            @update:model-value="updateField(subField.name, $event)"
          />
          <el-color-picker
            v-else-if="subField.type === 'color'"
            :model-value="item[subField.name]"
            :disabled="disabled"
            @update:model-value="updateField(subField.name, $event)"
          />
          <AdminImageInput
            v-else-if="subField.type === 'image'"
            :model-value="item[subField.name]"
            :action="uploadAction"
            lazy
            :cropper="subField.props?.cropper || {}"
            :removable="subField.props?.removable || false"
            :disabled="disabled"
            @update:model-value="updateField(subField.name, $event)"
          />
          <el-input-number
            v-else-if="subField.type === 'number'"
            :model-value="item[subField.name]"
            :disabled="disabled"
            @update:model-value="updateField(subField.name, $event)"
          />
          <el-input
            v-else-if="subField.type === 'textarea'"
            :model-value="item[subField.name]"
            type="textarea"
            :rows="subField.props?.rows || 3"
            :disabled="disabled"
            @update:model-value="updateField(subField.name, $event)"
          />
          <el-input
            v-else
            :model-value="item[subField.name]"
            :disabled="disabled"
            @update:model-value="updateField(subField.name, $event)"
          />
        </div>
      </div>
      <el-button
        v-if="!disabled"
        class="admin-has-one-input__remove"
        link
        type="danger"
        size="small"
        @click="clearItem"
      >
        <el-icon><Delete /></el-icon> 清除
      </el-button>
    </div>
    <el-button
      v-else-if="!disabled"
      class="admin-has-one-input__add"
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

defineOptions({ name: 'AdminHasOneInput' })

const props = defineProps({
  uploadAction: { type: String, default: '' },
  modelValue: {
    type: Object,
    default: null
  },
  fields: {
    type: Array,
    default: () => []
  },
  table: { type: String, default: '' },
  foreignKey: { type: String, default: '' },
  disabled: { type: Boolean, default: false }
})

const emit = defineEmits(['update:modelValue'])

const item = ref({})
const hasData = computed(() => Object.keys(item.value).length > 0)

watch(
  () => props.modelValue,
  value => {
    if (value && typeof value === 'object' && !Array.isArray(value) && Object.keys(value).length) {
      item.value = { ...buildEmptyItem(), ...value }
    } else {
      item.value = {}
    }
  },
  { immediate: true }
)

function buildEmptyItem() {
  const obj = {}
  props.fields.forEach(subField => {
    obj[subField.name] = getFieldDefault(subField)
  })
  return obj
}

function getFieldDefault(subField) {
  if (subField.default !== undefined && subField.default !== null) return subField.default
  switch (subField.type) {
    case 'switch': return subField.props?.inactiveValue ?? 0
    case 'number': return null
    case 'checkbox': return []
    default: return ''
  }
}

function addItem() {
  item.value = buildEmptyItem()
  emit('update:modelValue', { ...item.value })
}

function clearItem() {
  item.value = {}
  emit('update:modelValue', {})
}

function updateField(name, value) {
  item.value = { ...item.value, [name]: value }
  emit('update:modelValue', { ...item.value })
}

function isOptionType(type) {
  return ['select', 'multi_select', 'radio', 'checkbox', 'tag'].includes(type)
}
</script>

<style scoped lang="less">
.admin-has-one-input {
  width: 100%;
}

.admin-has-one-input__fields {
  padding: 12px;
  background: #fafafa !important;
  border: 1px solid #f0f0f0;
  border-radius: 8px;
}

.admin-has-one-input__field {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-bottom: 8px;

  &:last-of-type {
    margin-bottom: 4px;
  }
}

.admin-has-one-input__label {
  flex-shrink: 0;
  width: 80px;
  padding-top: 6px;
  font-size: 13px;
  color: rgba(0, 0, 0, .55);
  text-align: right;
  line-height: 1.4;
}

.admin-has-one-input__required {
  color: #ff4d4f;
  margin-right: 2px;
}

.admin-has-one-input__control {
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

.admin-has-one-input__remove {
  margin-top: 4px;
}

.admin-has-one-input__add {
  margin-top: 4px;
}
</style>
