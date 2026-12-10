<template>
  <div class="admin-transfer-input">
    <el-transfer
      v-model="selectedValue"
      :data="transferData"
      :titles="titles"
      :button-texts="buttonTexts"
      :filterable="filterable"
      :filter-placeholder="filterPlaceholder || '请输入搜索内容'"
      :target-order="targetOrder || 'original'"
      :disabled="disabled"
      :props="transferProps"
    />
  </div>
</template>

<script setup>
import { computed } from 'vue'

defineOptions({
  name: 'AdminTransferInput'
})

const props = defineProps({
  modelValue: {
    type: Array,
    default: () => []
  },
  options: {
    type: Array,
    default: () => []
  },
  titles: {
    type: Array,
    default: () => ['可选', '已选']
  },
  buttonTexts: {
    type: Array,
    default: () => []
  },
  filterable: {
    type: Boolean,
    default: false
  },
  filterPlaceholder: {
    type: String,
    default: ''
  },
  targetOrder: {
    type: String,
    default: 'original'
  },
  disabled: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update:modelValue'])

const transferProps = {
  key: 'key',
  label: 'label',
  disabled: 'disabled'
}

const transferData = computed(() => props.options.map(option => ({
  key: option.value,
  label: option.label,
  disabled: option.disabled === true
})))

const selectedValue = computed({
  get() {
    return normalizeValue(props.modelValue).map(matchOptionValue)
  },
  set(value) {
    emit('update:modelValue', Array.isArray(value) ? value : [])
  }
})

function normalizeValue(value) {
  if (Array.isArray(value)) {
    return value
  }
  if (typeof value !== 'string' || value.trim() === '') {
    return []
  }
  try {
    const parsed = JSON.parse(value)
    if (Array.isArray(parsed)) {
      return parsed
    }
  } catch {
    return value.split(',').map(item => item.trim()).filter(Boolean)
  }
  return []
}

function matchOptionValue(value) {
  const item = transferData.value.find(option => String(option.key) === String(value))
  return item ? item.key : value
}
</script>

<style scoped lang="less">
.admin-transfer-input {
  width: 100%;

  :deep(.el-transfer) {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
    align-items: center;
  }

  :deep(.el-transfer-panel) {
    width: min(260px, 100%);
  }
}

@media (max-width: 768px) {
  .admin-transfer-input {
    :deep(.el-transfer) {
      display: block;
    }

    :deep(.el-transfer-panel) {
      width: 100%;
    }

    :deep(.el-transfer__buttons) {
      display: flex;
      justify-content: center;
      padding: 10px 0;
    }
  }
}
</style>
