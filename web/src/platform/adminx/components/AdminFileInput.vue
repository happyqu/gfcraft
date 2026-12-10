<template>
  <div class="admin-file-input">
    <el-upload
      class="admin-file-input__upload"
      action="#"
      :file-list="fileList"
      :multiple="multiple"
      :limit="resolvedLimit"
      :disabled="disabled || uploading"
      :accept="accept"
      :before-upload="beforeUpload"
      :before-remove="beforeRemove"
      :on-remove="handleRemove"
      :on-preview="handlePreview"
      :on-exceed="handleExceed"
    >
      <el-button type="primary" plain :loading="uploading">
        <el-icon><Upload /></el-icon>
        <span>{{ buttonText || '选择文件' }}</span>
      </el-button>
      <template #tip>
        <div v-if="uploadTip" class="admin-file-input__tip">{{ uploadTip }}</div>
      </template>
    </el-upload>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Upload } from '@element-plus/icons-vue'
import request from '@/common/http/request'
import { removeUploadedFile } from '../utils/upload-removal'
import { sameStorageValue, storageFile, storageName, storageRef } from '../utils/storage-file'

defineOptions({
  name: 'AdminFileInput'
})

const props = defineProps({
  modelValue: {
    type: [String, Array, Object],
    default: ''
  },
  action: {
    type: String,
    default: ''
  },
  multiple: {
    type: Boolean,
    default: false
  },
  limit: {
    type: Number,
    default: 0
  },
  accept: {
    type: String,
    default: ''
  },
  maxSize: {
    type: Number,
    default: 0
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
  }
})

const emit = defineEmits(['update:modelValue'])

const fileList = ref([])
const uploading = ref(false)

const resolvedLimit = computed(() => props.multiple ? (props.limit || undefined) : 1)
const uploadTip = computed(() => {
  if (props.tip) {
    return props.tip
  }
  const parts = []
  if (props.accept) {
    parts.push(`支持 ${props.accept}`)
  }
  if (props.maxSize > 0) {
    parts.push(`单个文件不超过 ${props.maxSize}MB`)
  }
  if (props.multiple && props.limit > 0) {
    parts.push(`最多上传 ${props.limit} 个`)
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
    fileList.value = values.map(toUploadFile)
  },
  { immediate: true }
)

async function beforeUpload(file) {
  if (!validateFile(file)) {
    return false
  }
  await uploadFile(file)
  return false
}

function validateFile(file) {
  if (props.maxSize > 0 && file.size / 1024 / 1024 > props.maxSize) {
    ElMessage.error(`文件大小不能超过 ${props.maxSize}MB`)
    return false
  }
  if (props.multiple && props.limit > 0 && fileList.value.length >= props.limit) {
    ElMessage.warning(`最多上传 ${props.limit} 个文件`)
    return false
  }
  return true
}

async function uploadFile(file) {
  const uid = file.uid || Date.now()
  const pendingFile = {
    name: file.name,
    uid,
    raw: file,
    status: 'uploading',
    modelValue: ''
  }

  fileList.value = props.multiple ? [...fileList.value, pendingFile] : [pendingFile]
  uploading.value = true
  try {
    const data = await readAsDataURL(file)
    const result = await request({
      url: props.action,
      method: 'post',
      data: {
        type: 'file',
        name: file.name,
        data
      }
    })
    replacePendingFile(uid, {
      name: file.name,
      url: result.url,
      status: 'success',
      uid,
      modelValue: { ref: result.ref, url: result.url }
    })
    emitValue()
  } catch (error) {
    fileList.value = fileList.value.filter(item => item.uid !== uid)
    ElMessage.error('文件上传失败: ' + (error.message || '请重试'))
  } finally {
    uploading.value = false
  }
}

function replacePendingFile(uid, nextFile) {
  fileList.value = fileList.value.map(file => file.uid === uid ? nextFile : file)
}

async function beforeRemove(file) {
  if (!props.removable || !file?.modelValue) {
    return true
  }
  try {
    await ElMessageBox.confirm('确认删除该文件？原文件将立即从服务器移除。', '提示', {
      type: 'warning',
      confirmButtonText: '确认',
      cancelButtonText: '取消'
    })
    await deleteRemoteFile(storageRef(file.modelValue))
    return true
  } catch {
    return false
  }
}

function handleRemove(file) {
  fileList.value = fileList.value.filter(item => item.uid !== file.uid)
  emitValue()
}

function handlePreview(file) {
  const url = file?.url || file?.modelValue
  if (url) {
    window.open(url, '_blank', 'noopener,noreferrer')
  }
}

function handleExceed() {
  const limit = resolvedLimit.value
  if (limit) {
    ElMessage.warning(`最多上传 ${limit} 个文件`)
  }
}

async function deleteRemoteFile(ref) {
  return removeUploadedFile(props.action, ref, request)
}

function emitValue() {
  const values = fileList.value
    .map(file => file.modelValue || file.url)
    .filter(Boolean)
  emit('update:modelValue', props.multiple ? values : (values[0] || ''))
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
    if (props.multiple && text.startsWith('[')) {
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

function toUploadFile(value) {
  const file = storageFile(value)
  return {
    name: storageName(value),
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



function fileName(url) {
  if (isDataUrl(url)) {
    return 'file'
  }
  return storageName(url)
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
</script>

<style scoped lang="less">
.admin-file-input {
  width: 100%;

  &__upload {
    width: 100%;
  }

  &__tip {
    margin-top: 6px;
    color: rgba(0, 0, 0, .45);
    font-size: 12px;
    line-height: 1.4;
  }

  :deep(.el-upload-list) {
    max-width: 560px;
  }

  :deep(.el-upload-list__item) {
    border-radius: 6px;
  }
}
</style>
