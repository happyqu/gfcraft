<template>
  <ul class="collapsed-menu-list">
    <li v-for="menu in menus" :key="menu.id">
      <button v-if="menu.children?.length" class="collapsed-menu-label" type="button">{{ menu.name }}</button>
      <button v-else class="collapsed-menu-link" :class="{ 'is-active': getMenuIndex(menu) === activePath }" type="button" @click="selectMenu(menu)">
        {{ menu.name }}
      </button>
      <CollapsedMenuItems v-if="menu.children?.length" :menus="menu.children" :active-path="activePath" @select="$emit('select', $event)" />
    </li>
  </ul>
</template>

<script setup>
import { externalBlankMenuIndex, externalFrameRoutePath, isExternalBlankMenu, isExternalIframeMenu } from '@/platform/navigation/externalMenu'

const props = defineProps({
  menus: { type: Array, default: () => [] },
  activePath: { type: String, default: '' }
})
const emit = defineEmits(['select'])

function getMenuIndex(menu) {
  if (isExternalBlankMenu(menu)) return externalBlankMenuIndex(menu)
  if (isExternalIframeMenu(menu)) return externalFrameRoutePath(menu)
  return menu.path
}

function selectMenu(menu) {
  const index = getMenuIndex(menu)
  if (index?.startsWith('/') || isExternalBlankMenu(menu)) emit('select', index)
}
</script>

<style scoped>
.collapsed-menu-list { margin: 0; padding: 0; list-style: none; }
.collapsed-menu-list .collapsed-menu-list { padding-left: 12px; }
.collapsed-menu-label, .collapsed-menu-link { width: 100%; padding: 8px 10px; color: #606266; text-align: left; background: none; border: 0; border-radius: 4px; }
.collapsed-menu-label { color: #303133; font-weight: 500; cursor: default; }
.collapsed-menu-link { cursor: pointer; }
.collapsed-menu-link:hover { color: #1677ff; background: #f5f7fa; }
.collapsed-menu-link.is-active { color: #1677ff; background: #ecf5ff; }
</style>
