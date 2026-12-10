<template>
  <div ref="uploadRootRef" class="admin-image-input">
    <el-upload
      class="admin-image-input__upload"
      :class="{ 'admin-image-input__upload--filled': hasImage }"
      list-type="picture-card"
      action="#"
      :file-list="fileList"
      :limit="1"
      :disabled="disabled"
      :before-remove="beforeRemove"
      :on-remove="handleRemove"
      :on-preview="handlePreview"
      :before-upload="beforeUpload"
    >
      <el-icon><Plus /></el-icon>
    </el-upload>
    <el-dialog v-model="previewVisible" width="520px" append-to-body>
      <img class="admin-image-input__dialog-image" :src="previewUrl" alt="" />
    </el-dialog>
    <el-dialog
      v-model="cropperVisible"
      title="裁剪图片"
      width="min(860px, calc(100vw - 32px))"
      class="admin-image-input__cropper-dialog"
      append-to-body
      @opened="initCropper"
      @closed="handleCropperClosed"
    >
      <div ref="cropperBoxRef" class="admin-image-input__cropper">
        <img ref="cropperImageRef" :src="cropperSource" alt="" />
      </div>
      <template #footer>
        <el-button @click="cancelCropper">取消</el-button>
        <el-button type="primary" :loading="uploading" @click="confirmCropper">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import Cropper from 'cropperjs'
import request from '@/common/http/request'
import { removeUploadedFile } from '../utils/upload-removal'
import { sameStorageValue, storageFile, storageName, storageRef } from '../utils/storage-file'

defineOptions({
  name: 'AdminImageInput'
})

const props = defineProps({
  modelValue: {
    type: [String, Object],
    default: ''
  },
  action: {
    type: String,
    default: ''
  },
  cropper: {
    type: Object,
    default: () => ({})
  },
  disabled: {
    type: Boolean,
    default: false
  },
  removable: {
    type: Boolean,
    default: false
  },
  lazy: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update:modelValue'])

const fileList = ref([])
const previewVisible = ref(false)
const previewUrl = ref('')
const cropperVisible = ref(false)
const cropperSource = ref('')
const cropperBoxRef = ref(null)
const cropperImageRef = ref(null)
const uploadRootRef = ref(null)
const pendingFile = ref(null)
const uploading = ref(false)
const hasImage = computed(() => fileList.value.length > 0)
let cropperInstance = null
let cropperInitToken = 0
let previewObjectUrl = ''

watch(
  () => props.modelValue,
  value => {
    const currentFile = fileList.value[0]
    if (value && sameStorageValue(currentFile?.modelValue, value)) {
      return
    }
    const file = storageFile(value)
    fileList.value = value ? [{ name: storageName(value, 'image'), ...file, modelValue: file }] : []
  },
  { immediate: true }
)

function beforeUpload(file) {
  if (!file.type.startsWith('image/')) {
    ElMessage.error('请选择图片文件')
    return false
  }
  if (props.cropper?.enabled) {
    openCropper(file)
    return false
  }
  setImageFile(file)
  return false
}

async function openCropper(file) {
  pendingFile.value = file
  cropperSource.value = await readAsDataURL(file)
  cropperVisible.value = true
}

async function initCropper() {
  await nextTick()
  if (!cropperVisible.value || !cropperImageRef.value) {
    return
  }
  destroyCropper()
  const initToken = ++cropperInitToken
  await ensureImageReady(cropperImageRef.value)
  await waitForLayout()
  if (initToken !== cropperInitToken || !cropperVisible.value || !cropperImageRef.value) {
    return
  }
  cropperInstance = new Cropper(cropperImageRef.value, {
    container: cropperBoxRef.value,
    template: cropperTemplate()
  })
  const cropperImage = cropperInstance.getCropperImage()
  await cropperImage?.$ready?.()
  if (initToken !== cropperInitToken || !cropperVisible.value) {
    return
  }
  cropperImage?.$center?.('cover')
  cropperInstance.getCropperSelection()?.$render?.()
}

function cropperTemplate() {
  const aspectRatio = Number(props.cropper?.aspectRatio ?? 1)
  const ratio = Number.isFinite(aspectRatio) && aspectRatio > 0 ? aspectRatio : 1
  const initialCoverage = normalizeCoverage(props.cropper?.initialCoverage, 0.82)
  const imageAttrs = [
    boolAttr('rotatable', cropperBool('rotatable', true)),
    boolAttr('scalable', cropperBool('scalable', true)),
    boolAttr('skewable', cropperBool('skewable', true)),
    boolAttr('translatable', cropperBool('translatable', true))
  ].filter(Boolean).join(' ')
  const selectionAttrs = [
    boolAttr('movable', cropperBool('movable', true)),
    boolAttr('resizable', cropperBool('resizable', true)),
    boolAttr('zoomable', cropperBool('zoomable', true))
  ].filter(Boolean).join(' ')
  return `
    <cropper-canvas background>
      <cropper-image initial-center-size="cover" ${imageAttrs}></cropper-image>
      <cropper-shade hidden></cropper-shade>
      <cropper-handle action="select" plain></cropper-handle>
      <cropper-selection
        initial-coverage="${initialCoverage}"
        initial-aspect-ratio="${ratio}"
        aspect-ratio="${ratio}"
        ${selectionAttrs}
      >
        <cropper-grid role="grid" bordered covered></cropper-grid>
        <cropper-crosshair centered></cropper-crosshair>
        <cropper-handle action="move" theme-color="rgba(255, 255, 255, 0.35)"></cropper-handle>
        <cropper-handle action="n-resize"></cropper-handle>
        <cropper-handle action="e-resize"></cropper-handle>
        <cropper-handle action="s-resize"></cropper-handle>
        <cropper-handle action="w-resize"></cropper-handle>
        <cropper-handle action="ne-resize"></cropper-handle>
        <cropper-handle action="nw-resize"></cropper-handle>
        <cropper-handle action="se-resize"></cropper-handle>
        <cropper-handle action="sw-resize"></cropper-handle>
      </cropper-selection>
    </cropper-canvas>
  `
}

async function confirmCropper() {
  const file = pendingFile.value
  if (!file || !cropperInstance) {
    return
  }
  try {
    uploading.value = true
    const selection = cropperInstance.getCropperSelection()
    const canvas = await selection?.$toCanvas?.(cropperOutputOptions())
    if (!canvas) {
      throw new Error('裁剪失败')
    }
    const outputType = cropperOutputType(file)
    const outputQuality = cropperOutputQuality()
    const croppedBlob = await canvasToBlob(canvas, outputType, outputQuality)
    const croppedFile = new File([croppedBlob], file.name, {
      type: croppedBlob.type || outputType,
      lastModified: Date.now()
    })
    const croppedPreviewUrl = createPreviewUrl(croppedFile)
    const croppedDataURL = canvas.toDataURL(croppedFile.type || outputType, outputQuality)

    let modelValue = croppedDataURL
    let displayUrl = croppedPreviewUrl

    if (props.action && !props.lazy) {
      try {
        const result = await request({
          url: props.action,
          method: 'post',
          data: {
            type: 'image',
            name: croppedFile.name,
            data: croppedDataURL
          }
        })
        modelValue = { ref: result.ref, url: result.url }
        displayUrl = result.url
      } catch (error) {
        ElMessage.error('图片上传失败: ' + (error.message || '请重试'))
        uploading.value = false
        return
      }
    }

    fillUploadFile(croppedFile, displayUrl, {
      modelValue,
      status: 'success'
    })
    emit('update:modelValue', modelValue)
    cropperVisible.value = false
  } catch (error) {
    ElMessage.error(error.message || '图片处理失败')
  } finally {
    uploading.value = false
  }
}

function cancelCropper() {
  cropperVisible.value = false
}

function destroyCropper() {
  cropperInitToken += 1
  cropperInstance?.destroy?.()
  cropperInstance = null
}

async function ensureImageReady(image) {
  if (!image) {
    return
  }
  if (image.complete && image.naturalWidth > 0) {
    await image.decode?.().catch(() => {})
    return
  }
  await new Promise(resolve => {
    image.onload = resolve
    image.onerror = resolve
  })
  await image.decode?.().catch(() => {})
}

function waitForLayout() {
  return new Promise(resolve => {
    requestAnimationFrame(() => {
      requestAnimationFrame(resolve)
    })
  })
}

function cropperOutputOptions() {
  const options = {}
  if (props.cropper?.outputWidth > 0) {
    options.width = Number(props.cropper.outputWidth)
  }
  if (props.cropper?.outputHeight > 0) {
    options.height = Number(props.cropper.outputHeight)
  }
  return options
}

function cropperOutputType(file) {
  return props.cropper?.outputType || props.cropper?.mimeType || file?.type || 'image/png'
}

function cropperOutputQuality() {
  const quality = Number(props.cropper?.outputQuality ?? props.cropper?.quality)
  return Number.isFinite(quality) && quality > 0 && quality <= 1 ? quality : undefined
}

function normalizeCoverage(value, fallback) {
  const next = Number(value)
  return Number.isFinite(next) && next > 0 && next <= 1 ? next : fallback
}

function cropperBool(key, fallback) {
  return props.cropper?.[key] === undefined ? fallback : Boolean(props.cropper[key])
}

function boolAttr(name, enabled) {
  return enabled ? name : ''
}

async function setImageFile(file) {
  try {
    const previewUrl = createPreviewUrl(file)
    const data = await readAsDataURL(file)

    let modelValue = data
    let displayUrl = previewUrl

    if (props.action && !props.lazy) {
      uploading.value = true
      try {
        const result = await request({
          url: props.action,
          method: 'post',
          data: {
            type: 'image',
            name: file.name,
            data
          }
        })
        modelValue = { ref: result.ref, url: result.url }
        displayUrl = result.url
      } catch (error) {
        ElMessage.error('图片上传失败: ' + (error.message || '请重试'))
        return
      } finally {
        uploading.value = false
      }
    }

    fillUploadFile(file, displayUrl, {
      modelValue,
      status: 'success'
    })
    emit('update:modelValue', modelValue)
  } catch (error) {
    ElMessage.error(error.message || '图片处理失败')
  }
}

function fillUploadFile(file, url, options = {}) {
  const uid = file?.uid || fileList.value[0]?.uid || Date.now()
  fileList.value = [
    {
      name: options.name || file?.name || imageName(options.responseUrl || url),
      url,
      raw: file,
      status: options.status || 'ready',
      uid,
      modelValue: options.modelValue || ''
    }
  ]
}

function handleCropperClosed() {
  destroyCropper()
  cropperSource.value = ''
  pendingFile.value = null
}

async function beforeRemove(file) {
  if (isPendingCropperFile(file)) {
    return false
  }
  if (!props.removable || !isCurrentModelFile(file)) {
    return true
  }
  try {
    await ElMessageBox.confirm('确认删除该图片？原文件将立即从服务器移除。', '提示', {
      type: 'warning',
      confirmButtonText: '确认',
      cancelButtonText: '取消'
    })
    if (props.action && storageRef(props.modelValue)) {
      await deleteRemoteImage(storageRef(props.modelValue))
    }
    return true
  } catch {
    resetUploadFocus()
    return false
  }
}

function handleRemove(file) {
  if (isPendingCropperFile(file)) {
    return
  }
  revokePreviewUrl()
  fileList.value = []
  emit('update:modelValue', '')
}

function isPendingCropperFile(file) {
  const pending = pendingFile.value
  const rawFile = file?.raw || file
  return Boolean(
    pending &&
      (rawFile === pending ||
        (file?.uid && pending.uid && file.uid === pending.uid) ||
        (rawFile?.uid && pending.uid && rawFile.uid === pending.uid))
  )
}

function isCurrentModelFile(file) {
  const value = props.modelValue
  return Boolean(value && (sameStorageValue(file?.modelValue, value) || (!file?.raw && file?.url === storageFile(value).url)))
}

function handlePreview(file) {
  previewUrl.value = file.url
  previewVisible.value = true
}

async function deleteRemoteImage(ref) {
  return removeUploadedFile(props.action, ref, request)
}



function imageName(url) {
  if (isDataUrl(url)) {
    return 'image'
  }
  return storageName(url, 'image')
}

function isDataUrl(value) {
  return String(value).startsWith('data:')
}

function readAsDataURL(file) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(reader.result)
    reader.onerror = reject
    reader.readAsDataURL(file)
  })
}

function createPreviewUrl(file) {
  revokePreviewUrl()
  previewObjectUrl = URL.createObjectURL(file)
  return previewObjectUrl
}

function revokePreviewUrl() {
  if (!previewObjectUrl) {
    return
  }
  URL.revokeObjectURL(previewObjectUrl)
  previewObjectUrl = ''
}

function resetUploadFocus() {
  nextTick(() => {
    const activeElement = document.activeElement
    if (activeElement && uploadRootRef.value?.contains(activeElement)) {
      activeElement.blur?.()
    }
  })
}

function canvasToBlob(canvas, type, quality) {
  return new Promise((resolve, reject) => {
    canvas.toBlob(blob => {
      if (blob) {
        resolve(blob)
        return
      }
      reject(new Error('裁剪失败'))
    }, type || 'image/png', quality)
  })
}

onBeforeUnmount(() => {
  destroyCropper()
  revokePreviewUrl()
})
</script>

<style scoped lang="less">
.admin-image-input {
  width: 100%;

  &__dialog-image {
    display: block;
    max-width: 100%;
    margin: 0 auto;
  }

  &__cropper {
    position: relative;
    width: 100%;
    height: clamp(420px, 62vh, 560px);
    max-height: clamp(420px, 62vh, 560px);
    overflow: hidden;
    background: #f5f5f5;

    > img {
      display: block;
      max-width: 100%;
    }
  }

  :deep(.el-upload--picture-card),
  :deep(.el-upload-list--picture-card .el-upload-list__item) {
    width: 96px;
    height: 96px;
    background: #fff;
    border-color: #d9d9d9;
    border-radius: 6px;
    transition: border-color .2s, background-color .2s;
  }

  :deep(.el-upload--picture-card:hover) {
    background: #e6f4ff;
    border-color: #1677ff;
  }

  :deep(.el-upload-list--picture-card) {
    --el-upload-list-picture-card-size: 96px;
  }

  :deep(.el-icon--close-tip) {
    display: none !important;
  }

  &__upload--filled {
    :deep(.el-upload--picture-card) {
      display: none;
    }
  }
}

:global(.admin-image-input__cropper-dialog .el-dialog__body) {
  padding-top: 12px;
  padding-bottom: 12px;
}

:global(.admin-image-input__cropper-dialog cropper-canvas) {
  display: block;
  width: 100% !important;
  height: 100% !important;
  min-height: 420px;
}

:global(.admin-image-input__cropper-dialog cropper-selection) {
  outline-color: var(--el-color-primary);
}
</style>
