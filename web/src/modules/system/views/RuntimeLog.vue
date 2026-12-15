<template>
  <div class="runtime-log">
    <section class="panel logs">
      <div class="toolbar">
        <el-button type="primary" :icon="Refresh" :disabled="busy" @click="refresh">刷新</el-button>
        <template v-if="canDelete">
          <el-button type="danger" :disabled="busy || !selected" @click="confirmDelete(false)">删除此文件</el-button>
          <el-button type="danger" :disabled="busy || !files.length" @click="confirmDelete(true)">删除所有日志文件</el-button>
        </template>
        <el-button :icon="live ? VideoPause : VideoPlay" :disabled="!selected || (!live && busy)" @click="toggleLive">
          {{ live ? '停止实时日志' : '实时日志' }}
        </el-button>
        <el-button-group>
          <el-button :icon="ArrowLeft" aria-label="较新" :disabled="busy || !history.length" @click="readNewer" />
          <el-button :icon="ArrowRight" aria-label="更早" :disabled="busy || !page?.start" @click="readOlder" />
        </el-button-group>
      </div>
      <el-alert v-if="failure" :title="failure" type="error" :closable="false" show-icon />
      <div ref="viewport" v-loading="busy && !live" class="viewport" tabindex="0" aria-label="日志内容">
        <table v-if="entries.length">
          <colgroup><col class="level"><col class="env"><col class="time"><col></colgroup>
          <thead><tr><th>级别</th><th>环境</th><th>时间</th><th>内容</th></tr></thead>
          <tbody>
            <tr v-for="(entry, index) in entries" :key="index">
              <td>
                <el-tag v-if="entry.level" size="small" :type="levelType(entry.level)" :disable-transitions="true">
                  {{ entry.level }}
                </el-tag>
                <span v-else>—</span>
              </td>
              <td>{{ entry.env || environment || '—' }}</td>
              <td class="log-time" :title="entry.time">{{ entry.displayTime || '—' }}</td>
              <td>
                <div class="message" :class="{ expanded: expanded === entry, partial: entry.older || entry.newer }">
                  <div class="preview"><code v-measure>{{ expanded === entry ? fullEntry.message : entry.message }}</code></div>
                  <div class="message-actions">
                    <button class="expand" @click="showEntry(entry, false)">
                      {{ pending === entry && !dialog ? '取消加载' : expanded === entry ? '收起' : '展开' }}
                    </button>
                    <button @click="showEntry(entry, true)">查看详情</button>
                  </div>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
        <el-empty v-else-if="!busy && !failure" :description="selected ? '该日志文件为空' : emptyMessage" />
      </div>
    </section>
    <aside class="panel files">
      <h3>日志文件</h3>
      <el-input v-model="filter" clearable placeholder="搜索日志文件" aria-label="搜索日志文件" />
      <div class="file-list">
        <div v-for="file in visibleFiles" :key="file.name" class="file-row" :class="{ active: selected === file.name }">
          <button class="file-name" :aria-current="selected === file.name" :disabled="busy" @click="selectFile(file.name)">
            <el-icon><Document /></el-icon>{{ file.name }}
          </button>
          <el-button v-if="canDelete" class="file-delete" text circle :icon="Delete" :disabled="busy"
            :aria-label="'删除 ' + file.name" title="删除此文件" @click="confirmDelete(false, file.name)" />
        </div>
        <el-empty v-if="filter && !visibleFiles.length" :image-size="52" description="无匹配文件" />
      </div>
    </aside>
    <el-dialog v-model="dialog" title="日志详情" width="min(880px, 94vw)" top="8vh" append-to-body
      destroy-on-close @close="cancelDetail">
      <div v-loading="!!pending" class="detail">
        <template v-if="detail">
          <div class="detail-meta">
            <el-tag v-if="detail.level" size="small" :type="levelType(detail.level)">{{ detail.level }}</el-tag>
            <span>{{ detail.env || environment }}</span>
            <span>{{ detail.time }}</span>
            <span>{{ selected }}</span>
          </div>
          <pre tabindex="0">{{ formatted ? pretty : detail.message }}</pre>
        </template>
      </div>
      <template #footer>
        <el-button v-if="pretty" @click="formatted = !formatted">{{ formatted ? '查看原文' : '格式化 JSON' }}</el-button>
        <el-button :disabled="!detail" type="primary" @click="copyMessage">复制内容</el-button>
        <el-button @click="dialog = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, onDeactivated, onMounted, onUnmounted, ref, shallowRef } from 'vue'
import { assertSameLog, completeEntry, pageEntries, prettyMessage } from './logEntries.js'
import { ArrowLeft, ArrowRight, Delete, Document, Refresh, VideoPause, VideoPlay } from '@element-plus/icons-vue'
import { getAdminConfig } from '@/platform/config/api/config'
import { hasPerm } from '@/platform/auth/permission'
import { ElMessage, ElMessageBox } from 'element-plus'
import request from '@/common/http/request'

const files = ref([])
const configured = ref(false)
const selected = ref('')
const page = ref(null)
const environment = ref('')
const filter = ref('')
const live = ref(false)
const visibleFiles = computed(() => files.value.filter(file =>
  file.name.toLowerCase().includes(filter.value.trim().toLowerCase())
))

function levelType(level) {
  if (/^(ERRO|FATA|CRIT|PANI)/.test(level)) return 'danger'
  if (level.startsWith('WARN')) return 'warning'
  if (level.startsWith('NOTI')) return 'success'
  return level === 'INFO' ? 'primary' : 'info'
}

const entries = computed(() => pageEntries(page.value, history.value))
const expanded = shallowRef(null)
const fullEntry = shallowRef(null)
const pending = shallowRef(null)
const dialog = ref(false)
const detail = shallowRef(null)
const formatted = ref(false)
const pretty = computed(() => detail.value && prettyMessage(detail.value.message))
let detailRequest

// 测量未裁剪的内容，窗口宽度变化后同步更新折叠按钮。
const observer = new ResizeObserver(items => {
  for (const { target, contentRect } of items) {
    const lines = contentRect.height / parseFloat(getComputedStyle(target).lineHeight)
    target.closest('.message')?.classList.toggle('long', lines > 3.05)
  }
})
const vMeasure = {
  mounted: el => observer.observe(el),
  unmounted: el => observer.unobserve(el)
}

function cancelDetail() {
  detailRequest?.abort()
  pending.value = null
  detail.value = null
}

async function showEntry(entry, modal) {
  const cancel = pending.value === entry && !modal
  cancelDetail()
  if (cancel) return
  if (!modal && expanded.value === entry) {
    expanded.value = null
    fullEntry.value = null
    return
  }
  const operation = new AbortController()
  detailRequest = operation
  pending.value = entry
  dialog.value = modal
  formatted.value = false
  const name = selected.value
  try {
    const result = expanded.value === entry ? fullEntry.value : await completeEntry(
      entry, page.value, history.value, offset => request({
        url: '/admin/runtime-log/read', params: { name, before: offset }, signal: operation.signal
      })
    )
    if (operation.signal.aborted) return
    if (modal) {
      detail.value = result
    } else {
      fullEntry.value = result
      expanded.value = entry
    }
  } catch (error) {
    if (!operation.signal.aborted) {
      dialog.value = false
      ElMessage.error(error.message)
    }
  } finally {
    if (detailRequest === operation) pending.value = null
  }
}

async function copyMessage() {
  const text = formatted.value ? pretty.value : detail.value.message
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text)
    } else {
      const input = document.createElement('textarea')
      input.value = text
      document.body.appendChild(input)
      try {
        input.select()
        if (!document.execCommand('copy')) throw new Error()
      } finally {
        input.remove()
      }
    }
    ElMessage.success('已复制')
  } catch {
    ElMessage.error('复制失败，请手动选择内容复制')
  }
}

let timer
function stopLive() {
  clearInterval(timer)
  live.value = false
}

function toggleLive() {
  if (live.value) return stopLive()
  live.value = true
  timer = setInterval(() => {
    if (!busy.value && !document.hidden && !dialog.value && !pending.value && !expanded.value) readPage(null, [], true)
  }, 3000)
}
const history = ref([])
const busy = ref(false)
const failure = ref('')
const controller = new AbortController()
const canDelete = computed(() => hasPerm('sys:runtimeLog:delete'))

async function confirmDelete(all, name = selected.value) {
  const message = all
    ? '将删除日志目录下的全部 .log 文件，包括搜索未显示的文件。删除后无法恢复，确定继续吗？'
    : `确定删除「${name}」吗？删除后无法恢复。`
  try {
    await ElMessageBox.confirm(message, all ? '删除所有日志文件' : '删除此文件', {
      type: 'warning',
      confirmButtonText: all ? '全部删除' : '删除',
      confirmButtonClass: 'el-button--danger',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  if (controller.signal.aborted) return
  const keepCurrent = !all && name !== selected.value
  if (!keepCurrent) stopLive()
  busy.value = true
  try {
    const { deleted, failed } = await request({
      url: all ? '/admin/runtime-log/delete-all' : '/admin/runtime-log/delete',
      method: 'delete',
      params: all ? undefined : { name },
      signal: controller.signal
    })
    if (failed) {
      ElMessage.warning(`已删除 ${deleted} 个日志文件，${failed} 个删除失败`)
    } else {
      ElMessage.success(`已删除 ${deleted} 个日志文件`)
    }
    if (keepCurrent) {
      files.value = files.value.filter(file => file.name !== name)
      return
    }
    filter.value = ''
    files.value = []
    await selectFile('')
    await refresh()
  } catch (error) {
    if (!controller.signal.aborted) failure.value = error.message
  } finally {
    busy.value = false
  }
}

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
    stopLive()
    if (!controller.signal.aborted) failure.value = error.message
  } finally {
    busy.value = false
  }
}

async function selectFile(name) {
  stopLive()
  selected.value = name
  page.value = null
  history.value = []
  failure.value = ''
  if (name) await readPage(null, [])
}

function readOlder() {
  stopLive()
  const cursor = {
    end: page.value.end,
    continuation: entries.value.at(-1)?.older,
    prefix: page.value.content.slice(0, 256)
  }
  return readPage(page.value.start, [...history.value, cursor])
}

function readNewer() {
  return readPage(history.value.at(-1).end, history.value.slice(0, -1))
}

async function readPage(offset, nextHistory, silent = false) {
  cancelDetail()
  expanded.value = null
  fullEntry.value = null
  busy.value = true
  failure.value = ''
  try {
    const result = await request({
      url: '/admin/runtime-log/read',
      params: { name: selected.value, before: offset },
      signal: controller.signal
    })
    if (offset != null) assertSameLog(page.value, result)
    page.value = result
    history.value = nextHistory
    if (!silent && viewport.value) viewport.value.scrollTop = 0
  } catch (error) {
    stopLive()
    if (!controller.signal.aborted) failure.value = error.message
  } finally {
    busy.value = false
  }
}

const viewport = ref(null)
onMounted(() => {
  getAdminConfig().then(config => { environment.value = config.env || config.envName })
  refresh()
})
onDeactivated(() => {
  stopLive()
  dialog.value = false
  cancelDetail()
})
onUnmounted(() => {
  observer.disconnect()
  cancelDetail()
  stopLive()
  controller.abort()
})
</script>

<style scoped>
:global(.content-container:has(> .runtime-log)) {
  height: 100%;
}

.runtime-log {
  display: grid;
  grid-template-columns: minmax(0, 1fr) clamp(210px, 19%, 300px);
  grid-template-rows: minmax(0, 1fr);
  gap: 12px;
  height: 100%;
  min-height: 390px;
  color: var(--admin-text);
  font-size: 13px;
}

.panel {
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
  background: var(--admin-card-bg);
  border: 1px solid var(--admin-border);
  border-radius: 8px;
}

.toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  padding: 12px;
}

.toolbar > .el-button {
  margin: 0;
}

.el-button-group {
  margin-left: auto;
}

.viewport, .file-list {
  flex: 1;
  overflow: auto;
  border-top: 1px solid var(--admin-border);
}

.viewport {
  min-height: 320px;
}

table {
  width: 100%;
  min-width: 630px;
  table-layout: fixed;
  border-spacing: 0;
}

.level { width: 100px; }
.env { width: 90px; }
.time { width: 184px; }

.log-time {
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}

th, td {
  padding: 10px 12px;
  text-align: left;
  vertical-align: top;
  border-bottom: 1px solid var(--admin-border);
  overflow-wrap: anywhere;
  line-height: 1.6;
}

th {
  position: sticky;
  top: 0;
  background: var(--admin-header-bg);
}

code, .detail pre {
  display: block;
  white-space: pre-wrap;
  font: 13px/1.6 Consolas, monospace;
  overflow-wrap: anywhere;
}

.preview {
  font-size: 13px;
}

.message:not(.expanded) .preview {
  max-height: 4.8em;
  overflow: hidden;
}

.message-actions, .detail-meta {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.message-actions {
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
  padding-top: 2px;
}

.message-actions button {
  background: none;
  border: 0;
  padding: 0;
  cursor: pointer;
  color: var(--el-color-primary);
  font-size: 12px;
}

.message {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 8px;
  align-items: start;
}

.message:not(.long, .partial, .expanded) .expand {
  display: none;
}

.detail {
  min-height: 100px;
}

.detail-meta {
  color: var(--admin-text-secondary);
  overflow-wrap: anywhere;
}

.detail pre {
  margin: 12px 0 0;
  max-height: 55vh;
  overflow: auto;
  padding: 12px;
  background: var(--admin-header-bg);
  border-radius: 6px;
}

h3 {
  margin: 14px 14px 10px;
  font-size: 16px;
}

.files .el-input {
  width: auto;
  margin: 0 12px 12px;
}

.file-row {
  display: flex;
  align-items: center;
  border-bottom: 1px solid var(--admin-border);
}

.file-delete {
  flex: none;
  margin-right: 6px;
  color: var(--admin-text-muted);
}

.file-delete:enabled:is(:hover, :focus-visible) {
  color: var(--el-color-danger);
}

.file-name {
  display: flex;
  align-items: baseline;
  gap: 8px;
  flex: 1;
  min-width: 0;
  padding: 12px;
  background: transparent;
  border: none;
  color: inherit;
  font: inherit;
  line-height: 1.6;
  text-align: left;
  overflow-wrap: anywhere;
  cursor: pointer;
}

.file-row:hover { background: var(--admin-hover-bg); }

.file-row.active {
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
}

@media (max-width: 1100px) {
  .runtime-log { min-height: 440px; }
}

@media (max-width: 767px) {
  .runtime-log {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: 170px minmax(430px, 1fr);
    min-height: 612px;
  }

  .files { grid-row: 1; }
  .toolbar { padding: 8px; }
}
</style>
