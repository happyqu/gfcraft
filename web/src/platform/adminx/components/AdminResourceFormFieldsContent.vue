<template>
  <div class="admin-resource-form-fields-content">
    <template v-for="field in fields" :key="field.field">
      <div v-if="tipLayout?.before.get(field.field)?.length" class="admin-resource-form-inline-tips">
        <AdminFormTip
          v-for="tip in tipLayout.before.get(field.field)"
          :key="tip.renderKey"
          :tip="tip"
          :model="model"
          @close="dismissTip?.(tip.id)"
        />
      </div>
      <el-form-item
        :label="field.type === 'divider' ? '' : field.label"
        :prop="isSubmitIgnoredField(field) ? undefined : field.field"
        :class="{ 'is-full': isFullField(field), 'is-json-block': isJsonBlock(field), 'is-divider': field.type === 'divider', 'is-display': field.type === 'display' }"
      >
        <el-divider v-if="field.type === 'divider'" :content-position="field.props?.contentPosition || 'left'">
          {{ field.label }}
        </el-divider>
        <template v-else>
          <div class="admin-field-control-row">
            <div v-if="field.type === 'display'" class="admin-display-field">
              <div
                v-if="field.props?.html"
                class="admin-display-field__html"
                v-html="getDisplayContent(field)"
              />
              <div v-else class="admin-display-field__text">{{ getDisplayContent(field) }}</div>
            </div>
            <AdminImageInput
              v-else-if="field.type === 'image'"
              v-model="model[field.field]"
              :action="getUploadAction(field)"
              lazy
              :removable="field.removable"
              v-bind="getFormFieldProps(field)"
            />
            <AdminImagesInput
              v-else-if="field.type === 'images'"
              v-model="model[field.field]"
              :action="getUploadAction(field)"
              lazy
              :removable="field.removable"
              v-bind="getFormFieldProps(field)"
            />
            <AdminFileInput
              v-else-if="field.type === 'file' || field.type === 'files'"
              v-model="model[field.field]"
              :action="getUploadAction(field)"
              :removable="field.removable"
              v-bind="getFormFieldProps(field)"
            />
            <AdminTransferInput
              v-else-if="field.type === 'transfer'"
              v-model="model[field.field]"
              :options="getFieldOptions(field, model, scope)"
              v-bind="getFormFieldProps(field)"
            />
            <AdminAreaCascader
              v-else-if="isAreaField(field)"
              :field="field"
              :model="model"
              :control-props="getFormFieldProps(field)"
            />
            <AdminCascaderInput
              v-else-if="field.type === 'cascader'"
              v-model="model[field.field]"
              :field="field"
              :options="getFieldOptions(field, model, scope)"
              :control-props="getFormFieldProps(field)"
            />
            <AdminDateRangeInput
              v-else-if="isDateRangeField(field)"
              :field="field"
              :model="model"
              :picker-props="getFormFieldProps(field)"
            />
            <div v-else-if="field.type === 'checkbox'" class="admin-checkbox-field">
              <div
                v-if="field.props?.checkAll && getCheckboxOptions(field).length > 1"
                class="admin-checkbox-toolbar"
              >
                <el-checkbox
                  :disabled="getFormFieldProps(field).disabled || !getEnabledCheckboxOptions(field).length"
                  :model-value="isCheckboxAllChecked(field)"
                  :indeterminate="isCheckboxIndeterminate(field)"
                  @change="checked => handleCheckboxCheckAll(field, checked)"
                >
                  全选
                </el-checkbox>
              </div>
              <el-checkbox-group
                v-model="model[field.field]"
                class="admin-checkbox-group"
                v-bind="getFormFieldProps(field)"
              >
                <el-checkbox
                  v-for="option in getCheckboxOptions(field)"
                  :key="String(option.value)"
                  :value="option.value"
                  :disabled="option.disabled"
                >
                  {{ option.label }}
                </el-checkbox>
              </el-checkbox-group>
            </div>
            <AdminKeyValueInput
              v-else-if="field.type === 'key_value'"
              v-model="model[field.field]"
              v-bind="getFormFieldProps(field)"
            />
            <AdminEmbedsInput
              v-else-if="field.type === 'embeds'"
              v-model="model[field.field]"
              :upload-action="getUploadAction(field)"
              v-bind="getFormFieldProps(field)"
            />
            <AdminListInput
              v-else-if="field.type === 'list'"
              v-model="model[field.field]"
              v-bind="getFormFieldProps(field)"
            />
            <AdminTableInput
              v-else-if="field.type === 'table'"
              v-model="model[field.field]"
              :upload-action="getUploadAction(field)"
              :field-name="field.field"
              :option-base-url="optionBaseUrl"
              v-bind="getFormFieldProps(field)"
            />
            <AdminHasManyInput
              v-else-if="field.type === 'has_many'"
              v-model="model[field.field]"
              :upload-action="getUploadAction(field)"
              :field-name="field.field"
              :parent-model="model"
              :option-base-url="optionBaseUrl"
              v-bind="getFormFieldProps(field)"
            />
            <AdminHasOneInput
              v-else-if="field.type === 'has_one'"
              v-model="model[field.field]"
              :upload-action="getUploadAction(field)"
              v-bind="getFormFieldProps(field)"
            />
            <component
              :is="getFormComponent(field)"
              v-else
              v-model="model[field.field]"
              v-bind="getFormFieldProps(field)"
              :remote-method="getRemoteMethod(field, model, scope)"
              :loading="isSelectLoading(field, scope)"
            >
              <template v-if="isOptionField(field)">
                <el-option
                  v-for="option in getFieldOptions(field, model, scope)"
                  :key="String(option.value)"
                  :label="option.label"
                  :value="option.value"
                  :disabled="option.disabled"
                />
              </template>
            </component>
          </div>
          <div v-if="field.help" class="form-field-help">{{ field.help }}</div>
        </template>
      </el-form-item>
      <div v-if="tipLayout?.after.get(field.field)?.length" class="admin-resource-form-inline-tips">
        <AdminFormTip
          v-for="tip in tipLayout.after.get(field.field)"
          :key="tip.renderKey"
          :tip="tip"
          :model="model"
          @close="dismissTip?.(tip.id)"
        />
      </div>
    </template>
  </div>
</template>

<script setup>
import { defineAsyncComponent } from 'vue'
import AdminFormTip from './AdminFormTip.vue'
import AdminCascaderInput from './AdminCascaderInput.vue'
import AdminDateRangeInput from './AdminDateRangeInput.vue'
import AdminFileInput from './AdminFileInput.vue'
import AdminImageInput from './AdminImageInput.vue'
import AdminImagesInput from './AdminImagesInput.vue'
import AdminTransferInput from './AdminTransferInput.vue'
import AdminKeyValueInput from './AdminKeyValueInput.vue'
import AdminEmbedsInput from './AdminEmbedsInput.vue'
import AdminListInput from './AdminListInput.vue'
import AdminTableInput from './AdminTableInput.vue'
import AdminHasManyInput from './AdminHasManyInput.vue'
import AdminHasOneInput from './AdminHasOneInput.vue'
import { isDateRangeField } from '../utils/admin-form-utils'

// 仅在表单实际包含地区字段时加载地区数据。
const AdminAreaCascader = defineAsyncComponent(() => import('./AdminAreaCascader.vue'))

const props = defineProps({
  fields: {
    type: Array,
    default: () => []
  },
  model: {
    type: Object,
    required: true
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

const isFullField = (field) => {
  return ['textarea', 'image', 'images', 'file', 'files', 'transfer', 'divider', 'cascader', 'date_range', 'datetime_range', 'time_range', 'month', 'key_value', 'embeds', 'list', 'table', 'has_many', 'has_one'].includes(field.type) || field.props?.span === 'full'
}

const JSON_TYPES = ['key_value', 'embeds', 'list', 'table', 'has_many', 'has_one']

const isJsonBlock = (field) => {
  return JSON_TYPES.includes(field.type)
}

const isSubmitIgnoredField = (field) => {
  return ['divider', 'display'].includes(field.type)
}

const getDisplayContent = (field) => {
  const modelValue = props.model?.[field.field]
  if (modelValue !== undefined && modelValue !== null && modelValue !== '') {
    return modelValue
  }
  const content = field.props?.content ?? field.default ?? ''
  if (content === undefined || content === null) {
    return ''
  }
  return content
}

const normalizeCheckboxValue = (value) => Array.isArray(value) ? value : []

const getCheckboxOptions = (field) => {
  return props.getFieldOptions?.(field, props.model, props.scope) || []
}

const getEnabledCheckboxOptions = (field) => {
  return getCheckboxOptions(field).filter(option => !option.disabled)
}

const isCheckboxAllChecked = (field) => {
  const options = getEnabledCheckboxOptions(field)
  const selected = new Set(normalizeCheckboxValue(props.model[field.field]).map(item => String(item)))
  return options.length > 0 && options.every(option => selected.has(String(option.value)))
}

const isCheckboxIndeterminate = (field) => {
  const options = getEnabledCheckboxOptions(field)
  const selected = new Set(normalizeCheckboxValue(props.model[field.field]).map(item => String(item)))
  const selectedCount = options.filter(option => selected.has(String(option.value))).length
  return selectedCount > 0 && selectedCount < options.length
}

const handleCheckboxCheckAll = (field, checked) => {
  const enabledValues = getEnabledCheckboxOptions(field).map(option => option.value)
  const enabledValueSet = new Set(enabledValues.map(item => String(item)))
  const disabledSelectedValues = normalizeCheckboxValue(props.model[field.field])
    .filter(value => !enabledValueSet.has(String(value)))

  props.model[field.field] = checked
    ? [...disabledSelectedValues, ...enabledValues]
    : disabledSelectedValues
}
</script>

<style scoped lang="less">
@border-light: #f0f0f0;
@text-title: rgba(0, 0, 0, .88);
@text-label: rgba(0, 0, 0, .55);

.admin-resource-form-inline-tips {
  grid-column: 1 / -1;
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 18px;
  min-width: 0;

  &:empty {
    display: none;
  }
}

.admin-resource-form-fields-content {
  display: contents;
  min-width: 0;

  :deep(.el-form-item) {
    min-width: 0;
  }

  :deep(.el-form-item.is-full) {
    grid-column: 1 / -1;
  }

  :deep(.el-form-item.is-divider) {
    margin: 8px 0 18px;

    .el-form-item__content {
      margin-left: 0 !important;
    }

    .el-divider__text {
      color: @text-title;
      font-weight: 600;
    }
  }

  :deep(.el-form-item.is-display) {
    .el-form-item__content {
      min-width: 0;
    }
  }

  :deep(.el-form-item__content) {
    align-items: flex-start;
    flex-direction: column;
  }

  > :deep(.el-form-item:not(.is-divider, .is-display)) {
    margin-bottom: 8px;

    > .el-form-item__content {
      display: grid;
      grid-template-columns: minmax(0, 1fr);
      grid-template-rows: auto minmax(18px, auto);
      align-items: start;

      > .admin-field-control-row {
        grid-area: 1 / 1;
      }

      // 说明和错误共用一行，隐藏说明时仍保留它原本占用的高度。
      > .form-field-help,
      > .el-form-item__error {
        grid-area: 2 / 1;
        margin: 0;
        padding-top: 2px;
        font-size: 12px;
        line-height: 16px;
        overflow-wrap: anywhere;
      }

      > .el-form-item__error {
        position: static;
      }

      &:has(> .el-form-item__error) > .form-field-help {
        visibility: hidden;
      }
    }
  }

  :deep(.el-form-item.is-json-block) {
    margin-top: 20px;
    padding-top: 16px;
    border-top: 1px solid @border-light;

    &:first-child {
      margin-top: 0;
      padding-top: 0;
      border-top: none;
    }

    > .el-form-item__label {
      font-size: 14px;
      font-weight: 600;
      color: @text-title;
      text-align: left !important;
      line-height: 1.2;
    }

    > .el-form-item__content {
      margin-left: 0 !important;
    }
  }
}

.admin-field-control-row {
  display: flex;
  align-items: center;
  width: 100%;
  min-height: 32px;
  min-width: 0;
}

.form-field-help {
  width: 100%;
  margin-top: 4px;
  color: @text-label;
  font-size: 12px;
  line-height: 1.4;
  overflow-wrap: anywhere;
}

.admin-display-field {
  width: 100%;
  min-height: 32px;
  padding: 5px 0;
  color: rgba(0, 0, 0, .72);
  line-height: 1.6;
  word-break: break-word;
}

.admin-display-field__text,
.admin-display-field__html {
  max-width: 100%;
}

.admin-checkbox-field {
  width: 100%;
}

.admin-checkbox-toolbar {
  display: flex;
  align-items: center;
  min-height: 22px;
  margin-bottom: 2px;
  line-height: 1;

  :deep(.el-checkbox) {
    height: 22px;
    margin-right: 0;
  }
}

.admin-checkbox-group {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 14px;
  align-items: center;

  :deep(.el-checkbox) {
    height: 24px;
    margin-right: 0;
  }

  :deep(.el-checkbox__label) {
    padding-left: 6px;
  }
}
</style>
