<template>
  <el-dialog
    v-model="visibleModel"
    :title="currentAction?.label || '操作'"
    :width="dialogWidth"
    class="admin-action-dialog"
    center
    @close="visibleModel = false"
    @closed="handleClosed"
  >
    <AdminResourceForm
      :ref="setFormRef"
      :form-schema="currentAction?.form"
      :fields="fields"
      :model="model"
      :rules="rules"
      :label-position="isMobile ? 'top' : 'right'"
      :is-mobile="isMobile"
      scope="action"
      :get-upload-action="getUploadAction"
      :get-form-field-props="getFormFieldProps"
      :get-form-component="getFormComponent"
      :get-remote-method="getRemoteMethod"
      :is-select-loading="isSelectLoading"
      :is-area-field="isAreaField"
      :is-option-field="isOptionField"
      :get-field-options="getFieldOptions"
    />
    <template #footer>
      <span class="dialog-footer">
        <el-button @click="visibleModel = false">取消</el-button>
        <el-button v-if="formRef.value?.isStepLayout" :disabled="!formRef.value?.canPrevStep" @click="formRef.value?.prevStep()">上一步</el-button>
        <el-button v-if="formRef.value?.isStepLayout && formRef.value?.canNextStep" type="primary" @click="formRef.value?.nextStep()">下一步</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </span>
    </template>
  </el-dialog>
</template>

<script setup>
import { computed } from 'vue'
import AdminResourceForm from '@/platform/adminx/components/AdminResourceForm.vue'

const props = defineProps({
  visible: Boolean,
  currentAction: Object,
  formRef: Object,
  model: {
    type: Object,
    required: true
  },
  rules: Object,
  fields: {
    type: Array,
    default: () => []
  },
  submitting: Boolean,
  isMobile: Boolean,
  dialogWidth: {
    type: String,
    default: '500px'
  },
  handleClosed: Function,
  handleSubmit: Function,
  getUploadAction: Function,
  getFormFieldProps: Function,
  getFormComponent: Function,
  getRemoteMethod: Function,
  isSelectLoading: Function,
  isAreaField: Function,
  isOptionField: Function,
  getFieldOptions: Function
})

const emit = defineEmits(['update:visible'])

const visibleModel = computed({
  get: () => props.visible,
  set: value => emit('update:visible', value)
})

const setFormRef = (value) => {
  if (props.formRef) {
    props.formRef.value = value
  }
}
</script>

<style lang="less">
.admin-action-dialog.el-dialog {
  margin-bottom: 0;
}
</style>
