<template>
  <component
    :is="field.type === 'time_range' ? 'el-time-picker' : 'el-date-picker'"
    :model-value="rangeValue"
    class="admin-date-range-input"
    v-bind="pickerProps"
    @update:model-value="handleChange"
  />
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  field: {
    type: Object,
    required: true
  },
  model: {
    type: Object,
    required: true
  },
  pickerProps: {
    type: Object,
    default: () => ({})
  }
})

const targetFields = computed(() => props.field.props?.rangeFields || [])

const rangeValue = computed(() => {
  if (targetFields.value.length === 2) {
    const start = props.model[targetFields.value[0]]
    const end = props.model[targetFields.value[1]]
    if (start || end) {
      return [start || '', end || '']
    }
    return null
  }
  return props.model[props.field.field] || null
})

const handleChange = (value) => {
  if (targetFields.value.length === 2) {
    const arr = Array.isArray(value) ? value : []
    props.model[targetFields.value[0]] = arr[0] || ''
    props.model[targetFields.value[1]] = arr[1] || ''
    props.model[props.field.field] = arr[0] && arr[1] ? [...arr] : []
  } else {
    props.model[props.field.field] = value
  }
}
</script>

<style scoped lang="less">
.admin-date-range-input {
  width: 100%;

  :deep(.el-input__wrapper) {
    border-radius: 6px;
    box-shadow: 0 0 0 1px #d9d9d9 inset;

    &:hover,
    &.is-focus,
    &.is-focused {
      box-shadow: 0 0 0 1px #1677ff inset;
    }
  }
}
</style>
