<template>
  <span v-if="isHtmlDisplay" class="admin-field-html-display" v-html="value ?? ''"></span>
  <el-tooltip
    v-else-if="isOptionDisplay && isTextLimited"
    :content="fullDisplayText"
    placement="top"
  >
    <el-tag :type="option?.disabled ? 'info' : 'primary'" class="admin-field-limited">
      {{ limitedDisplayText }}
    </el-tag>
  </el-tooltip>
  <el-tag v-else-if="isOptionDisplay" :type="option?.disabled ? 'info' : 'primary'">
    {{ fullDisplayText }}
  </el-tag>
  <div v-else-if="column.type === 'label' && labelItems.length" class="admin-field-labels">
    <el-tag
      v-for="(item, index) in labelItems"
      :key="`${item}-${index}`"
      :type="labelType(item)"
    >
      {{ item }}
    </el-tag>
  </div>
  <span v-else-if="column.type === 'label'"></span>
  <el-image
    v-else-if="isImageDisplay && imageItems.length === 1"
    :src="imageItems[0]"
    :preview-src-list="imageItems"
    fit="cover"
    class="admin-field-image"
    :style="imageStyle"
  />
  <div v-else-if="isImageDisplay && imageItems.length > 1" class="admin-field-images">
    <el-image
      v-for="(src, index) in imageItems.slice(0, 3)"
      :key="`${src}-${index}`"
      :src="src"
      :preview-src-list="imageItems"
      :initial-index="index"
      fit="cover"
      class="admin-field-image"
      :style="imageStyle"
    />
    <el-tag v-if="imageItems.length > 3" size="small" type="info">+{{ imageItems.length - 3 }}</el-tag>
  </div>
  <span v-else-if="isImageDisplay"></span>
  <el-tooltip
    v-else-if="isQRCodeDisplay && qrCodeDataUrl"
    placement="top"
    popper-class="admin-field-qrcode-tooltip"
  >
    <template #content>
      <div class="admin-field-qrcode-preview">
        <img :src="qrCodeDataUrl" alt="QR Code" :style="qrCodePreviewStyle" />
        <div class="admin-field-qrcode-preview__text">{{ fullDisplayText }}</div>
      </div>
    </template>
    <el-image
      :src="qrCodeDataUrl"
      :preview-src-list="[qrCodeDataUrl]"
      fit="contain"
      class="admin-field-qrcode"
      :style="qrCodeStyle"
    />
  </el-tooltip>
  <span v-else-if="isQRCodeDisplay"></span>
  <el-tooltip
    v-else-if="column.type === 'link' && value && isTextLimited"
    :content="fullDisplayText"
    placement="top"
  >
    <el-link :href="linkHref" target="_blank" type="primary" class="admin-field-limited">
      {{ limitedDisplayText }}
    </el-link>
  </el-tooltip>
  <el-link v-else-if="column.type === 'link' && value" :href="linkHref" target="_blank" type="primary">
    {{ fullDisplayText }}
  </el-link>
  <span v-else-if="column.type === 'link'"></span>
  <el-link
    v-else-if="column.type === 'file' && value"
    :href="fileUrl(value)"
    :download="fileName(value)"
    target="_blank"
    type="primary"
  >
    {{ fileName(value) }}
  </el-link>
  <span v-else-if="column.type === 'file'"></span>
  <div v-else-if="column.type === 'files' && fileItems.length" class="admin-field-files">
    <el-link
      v-for="(file, index) in fileItems"
      :key="`${file}-${index}`"
      :href="fileUrl(file)"
      :download="fileName(file)"
      target="_blank"
      type="primary"
    >
      {{ fileName(file) }}
    </el-link>
  </div>
  <span v-else-if="column.type === 'files'"></span>
  <el-tooltip
    v-else-if="isAreaDisplay && isTextLimited"
    :content="fullDisplayText"
    placement="top"
  >
    <span class="admin-field-limited">{{ limitedDisplayText }}</span>
  </el-tooltip>
  <span v-else-if="isAreaDisplay">{{ fullDisplayText }}</span>
  <el-switch
    v-else-if="column.type === 'switch' || column.type === 'boolean'"
    :model-value="switchValue"
    :active-value="switchActiveValue"
    :inactive-value="switchInactiveValue"
    disabled
  />
  <span
    v-else-if="column.type === 'bool'"
    class="admin-field-bool"
    :class="boolValue ? 'admin-field-bool--true' : 'admin-field-bool--false'"
  >
    {{ boolValue ? '✓' : '✗' }}
  </span>
  <span v-else-if="isDotDisplay" class="admin-field-dot-display">
    <span class="admin-field-dot" :class="`admin-field-dot--${dotType}`"></span>
    <span>{{ fullDisplayText }}</span>
  </span>
  <el-descriptions
    v-else-if="isKeyValueDisplay"
    :column="1"
    border
    size="small"
    class="admin-field-json-display"
  >
    <el-descriptions-item v-for="(val, key) in objectValue" :key="key">
      <template #label><span class="admin-description-label">{{ key }}</span></template>
      {{ val }}
    </el-descriptions-item>
  </el-descriptions>
  <el-descriptions
    v-else-if="isEmbedsDisplay"
    :column="1"
    border
    size="small"
    class="admin-field-json-display"
  >
    <el-descriptions-item v-for="subField in embedFields" :key="subField.name">
      <template #label><span class="admin-description-label">{{ subField.label }}</span></template>
      {{ objectValue[subField.name] ?? '' }}
    </el-descriptions-item>
  </el-descriptions>
  <div v-else-if="isListDisplay" class="admin-field-list">
    <el-tag v-for="item in listValue" :key="item" size="small">{{ item }}</el-tag>
  </div>
  <el-table
    v-else-if="isTableDisplay"
    :data="tableValue"
    size="small"
    border
    class="admin-field-json-display"
  >
    <el-table-column v-for="col in tableColumns" :key="col.name" :prop="col.name" :label="col.label" />
  </el-table>
  <span v-else-if="isCopyable" class="admin-field-copyable">
    <el-tooltip
      v-if="isTextLimited"
      :content="fullDisplayText"
      placement="top"
    >
      <span class="admin-field-limited">{{ limitedDisplayText }}</span>
    </el-tooltip>
    <span v-else>{{ fullDisplayText }}</span>
    <el-tooltip content="复制" placement="top">
      <el-button
        class="admin-field-copyable__button"
        link
        type="primary"
        :disabled="!fullDisplayText"
        @click.stop="copyText"
      >
        <el-icon><CopyDocument /></el-icon>
      </el-button>
    </el-tooltip>
  </span>
  <el-tooltip
    v-else-if="isTextLimited"
    :content="fullDisplayText"
    placement="top"
  >
    <span class="admin-field-limited">{{ limitedDisplayText }}</span>
  </el-tooltip>
  <span v-else>{{ fullDisplayText }}</span>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { CopyDocument } from '@element-plus/icons-vue'
import QRCode from 'qrcode'

const props = defineProps({
  value: {
    type: null,
    default: ''
  },
  column: {
    type: Object,
    required: true
  },
  row: {
    type: Object,
    default: () => ({})
  }
})

const isOptionDisplay = computed(() => ['tag', 'radio', 'select'].includes(props.column.type))
const isHtmlDisplay = computed(() => props.column.props?.html === true)
const isAreaDisplay = computed(() => props.column.type === 'cascader' && props.column.props?.area === true)
const isImageDisplay = computed(() => props.column.type === 'image' || props.column.type === 'images')
const isQRCodeDisplay = computed(() => props.column.type === 'qrcode')
const areaText = computed(() => {
  const fields = props.column.props?.targetFields || []
  return fields
    .map(field => props.row?.[field])
    .filter(value => value !== undefined && value !== null && value !== '')
    .join(' / ')
})
const option = computed(() => {
  return (props.column.options || []).find(item => String(item.value) === String(props.value))
})
const hasOptions = computed(() => Array.isArray(props.column.options) && props.column.options.length > 0)
const limit = computed(() => {
  const value = Number(props.column.props?.limit || 0)
  return Number.isFinite(value) && value > 0 ? Math.floor(value) : 0
})
const fullDisplayText = computed(() => {
  if (isAreaDisplay.value) return areaText.value
  if (hasOptions.value) return String(option.value?.label ?? props.column.props?.optionDefault ?? props.value ?? '')
  return String(props.value ?? '')
})
const displayChars = computed(() => Array.from(fullDisplayText.value))
const isTextLimited = computed(() => limit.value > 0 && displayChars.value.length > limit.value)
const limitedDisplayText = computed(() => {
  if (!isTextLimited.value) return fullDisplayText.value
  return `${displayChars.value.slice(0, limit.value).join('')}...`
})
const linkHref = computed(() => String(props.column.props?.href || props.value || ''))
const switchActiveValue = computed(() => props.column.props?.activeValue ?? 1)
const switchInactiveValue = computed(() => props.column.props?.inactiveValue ?? 0)
const switchValue = computed(() => {
  if (String(props.value) === String(switchActiveValue.value) || props.value === true) {
    return switchActiveValue.value
  }
  return switchInactiveValue.value
})
const boolValue = computed(() => {
  const mapped = props.column.props?.boolValues?.[String(props.value)]
  if (typeof mapped === 'boolean') return mapped
  if (typeof props.value === 'boolean') return props.value
  if (typeof props.value === 'number') return props.value !== 0
  const text = String(props.value ?? '').trim().toLowerCase()
  return ['1', 'true', 'yes', 'y', 'on'].includes(text)
})
const isDotDisplay = computed(() => props.column.props?.dot === true)
const dotType = computed(() => {
  const type = props.column.props?.dotTypes?.[String(props.value)] || props.column.props?.dotDefault || 'primary'
  return ['danger', 'info', 'primary', 'success', 'warning'].includes(type) ? type : 'primary'
})
const isKeyValueDisplay = computed(() => props.column.type === 'key_value')
const isEmbedsDisplay = computed(() => props.column.type === 'embeds')
const isListDisplay = computed(() => props.column.type === 'list')
const isTableDisplay = computed(() => props.column.type === 'table')
const isCopyable = computed(() => props.column.props?.copyable === true)
const objectValue = computed(() => {
  const val = props.value
  if (val && typeof val === 'object' && !Array.isArray(val)) {
    return val
  }
  if (typeof val === 'string') {
    try { return JSON.parse(val) } catch { return {} }
  }
  return {}
})
const listValue = computed(() => {
  const val = props.value
  if (Array.isArray(val)) return val
  if (typeof val === 'string') {
    try { const parsed = JSON.parse(val); return Array.isArray(parsed) ? parsed : [] } catch { return [] }
  }
  return []
})
const imageItems = computed(() => normalizeMediaList(props.value).map(resolveImageUrl).filter(Boolean))
const labelItems = computed(() => normalizeLabelList(props.value))
const imageStyle = computed(() => {
  const style = {}
  const width = Number(props.column.props?.width || 0)
  const height = Number(props.column.props?.height || 0)
  if (Number.isFinite(width) && width > 0) {
    style.width = `${Math.floor(width)}px`
  }
  if (Number.isFinite(height) && height > 0) {
    style.height = `${Math.floor(height)}px`
  }
  return style
})
const qrCodeDataUrl = ref('')
const qrCodeSize = computed(() => normalizePositiveNumber(props.column.props?.size || props.column.props?.width, 48))
const qrCodePreviewSize = computed(() => normalizePositiveNumber(props.column.props?.previewSize, 180))
const qrCodeStyle = computed(() => ({
  width: `${qrCodeSize.value}px`,
  height: `${qrCodeSize.value}px`
}))
const qrCodePreviewStyle = computed(() => ({
  width: `${qrCodePreviewSize.value}px`,
  height: `${qrCodePreviewSize.value}px`
}))
const fileItems = computed(() => listValue.value.filter(Boolean))
const tableValue = computed(() => {
  const val = props.value
  if (Array.isArray(val)) return val
  if (typeof val === 'string') {
    try { const parsed = JSON.parse(val); return Array.isArray(parsed) ? parsed : [] } catch { return [] }
  }
  return []
})
const embedFields = computed(() => props.column.props?.fields || [])
const tableColumns = computed(() => props.column.props?.columns || [])

let qrCodeRequestId = 0
watch(
  () => [isQRCodeDisplay.value, fullDisplayText.value, qrCodePreviewSize.value, props.column.props?.margin, props.column.props?.errorCorrectionLevel],
  async () => {
    const requestId = ++qrCodeRequestId
    qrCodeDataUrl.value = ''
    if (!isQRCodeDisplay.value || !fullDisplayText.value) {
      return
    }
    try {
      const dataUrl = await QRCode.toDataURL(fullDisplayText.value, {
        errorCorrectionLevel: props.column.props?.errorCorrectionLevel || 'M',
        margin: normalizePositiveNumber(props.column.props?.margin, 1),
        width: qrCodePreviewSize.value
      })
      if (requestId === qrCodeRequestId) {
        qrCodeDataUrl.value = dataUrl
      }
    } catch {
      if (requestId === qrCodeRequestId) {
        qrCodeDataUrl.value = ''
      }
    }
  },
  { immediate: true }
)

function fileUrl(value) {
  if (value && typeof value === 'object') {
    return value.url || value.path || value.value || ''
  }
  return String(value || '')
}

function normalizeMediaList(value) {
  if (Array.isArray(value)) return value.filter(Boolean)
  if (value && typeof value === 'object') return [value]
  if (typeof value === 'string') {
    const text = value.trim()
    if (!text) return []
    if (text.startsWith('[')) {
      try {
        const parsed = JSON.parse(text)
        return Array.isArray(parsed) ? parsed.filter(Boolean) : []
      } catch {
        return []
      }
    }
    return [text]
  }
  return []
}

function normalizeLabelList(value) {
  if (Array.isArray(value)) return value.map(item => String(item ?? '')).filter(Boolean)
  if (value && typeof value === 'object') return Object.values(value).map(item => String(item ?? '')).filter(Boolean)
  if (typeof value === 'string') {
    const text = value.trim()
    if (!text) return []
    if (text.startsWith('[')) {
      try {
        const parsed = JSON.parse(text)
        return Array.isArray(parsed) ? parsed.map(item => String(item ?? '')).filter(Boolean) : []
      } catch {
        return []
      }
    }
    return [text]
  }
  if (value === undefined || value === null) return []
  return [String(value)]
}

function labelType(value) {
  const mapped = props.column.props?.types?.[String(value)]
  const type = mapped || props.column.props?.type || 'success'
  return type === 'default' ? '' : type
}

function resolveImageUrl(value) {
  let url = ''
  if (value && typeof value === 'object') {
    url = value.url || value.path || value.value || ''
  } else {
    url = String(value || '')
  }
  if (!url || isAbsoluteUrl(url)) {
    return url
  }
  const baseURL = String(props.column.props?.baseURL || '').replace(/\/+$/, '')
  if (!baseURL) {
    return url
  }
  return `${baseURL}/${url.replace(/^\/+/, '')}`
}

function isAbsoluteUrl(value) {
  return /^(https?:)?\/\//i.test(value) || /^(data|blob):/i.test(value)
}

function normalizePositiveNumber(value, fallback) {
  const number = Number(value)
  if (!Number.isFinite(number) || number <= 0) {
    return fallback
  }
  return Math.floor(number)
}

function fileName(value) {
  if (value && typeof value === 'object') {
    return value.name || fileName(fileUrl(value))
  }
  const url = String(value || '')
  if (!url) return ''
  if (url.startsWith('data:')) return 'file'
  const pathname = url.split('?')[0].split('#')[0]
  return decodeURIComponent(pathname.split('/').pop() || 'file')
}

async function copyText() {
  const text = fullDisplayText.value
  if (!text) return
  try {
    if (navigator?.clipboard?.writeText) {
      await navigator.clipboard.writeText(text)
    } else {
      fallbackCopyText(text)
    }
    ElMessage.success('已复制')
  } catch {
    ElMessage.error('复制失败')
  }
}

function fallbackCopyText(text) {
  const textarea = document.createElement('textarea')
  textarea.value = text
  textarea.setAttribute('readonly', 'readonly')
  textarea.style.position = 'fixed'
  textarea.style.left = '-9999px'
  document.body.appendChild(textarea)
  textarea.select()
  document.execCommand('copy')
  document.body.removeChild(textarea)
}
</script>

<style scoped lang="less">
.admin-field-image {
  width: 48px;
  height: 48px;
  border: 1px solid #f0f0f0;
  border-radius: 6px;
}

.admin-field-json-display {
  max-width: 100%;

  :deep(.el-descriptions__label) {
    color: rgba(0, 0, 0, .55);
    background: #fafafa;
    font-weight: 500;
  }

  :deep(.el-table th.el-table__cell) {
    background: #fafafa;
    color: rgba(0, 0, 0, .55);
    font-weight: 600;
  }
}

.admin-field-list {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;

  :deep(.el-tag) {
    border-radius: 4px;
  }
}

.admin-field-labels {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;

  :deep(.el-tag) {
    border-radius: 4px;
  }
}

:deep(.el-tag),
:deep(.el-tag *) {
  animation: none !important;
  transition: none !important;
}

.admin-field-bool {
  font-size: 16px;
  font-weight: 700;
  line-height: 1;
}

.admin-field-bool--true {
  color: #52c41a;
}

.admin-field-bool--false {
  color: #ff4d4f;
}

.admin-field-dot-display {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.admin-field-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #1677ff;
}

.admin-field-dot--danger {
  background: #ff4d4f;
}

.admin-field-dot--info {
  background: #909399;
}

.admin-field-dot--primary {
  background: #1677ff;
}

.admin-field-dot--success {
  background: #52c41a;
}

.admin-field-dot--warning {
  background: #faad14;
}

.admin-field-images {
  display: flex;
  align-items: center;
  gap: 4px;
}

.admin-field-qrcode {
  width: 48px;
  height: 48px;
  padding: 2px;
  border: 1px solid #f0f0f0;
  border-radius: 4px;
  background: #fff;
}

:global(.admin-field-qrcode-tooltip) {
  max-width: 240px;
}

:global(.admin-field-qrcode-preview) {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  max-width: 220px;
}

:global(.admin-field-qrcode-preview img) {
  background: #fff;
}

:global(.admin-field-qrcode-preview__text) {
  max-width: 220px;
  color: rgba(255, 255, 255, .92);
  font-size: 12px;
  line-height: 1.4;
  overflow-wrap: anywhere;
}

.admin-field-files {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 10px;
}

.admin-field-html-display {
  display: inline-block;
  max-width: 100%;
}

.admin-field-limited {
  display: inline-block;
  max-width: 100%;
  vertical-align: bottom;
}

.admin-field-copyable {
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  gap: 4px;

  &__button {
    flex: none;
    min-height: 18px;
    padding: 0;
    font-size: 13px;
  }
}
</style>
