<template>
  <div class="admin-embeds-input">
    <div
      v-for="subField in fields"
      :key="subField.name"
      class="admin-embeds-input__row"
    >
      <label v-if="subField.label" class="admin-embeds-input__label">
        <span v-if="subField.props?.required" class="is-required">*</span>
        {{ subField.label }}
      </label>
      <div class="admin-embeds-input__control">
        <!-- text -->
        <el-input
          v-if="subField.type === 'text'"
          v-model="localModel[subField.name]"
          :disabled="disabled"
          @update:model-value="syncOutput"
        />
        <!-- textarea -->
        <el-input
          v-else-if="subField.type === 'textarea'"
          v-model="localModel[subField.name]"
          type="textarea"
          :rows="2"
          :disabled="disabled"
          @update:model-value="syncOutput"
        />
        <!-- number -->
        <el-input-number
          v-else-if="subField.type === 'number'"
          v-model="localModel[subField.name]"
          :disabled="disabled"
          controls-position="right"
          @update:model-value="syncOutput"
        />
        <!-- select -->
        <el-select
          v-else-if="subField.type === 'select'"
          v-model="localModel[subField.name]"
          :disabled="disabled"
          @update:model-value="syncOutput"
        >
          <el-option
            v-for="opt in (subField.options || [])"
            :key="opt.value"
            :label="opt.label"
            :value="opt.value"
          />
        </el-select>
        <!-- radio -->
        <el-radio-group
          v-else-if="subField.type === 'radio'"
          v-model="localModel[subField.name]"
          :disabled="disabled"
          @update:model-value="syncOutput"
        >
          <el-radio
            v-for="opt in (subField.options || [])"
            :key="opt.value"
            :value="opt.value"
          >{{ opt.label }}</el-radio>
        </el-radio-group>
        <!-- checkbox -->
        <el-checkbox-group
          v-else-if="subField.type === 'checkbox'"
          v-model="localModel[subField.name]"
          :disabled="disabled"
          @update:model-value="syncOutput"
        >
          <el-checkbox
            v-for="opt in (subField.options || [])"
            :key="opt.value"
            :label="opt.label"
            :value="opt.value"
          />
        </el-checkbox-group>
        <!-- switch -->
        <el-switch
          v-else-if="subField.type === 'switch'"
          v-model="localModel[subField.name]"
          :active-value="subField.props?.activeValue ?? 1"
          :inactive-value="subField.props?.inactiveValue ?? 0"
          :disabled="disabled"
          @update:model-value="syncOutput"
        />
        <!-- date -->
        <el-date-picker
          v-else-if="subField.type === 'date'"
          v-model="localModel[subField.name]"
          type="date"
          :value-format="subField.props?.valueFormat || 'YYYY-MM-DD'"
          :disabled="disabled"
          @update:model-value="syncOutput"
        />
        <!-- datetime -->
        <el-date-picker
          v-else-if="subField.type === 'datetime'"
          v-model="localModel[subField.name]"
          type="datetime"
          :value-format="subField.props?.valueFormat || 'YYYY-MM-DD HH:mm:ss'"
          :disabled="disabled"
          @update:model-value="syncOutput"
        />
        <el-time-picker
          v-else-if="subField.type === 'time'"
          v-model="localModel[subField.name]"
          v-bind="getTimePickerProps(subField)"
          :disabled="disabled"
        />
        <!-- month -->
        <el-date-picker
          v-else-if="subField.type === 'month'"
          v-model="localModel[subField.name]"
          type="month"
          :format="subField.props?.valueFormat || 'YYYY-MM'"
          :value-format="subField.props?.valueFormat || 'YYYY-MM'"
          :disabled="disabled"
          @update:model-value="syncOutput"
        />
        <!-- color -->
        <el-color-picker
          v-else-if="subField.type === 'color'"
          v-model="localModel[subField.name]"
          :disabled="disabled"
          @update:model-value="syncOutput"
        />
        <!-- image -->
        <AdminImageInput
          v-else-if="subField.type === 'image'"
          v-model="localModel[subField.name]"
          :action="uploadAction"
          lazy
          :cropper="subField.props?.cropper || {}"
          :removable="subField.props?.removable || false"
          :disabled="disabled"
          @update:model-value="syncOutput"
        />
        <!-- fallback -->
        <el-input
          v-else
          v-model="localModel[subField.name]"
          :disabled="disabled"
          @update:model-value="syncOutput"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, watch } from 'vue'
import AdminImageInput from './AdminImageInput.vue'
import { getTimePickerProps } from '../utils/admin-resource-utils'

defineOptions({ name: 'AdminEmbedsInput' })

const props = defineProps({
  uploadAction: { type: String, default: '' },
  modelValue: {
    type: Object,
    default: () => ({})
  },
  fields: {
    type: Array,
    default: () => []
  },
  disabled: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update:modelValue'])

const localModel = reactive({})

watch(
  () => props.modelValue,
  value => {
    const obj = value && typeof value === 'object' && !Array.isArray(value) ? value : {}
    props.fields.forEach(subField => {
      const key = subField.name
      if (key in obj) {
        localModel[key] = normalizeSubFieldValue(subField, obj[key])
      } else if (!(key in localModel) || localModel[key] === getSubFieldDefault(subField)) {
        localModel[key] = getSubFieldDefault(subField)
      }
    })
  },
  { immediate: true }
)

watch(
  () => props.fields,
  fields => {
    fields.forEach(subField => {
      if (!(subField.name in localModel)) {
        localModel[subField.name] = getSubFieldDefault(subField)
      }
    })
  },
  { immediate: true }
)

function syncOutput() {
  const output = {}
  props.fields.forEach(subField => {
    output[subField.name] = localModel[subField.name]
  })
  emit('update:modelValue', { ...output })
}

function getSubFieldDefault(subField) {
  if (subField.default !== undefined && subField.default !== null) {
    return subField.default
  }
  switch (subField.type) {
    case 'switch': return subField.props?.inactiveValue ?? 0
    case 'number': return null
    case 'checkbox': return []
    default: return ''
  }
}

function normalizeSubFieldValue(subField, value) {
  if (value === undefined || value === null) {
    return getSubFieldDefault(subField)
  }
  if (subField.type === 'switch') {
    const activeValue = subField.props?.activeValue ?? 1
    const inactiveValue = subField.props?.inactiveValue ?? 0
    if (String(value) === String(activeValue)) {
      return activeValue
    }
    if (String(value) === String(inactiveValue)) {
      return inactiveValue
    }
    return value ? activeValue : inactiveValue
  }
  return value
}
</script>

<style scoped lang="less">
.admin-embeds-input {
  width: 100%;
  padding: 12px;
  background: #fafafa !important;
  border: 1px solid #f0f0f0;
  border-radius: 8px;

  &__row {
    display: flex;
    align-items: flex-start;
    gap: 10px;
    margin-bottom: 8px;

    &:last-child {
      margin-bottom: 0;
    }
  }

  &__label {
    flex-shrink: 0;
    width: 80px;
    padding-top: 6px;
    font-size: 13px;
    font-weight: 400;
    color: rgba(0, 0, 0, .55);
    text-align: right;
    line-height: 1.4;

    .is-required {
      color: #ff4d4f;
      margin-right: 2px;
    }
  }

  &__control {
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
}

@media (max-width: 768px) {
  .admin-embeds-input {
    &__row {
      flex-direction: column;
      gap: 4px;
    }

    &__label {
      width: auto;
      text-align: left;
    }
  }
}
</style>
