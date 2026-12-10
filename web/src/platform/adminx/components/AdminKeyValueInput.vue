<template>
  <div class="admin-key-value-input">
    <div v-for="(row, index) in rows" :key="index" class="admin-key-value-input__row">
      <el-input
        :model-value="row.key"
        :placeholder="keyLabel"
        :disabled="disabled"
        @update:model-value="updateRow(index, 'key', $event)"
      />
      <span class="admin-key-value-input__sep">:</span>
      <el-input
        :model-value="row.value"
        :placeholder="valueLabel"
        :disabled="disabled"
        @update:model-value="updateRow(index, 'value', $event)"
      />
      <el-button :disabled="disabled" link type="danger" @click="removeRow(index)">
        <el-icon><Delete /></el-icon>
      </el-button>
    </div>
    <el-button :disabled="disabled" link type="primary" @click="addRow">
      <el-icon><Plus /></el-icon> 添加
    </el-button>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { Delete, Plus } from '@element-plus/icons-vue'

defineOptions({ name: 'AdminKeyValueInput' })

const props = defineProps({
  modelValue: {
    type: Object,
    default: () => ({})
  },
  keyLabel: {
    type: String,
    default: '键'
  },
  valueLabel: {
    type: String,
    default: '值'
  },
  disabled: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update:modelValue'])

const rows = ref([])

watch(
  () => props.modelValue,
  value => {
    const obj = value && typeof value === 'object' && !Array.isArray(value) ? value : {}
    const current = toObject(rows.value)
    if (isEqualObjects(obj, current)) {
      return
    }
    rows.value = Object.entries(obj).map(([key, val]) => ({
      key: String(key),
      value: val == null ? '' : String(val)
    }))
  },
  { immediate: true }
)

function addRow() {
  rows.value.push({ key: '', value: '' })
  syncOutput()
}

function removeRow(index) {
  rows.value.splice(index, 1)
  syncOutput()
}

function updateRow(index, field, value) {
  rows.value[index] = { ...rows.value[index], [field]: value }
  syncOutput()
}

function syncOutput() {
  emit('update:modelValue', toObject(rows.value))
}

function toObject(rowList) {
  const obj = {}
  for (const row of rowList) {
    if (row.key !== '') {
      obj[row.key] = row.value
    }
  }
  return obj
}

function isEqualObjects(a, b) {
  const keysA = Object.keys(a)
  const keysB = Object.keys(b)
  if (keysA.length !== keysB.length) {
    return false
  }
  return keysA.every(key => String(a[key]) === String(b[key]))
}
</script>

<style scoped lang="less">
.admin-key-value-input {
  width: 100%;
  padding: 12px;
  background: #fafafa !important;
  border: 1px solid #f0f0f0;
  border-radius: 8px;

  &__row {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 8px;

    .el-input {
      flex: 1;
    }
  }

  &__sep {
    color: rgba(0, 0, 0, .38);
    font-size: 14px;
    flex-shrink: 0;
  }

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
