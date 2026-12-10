<template>
  <div class="admin-form-resource">
    <div class="admin-form-resource__header">
      <div>
        <h2>{{ schema?.title || '配置表单' }}</h2>
      </div>
      <div class="admin-form-resource__actions">
        <el-button :disabled="loading || submitting" @click="handleReset">重置</el-button>
        <el-button v-if="formRef?.isStepLayout" :disabled="!formRef?.canPrevStep" @click="formRef?.prevStep()">上一步</el-button>
        <el-button v-if="formRef?.isStepLayout && formRef?.canNextStep" type="primary" @click="formRef?.nextStep()">下一步</el-button>
        <el-button v-if="canSubmit" type="primary" :loading="submitting" @click="handleSubmit">保存</el-button>
      </div>
    </div>

    <el-alert
      v-if="loadError"
      class="admin-form-resource__alert"
      type="error"
      :title="loadError"
      show-icon
      :closable="false"
    />

    <el-skeleton v-if="loading" :rows="8" animated />
    <AdminResourceForm
      v-else
      ref="formRef"
      class="admin-form-resource__form"
      :form-schema="schema?.form"
      :fields="visibleFormFields"
      :model="formModel"
      :rules="formRules"
      :label-position="formLabelPosition"
      :is-mobile="isMobile"
      scope="form"
      :get-upload-action="getUploadAction"
      :get-form-field-props="getFormFieldProps"
      :get-form-component="getFormComponent"
      :get-remote-method="getRemoteMethod"
      :is-select-loading="isSelectLoading"
      :is-area-field="isAreaField"
      :is-option-field="isOptionField"
      :get-field-options="getFieldOptions"
    />
  </div>
</template>

<script setup>
import AdminResourceForm from '../components/AdminResourceForm.vue'
import { useAdminFormResource } from '../composables/useAdminFormResource'

defineOptions({
  name: 'AdminFormResource'
})

const {
  isMobile,
  formLabelPosition,
  loading,
  submitting,
  loadError,
  schema,
  canSubmit,
  formRef,
  formModel,
  visibleFormFields,
  formRules,
  handleSubmit,
  handleReset,
  getUploadAction,
  getFormFieldProps,
  getFormComponent,
  getRemoteMethod,
  isSelectLoading,
  isAreaField,
  isOptionField,
  getFieldOptions
} = useAdminFormResource()
</script>

<style scoped lang="less">
@primary: #1677ff;
@primary-light: #e6f4ff;
@bg-page: #f0f2f5;
@bg-card: #ffffff;
@border: #d9d9d9;
@border-light: #f0f0f0;
@text-title: rgba(0, 0, 0, .88);
@text-body: rgba(0, 0, 0, .72);
@text-label: rgba(0, 0, 0, .55);
@shadow-sm: 0 1px 2px rgba(0, 0, 0, .03);
@radius: 8px;
@radius-sm: 6px;

.admin-form-resource {
  min-height: calc(100vh - 84px);
  background: @bg-page;
  color: @text-body;
}

.admin-form-resource__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 16px;
  padding: 16px 20px;
  background: @bg-card;
  border: 1px solid @border-light;
  border-radius: @radius;
  box-shadow: @shadow-sm;

  h2 {
    margin: 0;
    color: @text-title;
    font-size: 20px;
    font-weight: 600;
    line-height: 1.4;
    letter-spacing: 0;
  }
}

.admin-form-resource__actions {
  display: flex;
  flex-shrink: 0;
  gap: 8px;

  :deep(.el-button) {
    border-radius: @radius-sm;
  }

  :deep(.el-button--primary) {
    background: @primary;
    border-color: @primary;
    box-shadow: 0 2px 0 rgba(5, 145, 255, .1);

    &:hover {
      background: #4096ff;
      border-color: #4096ff;
    }
  }
}

.admin-form-resource__alert {
  margin-bottom: 16px;
}

.admin-form-resource__form {
  max-width: 880px;
  padding: 20px 20px 8px;
  background: @bg-card;
  border: 1px solid @border-light;
  border-radius: @radius;
  box-shadow: @shadow-sm;

  :deep(.el-form-item__label) {
    color: @text-label;
    font-weight: 500;
  }

  :deep(.el-input__wrapper),
  :deep(.el-select__wrapper),
  :deep(.el-textarea__inner),
  :deep(.el-input-number .el-input__wrapper),
  :deep(.el-date-editor.el-input__wrapper),
  :deep(.el-cascader .el-input__wrapper) {
    border-radius: @radius-sm;
    box-shadow: 0 0 0 1px @border inset;
    transition: box-shadow .2s, background-color .2s;

    &:hover,
    &.is-focus,
    &.is-focused {
      box-shadow: 0 0 0 1px @primary inset;
    }
  }
}

.form-field-help {
  width: 100%;
  margin-top: 4px;
  color: @text-label;
  font-size: 12px;
  line-height: 1.4;
}

@media (max-width: 768px) {
  .admin-form-resource__header {
    align-items: stretch;
    flex-direction: column;
  }

  .admin-form-resource__actions {
    flex-wrap: wrap;
    justify-content: flex-start;
  }

  .admin-form-resource__form {
    max-width: none;
    padding: 16px 12px 4px;
  }
}
</style>
