<template>
    <!-- 有子菜单的节点 -->
  <el-sub-menu 
    v-if="hasChildren" 
    :index="subMenuIndex"
    :class="menuNodeClass"
    :style="menuStyle"
    :popper-offset="10"
  >
    <template #title>
      <el-icon v-if="props.level === 0" class="menu-icon"><component :is="menuIcon" /></el-icon>
      <span class="menu-text">{{ menu.name }}</span>
    </template>
    <menu-item 
      v-for="child in visibleChildren" 
      :key="child.id" 
      :menu="child"
      :parent-index="subMenuIndex"
      :level="level + 1"
      :popper-offset="4"
    />
  </el-sub-menu>

  <!-- 叶子节点（没有子菜单） -->
  <el-menu-item 
    v-else 
    :index="itemIndex"
    :class="menuNodeClass"
    :style="menuStyle"
  >
    <el-icon v-if="props.level === 0" class="menu-icon"><component :is="menuIcon" /></el-icon>
    <span class="menu-text">{{ menu.name }}</span>
  </el-menu-item>
</template>

<script setup>
import { computed } from 'vue'
import * as icons from '@element-plus/icons-vue'
import { externalBlankMenuIndex, externalFrameRoutePath, isExternalBlankMenu, isExternalIframeMenu } from '@/platform/navigation/externalMenu'

const props = defineProps({
  menu: {
    type: Object,
    required: true
  },
  parentIndex: {
    type: String,
    default: ''
  },
  level: {
    type: Number,
    default: 0
  }
})

const visibleChildren = computed(() => {
  return (props.menu.children || []).filter(child => child && (isVisibleMenu(child) || child.children?.length))
})

const hasChildren = computed(() => visibleChildren.value.length > 0)
const hasRoute = computed(() => 
  isRoutePath(props.menu.path) || isExternalBlankMenu(props.menu) || isExternalIframeMenu(props.menu)
)
const subMenuIndex = computed(() => `${props.parentIndex || 'menu'}-${props.menu.id}`)
const itemIndex = computed(() => {
  if (isExternalBlankMenu(props.menu)) {
    return externalBlankMenuIndex(props.menu)
  }
  if (isExternalIframeMenu(props.menu)) {
    return externalFrameRoutePath(props.menu)
  }
  return hasRoute.value ? props.menu.path : subMenuIndex.value
})
const menuNodeClass = computed(() => [
  'menu-node',
  props.level === 0 ? 'menu-node--root' : 'menu-node--child'
])

const isRoutePath = (path) => typeof path === 'string' && path.startsWith('/')
const isVisibleMenu = (menu) => isRoutePath(menu?.path) || isExternalBlankMenu(menu) || isExternalIframeMenu(menu)

// 动态样式：padding-left + CSS level 变量
// 一级菜单有 icon：文字起点 = 16px 左缩进 + 30px icon 占位
// 二级菜单无 icon：直接使用同样的 46px 左缩进，让文字与一级菜单文字左对齐
const menuStyle = computed(() => {
  const paddingLeft = props.level === 0
    ? 16
    : 46 + (props.level - 1) * 24

  return {
    '--menu-pl': `${paddingLeft}px`
  }
})

// 获取图标组件
const menuIcon = computed(() => {
  if (!props.menu.icon) return icons.Setting
  
  const iconName = props.menu.icon
  // 尝试直接使用 PascalCase 名称
  if (icons[iconName]) {
    return icons[iconName]
  }
  // 尝试转换名称格式
  const normalizedName = iconName
    .replace(/[-_]([a-z])/g, (_, c) => c.toUpperCase())
    .replace(/^[a-z]/, c => c.toUpperCase())
  
  if (icons[normalizedName]) {
    return icons[normalizedName]
  }
  // 返回默认图标
  return icons.Setting
})
</script>

<style lang="less" scoped>
.menu-icon {
  display: inline-flex !important;
  align-items: center;
  justify-content: center;
  width: 20px !important;
  height: 20px !important;
  margin: 0 10px 0 0 !important;
  border-radius: 6px;
  font-size: 16px !important;
  color: inherit;
  background: rgba(255, 255, 255, .04);
  flex-shrink: 0;
  vertical-align: middle;
  transition: color .18s ease, background-color .18s ease;
}

.menu-text {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 14px;
  letter-spacing: 0;
}
</style>
