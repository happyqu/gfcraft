<template>
  <div v-if="visible" class="admin-resource-form-tip-item">
    <el-alert
      :type="type"
      effect="dark"
      :closable="Boolean(tip.closable)"
      :show-icon="Boolean(tip.showIcon)"
      @close="emit('close')"
    >
      <template #title>
        <span class="admin-resource-form-tip">
          <strong v-if="title">{{ title }}</strong>
          <span>{{ content }}</span>
        </span>
      </template>
    </el-alert>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { isVisibleByConditions } from '../utils/form-conditions'
import { resolveFormTipText } from '../utils/admin-resource-utils'

const props = defineProps({
  tip: { type: Object, required: true },
  model: { type: Object, required: true }
})
const emit = defineEmits(['close'])
const visible = computed(() => isVisibleByConditions(props.tip.visibleWhen, props.model))
const title = computed(() => resolveFormTipText(props.tip.title, props.model))
const content = computed(() => resolveFormTipText(props.tip.content, props.model))
const type = computed(() => {
  const value = props.tip.type
  if (['success', 'warning', 'error', 'info'].includes(value)) return value
  return value === 'danger' ? 'error' : 'info'
})
</script>

<style scoped lang="less">
.admin-resource-form-tip-item {
  min-width: 0;

  :deep(.el-alert) {
    padding: 12px 16px;
    border-radius: 6px;
  }

  :deep(.el-alert__title) {
    font-size: 14px;
    line-height: 1.65;
  }
}

.admin-resource-form-tip {
  display: inline;
  white-space: pre-wrap;
  overflow-wrap: anywhere;

  strong {
    font-weight: 600;
  }
}
</style>
