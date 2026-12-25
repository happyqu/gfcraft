<template>
  <el-dialog
    v-model="visibleModel"
    :title="dialog?.title || '操作结果'"
    :width="dialogWidth"
    class="admin-resource-dialog"
    modal-class="admin-resource-centered-modal"
    align-center
    center
    @closed="handleClosed"
  >
    <template #header>
      <span class="admin-action-result-dialog__header" :class="`is-${normalizedType}`">
        <el-icon v-if="dialog?.type">
          <component :is="statusIcon" />
        </el-icon>
        <span>{{ dialog?.title || '操作结果' }}</span>
      </span>
    </template>

    <el-descriptions v-if="summaryItems.length" :column="isMobile ? 1 : 2" border>
      <el-descriptions-item
        v-for="(item, index) in summaryItems"
        :key="index"
      >
        <template #label><span class="admin-description-label">{{ item.label }}</span></template>
        {{ item.value }}
      </el-descriptions-item>
    </el-descriptions>

    <el-table
      v-if="tableColumns.length"
      :data="dialog?.table?.rows || []"
      border
      class="admin-action-result-dialog__table"
    >
      <el-table-column
        v-for="column in tableColumns"
        :key="column.key"
        :prop="column.key"
        :label="column.label"
        show-overflow-tooltip
      />
    </el-table>

    <template #footer>
      <span class="dialog-footer">
        <el-button type="primary" @click="visibleModel = false">关闭</el-button>
      </span>
    </template>
  </el-dialog>
</template>

<script setup>
import { computed } from 'vue'
import {
  CircleCheckFilled,
  CircleCloseFilled,
  InfoFilled,
  WarningFilled
} from '@element-plus/icons-vue'

const props = defineProps({
  visible: Boolean,
  dialog: Object,
  dialogWidth: String,
  isMobile: Boolean
})

const emit = defineEmits(['update:visible', 'closed'])

const visibleModel = computed({
  get: () => props.visible,
  set: value => emit('update:visible', value)
})

const statusIcons = {
  info: InfoFilled,
  success: CircleCheckFilled,
  warning: WarningFilled,
  error: CircleCloseFilled
}
const normalizedType = computed(() => statusIcons[props.dialog?.type] ? props.dialog.type : 'info')
const statusIcon = computed(() => statusIcons[normalizedType.value])
const summaryItems = computed(() => props.dialog?.summary || [])
const tableColumns = computed(() => props.dialog?.table?.columns || [])

const handleClosed = () => {
  emit('closed', props.dialog)
}
</script>

<style lang="less">
@import '../styles/admin-dialog.less';

.admin-action-result-dialog__header {
  display: inline-flex;
  align-items: center;
  gap: 8px;

  .el-icon {
    font-size: 18px;
  }

  &.is-info .el-icon {
    color: #1677ff;
  }

  &.is-success .el-icon {
    color: #52c41a;
  }

  &.is-warning .el-icon {
    color: #faad14;
  }

  &.is-error .el-icon {
    color: #ff4d4f;
  }
}

.admin-action-result-dialog__table {
  margin-top: 16px;
}
</style>
