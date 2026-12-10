/**
 * 响应式断点 composable
 * 用于在 Vue 组件中检测移动端 / 平板 / 桌面端
 */
import { ref, onMounted, onBeforeUnmount, computed } from 'vue'

const BREAKPOINTS = {
  mobile: 767,
  tablet: 1023
}

/**
 * useResponsive - 响应式断点检测
 *
 * @returns {Object}
 *   isMobile  {Ref<boolean>}  - 宽度 <= 767px
 *   isTablet  {Ref<boolean>}  - 768px ~ 1023px
 *   isDesktop {Ref<boolean>}  - 宽度 >= 1024px
 *   dialogWidth {ComputedRef<string>} - 弹窗推荐宽度
 *   dialogWidthLg {ComputedRef<string>} - 大型弹窗推荐宽度
 *   paginationLayout {ComputedRef<string>} - 分页 layout
 */
export function useResponsive() {
  const windowWidth = ref(typeof window !== 'undefined' ? window.innerWidth : 1280)

  const handleResize = () => {
    windowWidth.value = window.innerWidth
  }

  onMounted(() => {
    window.addEventListener('resize', handleResize)
  })

  onBeforeUnmount(() => {
    window.removeEventListener('resize', handleResize)
  })

  const isMobile = computed(() => windowWidth.value <= BREAKPOINTS.mobile)
  const isTablet = computed(() => windowWidth.value > BREAKPOINTS.mobile && windowWidth.value <= BREAKPOINTS.tablet)
  const isDesktop = computed(() => windowWidth.value > BREAKPOINTS.tablet)

  // 标准弹窗宽度（500~600px 级别）
  const dialogWidth = computed(() => {
    if (isMobile.value) return 'calc(100vw - 16px)'
    if (isTablet.value) return '560px'
    return '600px'
  })

  // 大型弹窗宽度（700px+ 级别）
  const dialogWidthLg = computed(() => {
    if (isMobile.value) return 'calc(100vw - 16px)'
    if (isTablet.value) return '680px'
    return '800px'
  })

  // 超大弹窗（1000px+ 级别，如奖品管理）
  const dialogWidthXl = computed(() => {
    if (isMobile.value) return 'calc(100vw - 16px)'
    if (isTablet.value) return 'calc(100vw - 48px)'
    return '1100px'
  })

  // 表单 label 位置
  const formLabelPosition = computed(() => isMobile.value ? 'top' : 'right')

  // 分页 layout
  const paginationLayout = computed(() =>
    isMobile.value
      ? 'total, prev, pager, next'
      : 'total, sizes, prev, pager, next, jumper'
  )

  return {
    windowWidth,
    isMobile,
    isTablet,
    isDesktop,
    dialogWidth,
    dialogWidthLg,
    dialogWidthXl,
    formLabelPosition,
    paginationLayout
  }
}
