<template>
  <template v-if="actions.length">
    <slot v-for="action in shown" :key="action.name" :action="action" />
    <el-button v-if="collapsed" :text="global" :type="global ? 'default' : 'primary'"
      :title="title" :aria-label="title" @click="open = true">
      <el-icon v-if="global"><Grid /></el-icon>
      <template v-else>全部操作 ···</template>
    </el-button>
    <el-dialog v-model="open" append-to-body destroy-on-close class="gf-action-center"
      :title="title" :fullscreen="mobile" width="min(960px, 94vw)" align-center
      @open-auto-focus="input?.focus()" @closed="search = ''">
      <el-input ref="input" v-model="search" clearable :prefix-icon="Search"
        placeholder="搜索操作或分组" aria-label="搜索操作或分组" size="large" />
      <div class="action-groups">
        <section v-for="[label, items] in groups" :key="label">
          <h3>{{ label }}</h3>
          <div class="action-grid">
            <div v-for="item in items" :key="item.name" class="action-card">
              <button type="button" class="run" :disabled="loading(item)" @click="run(item)">
                <el-icon v-if="loading(item)" class="is-loading"><Loading /></el-icon>
                {{ item.label }}
              </button>
              <span v-if="item.pinned" class="fixed">固定</span>
              <button v-else type="button" class="star" :aria-pressed="favorites.includes(item)"
                :aria-label="(favorites.includes(item) ? '取消收藏' : '收藏') + item.label"
                @click="toggle(item)">
                {{ favorites.includes(item) ? '★' : '☆' }}
              </button>
            </div>
          </div>
        </section>
        <el-empty v-if="!groups.length" description="未找到相关操作" />
      </div>
      <template #footer>
        <div class="hint">点击星标添加到工具栏<span>常用 {{ favorites.length }}/{{ limit }}</span></div>
      </template>
    </el-dialog>
  </template>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { Grid, Loading, Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { favoriteActions, groupActions } from '../composables/actionCenter'

const props = defineProps({
  actions: { type: Array, required: true },
  pageKey: String,
  toolbarWidth: Number,
  global: Boolean,
  mobile: Boolean,
  loading: { type: Function, required: true }
})
const emit = defineEmits(['execute'])
const input = ref()
const open = ref(false)
const search = ref('')
const saved = ref(null)
const title = computed(() => props.global ? '全局操作' : '全部操作')
const limit = computed(() => props.global ? 3 : 5)
const key = computed(() => {
  try {
    const id = JSON.parse(localStorage.getItem('userInfo'))?.id
    if (id == null || (!props.global && !props.pageKey)) return null
    return 'gfcraft:action-favorites:' + id + (props.global ? ':global' : ':page:' + props.pageKey)
  } catch { return null }
})

watch(key, value => {
  open.value = false
  saved.value = null
  if (!value) return
  try {
    const names = JSON.parse(localStorage.getItem(value))
    if (Array.isArray(names)) saved.value = names
  } catch { /* Storage unavailable, use defaults. */ }
}, { immediate: true })

const groups = computed(() => groupActions(props.actions, search.value))
const favorites = computed(() => favoriteActions(props.actions, saved.value, limit.value))
// Reserve space for search, built-in buttons and the action dialog trigger.
const capacity = computed(() => {
  if (props.mobile) return 0
  if (props.global || !props.toolbarWidth) return limit.value
  const pinnedCount = props.actions.filter(a => a.pinned).length
  return Math.max(0, Math.min(limit.value, Math.floor((props.toolbarWidth - 540) / 120) - pinnedCount))
})
const collapsed = computed(() => props.actions.some(a => !a.pinned) && (
  props.mobile || saved.value !== null || props.actions.some(a => a.group?.trim()) ||
  props.actions.filter(a => !a.pinned).length > capacity.value
))
const shown = computed(() => {
  if (!collapsed.value) return props.actions
  const pinned = props.actions.filter(a => a.pinned)
  return [...pinned, ...favorites.value.slice(0, capacity.value)]
})

function toggle(item) {
  const names = favorites.value.map(a => a.name)
  const index = names.indexOf(item.name)
  if (index >= 0) names.splice(index, 1)
  else if (names.length < limit.value) names.push(item.name)
  else return ElMessage.warning('最多收藏 ' + limit.value + ' 个常用操作，请先取消其他收藏')
  saved.value = names
  if (key.value) {
    try { localStorage.setItem(key.value, JSON.stringify(names)) }
    catch { ElMessage.warning('无法保存收藏，本次页面有效') }
  }
}

function run(item) {
  open.value = false
  emit('execute', item)
}
</script>

<style>
.el-dialog.gf-action-center.is-align-center {
  padding: 0;
  border-radius: 14px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  max-height: 88vh;
  max-height: 88dvh;
}
.el-dialog.gf-action-center.is-fullscreen { max-height: 100vh; max-height: 100dvh; border-radius: 0; }
.gf-action-center .el-dialog__header { padding: 20px 24px 14px; }
.gf-action-center .el-dialog__title { font-size: 21px; font-weight: 650; }
.gf-action-center .el-dialog__body { display: flex; flex-direction: column; min-height: 0; }
.gf-action-center .el-input { margin: 0 24px 16px; width: auto; flex: none; }
.gf-action-center .el-dialog__footer { padding: 12px 24px; }
</style>

<style scoped>
.action-groups {
  background: var(--el-fill-color-lighter);
  border-block: 1px solid var(--el-border-color-lighter);
  padding: 20px 24px;
  overflow: auto;
  overscroll-behavior: contain;
  flex: 1 1 auto;
}
section + section { margin-top: 24px; }
h3 { margin: 0 0 12px; font-size: 17px; color: var(--el-text-color-primary); }
.action-grid { display: grid; grid-template-columns: repeat(3,minmax(0,1fr)); gap: 10px; }
.action-card {
  display: flex;
  align-items: center;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color);
  border-radius: 9px;
  padding-right: 8px;
}
.action-card:hover, .action-card:focus-within { border-color: var(--el-color-primary-light-3); }
button { border: 0; cursor: pointer; background: transparent; font: inherit; }
.run {
  flex: 1;
  min-width: 0;
  align-self: stretch;
  padding: 14px 12px;
  text-align: left;
  overflow-wrap: anywhere;
  color: var(--el-text-color-primary);
}
.run:hover { color: var(--el-color-primary); }
.run:disabled { cursor: wait; opacity: .6; }
.fixed { font-size: 12px; color: var(--el-text-color-secondary); }
.star { width: 32px; height: 32px; font-size: 21px; border-radius: 7px; color: #a6b1c4; }
.star:hover, .star[aria-pressed=true] { background: #fff3d9; color: #a66700; }
.hint { display: flex; justify-content: space-between; align-items: center; color: var(--el-text-color-regular); font-size: 14px; }
.hint span { background: var(--el-fill-color-light); border-radius: 16px; padding: 5px 10px; }
@media (max-width: 900px) { .action-grid { grid-template-columns: repeat(2,minmax(0,1fr)); } }
@media (max-width: 600px) { .action-grid { grid-template-columns: 1fr; } }
</style>
