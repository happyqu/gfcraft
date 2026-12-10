<template>
  <el-cascader
    :model-value="areaValue"
    :options="chinaAreaOptions"
    :props="cascaderProps"
    class="admin-area-cascader"
    filterable
    v-bind="controlProps"
    @update:model-value="handleChange"
  />
</template>

<script setup>
import { computed } from 'vue'
import { chinaAreaOptions } from '../utils/chinaAreaOptions'
import { normalizeAreaValues } from '../utils/area-utils'

const props = defineProps({
  field: {
    type: Object,
    required: true
  },
  model: {
    type: Object,
    required: true
  },
  controlProps: {
    type: Object,
    default: () => ({})
  }
})

const targetFields = computed(() => props.field.props?.targetFields || ['province', 'city', 'district'])

const areaValue = computed(() => normalizeAreaValues(targetFields.value
  .map(field => props.model[field]))
  .filter(value => value !== undefined && value !== null && value !== '')
)

const cascaderProps = computed(() => ({
  expandTrigger: 'hover',
  checkStrictly: false,
  emitPath: true,
  ...(props.controlProps?.props || {})
}))

const handleChange = (value) => {
  const selected = normalizeAreaValues(Array.isArray(value) ? value : [])
  targetFields.value.forEach((field, index) => {
    props.model[field] = selected[index] || ''
  })
}
</script>

<style scoped lang="less">
.admin-area-cascader {
  width: 100%;

  :deep(.el-input__wrapper) {
    border-radius: 6px;
    box-shadow: 0 0 0 1px #d9d9d9 inset;

    &:hover,
    &.is-focus {
      box-shadow: 0 0 0 1px #1677ff inset;
    }
  }
}
</style>
