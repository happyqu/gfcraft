<template>
  <el-dialog
    v-model="dialogVisibleModel"
    :title="dialogTitle"
    :width="dialogWidth"
    class="admin-resource-dialog"
    modal-class="admin-resource-centered-modal"
    align-center
    center
    @close="handleDialogClose"
  >
    <AdminResourceForm
      v-loading="formLoading"
      :ref="el => setFormRef('formRef', el)"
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
      :option-base-url="optionBaseUrl"
    />
    <template #footer>
      <span class="dialog-footer">
        <el-button @click="dialogVisibleModel = false">取消</el-button>
        <el-button v-if="formRefs.formRef.value?.isStepLayout" :disabled="!formRefs.formRef.value?.canPrevStep" @click="formRefs.formRef.value?.prevStep()">上一步</el-button>
        <el-button v-if="formRefs.formRef.value?.isStepLayout && formRefs.formRef.value?.canNextStep" type="primary" @click="formRefs.formRef.value?.nextStep()">下一步</el-button>
        <el-button type="primary" :loading="submitting || formLoading" @click="handleSubmit">确定</el-button>
      </span>
    </template>
  </el-dialog>

  <el-dialog
    v-model="detailVisibleModel"
    :title="`查看${schema?.title || ''}`"
    :width="dialogWidth"
    class="admin-resource-dialog"
    modal-class="admin-resource-centered-modal"
    align-center
    center
  >
    <el-descriptions :column="isMobile ? 1 : 2" border>
      <template v-for="field in detailFields" :key="field.field">
        <el-descriptions-item v-if="field.type === 'divider'" :span="isMobile ? 1 : 2" label="">
          <el-divider :content-position="field.props?.contentPosition || 'left'">
            {{ field.label }}
          </el-divider>
        </el-descriptions-item>
        <el-descriptions-item v-else>
          <template #label><span class="admin-description-label">{{ field.label }}</span></template>
          <AdminFieldDisplay
            :row="detailModel"
            :column="field"
            :value="detailModel[field.field]"
          />
        </el-descriptions-item>
      </template>
    </el-descriptions>
  </el-dialog>

  <el-dialog
    v-model="actionDialogVisibleModel"
    :title="currentAction?.label || '操作'"
    :width="dialogWidth"
    class="admin-resource-dialog"
    modal-class="admin-resource-centered-modal"
    align-center
    center
    @close="handleActionDialogClose"
    @closed="handleActionDialogClosed"
  >
    <AdminResourceForm
      :ref="el => setFormRef('actionFormRef', el)"
      :form-schema="currentAction?.form"
      :fields="visibleActionFormFields"
      :model="actionFormModel"
      :rules="actionFormRules"
      :label-position="formLabelPosition"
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
      :option-base-url="optionBaseUrl"
    />
    <template #footer>
      <span class="dialog-footer">
        <el-button @click="actionDialogVisibleModel = false">取消</el-button>
        <el-button v-if="formRefs.actionFormRef.value?.isStepLayout" :disabled="!formRefs.actionFormRef.value?.canPrevStep" @click="formRefs.actionFormRef.value?.prevStep()">上一步</el-button>
        <el-button v-if="formRefs.actionFormRef.value?.isStepLayout && formRefs.actionFormRef.value?.canNextStep" type="primary" @click="formRefs.actionFormRef.value?.nextStep()">下一步</el-button>
        <el-button type="primary" :loading="actionSubmitting" @click="handleActionSubmit">确定</el-button>
      </span>
    </template>
  </el-dialog>

  <el-dialog
    v-model="linkedDialogVisibleModel"
    :title="linkedResource?.title || '关联管理'"
    :width="linkedDialogWidth"
    :top="linkedDialogTop"
    :style="linkedDialogStyle"
    class="admin-resource-linked-dialog"
    destroy-on-close
    center
    @closed="emit('clear-linked-resource')"
  >
    <AdminResource
      v-if="linkedResource"
      embedded
      :embedded-path="linkedResource.path"
      :embedded-query="linkedResource.query"
      :resource-route="resourceRoute"
    />
  </el-dialog>

  <el-dialog
    v-model="externalFrameVisibleModel"
    :title="externalFrame?.title || '页面'"
    :width="externalFrameWidth"
    class="admin-resource-external-dialog"
    modal-class="admin-resource-centered-modal"
    align-center
    destroy-on-close
    center
    @close="externalFrameVisibleModel = false"
    @closed="emit('clear-external-frame')"
  >
    <iframe
      v-if="externalFrame?.url"
      :ref="setExternalFrameElement"
      class="admin-resource-external-frame"
      :src="externalFrame.url"
      :style="{ height: externalFrame.height || '72vh' }"
      :sandbox="externalFrame.sandbox || undefined"
      :referrerpolicy="externalFrame.referrerPolicy || undefined"
    />
  </el-dialog>
</template>

<script setup>
import { computed, defineAsyncComponent } from 'vue'
import AdminFieldDisplay from './AdminFieldDisplay.vue'
import AdminResourceForm from './AdminResourceForm.vue'

const AdminResource = defineAsyncComponent(() => import('../views/AdminResource.vue'))

const props = defineProps({
  dialogVisible: Boolean,
  detailVisible: Boolean,
  actionDialogVisible: Boolean,
  linkedDialogVisible: Boolean,
  externalFrameVisible: Boolean,
  dialogTitle: String,
  dialogWidth: String,
  linkedDialogWidth: String,
  isMobile: Boolean,
  formLabelPosition: String,
  submitting: Boolean,
  formLoading: Boolean,
  actionSubmitting: Boolean,
  schema: Object,
  resourceRoute: Object,
  formRefs: {
    type: Object,
    required: true
  },
  formModel: {
    type: Object,
    required: true
  },
  formRules: Object,
  visibleFormFields: {
    type: Array,
    default: () => []
  },
  detailModel: {
    type: Object,
    required: true
  },
  detailFields: {
    type: Array,
    default: () => []
  },
  currentAction: Object,
  actionFormModel: {
    type: Object,
    required: true
  },
  actionFormRules: Object,
  visibleActionFormFields: {
    type: Array,
    default: () => []
  },
  linkedResource: Object,
  externalFrame: Object,
  setExternalFrameElement: Function,
  externalFrameWidth: String,
  handleDialogClose: Function,
  handleSubmit: Function,
  handleActionDialogClose: Function,
  handleActionDialogClosed: Function,
  handleActionSubmit: Function,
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

const emit = defineEmits([
  'update:dialogVisible',
  'update:detailVisible',
  'update:actionDialogVisible',
  'update:linkedDialogVisible',
  'update:externalFrameVisible',
  'clear-linked-resource',
  'clear-external-frame'
])

const createVisibleModel = propName => computed({
  get: () => props[propName],
  set: value => emit(`update:${propName}`, value)
})

const dialogVisibleModel = createVisibleModel('dialogVisible')
const detailVisibleModel = createVisibleModel('detailVisible')
const actionDialogVisibleModel = createVisibleModel('actionDialogVisible')
const linkedDialogVisibleModel = createVisibleModel('linkedDialogVisible')
const externalFrameVisibleModel = createVisibleModel('externalFrameVisible')
const linkedDialogTop = computed(() => {
  if (!props.linkedResource?.height) {
    return '32px'
  }
  return `max(32px, calc((100vh - ${props.linkedResource.height} - 57px) / 2))`
})
const linkedDialogStyle = computed(() => ({
  '--admin-resource-linked-height': props.linkedResource?.height || 'auto',
  '--admin-resource-linked-max-height': 'calc(100vh - 168px)'
}))

// 表单 ref 仍交给 useAdminResource 持有，提交校验逻辑不用跨组件搬迁。
const setFormRef = (name, el) => {
  if (props.formRefs[name]) {
    props.formRefs[name].value = el
  }
}
</script>

<style lang="less">
@import '../styles/admin-dialog.less';

.admin-resource-linked-dialog.el-dialog,
.admin-resource-external-dialog.el-dialog {
  .el-dialog__body {
    padding: 0;
    background: #f0f2f5;
  }
}

.admin-resource-linked-dialog.el-dialog {
  .el-dialog__body {
    height: var(--admin-resource-linked-height);
    max-height: var(--admin-resource-linked-max-height);
    overflow: auto;
  }
}

.admin-resource-external-frame {
  display: block;
  width: 100%;
  min-height: 420px;
  border: 0;
  background: #fff;
}
</style>
