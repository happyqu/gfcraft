<template>
  <div class="tabs-view">
    <!-- 左箭头 -->
    <button
      class="scroll-btn scroll-btn-left"
      :class="{ 'is-disabled': !canScrollLeft }"
      @click="scrollLeft"
      type="button"
    >
      <el-icon><ArrowLeft /></el-icon>
    </button>

    <!-- 右箭头 -->
    <button
      class="scroll-btn scroll-btn-right"
      :class="{ 'is-disabled': !canScrollRight }"
      @click="scrollRight"
      type="button"
    >
      <el-icon><ArrowRight /></el-icon>
    </button>

    <el-scrollbar ref="scrollbarRef" class="tabs-container" @scroll="updateScrollState">
      <div ref="tabsWrapperRef" class="tabs-wrapper">
        <span ref="indicatorRef" class="tab-indicator" aria-hidden="true" />
        <div
          v-for="tab in visitedTabs"
          :key="tab.path"
          :class="['tab-item', { 'is-active': isActive(tab) }]"
          :title="`${tab.title}（双击刷新）`"
          @click="handleTabClick(tab)"
          @dblclick="refreshTab(tab)"
          @contextmenu.prevent="showContextMenu($event, tab)"
        >
          <el-icon
            v-if="refreshingTabs.has(tab.path)"
            class="tab-refresh-spinner"
            role="status"
            aria-label="正在刷新"
          >
            <Loading />
          </el-icon>
          <span class="tab-title">{{ tab.title }}</span>
          <el-icon
            v-if="!tab.affix"
            class="tab-close-icon"
            @click.stop="closeTab(tab)"
          >
            <Close />
          </el-icon>
        </div>
      </div>
    </el-scrollbar>

    <!-- 右键菜单 -->
    <ul
      v-show="contextMenuVisible"
      :style="contextMenuStyle"
      class="context-menu"
      @click="hideContextMenu"
    >
      <li @click="refreshSelectedTab">
        <el-icon><Refresh /></el-icon>
        刷新
      </li>
      <li v-if="!selectedTab.affix" @click="closeSelectedTab">
        <el-icon><Close /></el-icon>
        关闭
      </li>
      <li @click="closeOtherTabs">
        <el-icon><CircleClose /></el-icon>
        关闭其他
      </li>
      <li @click="closeAllTabs">
        <el-icon><CircleCloseFilled /></el-icon>
        关闭所有
      </li>
    </ul>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTabsStore } from '@/platform/navigation/stores/tabs'
import {
  Close,
  Refresh,
  Loading,
  CircleClose,
  CircleCloseFilled,
  ArrowLeft,
  ArrowRight
} from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const tabsStore = useTabsStore()
defineProps({
  refreshingTabs: {
    type: Set,
    default: () => new Set()
  }
})
const emit = defineEmits(['refresh'])

const scrollbarRef = ref(null)
const tabsWrapperRef = ref(null)
const indicatorRef = ref(null)
let resizeObserver
const contextMenuVisible = ref(false)
const contextMenuStyle = ref({})
const selectedTab = ref({})
const canScrollLeft = ref(false)
const canScrollRight = ref(false)

// 滚动相关
const SCROLL_STEP = 160

const updateScrollState = () => {
  const el = scrollbarRef.value?.wrapRef
  if (!el) return
  canScrollLeft.value = el.scrollLeft > 0
  canScrollRight.value = el.scrollLeft + el.clientWidth < el.scrollWidth - 1
}

const scrollLeft = () => {
  const el = scrollbarRef.value?.wrapRef
  if (!el) return
  el.scrollBy({ left: -SCROLL_STEP, behavior: 'smooth' })
}

const scrollRight = () => {
  const el = scrollbarRef.value?.wrapRef
  if (!el) return
  el.scrollBy({ left: SCROLL_STEP, behavior: 'smooth' })
}

// 将激活的 tab 滚动到可视区域
const scrollActiveTabIntoView = (behavior = 'smooth') => {
  const wrap = scrollbarRef.value?.wrapRef
  const active = tabsWrapperRef.value?.querySelector('.tab-item.is-active')
  if (!wrap || !wrap.clientWidth) return
  if (active) {
    const viewport = wrap.getBoundingClientRect()
    const tab = active.getBoundingClientRect()
    const offset = tab.left < viewport.left
      ? tab.left - viewport.left
      : Math.max(0, tab.right - viewport.right)
    const indicator = indicatorRef.value
    indicator.style.transitionDuration = behavior === 'instant' || !indicator.style.transform ? '0s' : ''
    indicator.style.transform = `translateX(${active.offsetLeft + 8}px) scaleX(${Math.max(0, active.offsetWidth - 16)})`
    if (offset) wrap.scrollBy({ left: offset, behavior })
  } else {
    indicatorRef.value.style.transform = ''
  }
  updateScrollState()
}

const visitedTabs = computed(() => tabsStore.visitedTabs)

// 判断当前tab是否激活
const isActive = (tab) => tab.path === route.path

// 点击tab：只负责切换，刷新交给双击/右键/更多菜单
const handleTabClick = async (tab) => {
  if (!isActive(tab)) {
    return router.push(tab.path)
  }
  scrollActiveTabIntoView()
}

// 双击刷新指定tab
const refreshTab = (tab) => {
  hideContextMenu()
  if (!isActive(tab)) {
    router.push(tab.path).then(async () => {
      await nextTick()
      emit('refresh', tab.path)
    })
    return
  }
  emit('refresh', tab.path)
}

// 关闭tab
const closeTab = (tab) => {
  tabsStore.delVisitedTab(tab)
  if (isActive(tab)) {
    toLastTab()
  }
}

// 跳转到最后一个tab
const toLastTab = () => {
  const latestTab = visitedTabs.value.slice(-1)[0]
  if (latestTab) {
    router.push(latestTab.path)
  } else {
    router.push('/')
  }
}

// 显示右键菜单
const showContextMenu = (event, tab) => {
  selectedTab.value = tab
  contextMenuVisible.value = true
  contextMenuStyle.value = {
    left: `${event.clientX}px`,
    top: `${event.clientY}px`
  }
}

// 隐藏右键菜单
const hideContextMenu = () => {
  contextMenuVisible.value = false
}

// 刷新选中的tab
const refreshSelectedTab = () => refreshTab(selectedTab.value)

// 关闭选中的tab
const closeSelectedTab = () => {
  if (!selectedTab.value.affix) {
    closeTab(selectedTab.value)
  }
  hideContextMenu()
}

// 关闭其他tab
const closeOtherTabs = () => {
  tabsStore.delOtherTabs(selectedTab.value)
  hideContextMenu()
}

// 关闭所有tab
const closeAllTabs = () => {
  tabsStore.delAllTabs()
  hideContextMenu()
  toLastTab()
}

// 监听路由变化
watch(
  () => route.path,
  (path) => {
    tabsStore.addVisitedTab({
      name: route.name,
      path,
      title: route.meta.title || route.name,
      affix: route.meta.affix || false
    })
  },
  { immediate: true }
)

watch([() => route.path, () => visitedTabs.value.map(tab => tab.path)], () => scrollActiveTabIntoView(), { flush: 'post' })

// 点击其他地方隐藏右键菜单
const handleClickOutside = (event) => {
  if (!event.target.closest('.context-menu') && !event.target.closest('.tab-item')) {
    hideContextMenu()
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  // 首次布局和右侧工具栏宽度变化后，重新定位恢复的标签。
  resizeObserver = new ResizeObserver(() => scrollActiveTabIntoView('instant'))
  resizeObserver.observe(scrollbarRef.value.wrapRef)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
  resizeObserver?.disconnect()
})
</script>

<style lang="less" scoped>
// =================== 设计令牌 ===================
@tab-height: 32px;
@tab-height-m: 40px;
@tab-radius: 6px;
@tab-font: 13px;
@color-text: #5f6368;
@color-text-hover: #333;
@color-text-active: #1a73e8;
@color-bg-bar: transparent;
@color-bg-tab: transparent;
@color-bg-tab-hover: rgba(0, 0, 0, 0.04);
@color-bg-active: rgba(26, 115, 232, 0.06);
@color-indicator: #1a73e8;
@color-hover: rgba(26, 115, 232, 0.06);

// =================== Tab 栏容器 ===================
.tabs-view {
  position: relative;
  z-index: 10;
  flex: 1;
  height: 100%;
  min-width: 0;
  padding: 0 28px;

  @media screen and (max-width: 767px) {
    padding: 0 4px;
  }
}

// =================== 滚动箭头 ===================
.scroll-btn {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  z-index: 20;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: @tab-height;
  padding: 0;
  color: #9aa0a6;
  background: transparent;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  transition: color 0.15s, background-color 0.15s;

  .el-icon {
    font-size: 13px;
  }

  &:hover:not(.is-disabled) {
    color: @color-text-active;
    background: @color-hover;
  }

  &.is-disabled {
    cursor: default;
    color: #d4d7dc;
    background: transparent;
  }
}

.scroll-btn-left {
  left: 4px;
}

.scroll-btn-right {
  right: 4px;
}

@media screen and (max-width: 767px) {
  .scroll-btn {
    // 手机直接横滑标签栏
    display: none;
  }
}

// =================== 滚动容器 ===================
.tabs-container {
  height: 100%;

  :deep(.el-scrollbar__view) {
    height: 100%;
  }

  :deep(.el-scrollbar__bar) {
    display: none;
  }
}

// =================== Tab 列表 ===================
.tabs-wrapper {
  position: relative;
  display: flex;
  align-items: center;
  height: 100%;
  gap: 2px;
  padding-left: 2px;

  @media screen and (max-width: 767px) {
    gap: 1px;
  }
}

// =================== 单个 Tab ===================
.tab-indicator {
  position: absolute;
  left: 0;
  top: calc(50% + 13px);
  width: 1px;
  height: 2px;
  background: @color-indicator;
  transform: scaleX(0);
  transform-origin: left;
  pointer-events: none;

  @media (prefers-reduced-motion: no-preference) {
    transition: transform 160ms cubic-bezier(.2, 0, 0, 1);
  }

  @media screen and (max-width: 767px) {
    top: calc(50% + 18px);
  }
}

.tab-item {
  position: relative;
  display: inline-flex;
  align-items: center;
  flex-shrink: 0;
  height: @tab-height;
  max-width: 160px;
  padding: 0 14px;
  color: @color-text;
  font-size: @tab-font;
  line-height: 1;
  white-space: nowrap;
  cursor: pointer;
  user-select: none;
  background: @color-bg-tab;
  border: none;
  border-radius: @tab-radius;
  transition: color 0.15s, background 0.15s;

  &:hover {
    color: @color-text-hover;
    background: @color-bg-tab-hover;

    .tab-close-icon {
      opacity: 0.7;
    }
  }

  &.is-active {
    color: @color-text-active;
    text-shadow: 0 0 0.4px currentColor;
    background: @color-bg-active;

    .tab-close-icon {
      color: @color-text-active;
      opacity: 0.85;
    }
  }

  @media screen and (max-width: 767px) {
    height: @tab-height-m;
    max-width: 124px;
    padding: 0 6px 0 10px;
    font-size: 14px;
    border-radius: 5px;

    .tab-close-icon {
      opacity: 0.55;
    }
  }
}

// =================== 刷新状态 ===================
.tab-refresh-spinner {
  position: absolute;
  top: 50%;
  left: 2px;
  transform: translateY(-50%);
  color: @color-text-active;
  font-size: 12px;
  animation: tab-refresh-spin 800ms linear infinite;

  @media screen and (max-width: 767px) {
    left: 1px;
    font-size: 9px;
  }
}

@keyframes tab-refresh-spin {
  from { transform: translateY(-50%) rotate(0); }
  to { transform: translateY(-50%) rotate(360deg); }
}

@media (prefers-reduced-motion: reduce) {
  .tab-refresh-spinner {
    animation: none;
  }
}

// =================== Tab 标题 ===================
.tab-title {
  overflow: hidden;
  max-width: 110px;
  margin-right: 6px;
  text-overflow: ellipsis;

  @media screen and (max-width: 767px) {
    max-width: 68px;
    margin-right: 4px;
  }
}

// =================== 关闭图标 ===================
.tab-close-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 16px;
  margin-left: 0;
  color: #80868b;
  border-radius: 50%;
  opacity: 0;
  font-size: 10px;
  transition: color 0.1s, background 0.1s, opacity 0.1s;

  &:hover {
    color: #fff;
    background: #5f6368;
  }

  .is-active & {
    opacity: 0.85;

    &:hover {
      color: #fff;
      background: @color-text-active;
    }
  }

  @media screen and (max-width: 767px) {
    width: 32px;
    height: 36px;
    flex-shrink: 0;
    font-size: 14px;
    opacity: 0.8;
  }
}

// =================== 右键菜单 ===================
.context-menu {
  position: fixed;
  z-index: 1000;
  min-width: 130px;
  padding: 4px 0;
  margin: 0;
  list-style: none;
  background: #fff;
  border: 1px solid #e8eaef;
  border-radius: 8px;
  box-shadow: 0 6px 20px rgba(0, 0, 0, 0.1);

  li {
    display: flex;
    align-items: center;
    padding: 8px 14px;
    color: #3c4043;
    font-size: 13px;
    cursor: pointer;
    border-radius: 4px;
    margin: 0 4px;
    transition: background 0.1s;

    .el-icon {
      margin-right: 8px;
      font-size: 14px;
      color: #80868b;
    }

    &:hover {
      color: @color-text-active;
      background: @color-hover;

      .el-icon {
        color: @color-text-active;
      }
    }
  }
}
</style>
