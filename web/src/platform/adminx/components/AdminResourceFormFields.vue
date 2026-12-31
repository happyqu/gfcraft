<template>
  <div v-if="normalizedColumnGroups.length" class="admin-resource-form-columns">
    <div
      v-for="group in normalizedColumnGroups"
      :key="group.key"
      class="admin-resource-form-column"
      :style="{ gridColumn: `span ${group.span}` }"
    >
      <AdminResourceFormFieldsContent
        :fields="group.fields"
        :model="model"
        :tip-layout="tipLayout"
        :dismiss-tip="dismissTip"
        :scope="scope"
        :get-upload-action="getUploadAction"
        :get-form-field-props="getFormFieldProps"
        :get-form-component="getFormComponent"
        :get-remote-method="getRemoteMethod"
        :is-select-loading="isSelectLoading"
        :is-area-field="isAreaField"
        :is-option-field="isOptionField"
        :get-field-options="getFieldOptions"
        :option-base-url="optionBaseUrl"
      />
    </div>
  </div>
  <div v-else class="admin-resource-form-fields" :style="gridStyle">
    <AdminResourceFormFieldsContent
      :fields="fields"
      :model="model"
      :tip-layout="tipLayout"
      :dismiss-tip="dismissTip"
      :scope="scope"
      :get-upload-action="getUploadAction"
      :get-form-field-props="getFormFieldProps"
      :get-form-component="getFormComponent"
      :get-remote-method="getRemoteMethod"
      :is-select-loading="isSelectLoading"
      :is-area-field="isAreaField"
      :is-option-field="isOptionField"
      :get-field-options="getFieldOptions"
      :option-base-url="optionBaseUrl"
    />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import AdminResourceFormFieldsContent from './AdminResourceFormFieldsContent.vue'

const props = defineProps({
  fields: {
    type: Array,
    default: () => []
  },
  columnGroups: {
    type: Array,
    default: () => []
  },
  model: {
    type: Object,
    required: true
  },
  columns: {
    type: Number,
    default: 1
  },
  scope: {
    type: String,
    default: 'form'
  },
  tipLayout: Object,
  dismissTip: Function,
  getUploadAction: Function,
  getFormFieldProps: Function,
  getFormComponent: Function,
  getRemoteMethod: Function,
  isSelectLoading: Function,
  isAreaField: Function,
  isOptionField: Function,
  getFieldOptions: Function,
  optionBaseUrl: String
})

const gridStyle = computed(() => ({
  gridTemplateColumns: `repeat(${Math.max(1, props.columns || 1)}, minmax(0, 1fr))`
}))

const normalizedColumnGroups = computed(() => props.columnGroups
  .map((group, index) => ({
    key: group.key || `column-${index}`,
    span: Math.max(1, Math.min(24, Number(group.span || 24))),
    fields: group.fields || []
  }))
  .filter(group => group.fields.length > 0))
</script>

<style scoped lang="less">
.admin-resource-form-columns {
  display: grid;
  grid-template-columns: repeat(24, minmax(0, 1fr));
  column-gap: 18px;
  align-items: start;
}

.admin-resource-form-column {
  min-width: 0;
}

.admin-resource-form-fields {
  display: grid;
  column-gap: 18px;
  align-items: start;
}

@media (max-width: 768px) {
  .admin-resource-form-columns,
  .admin-resource-form-fields {
    grid-template-columns: 1fr !important;
  }

  .admin-resource-form-column {
    grid-column: 1 / -1 !important;
  }
}
</style>
