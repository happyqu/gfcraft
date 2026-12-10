<template>
  <nav class="collapsed-sidebar-menu" aria-label="折叠导航">
    <div v-for="menu in menus" :key="menu.id" class="collapsed-menu-item">
      <el-popover
        v-if="menu.children?.length"
        placement="right-start"
        trigger="hover"
        :width="200"
        :show-arrow="false"
        popper-class="collapsed-menu-popover"
      >
        <template #reference>
          <button class="collapsed-menu-trigger" :class="{ 'is-active': hasActiveMenu(menu) }" type="button" :aria-label="menu.name" :aria-haspopup="true">
            <el-icon class="menu-icon"><component :is="getMenuIcon(menu.icon)" /></el-icon>
          </button>
        </template>
        <CollapsedMenuItems :menus="menu.children" :active-path="activePath" @select="$emit('select', $event)" />
      </el-popover>
      <el-tooltip v-else :content="menu.name" placement="right">
        <button
          class="collapsed-menu-trigger"
          :class="{ 'is-active': getMenuIndex(menu) === activePath }"
          type="button"
          :aria-label="menu.name"
          @click="selectMenu(menu)"
        >
          <el-icon class="menu-icon"><component :is="getMenuIcon(menu.icon)" /></el-icon>
        </button>
      </el-tooltip>
    </div>
  </nav>
</template>

<script setup>
import * as icons from '@element-plus/icons-vue'
import CollapsedMenuItems from './CollapsedMenuItems.vue'
import {
  externalBlankMenuIndex,
  externalFrameRoutePath,
  isExternalBlankMenu,
  isExternalIframeMenu
} from '@/platform/navigation/externalMenu'

const props = defineProps({
  menus: { type: Array, default: () => [] },
  activePath: { type: String, default: '' }
})
const emit = defineEmits(['select'])

const getMenuIcon = name => {
  if (!name) return icons.Setting
  const normalizedName = name
    .replace(/[-_]([a-z])/g, (_, letter) => letter.toUpperCase())
    .replace(/^[a-z]/, letter => letter.toUpperCase())
  return icons[name] || icons[normalizedName] || icons.Setting
}
const getMenuIndex = menu => {
  if (isExternalBlankMenu(menu)) return externalBlankMenuIndex(menu)
  if (isExternalIframeMenu(menu)) return externalFrameRoutePath(menu)
  return menu.path
}

function hasActiveMenu(menu) {
  return getMenuIndex(menu) === props.activePath || (menu.children || []).some(hasActiveMenu)
}

function selectMenu(menu) {
  const index = getMenuIndex(menu)
  if (index?.startsWith('/') || isExternalBlankMenu(menu)) emit('select', index)
}
</script>

<style lang="less" scoped>
.collapsed-sidebar-menu { flex: 1; padding: 6px 7px 14px; overflow-y: auto; }
.collapsed-menu-item { margin: 0 0 2px; }
.collapsed-menu-trigger {
  width: 40px;
  height: 40px;
  padding: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: #a3adbd;
  background: transparent;
  border: 0;
  border-radius: 6px;
  cursor: pointer;
}
.collapsed-menu-trigger:hover { color: #f5f7fb; background: rgba(255, 255, 255, .06); }
.collapsed-menu-trigger.is-active { color: #cfe5ff; background: rgba(22, 119, 255, .08); }
.menu-icon { width: 18px; height: 18px; margin: 0; }
</style>
