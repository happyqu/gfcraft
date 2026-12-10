<template>
  <div class="admin-list-input">
    <div v-for="(_, index) in items" :key="index" class="admin-list-input__row">
      <el-input
        :model-value="items[index]"
        :disabled="disabled"
        @update:model-value="updateItem(index, $event)"
      />
      <el-button :disabled="disabled || items.length <= min" link type="danger" @click="removeItem(index)">
        <el-icon><Delete /></el-icon>
      </el-button>
    </div>
    <el-button :disabled="disabled || (max > 0 && items.length >= max)" link type="primary" @click="addItem">
      <el-icon><Plus /></el-icon> 添加
    </el-button>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { Delete, Plus } from '@element-plus/icons-vue'

defineOptions({ name: 'AdminListInput' })

const props = defineProps({
  modelValue: {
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
  }
})

const emit = defineEmits(['update:modelValue'])

const items = ref([])

watch(
  () => props.modelValue,
  value => {
    const arr = Array.isArray(value) ? value : []
    if (arraysEqual(arr, items.value)) {
      return
    }
    items.value = arr.map(item => item == null ? '' : String(item))
  },
  { immediate: true }
)

function addItem() {
  items.value.push('')
  syncOutput()
}

function removeItem(index) {
  items.value.splice(index, 1)
  syncOutput()
}

function updateItem(index, value) {
  items.value[index] = value
  syncOutput()
}

function syncOutput() {
  emit('update:modelValue', [...items.value])
}

function arraysEqual(a, b) {
  if (a.length !== b.length) {
    return false
  }
  return a.every((item, i) => String(item) === String(b[i]))
}
</script>

<style scoped lang="less">
.admin-list-input {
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
