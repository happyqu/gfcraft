<template>
  <el-cascader
    :model-value="value"
    v-bind="inputProps"
    :options="options"
    :props="cascaderProps"
    class="admin-cascader-input"
    @update:model-value="updateValue"
  />
</template>

<script setup>
import { computed } from 'vue'
import { normalizeCascaderValue } from '../utils/cascader-utils'

const props = defineProps({
  field: { type: Object, required: true },
  modelValue: { default: '' },
  options: { type: Array, default: () => [] },
  controlProps: { type: Object, default: () => ({}) }
})
const emit = defineEmits(['update:modelValue'])
const value = computed(() => normalizeCascaderValue(props.field, props.modelValue, props.options))
const inputProps = computed(() => {
  const result = { clearable: true, placeholder: props.field.placeholder || `请选择${props.field.label}`, ...props.controlProps }
  delete result.multiple
  delete result.checkStrictly
  return result
})
const cascaderProps = computed(() => ({
  emitPath: false,
  multiple: Boolean(props.field.props?.multiple),
  checkStrictly: Boolean(props.field.props?.checkStrictly)
}))
const updateValue = value => emit('update:modelValue', normalizeCascaderValue(props.field, value, props.options))
</script>

<style scoped>
.admin-cascader-input { width: 100%; min-width: 0; }
</style>
