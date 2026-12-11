<template>
  <el-card class="runtime-log">
    <template #header>
      <div class="runtime-log__toolbar">
        <el-select
          :model-value="selected"
          :disabled="busy || !files.length"
          filterable
          placeholder="选择日志文件"
          aria-label="日志文件"
          class="runtime-log__files"
          @change="selectFile"
        >
          <el-option v-for="file in files" :key="file.name" :label="file.name" :value="file.name" />
        </el-select>
        <el-button :loading="busy" @click="refresh">刷新</el-button>
      </div>
    </template>

    <el-alert v-if="failure" :title="failure" type="error" :closable="false" show-icon />
    <el-empty v-else-if="!busy && !files.length" :description="emptyMessage" />

    <template v-if="selected && (page || busy)">
      <div class="runtime-log__navigation">
        <span v-if="page && page.end > 0" class="runtime-log__range">
          字节 {{ (page.start + 1).toLocaleString() }} – {{ page.end.toLocaleString() }}
        </span>
        <el-button-group>
          <el-button :disabled="busy || !page?.start" @click="readOlder">更早</el-button>
          <el-button :disabled="busy || !history.length" @click="readNewer">较新</el-button>
        </el-button-group>
      </div>
      <div v-loading="busy" class="runtime-log__body">
        <pre v-if="page?.content" ref="content" tabindex="0" aria-label="日志内容">{{ page.content }}</pre>
        <el-empty v-else-if="!busy" description="该日志文件为空" />
      </div>
    </template>
  </el-card>
</template>

<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref } from 'vue'
import request from '@/common/http/request'

const files = ref([])
const configured = ref(false)
const selected = ref('')
const page = ref(null)
const content = ref(null)
const before = ref(null)
const history = ref([])
const busy = ref(false)
const failure = ref('')
const controller = new AbortController()

const emptyMessage = computed(() => configured.value
  ? '日志目录中暂无 .log 文件'
  : '尚未配置日志目录')

async function refresh() {
  busy.value = true
  failure.value = ''
  try {
    const result = await request({ url: '/admin/runtime-log/list', signal: controller.signal })
    files.value = result.files
    configured.value = result.configured
    const current = files.value.find(file => file.name === selected.value)
    await selectFile(current?.name ?? files.value[0]?.name ?? '')
  } catch (error) {
    if (!controller.signal.aborted) failure.value = error.message
  } finally {
    busy.value = false
  }
}

async function selectFile(name) {
  selected.value = name
  page.value = null
  before.value = null
  history.value = []
  failure.value = ''
  if (name) await readPage(null, [])
}

function readOlder() {
  return readPage(page.value.start, [...history.value, before.value])
}

function readNewer() {
  return readPage(history.value.at(-1), history.value.slice(0, -1))
}

async function readPage(offset, nextHistory) {
  busy.value = true
  failure.value = ''
  try {
    const result = await request({
      url: '/admin/runtime-log/read',
      params: { name: selected.value, before: offset },
      signal: controller.signal
    })
    page.value = result
    before.value = offset
    history.value = nextHistory
    await nextTick()
    if (content.value) content.value.scrollTop = content.value.scrollHeight
  } catch (error) {
    if (!controller.signal.aborted) failure.value = error.message
  } finally {
    busy.value = false
  }
}

onMounted(refresh)
onUnmounted(() => controller.abort())
</script>

<style scoped>
.runtime-log__toolbar,
.runtime-log__navigation {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
}

.runtime-log__files {
  width: min(100%, 380px);
}

.runtime-log__navigation {
  justify-content: flex-end;
  margin-bottom: 12px;
}

.runtime-log__range {
  margin-right: auto;
  color: var(--el-text-color-secondary);
  font-size: 13px;
  font-variant-numeric: tabular-nums;
}

.runtime-log__body {
  min-height: 96px;
}

.runtime-log__body pre {
  box-sizing: border-box;
  max-height: 65vh;
  overflow: auto;
  margin: 0;
  padding: 16px;
  border: 1px solid var(--el-border-color-light);
  border-radius: var(--el-border-radius-base);
  background: var(--el-fill-color-light);
  color: var(--el-text-color-primary);
  font: 13px/1.6 Consolas, 'Liberation Mono', monospace;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  tab-size: 4;
}
</style>
