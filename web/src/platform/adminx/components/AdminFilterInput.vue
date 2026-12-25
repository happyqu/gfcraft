<template>
  <div v-if="isRangeFilter(field)" class="filter-range">
    <component
      :is="rangeComponent"
      v-for="index in [0, 1]"
      :key="index"
      :model-value="rangeValue[index]"
      v-bind="rangeProps"
      :placeholder="`${index === 0 ? '起始' : '结束'}${field.placeholder || (timeRange ? '时间' : '值')}`"
      :aria-label="`${field.label}${index === 0 ? '起始值' : '结束值'}`"
      @update:model-value="value => updateBound(index, value)"
    />
  </div>
  <AdminCascaderInput
    v-else-if="field.type === 'cascader'"
    :field="field"
    :model-value="modelValue"
    :options="options"
    :control-props="getFieldProps(field)"
    @update:model-value="value => emit('update:modelValue', value)"
  />
  <el-radio-group v-else-if="field.type === 'radio' || field.type === 'switch'" :model-value="modelValue ?? ''" class="filter-choice" @update:model-value="updateChoice">
    <el-radio value="">全部</el-radio>
    <el-radio v-for="option in choiceOptions" :key="String(option.value)" :value="option.value" :disabled="option.disabled">{{ option.label }}</el-radio>
  </el-radio-group>
  <el-checkbox-group v-else-if="field.type === 'checkbox'" :model-value="Array.isArray(modelValue) ? modelValue : []" class="filter-choice" @update:model-value="value => emit('update:modelValue', value)">
    <el-checkbox v-for="option in options" :key="String(option.value)" :value="option.value" :disabled="option.disabled">{{ option.label }}</el-checkbox>
  </el-checkbox-group>
  <component
    :is="getFilterComponent(field)"
    v-else
    :model-value="modelValue"
    v-bind="getFieldProps(field)"
    :remote-method="getRemoteMethod?.(field, model, 'filter')"
    :loading="isSelectLoading?.(field, 'filter')"
    @update:model-value="value => emit('update:modelValue', value)"
  >
    <template v-if="isOptionField(field)">
      <el-option v-for="option in options" :key="String(option.value)" :label="option.label" :value="option.value" :disabled="option.disabled" />
    </template>
  </component>
</template>

<script setup>
import { computed } from 'vue'
import AdminCascaderInput from './AdminCascaderInput.vue'
import { getFieldProps, getFilterComponent, isOptionField } from '../utils/admin-resource-utils'
import { isRangeFilter } from '../utils/filter-utils'

const props = defineProps({
  field: { type: Object, required: true },
  modelValue: { default: null },
  model: { type: Object, required: true },
  getRemoteMethod: Function,
  isSelectLoading: Function,
  getFieldOptions: Function
})
const emit = defineEmits(['update:modelValue'])
const options = computed(() => props.getFieldOptions?.(props.field, props.model, 'filter') || props.field.options || [])
const rangeValue = computed(() => Array.isArray(props.modelValue) ? props.modelValue : [null, null])
const numericRange = computed(() => ['number', 'number_range'].includes(props.field.type))
const timeRange = computed(() => ['time', 'time_range'].includes(props.field.type))
const rangeComponent = computed(() => {
  if (numericRange.value) return 'el-input-number'
  return timeRange.value ? 'el-time-picker' : 'el-date-picker'
})
const rangeProps = computed(() => {
  const result = getFieldProps(timeRange.value ? { ...props.field, type: 'time' } : props.field)
  delete result.rangeParams
  if (numericRange.value) {
    delete result.type
    return { ...result, controls: false }
  }
  if (timeRange.value) return result
  const datetime = ['datetime', 'datetime_range'].includes(props.field.type)
  return { ...result, type: datetime ? 'datetime' : 'date', valueFormat: datetime ? 'YYYY-MM-DD HH:mm:ss' : 'YYYY-MM-DD' }
})
const choiceOptions = computed(() => props.field.type === 'switch' ? [
  { value: props.field.props?.activeValue ?? 1, label: props.field.props?.activeText || '是' },
  { value: props.field.props?.inactiveValue ?? 0, label: props.field.props?.inactiveText || '否' }
] : options.value.filter(option => option.value !== '' && option.value != null))
const updateBound = (index, value) => {
  const values = [...rangeValue.value]
  values[index] = value ?? null
  emit('update:modelValue', values)
}
const updateChoice = value => emit('update:modelValue', props.field.type === 'switch' && value === '' ? null : value)
</script>

<style scoped>
.filter-range { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; width: 100%; }
.filter-range :deep(.el-input-number), .filter-range :deep(.el-date-editor) { width: 100%; min-width: 0; }
@media (max-width: 540px) {
  .filter-range:has(.el-date-editor) { grid-template-columns: minmax(0, 1fr); }
}
.filter-choice { display: flex; flex-wrap: wrap; gap: 4px 14px; }
.filter-choice :deep(.el-radio), .filter-choice :deep(.el-checkbox) { margin-right: 0; }
</style>
