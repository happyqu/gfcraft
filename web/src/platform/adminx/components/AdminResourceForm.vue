<template>
  <el-form
    :ref="setInnerFormRef"
    :model="model"
    :rules="submitRules"
    :validate-on-rule-change="false"
    :scroll-into-view-options="{ block: 'nearest' }"
    :label-width="isMobile ? 'auto' : '110px'"
    :label-position="labelPosition"
    class="admin-resource-form"
    @validate="handleFieldValidation"
  >
    <div v-if="visibleFormTips.length" class="admin-resource-form-tips">
      <el-alert
        v-for="(tip, index) in visibleFormTips"
        :key="`${tip.type || 'info'}-${index}`"
        :type="formTipType(tip.type)"
        effect="dark"
        :closable="Boolean(tip.closable)"
        :show-icon="Boolean(tip.showIcon)"
      >
        <template #title>
          <span class="admin-resource-form-tip">
            <strong v-if="tip.resolvedTitle">{{ tip.resolvedTitle }}</strong>
            <span>{{ tip.resolvedContent }}</span>
          </span>
        </template>
      </el-alert>
    </div>

    <template v-if="isTabsLayout">
      <el-tabs v-model="activeGroupKey" class="admin-resource-form-tabs">
        <el-tab-pane
          v-for="group in visibleGroups"
          :key="group.key"
          :label="group.title"
          :name="group.key"
        >
          <div v-if="group.description" class="form-group-description">{{ group.description }}</div>
          <AdminResourceFormFields v-bind="fieldRendererProps" :fields="group.fields" />
        </el-tab-pane>
      </el-tabs>
    </template>

    <template v-else-if="isStepLayout">
      <el-steps
        :active="activeStepIndex"
        finish-status="success"
        align-center
        class="admin-resource-form-steps"
      >
        <el-step
          v-for="group in visibleGroups"
          :key="group.key"
          :title="group.title"
          :description="group.description"
        />
      </el-steps>
      <div v-if="currentGroup?.description" class="form-group-description">{{ currentGroup.description }}</div>
      <AdminResourceFormFields
        v-if="currentGroup"
        v-bind="fieldRendererProps"
        :fields="currentGroup.fields"
      />
    </template>

    <AdminResourceFormFields
      v-else
      :column-groups="visibleColumnGroups"
      v-bind="fieldRendererProps"
      :fields="fields"
    />
  </el-form>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import AdminResourceFormFields from './AdminResourceFormFields.vue'
import { getVisibleFormTips } from '../utils/admin-resource-utils'

const props = defineProps({
  formSchema: Object,
  fields: {
    type: Array,
    default: () => []
  },
  model: {
    type: Object,
    required: true
  },
  rules: Object,
  isMobile: Boolean,
  labelPosition: {
    type: String,
    default: 'right'
  },
  scope: {
    type: String,
    default: 'form'
  },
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

const innerFormRef = ref(null)
const activeGroupKey = ref('')
const activeStepIndex = ref(0)

// Element Plus 的控件会在失焦或值变化时请求校验，表单统一决定何时显示错误。
const submitRules = computed(() => Object.fromEntries(
  Object.entries(props.rules || {}).map(([field, rules]) => [
    field,
    [rules].flat().map(rule => ({ ...rule, trigger: 'submit' }))
  ])
))

const layout = computed(() => props.formSchema?.layout || {})
const visibleFormTips = computed(() => getVisibleFormTips(props.formSchema?.tips, props.model))
const layoutType = computed(() => layout.value.type || 'default')
const isTabsLayout = computed(() => layoutType.value === 'tabs' && visibleGroups.value.length > 0)
const isStepLayout = computed(() => layoutType.value === 'steps' && visibleGroups.value.length > 0)
const columns = computed(() => props.isMobile ? 1 : Number(layout.value.columns || 1))
const fieldMap = computed(() => new Map(props.fields.map(field => [field.field, field])))
const visibleColumnGroups = computed(() => {
  const groups = layout.value.columnGroups || []
  if (!groups.length) {
    return []
  }
  const used = new Set()
  const result = groups
    .map((group, index) => {
      const fields = (group.fields || [])
        .map(fieldName => fieldMap.value.get(fieldName))
        .filter(Boolean)
      fields.forEach(field => used.add(field.field))
      return {
        key: group.key || `column-${index}`,
        span: Math.max(1, Math.min(24, Number(group.span || 24))),
        fields
      }
    })
    .filter(group => group.fields.length > 0)

  const remainingFields = props.fields.filter(field => !used.has(field.field))
  if (remainingFields.length) {
    result.push({
      key: '__default',
      span: 24,
      fields: remainingFields
    })
  }
  return result
})

const visibleGroups = computed(() => {
  const used = new Set()
  const groups = (layout.value.groups || [])
    .map((group, index) => {
      const fields = (group.fields || [])
        .map(fieldName => fieldMap.value.get(fieldName))
        .filter(Boolean)
      fields.forEach(field => used.add(field.field))
      return {
        key: group.key || `group-${index}`,
        title: group.title || `分组${index + 1}`,
        description: group.description || '',
        fields
      }
    })
    .filter(group => group.fields.length > 0)

  const remainingFields = props.fields.filter(field => !used.has(field.field))
  if (remainingFields.length) {
    groups.push({
      key: '__default',
      title: '其他信息',
      description: '',
      fields: remainingFields
    })
  }
  return groups
})

const currentGroup = computed(() => visibleGroups.value[activeStepIndex.value])
const canPrevStep = computed(() => isStepLayout.value && activeStepIndex.value > 0)
const canNextStep = computed(() => isStepLayout.value && activeStepIndex.value < visibleGroups.value.length - 1)

const formTipType = (type) => {
  if (['success', 'warning', 'error', 'info'].includes(type)) {
    return type
  }
  if (type === 'danger') {
    return 'error'
  }
  return 'info'
}

const fieldRendererProps = computed(() => ({
  model: props.model,
  columns: columns.value,
  scope: props.scope,
  getUploadAction: props.getUploadAction,
  getFormFieldProps: props.getFormFieldProps,
  getFormComponent: props.getFormComponent,
  getRemoteMethod: props.getRemoteMethod,
  isSelectLoading: props.isSelectLoading,
  isAreaField: props.isAreaField,
  isOptionField: props.isOptionField,
  getFieldOptions: props.getFieldOptions,
  optionBaseUrl: props.optionBaseUrl
}))

watch(visibleGroups, groups => {
  if (!groups.length) {
    activeGroupKey.value = ''
    activeStepIndex.value = 0
    return
  }
  if (!groups.some(group => group.key === activeGroupKey.value)) {
    activeGroupKey.value = groups[0].key
  }
  if (activeStepIndex.value >= groups.length) {
    activeStepIndex.value = groups.length - 1
  }
}, { immediate: true })

const setInnerFormRef = (el) => {
  innerFormRef.value = el
}

const fieldWatchers = new Map()

const stopWatchingField = (prop) => {
  fieldWatchers.get(prop)?.()
  fieldWatchers.delete(prop)
}

const handleFieldValidation = (prop, valid) => {
  if (valid) {
    stopWatchingField(prop)
    return
  }
  const field = innerFormRef.value?.getField(prop)
  if (!field || fieldWatchers.has(prop)) return

  // 只复查已报错的字段，同时覆盖复选框、日期范围等由模型更新的控件。
  const stop = watch(
    [() => innerFormRef.value?.getField(prop) === field, () => field.fieldValue],
    ([isMounted]) => {
      if (!isMounted) {
        stopWatchingField(prop)
        return
      }
      if (field.validateState === 'error') {
        field.validate('').catch(() => {})
      }
    },
    { deep: true }
  )
  fieldWatchers.set(prop, stop)
}

const stopWatchingFields = () => fieldWatchers.forEach((_stop, prop) => stopWatchingField(prop))
onBeforeUnmount(stopWatchingFields)

const validate = async () => {
  try {
    await innerFormRef.value?.validate()
    return true
  } catch (error) {
    await focusFirstInvalidField(error)
    throw error
  }
}

const clearValidate = () => {
  stopWatchingFields()
  innerFormRef.value?.clearValidate()
}

const validateCurrentStep = async () => {
  return currentGroup.value ? validate() : true
}

const prevStep = () => {
  if (canPrevStep.value) {
    activeStepIndex.value -= 1
  }
}

const nextStep = async () => {
  if (!canNextStep.value) {
    return
  }
  try {
    await validateCurrentStep()
  } catch {
    return
  }
  activeStepIndex.value += 1
}

const focusFirstInvalidField = async (error) => {
  const invalidFields = error?.fields || error
  const firstField = Object.keys(invalidFields || {})[0]
  if (!firstField) {
    return
  }
  if (isTabsLayout.value) {
    const group = visibleGroups.value.find(group => group.fields.some(field => field.field === firstField))
    if (group) activeGroupKey.value = group.key
  }
  await nextTick()
  innerFormRef.value?.scrollToField(firstField)
  innerFormRef.value?.getField(firstField)?.$el
    ?.querySelector('input:not([type="hidden"]):enabled, textarea:enabled, select:enabled, button:enabled, [tabindex="0"]')
    ?.focus({ preventScroll: true })
}

defineExpose({
  validate,
  clearValidate,
  validateCurrentStep,
  prevStep,
  nextStep,
  isStepLayout,
  canPrevStep,
  canNextStep
})
</script>

<style scoped lang="less">
@primary: #1677ff;
@primary-light: #e6f4ff;
@border-light: #f0f0f0;
@text-title: rgba(0, 0, 0, .88);
@text-label: rgba(0, 0, 0, .55);
@radius: 8px;

.admin-resource-form {
  :deep(.el-form-item:not(.is-divider)) {
    align-items: flex-start;
  }

  :deep(.el-form-item__label) {
    display: flex;
    align-items: center;
    min-height: 32px;
    height: auto;
    line-height: 1.2;
    white-space: normal;
    word-break: break-word;
  }

  &.el-form--label-right {
    :deep(.el-form-item__label) {
      justify-content: flex-end;
      text-align: right;
    }
  }

  &.el-form--label-left {
    :deep(.el-form-item__label) {
      justify-content: flex-start;
      text-align: left;
    }
  }

  &.el-form--label-top {
    :deep(.el-form-item__label) {
      display: block;
      min-height: 0;
      line-height: 1.4;
    }
  }
}

.admin-resource-form-tips {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 18px;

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

  strong {
    font-weight: 600;
  }
}

.admin-resource-form-tabs {
  margin-top: -4px;

  :deep(.el-tabs__header) {
    margin: 0 0 16px;
    padding: 0 16px;
    background: #fff;
    border: 1px solid @border-light;
    border-radius: @radius;
  }

  :deep(.el-tabs__item) {
    height: 46px;
    color: @text-label;
    font-weight: 500;
  }

  :deep(.el-tabs__item.is-active) {
    color: @primary;
    font-weight: 600;
  }

  :deep(.el-tabs__active-bar) {
    background-color: @primary;
  }
}

.admin-resource-form-steps {
  margin-bottom: 22px;
  padding: 18px 20px;
  background: #fff;
  border: 1px solid @border-light;
  border-radius: @radius;

  :deep(.el-step__title) {
    color: @text-title;
    font-size: 13px;
    font-weight: 500;
  }

  :deep(.el-step__title.is-process) {
    color: @primary;
    font-weight: 600;
  }
}

.form-group-description {
  margin: 0 0 16px;
  padding: 10px 12px;
  color: @text-label;
  font-size: 13px;
  line-height: 1.5;
  background: @primary-light;
  border: 1px solid #91caff;
  border-radius: 6px;
}
</style>
