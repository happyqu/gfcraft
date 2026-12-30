<template>
  <el-container class="layout-container">
    <!-- 移动端遮罩层 -->
    <div
      v-show="isMobile && drawerVisible"
      class="mobile-overlay"
      @click="drawerVisible = false"
    />

    <!-- 侧边栏：桌面端固定，移动端抽屉 -->
    <el-aside
      :width="isMobile ? '0px' : (isCollapse ? '54px' : '220px')"
      class="sidebar"
      :class="{
        'sidebar-collapse': !isMobile && isCollapse,
        'sidebar-mobile': isMobile,
        'sidebar-mobile-open': isMobile && drawerVisible,
        'sidebar-arrow-delayed': !isMobile && !isCollapse && !sidebarArrowVisible
      }"
    >
      <div class="logo" :class="{ 'logo-collapse': !isMobile && isCollapse }">
        <div class="logo-icon" :class="{ 'logo-icon-has-image': adminLogo }">
          <img v-if="adminLogo" :src="adminLogo" :alt="adminTitle" />
        </div>
        <span v-if="isMobile || !isCollapse" class="logo-title">{{ adminTitle }}</span>
        <!-- 移动端关闭按钮 -->
        <el-button
          v-if="isMobile"
          class="drawer-close-btn"
          aria-label="关闭菜单"
          text
          @click="drawerVisible = false"
        >
          <el-icon><Close /></el-icon>
        </el-button>
      </div>
      <div
        v-if="menuSearchEnabled"
        class="menu-search"
        :class="{ 'menu-search-collapsed': !isMobile && isCollapse }"
      >
        <el-input
          v-if="isMobile || !isCollapse"
          ref="menuSearchInputRef"
          v-model="menuKeyword"
          class="menu-search-input"
          placeholder="搜索菜单"
          clearable
          :prefix-icon="Search"
          aria-label="搜索菜单"
          @keydown.esc="clearMenuSearch"
        />
        <el-tooltip v-else content="搜索菜单" placement="right">
          <button class="menu-search-trigger" type="button" aria-label="搜索菜单" @click="openMenuSearch">
            <el-icon><Search /></el-icon>
          </button>
        </el-tooltip>
      </div>
      <el-menu
        v-show="(isMobile || !isCollapse) && displayedMenuList.length"
        :collapse="false"
        ref="menuRef"
        :default-active="activeMenu"
        :unique-opened="!isMenuSearching"
        class="menu"
        :collapse-transition="false"
        background-color="#111827"
        text-color="#a3adbd"
        active-text-color="#e6f4ff"
        @select="handleMenuSelect"
      >
        <menu-item v-for="menu in displayedMenuList" :key="menu.id" :menu="menu" />
      </el-menu>
      <CollapsedSidebarMenu
        v-show="!isMobile && isCollapse"
        :menus="displayedMenuList"
        :active-path="activeMenu"
        @select="handleMenuSelect"
      />
      <div v-if="isMenuSearching && !displayedMenuList.length" class="menu-search-empty">
        未找到相关菜单
      </div>
    </el-aside>
    
    <el-container
      class="layout-main"
      :class="{ 'layout-main-collapse': !isMobile && isCollapse }"
    >
      <el-header class="header">
        <div class="header-top">
          <div class="header-left">
            <!-- 移动端：汉堡菜单按钮 -->
            <button class="collapse-btn" @click="handleToggleMenu" type="button"
              :aria-label="isMobile ? '打开菜单' : (isCollapse ? '展开菜单' : '收起菜单')"
              :aria-expanded="isMobile ? drawerVisible : !isCollapse">
              <el-icon>
                <Menu v-if="isMobile" />
                <Fold v-else-if="!isCollapse" />
                <Expand v-else />
              </el-icon>
            </button>
            <TabsView :refreshing-tabs="refreshingTabs" @refresh="refreshTab" />
          </div>
          <div class="header-right">
            <el-tag v-if="environmentLabel" size="small" effect="plain" class="environment-tag">
              {{ environmentLabel }}
            </el-tag>
            <ActionToolbar global :actions="visibleGlobalActions" :mobile="isMobile" :toolbar-width="globalToolbarWidth"
              :loading="isGlobalActionLoading" @execute="handleGlobalAction" v-slot="{ action }">
              <el-tooltip
                :content="action.tooltip || action.label"
                placement="bottom"
              >
                <el-button
                  class="action-btn"
                  :aria-label="action.label"
                  size="small"
                  text
                  :loading="isGlobalActionLoading(action)"
                  @click="handleGlobalAction(action)"
                >
                  <el-icon v-if="!isGlobalActionLoading(action)">
                    <component :is="getGlobalActionIcon(action.icon)" />
                  </el-icon>
                </el-button>
              </el-tooltip>
            </ActionToolbar>
            <div v-if="!isMobile" class="tabs-actions">
              <el-tooltip content="刷新当前页" placement="bottom">
                <el-button class="action-btn" size="small" text aria-label="刷新当前页" @click="refreshCurrentTab">
                  <el-icon><Refresh /></el-icon>
                </el-button>
              </el-tooltip>
              <el-dropdown popper-class="gf-action-menu" :show-arrow="true" @command="handleTabAction" trigger="click">
                <el-button class="action-btn" size="small" text>
                  <el-icon><More /></el-icon>
                </el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item command="refresh">
                      <el-icon><Refresh /></el-icon>
                      刷新当前页
                    </el-dropdown-item>
                    <el-dropdown-item command="closeCurrent" :disabled="!currentTab || currentTab.affix">
                      <el-icon><Close /></el-icon>
                      关闭当前页
                    </el-dropdown-item>
                    <el-dropdown-item command="closeOthers">
                      <el-icon><CircleClose /></el-icon>
                      关闭其他
                    </el-dropdown-item>
                    <el-dropdown-item command="closeAll">
                      <el-icon><CircleCloseFilled /></el-icon>
                      关闭所有
                    </el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
            <el-dropdown popper-class="gf-action-menu" :show-arrow="true"
              trigger="click"
              placement="bottom-end"
              :popper-options="{ modifiers: [{ name: 'offset', options: { offset: [-6, 16] } }] }"
              @command="handleUserAction"
            >
              <div class="user-info">
                <el-icon><UserFilled /></el-icon>
                <span v-if="!isMobile" class="username">{{ username }}</span>
                <el-icon class="dropdown-icon"><ArrowDown /></el-icon>
              </div>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="changePassword">
                    <el-icon><Lock /></el-icon>
                    修改密码
                  </el-dropdown-item>
                  <el-dropdown-item divided command="logout">
                    <el-icon><SwitchButton /></el-icon>
                    退出登录
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </div>
      </el-header>
      
      <el-main class="main-content">
        <div class="content-container">
          <div id="admin-resource-pages"></div>
          <router-view v-slot="{ Component, route }">
            <AdminListLoading v-if="waitingForList" class="tab-loading" />
            <keep-alive v-for="path in cachedResourcePaths" :key="`${resourceCacheVersion}-${getViewKey(path)}`">
              <component
                v-if="!waitingForList && path === route.path && isAdminResource(Component?.type)"
                :is="Component"
                :resource-route="route"
                ref="activeResourceViews"
              />
            </keep-alive>
            <keep-alive :key="resourceCacheVersion" :include="cachedViews">
              <component v-if="!isAdminResource(Component?.type)" :is="Component" :key="getViewKey(route.path)" ref="activeView" />
            </keep-alive>
          </router-view>
        </div>
      </el-main>
    </el-container>
    
    <!-- 修改密码弹窗 -->
    <el-dialog
      v-model="passwordDialogVisible"
      title="修改密码"
      :width="isMobile ? 'calc(100vw - 16px)' : '500px'"
      :before-close="handlePasswordDialogClose"
    >
      <el-form :model="passwordForm" :rules="passwordRules" ref="passwordFormRef" :label-width="isMobile ? 'auto' : '100px'" :label-position="isMobile ? 'top' : 'right'">
        <el-form-item label="新密码" prop="newPassword">
          <el-input 
            v-model="passwordForm.newPassword" 
            type="password" 
            placeholder="请输入新密码"
            :aria-describedby="adminConfig.passwordPolicy?.help ? 'admin-password-help' : undefined"
            show-password
            clearable
          />
          <PasswordPolicyHelp id="admin-password-help" :help="adminConfig.passwordPolicy?.help" />
        </el-form-item>
        
        <el-form-item label="确认新密码" prop="confirmPassword">
          <el-input 
            v-model="passwordForm.confirmPassword" 
            type="password" 
            placeholder="请再次输入新密码"
            show-password
            clearable
          />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="passwordDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handlePasswordChange" :loading="passwordLoading">
            修改密码
          </el-button>
        </span>
      </template>
    </el-dialog>

    <AdminActionDialog
      v-if="globalActionDialogOpened"
      v-model:visible="actionForm.actionFormVisible.value"
      :current-action="actionForm.currentAction.value"
      :form-ref="actionForm.actionFormRef"
      :model="actionForm.actionFormModel"
      :rules="actionForm.actionFormRules.value"
      :fields="actionForm.visibleActionFormFields.value"
      :submitting="actionSubmitting"
      :is-mobile="globalActionMobile"
      :dialog-width="globalActionDialogWidth"
      :handle-closed="actionForm.handleActionFormClosed"
      :handle-submit="handleGlobalActionSubmit"
      :get-upload-action="actionForm.getUploadAction"
      :get-form-field-props="actionForm.getFormFieldProps"
      :get-form-component="actionForm.getFormComponent"
      :get-remote-method="actionForm.getRemoteMethod"
      :is-select-loading="actionForm.isSelectLoading"
      :is-area-field="actionForm.isAreaField"
      :is-option-field="actionForm.isOptionField"
      :get-field-options="actionForm.getFieldOptions"
    />

    <AdminActionResultDialog
      v-if="actionResultVisible || actionResultDialog"
      v-model:visible="actionResultVisible"
      :dialog="actionResultDialog"
      :dialog-width="globalActionDialogWidth"
      :is-mobile="globalActionMobile"
      @closed="handleActionResultClosed"
    />
  </el-container>
</template>

<script setup>
import AdminListLoading from '@/platform/adminx/components/AdminListLoading.vue'
import ActionToolbar from '@/platform/admin-action/components/ActionToolbar.vue'
import { ref, reactive, computed, watch, onMounted, onBeforeUnmount, nextTick, defineAsyncComponent } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { 
  Fold, 
  Expand,
  More,
  Refresh,
  Close,
  CircleClose,
  CircleCloseFilled,
  ArrowDown,
  SwitchButton,
  UserFilled,
  Lock,
  Menu,
  Setting,
  Delete,
  Link,
  Download,
  Upload,
  Bell,
  Document,
  Operation,
  Tools,
  Search
} from '@element-plus/icons-vue'
import { getAdminConfig } from '@/platform/config/api/config'
import PasswordPolicyHelp from '@/platform/auth/components/PasswordPolicyHelp.vue'
import { newPasswordLengthRule } from '@/platform/auth/composables/useAdminPasswordPolicy'
import { getPermissions } from '@/platform/auth/permission'
import { isModuleDisabled, userMenus } from '@/app/router/dynamic'
import TabsView from './TabsView.vue'
import MenuItem from './MenuItem.vue'
import CollapsedSidebarMenu from './CollapsedSidebarMenu.vue'
import { useGlobalActions } from '@/platform/admin-action/composables/useGlobalActions'
import { useTabsStore } from '@/platform/navigation/stores/tabs'
import { isExternalBlankMenu, isExternalIframeMenu, parseExternalBlankMenuIndex } from '@/platform/navigation/externalMenu'
import { filterMenuTree, findMenuParentIndexes } from '@/platform/navigation/menuSearch'

const route = useRoute()
const router = useRouter()
const tabsStore = useTabsStore()

const SIDEBAR_COLLAPSE_STORAGE_KEY = 'admin-sidebar-collapse'
const isCollapse = ref(localStorage.getItem(SIDEBAR_COLLAPSE_STORAGE_KEY) === '1')
const drawerVisible = ref(false)
const sidebarArrowVisible = ref(true)
const normalizeMenus = (menus) => {
  return menus
    .filter(isVisibleMenu)
    .map(menu => ({
      ...menu,
      children: normalizeMenus(menu.children || [])
    }))
}

const isVisibleMenu = (menu) => {
  return Boolean(menu && (isRoutePath(menu.path) || isExternalBlankMenu(menu) || isExternalIframeMenu(menu) || menu.children?.length))
}

const isRoutePath = (path) => typeof path === 'string' && path.startsWith('/')

const menuList = computed(() => normalizeMenus(userMenus.value))
const menuRef = ref()
const adminConfig = ref({
  title: '管理系统',
  logo: '',
  menuSearch: true
})
const AdminActionDialog = defineAsyncComponent(() => import('@/platform/admin-action/components/AdminActionDialog.vue'))
const AdminActionResultDialog = defineAsyncComponent(() => import('@/platform/adminx/components/AdminActionResultDialog.vue'))
const {
  isMobile: globalActionMobile,
  dialogWidth: globalActionDialogWidth,
  actionResultVisible,
  actionResultDialog,
  visibleGlobalActions,
  actionSubmitting,
  actionForm,
  handleActionResultClosed,
  handleGlobalAction,
  handleGlobalActionSubmit,
  isGlobalActionLoading
} = useGlobalActions({
  refreshPage: () => refreshCurrentTab()
})
const globalActionDialogOpened = ref(false)
watch(actionForm.actionFormVisible, () => { globalActionDialogOpened.value = true }, { once: true })

const globalActionIcons = {
  Refresh,
  Setting,
  Delete,
  Link,
  Download,
  Upload,
  Bell,
  Document,
  Operation,
  Tools
}

const getGlobalActionIcon = (icon) => globalActionIcons[icon] || Operation

// ---- 移动端检测 ----
const MOBILE_BREAKPOINT = 767
const SIDEBAR_ARROW_DELAY = 180
const viewportWidth = ref(window.innerWidth)
const isMobile = computed(() => viewportWidth.value <= MOBILE_BREAKPOINT)
let sidebarArrowTimer = null

const clearSidebarArrowTimer = () => {
  if (sidebarArrowTimer) {
    clearTimeout(sidebarArrowTimer)
    sidebarArrowTimer = null
  }
}

const checkMobile = () => {
  viewportWidth.value = window.innerWidth
  // 桌面端时关闭抽屉
  if (!isMobile.value) {
    drawerVisible.value = false
  }
}

// 切换菜单：移动端切换抽屉，桌面端切换折叠
const handleToggleMenu = () => {
  if (isMobile.value) {
    drawerVisible.value = !drawerVisible.value
  } else {
    const nextCollapse = !isCollapse.value
    clearSidebarArrowTimer()
    if (nextCollapse) {
      sidebarArrowVisible.value = false
    } else {
      sidebarArrowVisible.value = false
      sidebarArrowTimer = setTimeout(() => {
        sidebarArrowVisible.value = true
        sidebarArrowTimer = null
      }, SIDEBAR_ARROW_DELAY)
    }
    isCollapse.value = nextCollapse
  }
}

// 获取用户信息
const userInfo = ref({})
const username = computed(() => {
  return userInfo.value.nickname || userInfo.value.username || 'Admin'
})

const activeMenu = computed(() => route.path)
const cachedViews = computed(() => tabsStore.cachedViews)
const currentTab = computed(() => tabsStore.visitedTabs.find(tab => tab.path === route.path))
const getViewKey = (path) => `${path}-${tabsStore.getRefreshKey(path)}`
const activeView = ref(null)
const activeResourceViews = ref([])
const refreshingTabs = reactive(new Set())
const refreshRequestCounts = new Map()
const isAdminResource = (view) => view?.name === 'AdminResource'
// 先绘制新标签和加载状态，再激活表格。连续切换时取消中间页的激活。
const waitingForList = ref(false)
watch(() => route.path, (_, __, onCleanup) => {
  waitingForList.value = isAdminResource(route.matched.at(-1)?.components?.default)
  if (!waitingForList.value) return
  let frame = requestAnimationFrame(() => {
    frame = requestAnimationFrame(() => { waitingForList.value = false })
  })
  onCleanup(() => cancelAnimationFrame(frame))
})
// 每个标签单独持有列表实例，关闭标签即可清除对应缓存。
const cachedResourcePaths = computed(() => {
  // 保持缓存顺序，避免切换时将当前页面的 KeepAlive 移到最前面。
  const paths = new Set(tabsStore.visitedTabs.map(tab => tab.path))
  paths.add(route.path)
  return [...paths].filter(path => isAdminResource(router.resolve(path).matched.at(-1)?.components?.default))
})
const resourceCacheVersion = ref(0)
let resourceCacheAccess
watch([() => route.fullPath, () => tabsStore.getRefreshKey(route.path)], () => {
  // 路由守卫更新权限后再决定能否复用旧数据。重新登录也会更新刷新键。
  const access = JSON.stringify([localStorage.getItem('token'), getPermissions().sort()])
  if (access === resourceCacheAccess) return
  resourceCacheAccess = access
  resourceCacheVersion.value++
}, { immediate: true })
const adminTitle = computed(() => adminConfig.value.title || '管理系统')
const environmentLabel = computed(() => adminConfig.value.envName || adminConfig.value.env || '')
// Reserve the expanded sidebar width throughout its animation, avoiding layout reads.
const globalToolbarWidth = computed(() => Math.max(1, viewportWidth.value - 220))
const adminLogo = computed(() => adminConfig.value.logo || '')
const menuSearchInputRef = ref()
const menuKeyword = ref('')
const menuSearchEnabled = computed(() => adminConfig.value.menuSearch !== false)
const isMenuSearching = computed(() => menuKeyword.value.trim().length > 0)
const displayedMenuList = computed(() => {
  if (!isMenuSearching.value) return menuList.value
  return filterMenuTree(menuList.value, menuKeyword.value)
})
watch(menuSearchEnabled, (enabled) => {
  if (!enabled) menuKeyword.value = ''
})
watch(isCollapse, (collapse) => {
  localStorage.setItem(SIDEBAR_COLLAPSE_STORAGE_KEY, collapse ? '1' : '0')
  if (collapse) menuKeyword.value = ''
})
watch(displayedMenuList, async () => {
  if (!isMenuSearching.value) return
  await nextTick()
  if (!isMenuSearching.value) return
  collectSubMenuIndexes(displayedMenuList.value).forEach(index => menuRef.value?.open(index))
})
watch(isMenuSearching, async (searching) => {
  if (searching || (!isMobile.value && isCollapse.value)) return
  await nextTick()
  if (isMenuSearching.value || (!isMobile.value && isCollapse.value)) return
  collapseAllMenus()
  const parentMenuIndexes = findMenuParentIndexes(menuList.value, activeMenu.value) || []
  parentMenuIndexes.forEach(index => menuRef.value?.open(index))
})

// 移动端当前页标题
const currentPageTitle = computed(() => {
  return route.meta?.title || currentTab.value?.title || '管理系统'
})

// 密码修改弹窗相关
const passwordDialogVisible = ref(false)
const passwordFormRef = ref()
const passwordLoading = ref(false)

const passwordForm = reactive({
  newPassword: '',
  confirmPassword: ''
})

const passwordRules = computed(() => {
  return {
    newPassword: [
      { required: true, message: '请输入新密码', trigger: 'blur' },
      newPasswordLengthRule(adminConfig.value.passwordPolicy)
    ],
    confirmPassword: [
      { required: true, message: '请确认新密码', trigger: 'blur' },
      {
        validator: (rule, value, callback) => {
          if (value !== passwordForm.newPassword) {
            callback(new Error('两次输入的密码不一致'))
          } else {
            callback()
          }
        },
        trigger: 'blur'
      }
    ]
  }
})

const collectSubMenuIndexes = (menus, parentIndex = 'menu') => {
  return menus.flatMap((menu) => {
    const children = (menu.children || []).filter(isVisibleMenu)
    if (!children.length) {
      return []
    }

    const index = `${parentIndex}-${menu.id}`
    return [index, ...collectSubMenuIndexes(children, index)]
  })
}

const collapseAllMenus = () => {
  collectSubMenuIndexes(menuList.value).forEach(index => {
    menuRef.value?.close(index)
  })
}

const handleMenuSelect = async (index) => {
  const externalUrl = parseExternalBlankMenuIndex(index)
  if (externalUrl) {
    window.open(externalUrl, '_blank', 'noopener,noreferrer')
  } else if (index?.startsWith('/')) {
    await router.push(index)
  } else {
    return
  }
  // 移动端：等页面切换完成后关闭抽屉
  if (isMobile.value) {
    await nextTick()
    drawerVisible.value = false
  }
}

const clearMenuSearch = () => {
  menuKeyword.value = ''
}

const openMenuSearch = async () => {
  clearSidebarArrowTimer()
  if (isMobile.value) {
    drawerVisible.value = true
  } else {
    sidebarArrowVisible.value = true
    isCollapse.value = false
  }
  await nextTick()
  menuSearchInputRef.value?.focus?.()
}

const trackTabRefresh = async (path, request) => {
  refreshRequestCounts.set(path, (refreshRequestCounts.get(path) || 0) + 1)
  refreshingTabs.add(path)
  try {
    await request
  } finally {
    const remaining = (refreshRequestCounts.get(path) || 1) - 1
    if (remaining > 0) {
      refreshRequestCounts.set(path, remaining)
    } else {
      refreshRequestCounts.delete(path)
      refreshingTabs.delete(path)
    }
  }
}

const refreshTab = (path) => {
  if (path !== route.path) return
  if (waitingForList.value) {
    waitingForList.value = false
    return nextTick(() => refreshTab(path))
  }
  const view = activeResourceViews.value[0] || activeView.value
  const request = view?.refreshList?.()
  if (request?.then) return trackTabRefresh(path, request)
  if (request) return
  tabsStore.refreshPage(path)
}

const refreshCurrentTab = () => refreshTab(route.path)

const loadAdminConfig = async () => {
  try {
    adminConfig.value = await getAdminConfig()
  } catch (error) {
    console.error('获取后台配置失败:', error)
  }
}

const updateDocumentTitle = () => {
  const pageTitle = route.meta?.title || currentTab.value?.title || ''
  document.title = pageTitle ? `${pageTitle} - ${adminTitle.value}` : adminTitle.value
}

// 处理tab操作
const handleTabAction = (command) => {
  switch (command) {
    case 'refresh':
      refreshCurrentTab()
      break
    case 'closeCurrent':
      if (currentTab.value && !currentTab.value.affix) {
        tabsStore.delVisitedTab(currentTab.value)
        if (tabsStore.visitedTabs.length > 0) {
          const lastTab = tabsStore.visitedTabs.slice(-1)[0]
          router.push(lastTab.path)
        }
      }
      break
    case 'closeOthers':
      if (currentTab.value) {
        tabsStore.delOtherTabs(currentTab.value)
      }
      break
    case 'closeAll':
      tabsStore.delAllTabs()
      router.push('/dashboard')
      break
  }
}

// 处理用户操作
const handleUserAction = async (command) => {
  switch (command) {
    case 'changePassword':
      passwordDialogVisible.value = true
      break
    case 'logout':
      try {
        const { logout } = await import('@/platform/auth/api/auth')
        await logout()
        tabsStore.$reset()
        localStorage.removeItem('token')
        localStorage.removeItem('userInfo')
        router.push('/login')
        ElMessage.success('退出登录成功')
      } catch (error) {
        console.error('退出登录失败:', error)
        ElMessage.error('退出登录失败')
      }
      break
  }
}

// 处理密码修改弹窗关闭
const handlePasswordDialogClose = () => {
  passwordDialogVisible.value = false
  resetPasswordForm()
}

// 处理密码修改
const handlePasswordChange = async () => {
  if (!passwordFormRef.value) return
  
  await passwordFormRef.value.validate(async (valid) => {
    if (valid) {
      passwordLoading.value = true
      
      try {
        const { changeCurrentUserPassword } = await import('@/modules/user/api/user')
        await changeCurrentUserPassword({
          newPassword: passwordForm.newPassword
        })
        
        ElMessage.success('密码修改成功')
        passwordDialogVisible.value = false
        resetPasswordForm()
      } catch (error) {
        console.error('修改密码失败:', error)
        ElMessage.error(error.message || '修改密码失败')
      } finally {
        passwordLoading.value = false
      }
    }
  })
}

// 重置密码表单
const resetPasswordForm = () => {
  Object.assign(passwordForm, {
    newPassword: '',
    confirmPassword: ''
  })
  if (passwordFormRef.value) {
    passwordFormRef.value.clearValidate()
  }
}

// 加载用户信息
const loadUserInfo = () => {
  try {
    const userInfoStr = localStorage.getItem('userInfo')
    if (userInfoStr) {
      userInfo.value = JSON.parse(userInfoStr) || {}
    }
  } catch (error) {
    console.error('获取用户信息失败:', error)
  }
}

loadUserInfo()
const tabsUserId = userInfo.value.id
tabsStore.restoreVisitedTabs(tabsUserId, tab => {
  const restored = router.resolve(tab.path)
  if (restored.matched[0]?.name !== 'root' || restored.matched.length < 2 || isModuleDisabled(restored.meta.moduleKey)) return
  const isFallback = restored.name === 'adminResource' || restored.name === 'adminFormResource'
  if (isFallback && restored.name !== tab.name) return

  return {
    name: restored.name,
    path: restored.path,
    title: restored.meta.title || restored.name,
    affix: restored.meta.affix || false
  }
})
watch(() => tabsStore.visitedTabs, () => tabsStore.saveVisitedTabs(tabsUserId), {
  deep: true,
  flush: 'sync',
  immediate: true
})

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
  loadAdminConfig()
})

watch(
  () => [route.meta?.title, currentTab.value?.title, adminTitle.value],
  updateDocumentTitle,
  { immediate: true }
)

onBeforeUnmount(() => {
  clearSidebarArrowTimer()
  window.removeEventListener('resize', checkMobile)
})
</script>

<style lang="less" scoped>
@sidebar-bg: #111827;
@sidebar-bg-soft: #172033;
@sidebar-border: rgba(255, 255, 255, .08);
@sidebar-text: #a3adbd;
@sidebar-text-strong: #f5f7fb;
@sidebar-muted: #687386;
@sidebar-active: #1677ff;
@sidebar-active-bg: rgba(22, 119, 255, .08);
@sidebar-hover-bg: rgba(255, 255, 255, .06);
@sidebar-shadow: 10px 0 24px rgba(15, 23, 42, .08);
@radius: 8px;
@radius-sm: 6px;

// =================== 布局容器 ===================
.layout-container {
  height: 100vh;
  width: 100%;
  position: relative;
}

// =================== 移动端遮罩 ===================
.mobile-overlay {
  position: fixed;
  inset: 0;
  z-index: 998;
  background: rgba(15, 23, 42, 0.42);
  backdrop-filter: blur(3px);
  -webkit-tap-highlight-color: transparent;
}

// =================== 侧边栏 ===================
.sidebar {
  background:
    linear-gradient(180deg, rgba(255, 255, 255, .04) 0%, rgba(255, 255, 255, 0) 120px),
    @sidebar-bg;
  border-right: 1px solid rgba(255, 255, 255, .06);
  box-shadow: @sidebar-shadow;
  overflow: hidden;
  transition: width 0.24s cubic-bezier(.2, 0, 0, 1);
  display: flex;
  flex-direction: column;
  transform: translateZ(0);
  will-change: width;
  contain: layout paint style;
  flex: 0 0 220px;
}

.layout-main {
  min-width: 0;
  height: 100vh;
  flex: 1;
  transition:
    margin-left 0.24s cubic-bezier(.2, 0, 0, 1),
    width 0.24s cubic-bezier(.2, 0, 0, 1);
}

.sidebar-collapse {
  width: 54px !important;
}

@media screen and (min-width: 768px) {
  .sidebar {
    position: fixed;
    inset: 0 auto 0 0;
    z-index: 100;
    width: 220px !important;
  }

  .sidebar.sidebar-collapse {
    width: 54px !important;
  }

  .layout-main {
    width: calc(100% - 220px);
    margin-left: 220px;
    flex: none;
  }

  .layout-main-collapse {
    width: calc(100% - 54px);
    margin-left: 54px;
  }
}

// 移动端抽屉侧边栏
.sidebar-mobile {
  position: fixed !important;
  left: 0;
  top: 0;
  height: 100vh;
  z-index: 999;
  width: 0 !important;
  transform: translateX(-100%);
  transition: transform 0.3s ease, width 0s 0.3s;
  overflow: hidden;
  contain: layout paint style;
  will-change: transform;
}

.sidebar-mobile-open {
  width: 240px !important;
  transform: translateX(0);
  transition: transform 0.3s ease;
  box-shadow: 16px 0 40px rgba(15, 23, 42, .28);
}

// =================== Logo区域 ===================
.logo {
  height: 60px;
  min-height: 60px;
  display: flex;
  align-items: center;
  justify-content: flex-start;
  padding: 0 18px;
  background: rgba(17, 24, 39, .92);
  border-bottom: 1px solid @sidebar-border;
  transition: all 0.3s ease;
  gap: 12px;
  overflow: hidden;
  white-space: nowrap;
  flex-shrink: 0;
}

.logo-collapse {
  justify-content: center;
  padding: 0;
}

.logo-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border-radius: @radius-sm;
  background: linear-gradient(135deg, #1677ff, #69b1ff);
  box-shadow: 0 8px 18px rgba(22, 119, 255, .28);
  flex-shrink: 0;

  img {
    width: 100%;
    height: 100%;
    object-fit: contain;
    border-radius: inherit;
  }

  &::before {
    content: '';
    width: 14px;
    height: 14px;
    border-radius: 4px;
    background: rgba(255, 255, 255, .92);
    box-shadow: inset 0 -2px 0 rgba(22, 119, 255, .18);
  }
}

.logo-icon-has-image::before {
  display: none;
}

.logo-title {
  font-size: 15px;
  font-weight: 600;
  color: @sidebar-text-strong;
  letter-spacing: 0;
  white-space: nowrap;
  flex: 1;
}

.drawer-close-btn {
  color: @sidebar-text;
  padding: 4px;
  margin-left: auto;
  flex-shrink: 0;
  border-radius: @radius-sm;

  &:hover {
    color: @sidebar-text-strong;
    background: @sidebar-hover-bg;
  }

  :deep(.el-icon) {
    font-size: 18px;
  }
}

// =================== 菜单搜索 ===================
.menu-search {
  padding: 8px 12px 4px;
  flex-shrink: 0;

  :deep(.el-input__wrapper) {
    padding: 0 6px;
    background: rgba(255, 255, 255, .02);
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, .06);
    border-radius: @radius-sm;
    transition: background-color .18s ease, box-shadow .18s ease;
  }

  :deep(.el-input__wrapper:hover) {
    background: rgba(255, 255, 255, .035);
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, .1);
  }

  :deep(.el-input__wrapper.is-focus) {
    background: rgba(255, 255, 255, .05);
    box-shadow: inset 0 0 0 1px rgba(105, 177, 255, .32);
  }

  :deep(.el-input__inner) {
    height: 28px;
    font-size: 13px;
    color: @sidebar-text;

    &::placeholder {
      color: @sidebar-muted;
    }
  }

  :deep(.el-input__prefix),
  :deep(.el-input__suffix) {
    color: @sidebar-muted;
  }

  :deep(.el-input__prefix .el-icon) {
    font-size: 14px;
  }
}

.menu-search-collapsed {
  display: flex;
  justify-content: center;
  padding: 8px 8px 4px;
}

.menu-search-trigger {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  padding: 0;
  border: none;
  border-radius: @radius-sm;
  background: transparent;
  color: @sidebar-muted;
  cursor: pointer;
  transition: color .18s ease, background-color .18s ease;

  &:hover {
    color: @sidebar-text-strong;
    background: rgba(255, 255, 255, .05);
  }

  :deep(.el-icon) {
    font-size: 15px;
  }
}

.menu-search-empty {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 18px 10px;
  font-size: 13px;
  color: @sidebar-muted;
  text-align: center;
}

// =================== 菜单容器 ===================
.menu {
  border-right: none !important;
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  background-color: transparent !important;
  padding: 10px 8px 14px;
}

:deep(.el-menu) {
  border-right: none !important;
  background-color: transparent !important;
  counter-reset: menuCounter;
}

:deep(.el-sub-menu .el-menu) {
  counter-reset: menuCounter;
}

// =================== 通用菜单项/标题 ===================
:deep(.el-menu-item),
:deep(.el-sub-menu__title) {
  height: 40px;
  line-height: 40px;
  margin: 2px 0;
  padding: 0 12px 0 var(--menu-pl, 0px) !important;
  color: @sidebar-text !important;
  background-color: transparent !important;
  font-size: 14px;
  border-radius: @radius;
  transition: color .18s ease, background-color .18s ease, box-shadow .18s ease;
  position: relative;
  display: flex;
  align-items: center;
  white-space: nowrap;
  overflow: hidden;
}

:deep(.el-menu-item:hover),
:deep(.el-sub-menu__title:hover) {
  color: @sidebar-text-strong !important;
  background: @sidebar-hover-bg !important;
}

// =================== 图标 ===================
:deep(.el-menu-item .el-icon),
:deep(.el-sub-menu__title .el-icon) {
  width: 20px;
  height: 20px;
  margin-right: 10px;
  font-size: 16px;
  flex-shrink: 0;
  vertical-align: middle;
  color: @sidebar-muted;
  transition: color .18s ease, background-color .18s ease;
}

:deep(.el-menu-item:hover .el-icon),
:deep(.el-sub-menu__title:hover .el-icon),
:deep(.el-menu-item:hover .menu-icon),
:deep(.el-sub-menu__title:hover .menu-icon) {
  color: @sidebar-text-strong;
}

// =================== 文字 ===================
:deep(.el-sub-menu__title .menu-text),
:deep(.el-menu-item .menu-text) {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 14px;
  color: inherit;
}

// =================== 激活状态 ===================
:deep(.el-menu-item.is-active) {
  color: #cfe5ff !important;
  font-weight: 500;
  background: @sidebar-active-bg !important;

  .el-icon,
  .menu-icon {
    color: #91caff !important;
  }

  &::before {
    content: '';
    position: absolute;
    left: 0;
    top: 50%;
    transform: translateY(-50%);
    width: 2px;
    height: 14px;
    background: #69b1ff;
    border-radius: 999px;
  }
}

:deep(.el-sub-menu.is-active > .el-sub-menu__title) {
  color: #cfe5ff !important;
  font-weight: 500;

  .el-icon,
  .menu-icon {
    color: #91caff !important;
  }
}

:deep(.el-sub-menu.is-opened > .el-sub-menu__title) {
  color: @sidebar-text-strong !important;
  background: rgba(255, 255, 255, .04) !important;
}

// =================== 子菜单面板 ===================
:deep(.el-sub-menu .el-menu) {
  background-color: transparent !important;
}

// 消除子菜单展开时的抖动
// will-change 让浏览器为高度变化预留 GPU 层，避免重排导致的闪烁
// contain: layout 隔离子项的布局计算，防止子元素 reflow 干扰容器高度动画
:deep(.el-sub-menu > .el-menu) {
  will-change: height;
  contain: layout;
}

:deep(.el-sub-menu .el-sub-menu__title) {
  color: @sidebar-text !important;
  font-size: 14px;
}

:deep(.el-sub-menu .el-menu-item) {
  color: @sidebar-text !important;
  font-size: 13px;
  height: 38px;
  line-height: 38px;
  position: relative;
}

:deep(.el-sub-menu .el-menu-item:hover) {
  color: @sidebar-text-strong !important;
}

:deep(.el-sub-menu .el-menu-item.is-active) {
  color: #cfe5ff !important;
  font-weight: 500;

  &::before {
    content: '';
    position: absolute;
    left: 0;
    top: 50%;
    transform: translateY(-50%);
    width: 2px;
    height: 14px;
    background: #69b1ff;
    border-radius: 999px;
  }
}

// =================== 展开箭头 ===================
:deep(.el-sub-menu__icon-arrow) {
  color: @sidebar-muted !important;
  font-size: 11px;
  right: 10px;
  margin-top:-10px;
  transition: transform 0.2s ease;
}

:deep(.el-sub-menu.is-opened > .el-sub-menu__title .el-sub-menu__icon-arrow) {
  transform: rotate(90deg);
  color: @sidebar-text !important;
}

.sidebar-arrow-delayed {
  :deep(.el-sub-menu__icon-arrow),
  :deep(.el-sub-menu__title > .el-sub-menu__icon-arrow) {
    visibility: hidden !important;
    opacity: 0 !important;
  }
}

// =================== 折叠状态（桌面端） ===================
:deep(.el-menu--collapse) {
  width: 54px !important;
}

:deep(.el-menu--collapse .el-menu-item),
:deep(.el-menu--collapse .el-sub-menu__title) {
  width: 40px !important;
  height: 40px;
  padding: 0 !important;
  justify-content: center;
}

:deep(.el-menu--collapse .menu-icon) {
  display: inline-flex !important;
  width: 18px !important;
  height: 18px !important;
  margin: 0 !important;
  visibility: visible !important;
  opacity: 1 !important;
}

:deep(.el-menu--collapse .menu-text),
:deep(.el-menu--collapse .el-sub-menu__icon-arrow),
:deep(.el-menu--collapse .el-sub-menu__title > .el-sub-menu__icon-arrow) {
  display: none !important;
  width: 0 !important;
  height: 0 !important;
  margin: 0 !important;
  visibility: hidden !important;
  opacity: 0 !important;
}

// =================== 滚动条 ===================
.menu::-webkit-scrollbar {
  width: 3px;
}

.menu::-webkit-scrollbar-track {
  background: transparent;
}

.menu::-webkit-scrollbar-thumb {
  background: rgba(255, 255, 255, 0.10);
  border-radius: 3px;
}

.menu::-webkit-scrollbar-thumb:hover {
  background: rgba(255, 255, 255, 0.20);
}

// =================== Header ===================
.header {
  height: 44px;
  min-height: 44px;
  padding: 0;
  background: #fff;
  border-bottom: 1px solid #e8eaed;
}

.header-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 44px;
  padding: 0 6px;
}

.header-left {
  display: flex;
  align-items: center;
  flex: 1;
  min-width: 0;
  height: 100%;
  gap: 4px;
}

// ---- 统一交互按钮基类 ----
.collapse-btn {
  width: 32px;
  height: 32px;
  padding: 0;
  color: #5f6368;
  background: transparent;
  border: none;
  border-radius: 6px;
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  outline: none;
  -webkit-tap-highlight-color: transparent;
  transition: color 0.12s, background-color 0.12s;

  :deep(.el-icon) {
    font-size: 18px;
    color: inherit;
    pointer-events: none;
  }

  &:hover {
    color: #1a73e8;
    background: #f1f5fd;
  }

  &:active {
    color: #0958d9;
    background: #e8f0fe;
  }
}

// 移动端页面标题
.mobile-page-title {
  font-size: 15px;
  font-weight: 600;
  color: #303133;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: calc(100vw - 160px);
}

.environment-tag {
  flex-shrink: 0;
  white-space: nowrap;
  font-size: 12px;
  color: var(--el-text-color-regular);
  border-color: var(--el-border-color);
}

.header-right {
  display: flex;
  align-items: center;
  flex-shrink: 0;
  height: 100%;
  gap: 4px;
}

.tabs-actions {
  display: flex;
  align-items: center;
  height: 100%;
}

.action-btn {
  width: 32px;
  height: 32px;
  padding: 0;
  color: #5f6368;
  background: transparent;
  border: none;
  border-radius: 6px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: color 0.12s, background-color 0.12s;

  :deep(.el-icon) {
    font-size: 16px;
    color: inherit;
  }

  &:hover {
    color: #1a73e8;
    background: #f1f5fd;
  }
}

.user-info {
  display: flex;
  align-items: center;
  height: 32px;
  padding: 0 10px;
  color: #5f6368;
  font-size: 13px;
  cursor: pointer;
  border-radius: 6px;
  transition: color 0.12s, background 0.12s;

  &:hover {
    color: #1a73e8;
    background: #f1f5fd;
  }
}

.username {
  margin: 0 6px;
  font-weight: 500;
}

.dropdown-icon {
  margin-left: 2px;
  font-size: 12px;
  transition: transform 0.25s;
}

.user-info:hover .dropdown-icon {
  transform: rotate(180deg);
}

// =================== 主内容区 ===================
.main-content {
  height: calc(100vh - 44px);
  padding: 10px;
  overflow-x: hidden;
  background-color: #f0f2f5;
}

.tab-loading {
  min-height: calc(100vh - 84px);
  align-content: center;
  box-sizing: border-box;
}

.content-container {
  min-height: calc(100vh - 76px);
  background: transparent;
}

// =================== 移动端覆盖样式 ===================
@media screen and (max-width: 767px) {
  .sidebar-mobile {
    height: 100dvh;
    padding-bottom: env(safe-area-inset-bottom);

    :deep(.el-menu-item),
    :deep(.el-sub-menu__title) {
      height: 44px;
      line-height: 44px;
      font-size: 14px;
    }
  }

  .drawer-close-btn,
  .header-right :deep(.el-button) {
    width: 40px;
    height: 40px;
    padding: 0;
    font-size: 17px;
  }

  .header, .header-top {
    height: 48px;
    min-height: 48px;
  }

  .header-top {
    padding: 0 4px;
  }

  .header-left {
    gap: 2px;
  }

  .collapse-btn {
    width: 40px;
    height: 40px;
    border-radius: 5px;

    :deep(.el-icon) {
      font-size: 18px;
    }
  }

  .header-right {
    gap: 2px;
  }

  .user-info {
    height: 40px;
    padding: 0 6px;
    font-size: 14px;
  }

  .main-content {
    padding: 8px;
  }

  .sidebar-mobile .logo {
    display: flex !important;
    height: 56px;
    min-height: 56px;
    padding: 0 14px 0 16px;
  }

  .sidebar-mobile .logo-title {
    display: inline-block;
    font-size: 15px;
  }
}
</style>
