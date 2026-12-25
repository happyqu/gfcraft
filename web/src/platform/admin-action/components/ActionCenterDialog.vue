<template>
  <el-dialog v-model="open" append-to-body destroy-on-close class="gf-action-center"
    :title="title" :fullscreen="mobile" width="min(960px, 95vw)" align-center
    @open-auto-focus="input?.focus()" @closed="search = ''">
    <el-input ref="input" v-model="search" clearable :prefix-icon="Search"
      placeholder="搜索操作或分组" aria-label="搜索操作或分组" size="large" />
    <div class="action-groups" :key="search">
      <section v-for="[label, items] in groups" :key="label">
        <h3>{{ label }}</h3>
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
        <span class="count">常用 {{ favorites.length }}/{{ limit }}</span>
      </div>
    </template>
  </el-dialog>
</template>

<script setup>
import { computed, ref } from 'vue'
import { Loading, Search, Star, StarFilled } from '@element-plus/icons-vue'
import { groupActions } from '../composables/actionCenter'

const open = defineModel({ type: Boolean })
const props = defineProps({
  title: String,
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

function run(item) {
  open.value = false
  emit('execute', item)
}
</script>

<style>
.el-dialog.gf-action-center {
  --gutter: 18px;
  --action-line: #dfe7f1;
  --action-ink: #23334c;
  display: flex;
  flex-direction: column;
  padding: 0;
  max-height: calc(100vh - 20px);
  max-height: calc(100dvh - 20px);
  border: 1px solid var(--action-line);
  overflow: hidden;
  border-radius: 14px;
}
.el-dialog.gf-action-center.is-fullscreen {
  --gutter: 16px;
  width: 100% !important;
  max-width: none !important;
  margin: 0 !important;
  border-radius: 0 !important;
  height: 100vh;
  height: 100dvh;
  max-height: 100vh;
  max-height: 100dvh;
}
.gf-action-center .el-dialog__header { padding: 12px var(--gutter) 8px !important; }
.gf-action-center .el-dialog__title {
  color: var(--action-ink);
  font-size: 18px;
  font-weight: 650;
  line-height: 32px;
}
.gf-action-center .el-dialog__headerbtn {
  top: 12px;
  right: var(--gutter);
  width: 32px;
  height: 32px;
  background: #f0f4f8;
  border-radius: 7px;
}
.gf-action-center .el-dialog__headerbtn .el-dialog__close { color: #485870; stroke: currentColor; stroke-width: 80; }
.gf-action-center .el-dialog__headerbtn:hover { background: #e4ebf4; }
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
  margin: 0 var(--gutter) 12px;
  width: auto;
  flex: none;
  --el-input-border-radius: 8px;
  --el-input-height: 38px;
  --el-input-icon-color: #64748b;
}
.gf-action-center .el-input__wrapper { padding-inline: 12px; }
.gf-action-center .el-input__wrapper.is-focus {
  box-shadow: inset 0 0 0 1px #5186d9, 0 0 0 2px #e4edfb;
}
.gf-action-center .el-dialog__footer { padding: 9px var(--gutter) !important; }
</style>

<style scoped>
.action-groups {
  padding: 10px var(--gutter) 14px;
  background: #f6f8fc;
  border-block: 1px solid var(--action-line);
  overflow: auto;
  overscroll-behavior: contain;
  flex: 1 1 auto;
}
section + section { margin-top: 14px; }
h3 {
  margin: 0 0 6px;
  font-size: 13px;
  line-height: 18px;
  font-weight: 600;
  color: #52637e;
  overflow-wrap: anywhere;
}
.action-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 6px;
}
.action-card {
  display: flex;
  align-items: center;
  padding-right: 4px;
  background: white;
  border: 1px solid var(--action-line);
  border-radius: 8px;
  transition: border-color .15s;
}
.action-card:hover, .action-card:focus-within { border-color: var(--el-color-primary-light-3); }
button {
  display: flex;
  align-items: center;
  font: inherit;
  border: 0;
  border-radius: 5px;
  cursor: pointer;
  background: transparent;
}
button:focus-visible { outline: 2px solid var(--el-color-primary); outline-offset: -2px; }
.run {
  flex: 1;
  gap: 6px;
  min-width: 0;
  min-height: 36px;
  align-self: stretch;
  padding: 7px 10px;
  font-size: 13px;
  line-height: 19px;
  text-align: left;
  overflow-wrap: anywhere;
  color: var(--action-ink);
}
.run:hover { color: var(--el-color-primary); }
.run.danger { color: var(--el-color-danger); }
.run:disabled { cursor: wait; opacity: .6; }
.fixed { padding-inline: 6px; font-size: 12px; color: var(--el-text-color-secondary); }
.star {
  flex: none;
  justify-content: center;
  width: 28px;
  height: 28px;
  padding: 0;
  font-size: 17px;
  color: #bdc9db;
}
.star:hover, .star[aria-pressed=true] { color: #925500; background: #fff2d6; }
.star[aria-pressed=true] { font-size: 20px; }
.hint {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: #52637e;
}
.count {
  padding: 3px 9px;
  line-height: 17px;
  border-radius: 14px;
  background: #eef3fa;
  white-space: nowrap;
  color: #415678;
}
@media (max-width: 740px) {
  .action-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 540px) {
  .action-grid { grid-template-columns: minmax(0, 1fr); }
  .star { width: 38px; height: 38px; }
  .run { min-height: 46px; font-size: 14px; }
}
</style>
