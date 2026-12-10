<template>
  <div class="admin-images-input">
    <draggable
      v-model="fileList"
      item-key="uid"
      class="admin-images-input__list"
      handle=".admin-images-input__drag"
      :disabled="disabled || fileList.length < 2"
      @end="emitValue"
    >
      <template #item="{ element, index }">
        <div class="admin-images-input__item">
          <el-image
            :src="element.url"
            fit="cover"
            class="admin-images-input__thumb"
            :preview-src-list="previewList"
            :initial-index="index"
            preview-teleported
          />
          <div v-if="!disabled" class="admin-images-input__mask">
            <el-tooltip content="拖动排序" placement="top">
              <el-button class="admin-images-input__drag" circle text>
                <el-icon><Rank /></el-icon>
              </el-button>
            </el-tooltip>
            <el-tooltip content="上移" placement="top">
              <el-button circle text :disabled="index === 0" @click="moveImage(index, -1)">
                <el-icon><ArrowUp /></el-icon>
              </el-button>
            </el-tooltip>
            <el-tooltip content="下移" placement="top">
              <el-button circle text :disabled="index === fileList.length - 1" @click="moveImage(index, 1)">
                <el-icon><ArrowDown /></el-icon>
              </el-button>
            </el-tooltip>
            <el-tooltip content="删除" placement="top">
              <el-button circle text type="danger" @click="removeImage(element)">
                <el-icon><Delete /></el-icon>
              </el-button>
            </el-tooltip>
          </div>
        </div>
      </template>
      <template #footer>
        <el-upload
          v-if="canUpload"
          class="admin-images-input__upload"
          action="#"
          list-type="picture-card"
          :show-file-list="false"
          :multiple="true"
          :disabled="disabled || uploading"
          :before-upload="beforeUpload"
        >
          <el-icon><Plus /></el-icon>
        </el-upload>
      </template>
    </draggable>
    <div v-if="uploadTip" class="admin-images-input__tip">{{ uploadTip }}</div>
    <el-dialog
      v-model="cropperVisible"
      title="裁剪图片"
      width="min(860px, calc(100vw - 32px))"
      class="admin-images-input__cropper-dialog"
      append-to-body
      @opened="initCropper"
      @closed="handleCropperClosed"
    >
      <div ref="cropperBoxRef" class="admin-images-input__cropper">
        <img ref="cropperImageRef" :src="cropperSource" alt="" />
      </div>
      <template #footer>
        <el-button @click="cancelCropper">跳过</el-button>
        <el-button type="primary" :loading="uploading" @click="confirmCropper">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowDown, ArrowUp, Delete, Plus, Rank } from '@element-plus/icons-vue'
// vuedraggable 4.x 仅提供 UMD/CJS 产物，打包进库会引入 `import vue from "vue"` 的默认导入，
// 导致使用方构建失败；改用原生 ESM 的 vue-draggable-next，它只提供具名导出。
import { VueDraggableNext as draggable } from 'vue-draggable-next'
import Cropper from 'cropperjs'
import request from '@/common/http/request'
import { removeUploadedFile } from '../utils/upload-removal'
import { sameStorageValue, storageFile, storageName, storageRef } from '../utils/storage-file'

defineOptions({
  name: 'AdminImagesInput'
})

const props = defineProps({
  modelValue: {
    type: [Array, String, Object],
    default: () => []
  },
  action: {
    type: String,
    default: ''
  },
  limit: {
    type: Number,
    default: 0
  },
  maxSize: {
    type: Number,
    default: 0
  },
  cropper: {
    type: Object,
    default: () => ({})
  },
  buttonText: {
    type: String,
    default: ''
  },
  tip: {
    type: String,
    default: ''
  },
  removable: {
    type: Boolean,
    default: false
  },
  disabled: {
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
const uploading = ref(false)
const cropperVisible = ref(false)
const cropperSource = ref('')
const cropperBoxRef = ref(null)
const cropperImageRef = ref(null)
const pendingFile = ref(null)
const cropperQueue = ref([])
const objectUrls = new Set()
let cropperInstance = null
let cropperInitToken = 0

const canUpload = computed(() => !props.disabled && (!props.limit || fileList.value.length < props.limit))
const previewList = computed(() => fileList.value.map(file => file.url).filter(Boolean))
const uploadTip = computed(() => {
  if (props.tip) {
    return props.tip
  }
  const parts = ['支持多图上传，可拖动排序']
  if (props.maxSize > 0) {
    parts.push(`单张不超过 ${props.maxSize}MB`)
  }
  if (props.limit > 0) {
    parts.push(`最多上传 ${props.limit} 张`)
  }
  return parts.join('，')
})

watch(
  () => props.modelValue,
  value => {
    const values = normalizeModelValue(value)
    const currentValues = fileList.value.map(file => file.modelValue).filter(Boolean)
    if (sameValues(values, currentValues)) {
      return
    }
    revokeObjectUrls()
    fileList.value = values.map(toImageFile)
  },
  { immediate: true }
)

async function beforeUpload(file) {
  if (!validateFile(file)) {
    return false
  }
  if (props.cropper?.enabled) {
    cropperQueue.value.push(file)
    if (!cropperVisible.value && !pendingFile.value) {
      openNextCropper()
    }
    return false
  }
  await addImageFile(file)
  return false
}

function validateFile(file) {
  if (!file.type.startsWith('image/')) {
    ElMessage.error('请选择图片文件')
    return false
  }
  if (props.maxSize > 0 && file.size / 1024 / 1024 > props.maxSize) {
    ElMessage.error(`图片大小不能超过 ${props.maxSize}MB`)
    return false
  }
  const pendingCount = cropperQueue.value.length + (pendingFile.value ? 1 : 0)
  if (props.limit > 0 && fileList.value.length + pendingCount >= props.limit) {
    ElMessage.warning(`最多上传 ${props.limit} 张图片`)
    return false
  }
  return true
}

async function addImageFile(file) {
  try {
    const item = await buildImageItem(file)
    if (!item) {
      return
    }
    fileList.value = [...fileList.value, item]
    emitValue()
  } catch (error) {
    ElMessage.error(error.message || '图片处理失败')
  }
}

async function buildImageItem(file, dataUrl = '') {
  const displayUrl = createObjectUrl(file)
  const data = dataUrl || await readAsDataURL(file)
  let modelValue = data
  let url = displayUrl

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
      url = result.url
    } catch (error) {
      ElMessage.error('图片上传失败: ' + (error.message || '请重试'))
      return null
    } finally {
      uploading.value = false
    }
  }

  return {
    name: file.name,
    url,
    raw: file,
    status: 'success',
    uid: file.uid || `${Date.now()}-${fileList.value.length}`,
    modelValue
  }
}

async function openNextCropper() {
  if (cropperVisible.value || pendingFile.value || cropperQueue.value.length === 0) {
    return
  }
  const file = cropperQueue.value.shift()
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
    const item = await buildImageItem(croppedFile, canvas.toDataURL(croppedFile.type || outputType, outputQuality))
    if (item) {
      fileList.value = [...fileList.value, item]
      emitValue()
    }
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

function handleCropperClosed() {
  destroyCropper()
  cropperSource.value = ''
  pendingFile.value = null
  nextTick(openNextCropper)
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

async function removeImage(file) {
  if (!file) {
    return
  }
  if (props.removable && storageRef(file.modelValue)) {
    try {
      await ElMessageBox.confirm('确认删除该图片？原文件将立即从服务器移除。', '提示', {
        type: 'warning',
        confirmButtonText: '确认',
        cancelButtonText: '取消'
      })
      await deleteRemoteImage(storageRef(file.modelValue))
    } catch {
      return
    }
  }
  fileList.value = fileList.value.filter(item => item.uid !== file.uid)
  emitValue()
}

function moveImage(index, direction) {
  const nextIndex = index + direction
  if (nextIndex < 0 || nextIndex >= fileList.value.length) {
    return
  }
  const next = [...fileList.value]
  const [item] = next.splice(index, 1)
  next.splice(nextIndex, 0, item)
  fileList.value = next
  emitValue()
}

async function deleteRemoteImage(url) {
  return removeUploadedFile(props.action, url, request)
}

function emitValue() {
  emit('update:modelValue', fileList.value.map(file => file.modelValue || file.url).filter(Boolean))
}

function normalizeModelValue(value) {
  if (Array.isArray(value)) {
    return value.filter(Boolean)
  }
  if (typeof value === 'string') {
    const text = value.trim()
    if (!text) {
      return []
    }
    if (text.startsWith('[')) {
      try {
        const parsed = JSON.parse(text)
        return Array.isArray(parsed) ? parsed.filter(Boolean) : []
      } catch {
        return []
      }
    }
    return [value]
  }
  return []
}

function toImageFile(value) {
  const file = storageFile(value)
  return {
    name: storageName(value, 'image'),
    url: file.url,
    status: 'success',
    uid: file.ref || file.url,
    modelValue: file
  }
}

function sameValues(left, right) {
  if (left.length !== right.length) {
    return false
  }
  return left.every((value, index) => sameStorageValue(value, right[index]))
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

function createObjectUrl(file) {
  const url = URL.createObjectURL(file)
  objectUrls.add(url)
  return url
}

function revokeObjectUrls() {
  objectUrls.forEach(url => URL.revokeObjectURL(url))
  objectUrls.clear()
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
  revokeObjectUrls()
})
</script>

<style scoped lang="less">
.admin-images-input {
  width: 100%;

  &__list {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    align-items: flex-start;
  }

  &__item {
    position: relative;
    width: 96px;
    height: 96px;
    overflow: hidden;
    background: #fff;
    border: 1px solid #d9d9d9;
    border-radius: 6px;
  }

  &__thumb {
    width: 100%;
    height: 100%;
  }

  &__mask {
    position: absolute;
    inset: 0;
    display: grid;
    grid-template-columns: repeat(2, 32px);
    grid-template-rows: repeat(2, 32px);
    gap: 4px;
    place-content: center;
    background: rgba(0, 0, 0, .48);
    opacity: 0;
    transition: opacity .2s;
  }

  &__item:hover &__mask,
  &__item:focus-within &__mask {
    opacity: 1;
  }

  &__drag {
    cursor: move;
  }

  &__tip {
    margin-top: 6px;
    color: rgba(0, 0, 0, .45);
    font-size: 12px;
    line-height: 1.4;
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

  :deep(.el-upload--picture-card) {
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
}

:global(.admin-images-input__cropper-dialog .el-dialog__body) {
  padding-top: 12px;
  padding-bottom: 12px;
}

:global(.admin-images-input__cropper-dialog cropper-canvas) {
  display: block;
  width: 100% !important;
  height: 100% !important;
  min-height: 420px;
}
</style>
