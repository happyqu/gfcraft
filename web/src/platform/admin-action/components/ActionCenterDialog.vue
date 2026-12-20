<template>
  <el-dialog v-model="open" append-to-body destroy-on-close class="gf-action-center"
    :title="title" :fullscreen="mobile" width="min(960px, 94vw)" align-center
    @open-auto-focus="input?.focus()" @closed="search = ''">
    <div v-if="context" class="record-context">{{ context }}</div>
    <el-input ref="input" v-model="search" clearable :prefix-icon="Search"
      placeholder="搜索操作或分组" aria-label="搜索操作或分组" size="large" />
    <div class="action-groups">
      <section v-if="hiddenFavorites.length" class="hidden-favorites">
        <h3>当前行不可用的收藏</h3>
        <div class="action-grid">
          <div v-for="item in hiddenFavorites" :key="item.name" class="action-card">
            <div class="hidden-favorite-label">
              <span>{{ item.label }}</span>
              <span class="fixed">当前行不可用</span>
            </div>
            <button type="button" class="star" :aria-pressed="true"
              :aria-label="'取消收藏' + item.label" @click="$emit('toggle', item)">★</button>
          </div>
        </div>
      </section>
      <section v-for="[label, items] in groups" :key="label">
        <h3>{{ label }}</h3>
        <div class="action-grid">
          <div v-for="item in items" :key="item.name" class="action-card">
            <button type="button" class="run" :class="{ danger: item.type === 'danger' }" :disabled="loading(item)" @click="run(item)">
              <el-icon v-if="loading(item)" class="is-loading"><Loading /></el-icon>
              {{ item.label }}
            </button>
            <span v-if="item.pinned" class="fixed">固定</span>
            <button v-else type="button" class="star" :aria-pressed="favorites.includes(item)"
              :aria-label="(favorites.includes(item) ? '取消收藏' : '收藏') + item.label"
              @click="$emit('toggle', item)">
              {{ favorites.includes(item) ? '★' : '☆' }}
            </button>
          </div>
        </div>
      </section>
      <el-empty v-if="!groups.length" description="未找到相关操作" />
    </div>
    <template #footer>
      <div class="hint">点击星标添加到{{ context ? '操作列' : '工具栏' }}<span>常用 {{ favorites.length }}/{{ limit }}</span></div>
    </template>
  </el-dialog>
</template>

<script setup>
import { computed, ref } from 'vue'
import { Loading, Search } from '@element-plus/icons-vue'
import { groupActions } from '../composables/actionCenter'

const open = defineModel({ type: Boolean })
const props = defineProps({
  title: String,
  context: String,
  actions: Array,
  favorites: Array,
  limit: Number,
  mobile: Boolean,
  loading: Function
})
const emit = defineEmits(['execute', 'toggle'])
const input = ref()
const search = ref('')
const groups = computed(() => groupActions(props.actions, search.value))
// Only row dialogs can have favorites outside the current visible action list.
const hiddenFavorites = computed(() => props.context
  ? props.favorites.filter(item => !props.actions.some(action => action.name === item.name))
  : [])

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
.record-context { margin: 0 24px 14px; color: var(--el-text-color-regular); overflow-wrap: anywhere; }
.run.danger { color: var(--el-color-danger); }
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
.hidden-favorite-label {
  flex: 1;
  min-width: 0;
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  color: var(--el-text-color-secondary);
  overflow-wrap: anywhere;
}
.hidden-favorites .star { flex-shrink: 0; }
.fixed { font-size: 12px; color: var(--el-text-color-secondary); }
.star { width: 32px; height: 32px; font-size: 21px; border-radius: 7px; color: #a6b1c4; }
.star:hover, .star[aria-pressed=true] { background: #fff3d9; color: #a66700; }
.hint { display: flex; justify-content: space-between; align-items: center; color: var(--el-text-color-regular); font-size: 14px; }
.hint span { background: var(--el-fill-color-light); border-radius: 16px; padding: 5px 10px; }
@media (max-width: 900px) { .action-grid { grid-template-columns: repeat(2,minmax(0,1fr)); } }
@media (max-width: 600px) { .action-grid { grid-template-columns: 1fr; } }
</style>
