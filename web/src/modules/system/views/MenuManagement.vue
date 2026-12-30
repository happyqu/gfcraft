<template>
  <div class="menu-management">
    <el-card class="menu-panel" shadow="never">
      <div class="page-header">
        <div class="page-header-left">
          <div class="tree-actions">
            <el-input
              v-model="searchKeyword"
              class="menu-search"
              clearable
              placeholder="搜索菜单名称 / 路径 / 权限 / 组件"
              @clear="handleSearchClear"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
            <el-button @click="handleExpandAll">
              <el-icon><Expand /></el-icon>
              全部展开
            </el-button>
            <el-button @click="handleCollapseAll">
              <el-icon><Fold /></el-icon>
              全部收起
            </el-button>
          </div>
        </div>
        <div class="page-header-right">
          <el-button v-if="menuPerms.export" type="success" @click="handleExport">
            <el-icon><Download /></el-icon>
            导出
          </el-button>
          <el-button v-if="menuPerms.create" type="warning" @click="handleImportMenu">
            <el-icon><Upload /></el-icon>
            导入菜单
          </el-button>
          <el-button v-if="menuPerms.create" type="primary" :disabled="editLoadingId !== null" @click="handleAdd">
            <el-icon><Plus /></el-icon>
            添加菜单
          </el-button>
        </div>
      </div>
      
      <div v-loading="loading" class="menu-tree-table" :style="{ '--menu-row-height': `${menuRowHeight}px` }">
        <div class="menu-tree-header menu-tree-grid">
          <div>菜单名称</div>
          <div>图标</div>
          <div>路径</div>
          <div>类型</div>
          <div>权限前缀</div>
          <div>状态</div>
          <div>操作</div>
        </div>

        <el-empty
          v-if="!loading && visibleMenuRows.length === 0"
          :description="searchKeywordTrimmed ? '未找到匹配菜单' : '暂无菜单'"
        />

        <div
          v-else
          ref="treeBodyRef"
          class="menu-tree-body"
          @scroll="handleTreeScroll"
        >
          <div
            class="menu-tree-spacer"
            :style="{ height: `${visibleMenuRows.length * menuRowHeight}px` }"
          >
          <div
            v-for="item in renderedMenuRows"
            :key="item.row.id"
            class="menu-tree-row menu-tree-grid"
            :class="{
              'parent-row': item.row._isParent,
              'is-sortable': canReorderMenus && (item.previousSibling || item.nextSibling),
              'is-dragging': draggedMenu?.id === item.row.id,
              'drop-before': menuDropTarget?.row.id === item.row.id && menuDropTarget.position === 'before',
              'drop-after': menuDropTarget?.lineId === item.row.id && menuDropTarget.position === 'after'
            }"
            :style="{ transform: `translateY(${item.index * menuRowHeight}px)` }"
            :draggable="canReorderMenus && Boolean(item.previousSibling || item.nextSibling)"
            :tabindex="canReorderMenus && (item.previousSibling || item.nextSibling) ? 0 : undefined"
            @pointerdown="handleMenuPointerDown"
            @dragstart="handleMenuDragStart($event, item.row)"
            @dragend="clearMenuDrag"
            @dragover="handleMenuDragOver($event, item)"
            @dragleave="handleMenuDragLeave($event, item.row)"
            @drop="handleMenuDrop($event, item.row)"
            @keydown.up.self.prevent="moveMenu(item.row, item.previousSibling, 'before')"
            @keydown.down.self.prevent="moveMenu(item.row, item.nextSibling, 'after')"
          >
            <div
              class="menu-name-cell"
              :style="{ paddingLeft: `${item.level * 20}px` }"
            >
              <el-button
                v-if="item.row._isParent"
                class="expand-toggle"
                link
                :aria-label="isRowExpanded(item.row) ? '收起子菜单' : '展开子菜单'"
                :aria-expanded="isRowExpanded(item.row)"
                @click="toggleRowExpanded(item.row)"
              >
                <el-icon>
                  <ArrowDown v-if="isRowExpanded(item.row)" />
                  <ArrowRight v-else />
                </el-icon>
              </el-button>
              <span v-else class="expand-placeholder" />
              <button
                v-if="item.row._isParent"
                type="button"
                class="menu-name-text menu-name-toggle"
                :title="item.row.name"
                :aria-expanded="isRowExpanded(item.row)"
                @click="toggleRowExpanded(item.row)"
              >
                {{ item.row.name }}
              </button>
              <span v-else class="menu-name-text" :title="item.row.name">{{ item.row.name }}</span>
              <el-tooltip content="导出菜单" placement="top" :show-after="300">
                <el-button
                  v-if="menuPerms.export"
                  class="menu-row-export-icon"
                  type="success"
                  link
                  @click.stop="handleRowExport(item.row)"
                >
                  <el-icon><Download /></el-icon>
                </el-button>
              </el-tooltip>
            </div>
            <div>
              <el-icon v-if="item.row._iconComponent" class="table-menu-icon">
                <component :is="item.row._iconComponent" />
              </el-icon>
              <span v-else class="muted-text">-</span>
            </div>
            <div class="truncate-text" :title="item.row.path">{{ item.row.path || '-' }}</div>
            <div>
              <el-tag size="small" :type="item.row._typeTag">{{ item.row._typeLabel }}</el-tag>
            </div>
            <div class="truncate-text" :title="item.row.perms">{{ item.row.perms || '-' }}</div>
            <div>
              <el-switch
                v-if="menuPerms.update"
                class="menu-status-switch"
                :model-value="item.row.status"
                :active-value="1"
                :inactive-value="0"
                :loading="statusSavingId === item.row.id"
                :disabled="statusSavingId !== null && statusSavingId !== item.row.id"
                inline-prompt
                active-text="启用"
                inactive-text="禁用"
                :aria-label="`${item.row.name}：${item.row.status === 1 ? '已启用' : '已禁用'}`"
                @change="value => handleStatusToggle(item.row, value)"
              />
              <el-tag v-else size="small" :type="item.row.status === 1 ? 'success' : 'danger'">
                {{ item.row.status === 1 ? '启用' : '禁用' }}
              </el-tag>
            </div>
            <div class="row-actions">
              <el-button v-if="menuPerms.create" size="small" :disabled="editLoadingId !== null" @click="handleAdd(item.row)">子菜单</el-button>
              <el-button v-if="menuPerms.update" size="small" :loading="editLoadingId === item.row.id" :disabled="editLoadingId !== null" @click="handleEdit(item.row)">编辑</el-button>
              <el-button v-if="menuPerms.update" size="small" @click="handleRoleEdit(item.row)">角色</el-button>
              <el-button v-if="menuPerms.delete" size="small" type="danger" @click="handleDelete(item.row)">删除</el-button>
            </div>
          </div>
          </div>
        </div>
      </div>

    </el-card>
    
    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      :width="dialogWidth"
    >
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item label="父级菜单" prop="parentId">
          <el-tree-select
            v-model="form.parentId"
            :data="menuTreeOptions"
            :props="{ value: 'id', label: 'name', children: 'children' }"
            placeholder="请选择父级菜单"
            clearable
            check-strictly
          />
        </el-form-item>
        <el-form-item label="菜单名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="图标" prop="icon">
          <el-popover placement="bottom-start" :width="486" trigger="click" v-model:visible="iconPopoverVisible">
            <template #reference>
              <el-input v-model="form.icon" placeholder="请选择图标" readonly>
                <template #prefix>
                  <el-icon v-if="form.icon">
                    <component :is="selectedIconComponent" />
                  </el-icon>
                </template>
              </el-input>
            </template>
            <div class="icon-selector">
              <div
                v-for="icon in iconOptions"
                :key="icon.name"
                class="icon-item"
                :class="{ active: form.icon === icon.name }"
                @click="selectIcon(icon.name)"
              >
                <el-icon :size="20">
                  <component :is="icon.component" />
                </el-icon>
                <span class="icon-name">{{ icon.name }}</span>
              </div>
            </div>
          </el-popover>
        </el-form-item>
        <el-form-item label="路径" prop="path">
          <el-input v-model="form.path" :placeholder="pathPlaceholder" />
        </el-form-item>
        <el-form-item label="类型" prop="type">
          <el-radio-group v-model="form.type">
            <el-radio :value="1">普通页</el-radio>
            <el-radio :value="2">配置页</el-radio>
            <el-radio :value="3">外链新窗</el-radio>
            <el-radio :value="4">外链Tab</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="form.type === 1" label="组件" prop="component">
          <el-input v-model="form.component" placeholder="例如 shop/GoodsManagement，可为空使用静态路由" />
        </el-form-item>
        <el-form-item label="权限前缀" prop="perms">
          <el-input v-model="form.perms" placeholder="例如 sys:user" />
        </el-form-item>
        <el-form-item label="排序" prop="orderNum">
          <el-input-number v-model="form.orderNum" :min="0" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="form.status">
            <el-radio :value="1">启用</el-radio>
            <el-radio :value="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSubmit">确定</el-button>
        </span>
      </template>
    </el-dialog>

    <el-dialog
      v-model="roleDialogVisible"
      :title="roleDialogTitle"
      :width="dialogWidthLg"
      class="menu-role-dialog"
      :close-on-click-modal="false"
      :before-close="handleRoleDialogClose"
    >
      <div v-loading="roleLoading" class="menu-role-content">
        <el-alert v-if="roleLoadFailed" title="获取菜单角色失败，请关闭后重试" type="error" :closable="false" />
        <div class="role-menu-summary">
          <div>
            <span class="summary-label">当前菜单</span>
            <span class="summary-title">{{ currentRoleMenu?.name || '-' }}</span>
          </div>
          <el-tag v-if="currentRoleMenu?.perms" type="info">{{ currentRoleMenu.perms }}</el-tag>
          <el-tag v-else type="warning">仅菜单</el-tag>
        </div>
        <div class="role-add-bar">
          <el-select
            v-model="pendingRoleId"
            filterable
            clearable
            class="role-add-select"
            placeholder="选择要添加的角色"
            :disabled="roleLoading"
          >
            <el-option
              v-for="role in availableRoleOptions"
              :key="role.id"
              :label="role.label"
              :value="role.id"
            />
          </el-select>
          <el-button type="primary" :icon="Plus" :disabled="!pendingRoleId" @click="handleAddRolePermission">添加角色</el-button>
        </div>
        <el-table :data="selectedRoleRows" border class="role-permission-table" empty-text="暂未添加角色">
          <el-table-column label="角色" min-width="180">
            <template #default="{ row }">
              <div class="role-cell">
                <span class="role-option-name">{{ row.name }}</span>
                <span class="role-option-code">{{ row.code }}</span>
                <el-tag v-if="row.super" size="small" type="warning">超级权限</el-tag>
                <el-tag v-if="row.status === 0" size="small" type="danger">禁用</el-tag>
              </div>
            </template>
          </el-table-column>
          <el-table-column v-if="currentRoleMenu?.perms" label="权限" min-width="360">
            <template #default="{ row }">
              <div class="role-action-checks">
                <el-checkbox
                  v-for="action in rolePermissionActions"
                  :key="action"
                  v-model="row.permissionState[action]"
                  :disabled="row.super"
                >
                  {{ rolePermissionActionLabels[action] }}
                </el-checkbox>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="92" align="center">
            <template #default="{ row }">
              <el-button
                size="small"
                type="danger"
                :icon="Delete"
                circle
                :disabled="row.super"
                @click="handleRemoveRolePermission(row)"
              />
            </template>
          </el-table-column>
        </el-table>
        <div class="role-dialog-summary">
          已添加 {{ selectedRoleRows.length }} 个角色
        </div>
      </div>

      <template #footer>
        <span class="dialog-footer">
          <el-button :disabled="roleSaving" @click="handleRoleDialogClose">取消</el-button>
          <el-button type="primary" :loading="roleSaving" :disabled="roleLoading || roleLoadFailed" @click="handleRoleSubmit">保存角色</el-button>
        </span>
      </template>
    </el-dialog>

    <el-dialog
      v-model="importDialogVisible"
      title="导入菜单"
      :width="dialogWidthLg"
    >
      <el-alert
        title="请粘贴 JSON 配置：支持单个菜单对象或菜单数组；子菜单可多层嵌套并支持 status，导入菜单用 title + uri 作为唯一条件，不会自动创建按钮权限。"
        type="info"
        show-icon
        :closable="false"
        class="import-tip"
      />
      <el-input
        v-model="importContent"
        type="textarea"
        :rows="14"
        resize="vertical"
        placeholder='例如：{"title":"Banner管理","icon":"Picture","orderNum":1,"status":1,"sub":[{"title":"Banner类型","uri":"banner/type","permsPrefix":"banner:type","icon":"List","orderNum":1,"status":1}]}'
      />
      <div class="import-example">
        <el-button link type="primary" @click="fillImportExample">填入示例</el-button>
      </div>

      <template #footer>
        <span class="dialog-footer">
          <el-button @click="importDialogVisible = false">取消</el-button>
          <el-button type="primary" :loading="importLoading" @click="handleImportSubmit">确认导入</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, shallowRef, reactive, computed, watch, onMounted, onActivated, onBeforeUnmount } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Monitor, User, Setting, Document, Avatar,
  ArrowDown, ArrowRight, Expand, Fold, Download, Plus, Delete, Lock,
  // 一级菜单常用图标
  HomeFilled, Odometer, DataAnalysis, Guide,
  Tools, Key, Unlock,
  Bell, BellFilled, Message, ChatLineRound,
  Goods, ShoppingCart, Ticket, PriceTag,
  Folder, FolderOpened, FolderAdd, CopyDocument,
  Edit, EditPen, CircleCheck, CirclePlus, Check, Close, Remove, Minus,
  DeleteFilled,
  Search, ZoomIn, ZoomOut, View, Hide, Aim,
  Refresh, RefreshLeft, RefreshRight, Loading, Promotion,
  Upload, UploadFilled,
  Share, Connection, Link,
  Printer, Cpu, Grid, Menu, Operation,
  List, Tickets, Collection, CollectionTag,
  Star, StarFilled,
  Warning, WarningFilled, InfoFilled, CircleCloseFilled, CircleCheckFilled,
  PieChart, DataLine, TrendCharts, Histogram,
  UserFilled, More, MoreFilled, Picture, PictureFilled,
  AlarmClock
} from '@element-plus/icons-vue'
import { getMenuList, createMenu, quickCreateMenu, updateMenu, reorderMenu, deleteMenu, getMenuDetail, getMenuRoles, assignMenuRoles, exportMenu } from '@/modules/system/api/menu'
import { hasPerm } from '@/platform/auth/permission'
import { useResponsive } from '@/common/composables/useResponsive'

defineOptions({
  name: 'menuManagement'
})

const { dialogWidth, dialogWidthLg } = useResponsive()

const expandedRowIds = ref(new Set())
const normalExpandedRowIds = ref(new Set())
const loading = ref(false)
const treeBodyRef = ref()
const treeScrollTop = ref(0)
const treeViewportHeight = ref(560)
const menuRowHeight = 60
const menuRowOverscan = 10
const searchKeyword = ref('')
const draggedMenu = shallowRef(null)
const menuDropTarget = shallowRef(null)
const reorderSaving = ref(false)
const statusSavingId = ref(null)
let menuDragBlocked = false
let menuListRequestId = 0
let menuLoadingRequestId = 0

const form = reactive({
  id: null,
  parentId: 0,
  name: '',
  icon: '',
  path: '',
  component: '',
  perms: '',
  type: 1,
  orderNum: 0,
  status: 1
})

const rules = {
  name: [
    { required: true, message: '请输入菜单名称', trigger: 'blur' }
  ]
}

const menuData = shallowRef([])
const dialogVisible = ref(false)
const editLoadingId = ref(null)
const dialogTitle = ref('')
const formRef = ref()
const iconPopoverVisible = ref(false)
const importDialogVisible = ref(false)
const importContent = ref('')
const importLoading = ref(false)
const roleDialogVisible = ref(false)
const roleLoading = ref(false)
const roleLoadFailed = ref(false)
let roleRequestId = 0
const roleSaving = ref(false)
const roleList = ref([])
const pendingRoleId = ref()
const currentRoleMenu = ref(null)

const rolePermissionActions = ['query', 'create', 'update', 'delete', 'export']
const rolePermissionActionLabels = {
  query: '查询',
  create: '新增',
  update: '修改',
  delete: '删除',
  export: '导出'
}

const menuPerms = computed(() => ({
  create: hasPerm('sys:menu:create'),
  update: hasPerm('sys:menu:update'),
  delete: hasPerm('sys:menu:delete'),
  export: hasPerm('sys:menu:export')
}))

const searchKeywordTrimmed = computed(() => searchKeyword.value.trim())
const normalizedSearchKeyword = computed(() => searchKeywordTrimmed.value.toLowerCase())
const canReorderMenus = computed(() => menuPerms.value.update && !searchKeywordTrimmed.value && !loading.value && !reorderSaving.value)

const menuTreeOptions = computed(() => {
  return [{ id: 0, name: '根菜单', children: menuData.value }]
})

const pathPlaceholder = computed(() => {
  if (form.type === 3 || form.type === 4) {
    return '请输入 http:// 或 https:// 外链地址'
  }
  return '例如 /system/menu'
})

const getMenuTypeLabel = (type) => {
  switch (Number(type)) {
    case 2:
      return '配置页'
    case 3:
      return '外链新窗'
    case 4:
      return '外链Tab'
    default:
      return '普通页'
  }
}

const getMenuTypeTag = (type) => {
  switch (Number(type)) {
    case 2:
      return 'warning'
    case 3:
      return 'success'
    case 4:
      return 'info'
    default:
      return 'primary'
  }
}

// 适合左侧菜单的扁平风格图标
const allIcons = [
  // 系统/首页
  'HomeFilled', 'Odometer', 'DataAnalysis', 'Guide',
  // 用户/权限
  'User', 'UserFilled', 'Avatar', 'Key', 'Lock', 'Unlock',
  // 消息/通知
  'Bell', 'BellFilled', 'Message', 'ChatLineRound',
  // 业务/商品
  'Goods', 'ShoppingCart', 'Ticket', 'PriceTag', 'Tickets',
  // 文件/文档
  'Folder', 'FolderOpened', 'FolderAdd', 'Document', 'CopyDocument',
  // 编辑/操作
  'Edit', 'EditPen', 'CircleCheck', 'CirclePlus', 'Check', 'Close', 'Remove', 'Minus',
  'Delete', 'DeleteFilled',
  // 搜索/查看
  'Search', 'ZoomIn', 'ZoomOut', 'View', 'Hide', 'Aim',
  // 工具/功能
  'Refresh', 'RefreshLeft', 'RefreshRight', 'Loading', 'Promotion',
  'Upload', 'UploadFilled', 'Download',
  // 连接/网络
  'Share', 'Connection', 'Link',
  // 设备/硬件
  'Printer', 'Monitor', 'Cpu',
  // 布局/导航
  'Grid', 'Menu', 'Operation', 'List', 'More', 'MoreFilled',
  // 收藏/标签
  'Collection', 'CollectionTag', 'Star', 'StarFilled',
  // 状态/提示
  'Warning', 'WarningFilled', 'InfoFilled', 'CircleCloseFilled', 'CircleCheckFilled',
  // 图表/数据
  'PieChart', 'DataLine', 'TrendCharts', 'Histogram',
  // 其他
  'Setting', 'Tools', 'Picture', 'PictureFilled',
  'AlarmClock',
]

const iconComponentMap = {
  Monitor, User, Setting, Document, Avatar,
  ArrowDown, ArrowRight, Expand, Fold, Download, Plus, Delete, Lock,
  HomeFilled, Odometer, DataAnalysis, Guide,
  Tools, Key, Unlock,
  Bell, BellFilled, Message, ChatLineRound,
  Goods, ShoppingCart, Ticket, PriceTag,
  Folder, FolderOpened, FolderAdd, CopyDocument,
  Edit, EditPen, CircleCheck, CirclePlus, Check, Close, Remove, Minus,
  DeleteFilled,
  Search, ZoomIn, ZoomOut, View, Hide, Aim,
  Refresh, RefreshLeft, RefreshRight, Loading, Promotion,
  Upload, UploadFilled,
  Share, Connection, Link,
  Printer, Cpu, Grid, Menu, Operation,
  List, Tickets, Collection, CollectionTag,
  Star, StarFilled,
  Warning, WarningFilled, InfoFilled, CircleCloseFilled, CircleCheckFilled,
  PieChart, DataLine, TrendCharts, Histogram,
  UserFilled, More, MoreFilled, Picture, PictureFilled,
  AlarmClock
}

const iconOptions = allIcons.map((name) => ({
  name,
  component: iconComponentMap[name]
}))

const selectedIconComponent = computed(() => iconComponentMap[form.icon] || null)

const roleDialogTitle = computed(() => {
  const name = currentRoleMenu.value?.name || '-'
  return `关联角色 - ${name}`
})

const roleOptions = computed(() => {
  return roleList.value.map(role => ({
    ...role,
    label: `${role.name}（${role.code}）`
  }))
})

const selectedRoleRows = computed(() => roleList.value.filter(role => role.selected))

const availableRoleOptions = computed(() => {
  return roleOptions.value.filter(role => !role.selected && !role.super)
})

const withMenuDisplayMeta = (menus = []) => {
  return menus.map((menu) => {
    const children = menu.children?.length ? withMenuDisplayMeta(menu.children) : []
    const type = Number(menu.type)

    return {
      ...menu,
      children,
      _iconComponent: iconComponentMap[menu.icon] || null,
      _typeLabel: getMenuTypeLabel(type),
      _typeTag: getMenuTypeTag(type),
      _isParent: children.length > 0
    }
  })
}

const menuMatchesKeyword = (menu, keyword) => {
  if (!keyword) return true

  return [
    menu.name,
    menu.path,
    menu.perms,
    menu.component,
    menu.icon
  ].some((value) => String(value || '').toLowerCase().includes(keyword))
}

const filterMenuTree = (menus = [], keyword = '') => {
  if (!keyword) return menus

  return menus.reduce((result, menu) => {
    const children = filterMenuTree(menu.children || [], keyword)
    const matched = menuMatchesKeyword(menu, keyword)

    if (matched || children.length > 0) {
      result.push({
        ...menu,
        children,
        _isParent: children.length > 0,
        _searchMatched: matched
      })
    }

    return result
  }, [])
}

const activeMenuData = computed(() => {
  return normalizedSearchKeyword.value
    ? filterMenuTree(menuData.value, normalizedSearchKeyword.value)
    : menuData.value
})

const allMenuRows = computed(() => {
  const rows = []

  const walk = (items = []) => {
    items.forEach((item) => {
      rows.push(item)
      walk(item.children)
    })
  }

  walk(activeMenuData.value)
  return rows
})

const expandableRows = computed(() => allMenuRows.value.filter((row) => row._isParent))

const visibleMenuRows = computed(() => {
  const rows = []
  const expanded = expandedRowIds.value

  const walk = (items = [], level = 0) => {
    items.forEach((row, index) => {
      const item = { row, level, previousSibling: items[index - 1], nextSibling: items[index + 1] }
      rows.push(item)
      if (row._isParent && expanded.has(row.id)) {
        walk(row.children, level + 1)
        const last = rows.at(-1)
        item.subtreeEndId = last.row.id
        // 子树底部与父菜单的「之后」是同一个落点。
        last.endOfSubtrees ??= []
        last.endOfSubtrees.push(item)
      }
    })
  }

  walk(activeMenuData.value)
  return rows
})

const renderedMenuRows = computed(() => {
  const rows = visibleMenuRows.value
  const viewportRows = Math.ceil(treeViewportHeight.value / menuRowHeight)
  const start = Math.max(0, Math.floor(treeScrollTop.value / menuRowHeight) - menuRowOverscan)
  const end = Math.min(rows.length, start + viewportRows + menuRowOverscan * 2)
  const windowRows = rows.slice(start, end).map((item, offset) => ({ ...item, index: start + offset }))

  if (draggedMenu.value) {
    // 滚动时保留拖动源节点，直到浏览器触发拖动结束。
    const index = rows.findIndex(({ row }) => row.id === draggedMenu.value.id)
    if (index >= 0 && index < start) windowRows.unshift({ ...rows[index], index })
    if (index >= end) windowRows.push({ ...rows[index], index })
  }
  return windowRows
})

const setExpandedRows = (rows) => {
  expandedRowIds.value = new Set(rows.map((row) => row.id))
}

const setScrollTop = (top = 0) => {
  treeScrollTop.value = top
  if (treeBodyRef.value) {
    treeBodyRef.value.scrollTop = top
  }
}

const isRowExpanded = (row) => expandedRowIds.value.has(row.id)

const toggleRowExpanded = (row) => {
  const nextIds = new Set(expandedRowIds.value)
  if (nextIds.has(row.id)) {
    nextIds.delete(row.id)
  } else {
    nextIds.add(row.id)
  }
  expandedRowIds.value = nextIds
  if (!searchKeywordTrimmed.value) {
    normalExpandedRowIds.value = new Set(nextIds)
  }
}

const handleTreeScroll = (event) => {
  treeScrollTop.value = event.currentTarget.scrollTop
}

watch(treeBodyRef, (body, _, onCleanup) => {
  if (!body) return
  const updateHeight = () => {
    treeViewportHeight.value = body.clientHeight || treeViewportHeight.value
  }
  updateHeight()
  const observer = new ResizeObserver(updateHeight)
  observer.observe(body)
  onCleanup(() => observer.disconnect())
}, { flush: 'post' })

const handleSearchClear = () => {
  searchKeyword.value = ''
}

const canDropMenu = (source, target) => (
  canReorderMenus.value && source && target &&
  source.id !== target.id && source.parentId === target.parentId
)

const handleMenuPointerDown = (event) => {
  menuDragBlocked = Boolean(event.target.closest('button'))
}

const handleMenuDragStart = (event, row) => {
  if (menuDragBlocked || !canReorderMenus.value || !event.currentTarget.draggable || !event.dataTransfer) {
    event.preventDefault()
    return
  }
  draggedMenu.value = row
  event.dataTransfer.effectAllowed = 'move'
  event.dataTransfer.setData('text/plain', String(row.id))
}

const handleMenuDragOver = (event, item) => {
  const source = draggedMenu.value
  if (!source) return
  const bounds = event.currentTarget.getBoundingClientRect()
  const position = event.clientY < bounds.top + bounds.height / 2 ? 'before' : 'after'
  const target = canDropMenu(source, item.row)
    ? item
    : position === 'after' && item.endOfSubtrees?.find(ancestor => canDropMenu(source, ancestor.row))
  if (!target) {
    menuDropTarget.value = null
    return
  }
  event.preventDefault()
  event.dataTransfer.dropEffect = 'move'
  if (menuDropTarget.value?.overId !== item.row.id || menuDropTarget.value.position !== position) {
    menuDropTarget.value = {
      row: target.row,
      overId: item.row.id,
      lineId: target.subtreeEndId ?? target.row.id,
      position
    }
  }
}

const handleMenuDragLeave = (event, row) => {
  if (menuDropTarget.value?.overId === row.id && !event.currentTarget.contains(event.relatedTarget)) {
    menuDropTarget.value = null
  }
}

const clearMenuDrag = () => {
  draggedMenu.value = null
  menuDropTarget.value = null
}

const handleMenuDrop = (event, row) => {
  const source = draggedMenu.value
  const target = menuDropTarget.value
  clearMenuDrag()
  if (target?.overId !== row.id || !canDropMenu(source, target.row)) return
  event.preventDefault()
  moveMenu(source, target.row, target.position)
}

const moveMenu = async (source, target, position) => {
  if (!canDropMenu(source, target)) return
  const siblings = source.parentId
    ? allMenuRows.value.find(row => row.id === source.parentId)?.children
    : menuData.value
  if (!siblings) return
  const originalOrder = siblings.slice()
  const from = siblings.indexOf(source)
  const targetIndex = siblings.indexOf(target)
  if (from < 0 || targetIndex < 0) return
  const to = targetIndex - Number(from < targetIndex) + Number(position === 'after')
  if (from === to) return

  reorderSaving.value = true
  // 放下后就更新显示，保存期间沿用当前列表和滚动位置。
  siblings.splice(from, 1)
  siblings.splice(to, 0, source)
  const reorderedTree = menuData.value.slice()
  menuData.value = reorderedTree
  try {
    await reorderMenu({ parentId: source.parentId, id: source.id, targetId: target.id, position })
  } catch {
    if (menuData.value === reorderedTree) {
      siblings.splice(0, siblings.length, ...originalOrder)
      menuData.value = source.parentId ? reorderedTree.slice() : originalOrder
    }
  } finally {
    await loadData({ silent: true })
    reorderSaving.value = false
  }
}

// 选择图标方法
const selectIcon = (icon) => {
  form.icon = icon
  iconPopoverVisible.value = false
}

onMounted(() => {
  loadData()
})

onActivated(() => {
  if (!loading.value) loadData({ silent: true })
})

watch(searchKeywordTrimmed, (keyword, previousKeyword) => {
  if (keyword && !previousKeyword) {
    normalExpandedRowIds.value = new Set(expandedRowIds.value)
  }

  if (keyword) {
    setExpandedRows(expandableRows.value)
  } else if (previousKeyword) {
    expandedRowIds.value = new Set(normalExpandedRowIds.value)
  }

  setScrollTop(0)
})

const loadData = async ({ silent = false } = {}) => {
  const requestId = ++menuListRequestId
  if (!silent) {
    menuLoadingRequestId = requestId
    loading.value = true
  }
  try {
    const res = await getMenuList()
    if (requestId !== menuListRequestId) return
    // 菜单是树形结构，一次性返回全部数据，不使用分页
    menuData.value = withMenuDisplayMeta(res.list || [])
    if (!silent) {
      setExpandedRows(menuData.value.filter((row) => row._isParent))
      normalExpandedRowIds.value = new Set(expandedRowIds.value)
    }
    if (searchKeywordTrimmed.value) {
      setExpandedRows(expandableRows.value)
    }
  } catch (error) {
    console.error('获取菜单列表失败:', error)
    ElMessage.error('获取菜单列表失败')
  } finally {
    if (requestId === menuLoadingRequestId) loading.value = false
  }
}

const findMenuNode = (menus, id) => {
  for (const menu of menus) {
    if (menu.id === id) return menu
    const matched = findMenuNode(menu.children || [], id)
    if (matched) return matched
  }
  return null
}

const findMenuBranchIds = (menus, id, ancestors = []) => {
  for (const menu of menus) {
    const branch = [...ancestors, menu.id]
    if (menu.id === id) return branch
    const matched = findMenuBranchIds(menu.children || [], id, branch)
    if (matched.length) return matched
  }
  return []
}

const expandMenuBranch = (id) => {
  const branchIds = findMenuBranchIds(menuData.value, id)
  if (!branchIds.length) return
  const nextIds = new Set(expandedRowIds.value)
  branchIds.forEach(branchId => nextIds.add(branchId))
  expandedRowIds.value = nextIds
  if (!searchKeywordTrimmed.value) {
    normalExpandedRowIds.value = new Set(nextIds)
  }
}

const buildMenuUpdatePayload = (menu) => ({
  id: menu.id,
  parentId: menu.parentId,
  name: menu.name,
  path: menu.path || '',
  component: menu.component || '',
  perms: menu.perms || '',
  icon: menu.icon || '',
  type: menu.type,
  orderNum: menu.orderNum,
  status: menu.status
})

const handleStatusToggle = async (row, nextStatus) => {
  if (!menuPerms.value.update || statusSavingId.value !== null || row.status === nextStatus) {
    return
  }

  const previousStatus = row.status
  const original = findMenuNode(menuData.value, row.id)
  statusSavingId.value = row.id
  row.status = nextStatus
  if (original) {
    original.status = nextStatus
  }

  try {
    await updateMenu(buildMenuUpdatePayload(row))
    ElMessage.success(nextStatus === 1 ? '已启用' : '已禁用')
  } catch (error) {
    row.status = previousStatus
    if (original) {
      original.status = previousStatus
    }
    console.error('更新菜单状态失败:', error)
  } finally {
    statusSavingId.value = null
  }
}

const toggleAllRows = (expanded) => {
  setExpandedRows(expanded ? expandableRows.value : [])
  if (!searchKeywordTrimmed.value) {
    normalExpandedRowIds.value = new Set(expandedRowIds.value)
  }
}

const handleExpandAll = () => {
  toggleAllRows(true)
}

const handleCollapseAll = () => {
  toggleAllRows(false)
}

const handleAdd = (row) => {
  dialogTitle.value = row ? '添加子菜单' : '添加菜单'
  dialogVisible.value = true
  resetForm()
  if (row) {
    form.parentId = row.id
  }
}

const handleImportMenu = () => {
  importDialogVisible.value = true
  importLoading.value = false
  if (!importContent.value) {
    fillImportExample()
  }
}

const fillImportExample = () => {
  importContent.value = JSON.stringify({
    title: 'Banner管理',
    icon: 'Picture',
    orderNum: 1,
    status: 1,
    sub: [
      {
        title: 'Banner类型',
        uri: 'banner/type',
        permsPrefix: 'banner:type',
        icon: 'List',
        orderNum: 1,
        status: 1
      },
      {
        title: 'Banner列表',
        uri: 'banner/list',
        permsPrefix: 'banner:list',
        icon: 'PictureFilled',
        orderNum: 2,
        status: 1
      }
    ]
  }, null, 2)
}

const handleImportSubmit = async () => {
  const content = importContent.value.trim()
  if (!content) {
    ElMessage.warning('请粘贴菜单配置 JSON')
    return
  }

  let data
  try {
    data = JSON.parse(content)
  } catch (error) {
    ElMessage.error('JSON 格式不正确，请检查配置内容')
    return
  }

  importLoading.value = true
  try {
    const configs = Array.isArray(data) ? data : [data]
    let createdCount = 0
    let skippedCount = 0

    for (const config of configs) {
      const res = await quickCreateMenu(config)
      createdCount += res.created?.length || 0
      skippedCount += res.skipped?.length || 0
    }

    ElMessage.success(`导入完成：新增 ${createdCount} 个，跳过 ${skippedCount} 个`)
    importDialogVisible.value = false
    loadData()
  } catch (error) {
    console.error('导入菜单失败:', error)
    ElMessage.error('导入菜单失败')
  } finally {
    importLoading.value = false
  }
}

const handleExport = async () => {
  try {
    const blob = await exportMenu({ format: 'json' })
    downloadMenuBlob(blob, `menus_${new Date().getTime()}.json`)
    ElMessage.success('导出成功')
  } catch (error) {
    console.error('导出失败:', error)
    ElMessage.error('导出失败')
  }
}

const handleRowExport = async (row) => {
  if (!row?.id) return

  try {
    const blob = await exportMenu({ format: 'json', id: row.id })
    downloadMenuBlob(blob, `menu_${row.name || row.id}_${new Date().getTime()}.json`)
    ElMessage.success('导出成功')
  } catch (error) {
    console.error('导出菜单失败:', error)
    ElMessage.error('导出菜单失败')
  }
}

const toMenuDownloadBlob = (data) => {
  if (data instanceof Blob) {
    return data
  }

  const content = typeof data === 'string'
    ? data
    : JSON.stringify(data, null, 2)

  return new Blob([content], { type: 'application/json;charset=utf-8' })
}

const downloadMenuBlob = (data, filename) => {
  const blob = toMenuDownloadBlob(data)
  const url = window.URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  window.URL.revokeObjectURL(url)
}

const handleEdit = async (row) => {
  if (editLoadingId.value !== null) return
  editLoadingId.value = row.id
  try {
    const res = await getMenuDetail(row.id)
    const menu = res.menu || res
    
    dialogTitle.value = '编辑菜单'
    dialogVisible.value = true
    
    Object.assign(form, {
      id: menu.id,
      parentId: menu.parentId,
      name: menu.name,
      icon: menu.icon,
      path: menu.path,
      component: menu.component,
      perms: menu.perms || '',
      type: menu.type || 1,
      orderNum: menu.orderNum,
      status: menu.status
    })
  } catch (error) {
    console.error('获取菜单详情失败:', error)
    ElMessage.error('获取菜单详情失败')
  } finally {
    editLoadingId.value = null
  }
}

const handleRoleEdit = async (row) => {
  if (roleSaving.value) return
  const requestId = ++roleRequestId
  currentRoleMenu.value = row
  roleDialogVisible.value = true
  roleLoading.value = true
  roleLoadFailed.value = false
  roleList.value = []
  pendingRoleId.value = undefined

  try {
    const res = await getMenuRoles(row.id)
    if (requestId !== roleRequestId) return
    roleList.value = (res.list || []).map(role => ({
      ...role,
      selected: Boolean(role.selected),
      permissionState: initRolePermissionState(role.permissions || [])
    }))
  } catch (error) {
    if (requestId !== roleRequestId) return
    roleLoadFailed.value = true
    console.error('获取菜单角色失败:', error)
    ElMessage.error('获取菜单角色失败')
  } finally {
    if (requestId === roleRequestId) roleLoading.value = false
  }
}

onBeforeUnmount(() => { roleRequestId++ })

const initRolePermissionState = (permissions = []) => {
  const permissionSet = new Set(permissions)
  return rolePermissionActions.reduce((state, action) => {
    state[action] = permissionSet.has(rolePermissionCode(action))
    return state
  }, {})
}

const initFullRolePermissionState = () => {
  return rolePermissionActions.reduce((state, action) => {
    state[action] = true
    return state
  }, {})
}

const initEmptyRolePermissionState = () => {
  return rolePermissionActions.reduce((state, action) => {
    state[action] = false
    return state
  }, {})
}

const rolePermissionCode = (action) => {
  return currentRoleMenu.value?.perms ? `${currentRoleMenu.value.perms}:${action}` : ''
}

const handleAddRolePermission = () => {
  if (!pendingRoleId.value) return

  const role = roleList.value.find(item => item.id === pendingRoleId.value)
  if (!role || role.super) return

  role.selected = true
  role.permissionState = initFullRolePermissionState()
  pendingRoleId.value = undefined
}

const handleRemoveRolePermission = (row) => {
  if (row.super) return
  row.selected = false
  row.permissionState = initEmptyRolePermissionState()
}

const handleRoleDialogClose = (done) => {
  if (roleSaving.value) return
  roleRequestId++
  roleDialogVisible.value = false
  if (typeof done === 'function') done()
}

const handleRoleSubmit = async () => {
  if (!roleDialogVisible.value || roleLoading.value || roleLoadFailed.value || roleSaving.value || !currentRoleMenu.value?.id) return

  try {
    roleSaving.value = true
    await assignMenuRoles({
      id: currentRoleMenu.value.id,
      roleIds: selectedRoleRows.value.filter(role => !role.super).map(role => role.id),
      rolePermissions: roleList.value.filter(role => !role.super).map(role => ({
        roleId: role.id,
        permissions: role.selected ? collectMenuRolePermissions(role) : []
      }))
    })
    ElMessage.success('角色关联保存成功')
    roleDialogVisible.value = false
  } catch (error) {
    console.error('保存菜单角色失败:', error)
    ElMessage.error('保存菜单角色失败')
  } finally {
    roleSaving.value = false
  }
}

const collectMenuRolePermissions = (role) => {
  if (!currentRoleMenu.value?.perms) return []

  return rolePermissionActions
    .filter(action => role.permissionState?.[action])
    .map(action => rolePermissionCode(action))
}

const handleDelete = (row) => {
  const message = row._isParent
    ? `确定要删除菜单"${row.name}"及其全部子菜单吗？关联角色、菜单权限和同步记录会自动清理。`
    : `确定要删除菜单"${row.name}" 吗？关联角色、菜单权限和同步记录会自动清理。`
  ElMessageBox.confirm(
    message,
    '警告',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }
  ).then(async () => {
    try {
      await deleteMenu(row.id)
      ElMessage.success('删除成功')
      loadData()
    } catch (error) {
      console.error('删除菜单失败:', error)
    }
  }).catch(() => {
    ElMessage.info('已取消删除')
  })
}

const handleSubmit = async () => {
  if (!formRef.value) return
  
  await formRef.value.validate(async (valid) => {
    if (valid) {
      if ((form.type === 3 || form.type === 4) && !/^https?:\/\//i.test(form.path || '')) {
        ElMessage.warning('外链菜单路径必须以 http:// 或 https:// 开头')
        return
      }
      try {
        if (form.type !== 1) {
          form.component = ''
        }
        const parentId = form.parentId
        if (form.id) {
          await updateMenu(form)
          ElMessage.success('更新成功')
        } else {
          await createMenu(form)
          ElMessage.success('添加成功')
        }
        dialogVisible.value = false
        // 静默刷新菜单树，保留当前展开项与滚动位置，避免编辑后整页重建。
        expandMenuBranch(parentId)
        await loadData({ silent: true })
      } catch (error) {
        console.error('保存菜单失败:', error)
        ElMessage.error('保存菜单失败')
      }
    }
  })
}

const resetForm = () => {
  Object.assign(form, {
    id: null,
    parentId: 0,
    name: '',
    icon: '',
    path: '',
    component: '',
    perms: '',
    type: 1,
    orderNum: 0,
    status: 1
  })
}

</script>

<style lang="less" scoped>
@primary: #1677ff;
@primary-light: #e6f4ff;
@bg-page: #f0f2f5;
@bg-card: #ffffff;
@border: #d9d9d9;
@border-light: #f0f0f0;
@text-title: rgba(0, 0, 0, .88);
@text-body: rgba(0, 0, 0, .72);
@text-label: rgba(0, 0, 0, .55);
@radius: 8px;
@radius-sm: 6px;
@shadow-sm: 0 1px 2px rgba(0, 0, 0, .03);

.menu-management {
  // 后台顶栏 44px，主内容区上下各留 10px。
  --menu-layout-inset: 64px;
  width: 100%;
  background: @bg-page;
  color: @text-body;

  .menu-panel {
    display: flex;
    flex-direction: column;
    max-height: max(400px, calc(100dvh - var(--menu-layout-inset)));
    border: 1px solid @border-light;
    border-radius: @radius;
    box-shadow: @shadow-sm;
    overflow: hidden;
  }

  :deep(.el-card__body) {
    display: flex;
    flex-direction: column;
    min-height: 0;
    padding-bottom: 12px !important;
  }

  .page-header {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: space-between;
    gap: 20px;
    margin-bottom: 16px;
  }

  .page-header-left {
    display: flex;
    align-items: center;
    gap: 18px;
    min-width: 0;
  }

  .page-header-right,
  .tree-actions {
    display: flex;
    align-items: center;
    gap: 4px;
    flex-wrap: wrap;

    :deep(.el-button + .el-button) {
      margin-left: 0;
    }
  }

  .menu-search {
    width: 320px;
  }

  .menu-row-export-icon {
    visibility: hidden;
    width: 22px;
    height: 22px;
    padding: 0;
    opacity: 0;
    transition: opacity .2s;
    vertical-align: middle;
  }

  .table-menu-icon {
    color: @text-label;
  }

  .import-tip {
    margin-bottom: 12px;
  }

  .import-example {
    display: flex;
    justify-content: flex-end;
    margin-top: 8px;
  }

  .menu-tree-table {
    display: flex;
    flex-direction: column;
    min-height: 0;
    border: 1px solid @border-light;
    border-radius: @radius;
    background: @bg-card;
    color: @text-body;
    font-size: 13px;
    line-height: 20px;
    max-width: 100%;
    overflow-x: auto;
  }

  .menu-tree-grid {
    display: grid;
    grid-template-columns: minmax(220px, 2fr) 64px minmax(160px, 1.3fr) 96px minmax(140px, 1.1fr) 88px 150px;
    align-items: center;
    min-width: 1000px;
  }

  .menu-tree-header {
    flex-shrink: 0;
    background: #fafafa;
    border-bottom: 1px solid @border-light;
    color: @text-label;
    font-size: 12px;
    font-weight: 600;
    min-height: 38px;
  }

  .menu-tree-header > div,
  .menu-tree-row > div {
    min-width: 0;
    padding: 6px 12px;
  }

  .menu-tree-body {
    position: relative;
    min-width: 1000px;
    min-height: var(--menu-row-height);
    overflow-x: hidden;
    overflow-y: auto;
  }

  .menu-tree-spacer {
    position: relative;
    width: 100%;
    min-width: 100%;
  }

  .menu-tree-row {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: var(--menu-row-height);
    border-bottom: 1px solid @border-light;
    will-change: transform;

    &:last-child {
      border-bottom: 0;
    }

    &:hover {
      background: @primary-light;
    }

    &:hover .menu-row-export-icon {
      visibility: visible;
      opacity: 1;
    }
  }

  .menu-tree-row.parent-row {
    background: #fcfcfc;
  }

  .menu-tree-row.is-sortable {
    cursor: grab;
  }

  .menu-tree-row.is-dragging {
    opacity: .5;
    cursor: grabbing;
  }

  .menu-tree-row:focus-visible {
    outline: 2px solid @primary;
    outline-offset: -2px;
  }

  .menu-tree-row.drop-before {
    box-shadow: inset 0 2px @primary;
  }

  .menu-tree-row.drop-after {
    box-shadow: inset 0 -2px @primary;
  }

  .menu-name-cell {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    max-width: 100%;
    min-height: 24px;
  }

  .menu-name-text,
  .truncate-text {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .menu-name-text {
    color: @text-title;
    font-weight: 500;
  }

  .menu-name-toggle {
    padding: 0;
    border: 0;
    background: transparent;
    font-family: inherit;
    font-size: inherit;
    line-height: inherit;
    cursor: pointer;
  }

  .expand-toggle {
    width: 22px;
    height: 22px;
    padding: 0;
    color: @text-label;
  }

  .expand-placeholder {
    width: 22px;
    height: 22px;
    flex: 0 0 22px;
  }

  .muted-text {
    color: rgba(0, 0, 0, .32);
  }

  :deep(.el-button) {
    border-radius: @radius-sm;
  }

  .menu-tree-row > .row-actions {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 4px;
    align-items: center;
    padding-block: 3px;
  }

  .row-actions :deep(.el-button) {
    width: 100%;
    min-width: 0;
    height: 24px;
    padding: 4px 6px;
    margin-left: 0;
  }

  :deep(.el-button--primary) {
    --el-button-bg-color: @primary;
    --el-button-border-color: @primary;
    --el-button-hover-bg-color: #4096ff;
    --el-button-hover-border-color: #4096ff;
  }

  :deep(.el-tag) {
    border-radius: 4px;
    transition: none !important;
    animation: none !important;
  }

  :deep(.el-tag *) {
    transition: none !important;
    animation: none !important;
  }

  :deep(.el-input__wrapper),
  :deep(.el-select__wrapper),
  :deep(.el-textarea__inner),
  :deep(.el-input-number .el-input__wrapper) {
    border-radius: @radius-sm;
    box-shadow: 0 0 0 1px @border inset;
    transition: box-shadow .2s, background-color .2s;

    &:hover,
    &.is-focus,
    &.is-focused {
      box-shadow: 0 0 0 1px @primary inset;
    }
  }

  :deep(.el-dialog) {
    border-radius: @radius;
  }

  :deep(.el-dialog__header) {
    margin-right: 0;
    padding: 18px 24px;
    border-bottom: 1px solid @border-light;
  }

  :deep(.el-dialog__body) {
    padding: 20px 24px;
    background: #fafafa;
  }

  :deep(.el-dialog__footer) {
    padding: 14px 24px;
    border-top: 1px solid @border-light;
    background: @bg-card;
  }
}

.menu-role-content {
  .role-menu-summary {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 12px;
    padding: 10px 12px;
    background: @bg-card;
    border: 1px solid @border-light;
    border-radius: @radius-sm;
  }

  .summary-label {
    margin-right: 8px;
    color: @text-label;
    font-size: 13px;
  }

  .summary-title {
    color: @text-title;
    font-weight: 600;
  }

  .role-add-bar {
    display: grid;
    grid-template-columns: minmax(260px, 1fr) auto;
    align-items: center;
    gap: 12px;
    margin-bottom: 12px;
  }

  .role-add-select {
    width: 100%;
  }

  .role-permission-table {
    width: 100%;
  }

  :deep(.el-table th.el-table__cell) {
    background: #fafafa;
    color: @text-label;
    font-size: 13px;
    font-weight: 600;
  }

  .role-cell {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .role-option-name {
    color: @text-title;
    font-weight: 500;
  }

  .role-option-code {
    color: @text-label;
    font-size: 12px;
  }

  .role-action-checks {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;

    :deep(.el-checkbox) {
      margin-right: 0;
    }
  }

  .role-dialog-summary {
    margin-top: 10px;
    color: @text-label;
    font-size: 13px;
    text-align: right;
  }
}

.icon-selector {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  max-height: 400px;
  width: 100%;
  padding: 10px;
  overflow-y: auto;

  .icon-item {
    display: flex;
    align-items: center;
    justify-content: flex-start;
    height: 40px;
    min-width: 0;
    padding: 8px;
    border: 1px solid @border-light;
    border-radius: @radius-sm;
    box-sizing: border-box;
    cursor: pointer;
    transition: border-color .2s, background-color .2s, color .2s;

    &:hover {
      border-color: #91caff;
      background: @primary-light;
    }

    &.active {
      border-color: @primary;
      background: @primary;
      color: #fff;
    }
  }

  .icon-name {
    flex: 1;
    min-width: 0;
    margin-left: 8px;
    overflow: hidden;
    font-size: 12px;
    line-height: 1.2;
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

@media (max-width: 768px) {
  .menu-management {
    .page-header,
    .page-header-left,
    .page-header-right,
    .tree-actions {
      align-items: stretch;
      flex-direction: column;
    }

    .page-header {
      gap: 12px;
    }

    .page-header-right,
    .tree-actions {
      width: 100%;

      .menu-search,
      :deep(.el-button) {
        width: 100%;
      }
    }

    .menu-tree-grid {
      grid-template-columns: minmax(220px, 2fr) 64px minmax(160px, 1.3fr) 96px minmax(140px, 1.1fr) 88px 240px;
    }

    .menu-tree-grid,
    .menu-tree-body {
      min-width: 1010px;
    }

    .menu-tree-row > .row-actions {
      grid-template-columns: repeat(4, minmax(0, 1fr));
    }
  }

  .menu-role-content {
    .role-add-bar {
      grid-template-columns: 1fr;
    }

    .role-action-checks {
      gap: 6px;
    }
  }

  .icon-selector {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 767px) {
  .menu-management {
    --menu-layout-inset: 60px;
  }
}
</style>
