<template>
  <el-dialog v-model="open" append-to-body destroy-on-close class="gf-action-center"
    :title="title" :fullscreen="mobile" :width="compact ? 'min(440px, 94vw)' : 'min(680px, 94vw)'" align-center
    @open-auto-focus="input?.focus()" @closed="search = ''">
    <template #header="{ titleId, titleClass }">
      <div class="heading">
        <el-icon aria-hidden="true"><Grid v-if="global" /><Operation v-else /></el-icon>
        <h2 :id="titleId" :class="titleClass">{{ title }}</h2>
      </div>
    </template>
    <el-input v-if="actions.length > 6" ref="input" v-model="search" clearable :prefix-icon="Search"
      placeholder="搜索操作或分组" aria-label="搜索操作或分组" size="large" />
    <div class="action-groups" :class="{ compact }" :key="search">
      <section v-for="[label, items] in groups" :key="label">
        <h3 v-if="hasGroups">{{ label }}</h3>
        <div class="action-grid">
          <div v-for="item in items" :key="item.name" class="action-card">
            <button type="button" class="run" :class="{ danger: item.type === 'danger' }" :disabled="loading(item)" @click="run(item)">
              <el-icon v-if="loading(item)" class="is-loading"><Loading /></el-icon>
              <span>{{ item.label }}</span>
            </button>
            <span v-if="item.pinned" class="fixed">固定</span>
            <button v-else type="button" class="star" :aria-pressed="favorites.includes(item)"
              :aria-label="(favorites.includes(item) ? '取消收藏' : '收藏') + item.label"
              @click="$emit('toggle', item)">
              <el-icon aria-hidden="true"><StarFilled v-if="favorites.includes(item)" /><Star v-else /></el-icon>
            </button>
          </div>
        </div>
      </section>
      <el-empty v-if="!groups.length" :image-size="64" description="未找到相关操作" />
    </div>
    <template #footer>
      <div class="hint">
        <span>点击星标添加到工具栏</span>
        <span class="count"><el-icon><StarFilled /></el-icon>常用 {{ favorites.length }}/{{ limit }}</span>
      </div>
    </template>
  </el-dialog>
</template>

<script setup>
import { computed, ref } from 'vue'
import { Grid, Loading, Operation, Search, Star, StarFilled } from '@element-plus/icons-vue'
import { groupActions } from '../composables/actionCenter'

const open = defineModel({ type: Boolean })
const props = defineProps({
  title: String,
  global: Boolean,
  actions: Array,
  favorites: Array,
  limit: Number,
  mobile: Boolean,
  loading: Function
})
const emit = defineEmits(['execute', 'toggle'])
const input = ref()
const search = ref('')
const compact = computed(() => props.mobile || props.actions.length <= 6)
const hasGroups = computed(() => props.actions.some(item => item.group?.trim()))
const groups = computed(() => groupActions(props.actions, search.value))

function run(item) {
  open.value = false
  emit('execute', item)
}
</script>

<style>
.el-dialog.gf-action-center {
  --gutter: 20px;
  display: flex;
  flex-direction: column;
  padding: 0;
  max-height: min(720px, 84dvh);
  overflow: hidden;
  border-radius: 12px;
}
.el-dialog.gf-action-center.is-fullscreen {
  --gutter: 16px;
  width: 100% !important;
  max-width: none !important;
  margin: 0 !important;
  border-radius: 0 !important;
  height: 100dvh;
  max-height: 100dvh;
}
.gf-action-center .el-dialog__header { padding: 16px var(--gutter); }
.gf-action-center .el-dialog__headerbtn { top: 7px; right: 6px; }
.gf-action-center .el-dialog__body {
  display: flex;
  flex-direction: column;
  flex: 1 1 auto;
  min-height: 0;
  padding: 0 !important;
  max-height: none !important;
  overflow: hidden !important;
}
.gf-action-center .el-input {
  margin: 0 var(--gutter) 8px;
  width: auto;
  flex: none;
  --el-input-border-radius: 8px;
  --el-input-bg-color: var(--el-fill-color-lighter);
}
.gf-action-center .el-dialog__footer {
  padding: 12px var(--gutter);
  border-top: 1px solid var(--el-border-color-lighter);
  background: var(--el-fill-color-lighter);
}
</style>

<style scoped>
.heading, .hint, .count, .action-card, .run, .star {
  display: flex;
  align-items: center;
}
.heading { gap: 10px; }
.heading .el-icon {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  font-size: 17px;
  color: var(--el-color-primary);
  background: var(--el-color-primary-light-9);
}
.heading h2 { margin: 0; font-size: 17px; font-weight: 600; }
.action-groups {
  padding: 0 var(--gutter) 14px;
  overflow: auto;
  overscroll-behavior: contain;
}
section + section { margin-top: 10px; }
h3 {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 0;
  padding: 10px 0 6px;
  font-size: 13px;
  font-weight: 500;
  color: var(--el-text-color-secondary);
  overflow-wrap: anywhere;
}
h3::after { content: ''; flex: 1; height: 1px; background: var(--el-border-color-lighter); }
.action-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 2px 20px;
}
.compact .action-grid { grid-template-columns: minmax(0, 1fr); }
.action-card {
  border-radius: 7px;
  padding-right: 4px;
  transition: background-color .15s;
}
.action-card:hover, .action-card:focus-within { background: var(--el-fill-color-light); }
button {
  font: inherit;
  border: 0;
  border-radius: 6px;
  cursor: pointer;
  background: transparent;
}
button:focus-visible { outline: 2px solid var(--el-color-primary); outline-offset: -2px; }
.run {
  flex: 1;
  gap: 6px;
  min-width: 0;
  min-height: 44px;
  align-self: stretch;
  padding: 9px 10px;
  font-size: 14px;
  line-height: 1.5;
  text-align: left;
  overflow-wrap: anywhere;
  color: var(--el-text-color-primary);
}
.run:hover { color: var(--el-color-primary); }
.run.danger { color: var(--el-color-danger); }
.run:disabled { cursor: wait; opacity: .6; }
.fixed { padding-inline: 6px; font-size: 12px; color: var(--el-text-color-secondary); }
.star {
  flex: none;
  justify-content: center;
  width: 36px;
  height: 36px;
  font-size: 18px;
  color: var(--el-text-color-placeholder);
}
.star:hover { background: var(--el-color-warning-light-9); }
.star:hover, .star[aria-pressed=true], .count .el-icon { color: var(--el-color-warning); }
.star[aria-pressed=true] { font-size: 21px; }
.hint { justify-content: space-between; gap: 8px; font-size: 13px; color: var(--el-text-color-secondary); }
.count { gap: 4px; white-space: nowrap; color: var(--el-text-color-regular); }
.count .el-icon { font-size: 16px; }
@media (max-width: 768px) {
  .action-grid { grid-template-columns: minmax(0, 1fr); }
  .star { width: 44px; height: 44px; }
  .run { min-height: 48px; font-size: 15px; }
}
</style>
