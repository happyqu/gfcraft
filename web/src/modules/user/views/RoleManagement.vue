<template>
  <div class="role-management">
    <el-card v-if="!permissionOnly">
      <div class="page-header">
        <div class="page-header-left">
          <el-button 
            size="default" 
            @click="toggleSearchForm"
            class="filter-btn"
          >
            <el-icon>
              <Filter />
            </el-icon>
            筛选
          </el-button>
        </div>
        <div class="page-header-right">
          <el-button v-if="hasPerm('sys:role:export')" type="success" @click="handleExport">
            <el-icon><Download /></el-icon>
            导出
          </el-button>
          <el-button v-if="hasPerm('sys:role:create')" type="primary" :disabled="editLoadingId !== null" @click="handleAdd">
            <el-icon><Plus /></el-icon>
            添加角色
          </el-button>
        </div>
      </div>
      
      <div class="search-bar" v-show="isSearchExpanded">
        <div class="search-form-container">
          <el-form :inline="true" :model="searchForm" class="search-form">
            <el-form-item label="ID">
              <el-input v-model="searchForm.id" placeholder="请输入ID" clearable />
            </el-form-item>
            <el-form-item label="角色名称">
              <el-input v-model="searchForm.name" placeholder="请输入角色名称" clearable />
            </el-form-item>
            <el-form-item label="角色编码">
              <el-input v-model="searchForm.code" placeholder="请输入角色编码" clearable />
            </el-form-item>
            <el-form-item label="状态">
              <el-select v-model="searchForm.status" placeholder="请选择状态" clearable>
                <el-option label="启用" :value="1" />
                <el-option label="禁用" :value="0" />
              </el-select>
            </el-form-item>
            <el-form-item label="创建时间">
              <el-date-picker
                v-model="searchForm.createTime"
                type="daterange"
                range-separator="至"
                start-placeholder="开始日期"
                end-placeholder="结束日期"
                clearable
              />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="handleSearch">搜索</el-button>
              <el-button @click="handleReset">重置</el-button>
            </el-form-item>
          </el-form>
        </div>
      </div>
      
      <div class="batch-actions" v-show="selectedRows.length > 0">
          <span class="selected-info">已选择 {{ selectedRows.length }} 项</span>
          <el-button v-if="hasPerm('sys:role:delete')" size="small" type="danger" @click="handleBatchDelete">
            <el-icon><Delete /></el-icon>
            批量删除
          </el-button>
          <el-button size="small" type="warning" @click="handleBatchExport">
            <el-icon><Download /></el-icon>
            批量导出
          </el-button>
          <el-button v-if="hasPerm('sys:role:update')" size="small" @click="handleBatchDisable">
            <el-icon><Lock /></el-icon>
            批量禁用
          </el-button>
        </div>
        <el-table :data="tableData" border style="width: 100%" @selection-change="handleSelectionChange">
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="角色名称" />
        <el-table-column prop="code" label="角色编码" />
        <el-table-column prop="description" label="描述" />
        <el-table-column prop="status" label="状态">
          <template #default="scope">
            <el-tag :type="scope.row.status === 1 ? 'success' : 'danger'">
              {{ scope.row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="创建时间">
          <template #default="scope">
            {{ formatDateTime(scope.row.createdAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="scope">
            <el-button v-if="hasPerm('sys:role:update')" size="small" :loading="editLoadingId === scope.row.id" :disabled="editLoadingId !== null" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button v-if="hasPerm('sys:role:update')" size="small" @click="handlePermission(scope.row)">权限</el-button>
            <el-button v-if="hasPerm('sys:role:delete')" size="small" type="danger" @click="handleDelete(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <div class="pagination">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          :prev-text="'上一页'"
          :next-text="'下一页'"
          :pager-count="7"
          :layout="paginationLayout"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
    
    <el-dialog
      v-if="!permissionOnly"
      v-model="dialogVisible"
      :title="dialogTitle"
      :width="dialogWidth"
    >
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item label="角色名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="角色编码" prop="code">
          <el-input v-model="form.code" placeholder="例如：admin:operator" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="form.description" type="textarea" :rows="3" />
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

    <!-- 内嵌页面由角色列表负责弹窗，权限编辑器直接渲染在 iframe 中。 -->
    <component
      :is="permissionOnly ? 'section' : ElDialog"
      v-bind="permissionEditorProps"
    >
      <h2 v-if="permissionOnly && currentPermissionRole" class="permission-role-title">
        {{ currentPermissionRole.name }}（{{ currentPermissionRole.code }}）
      </h2>
      <div v-loading="permissionLoading" class="permission-content">
        <el-alert v-if="permissionLoadFailed" title="获取权限数据失败，请关闭后重试" type="error" :closable="false" />
        <div v-show="!permissionLoadFailed" class="permission-header-card">
          <div class="permission-mode-card" :class="{ active: superPermission }">
            <el-checkbox v-model="superPermission" :disabled="permissionLoading" @change="handleSuperPermissionChange">
              后台超级权限 admin:*
            </el-checkbox>
            <span>开启后仅提交超级权限</span>
          </div>
          <div class="custom-permission-panel inline" :class="{ disabled: superPermission }">
            <span class="custom-permission-title">特殊权限</span>
            <div class="custom-permission-tags">
              <el-select
                v-model="customPermissions"
                class="custom-permission-select"
                placeholder="请选择特殊权限"
                multiple
                filterable
                clearable
                collapse-tags
                collapse-tags-tooltip
                :loading="customPermissionOptionsLoading"
                :disabled="superPermission"
              >
                <el-option
                  v-for="permission in selectableCustomPermissionOptions"
                  :key="permission.code"
                  :label="permissionLabel(permission)"
                  :value="permission.code"
                />
              </el-select>
            </div>
          </div>
        </div>

        <div v-show="!permissionLoadFailed" class="permission-toolbar">
          <el-input
            v-model="permissionKeywordInput"
            clearable
            class="permission-search"
            placeholder="搜索菜单名称、权限前缀或完整权限码"
            :disabled="permissionLoading"
          />
          <div class="permission-toolbar-actions">
            <el-checkbox
              :model-value="allMenusSelected"
              :indeterminate="menuSelectionIndeterminate"
              :disabled="superPermission || permissionLoading || menuList.length === 0"
              @change="setAllMenuSelection"
            >
              全选菜单
            </el-checkbox>
            <el-button size="small" @click="expandPermissionTree(true)">展开全部</el-button>
            <el-button size="small" @click="expandPermissionTree(false)">收起全部</el-button>
            <el-button size="small" :disabled="superPermission" @click="clearPermissionSelection">清空选择</el-button>
          </div>
          <div class="permission-summary">
            菜单 {{ permissionSummary.menuCount }} / 标准 {{ permissionSummary.permissionCount }} / 特殊 {{ customPermissions.length }}
          </div>
        </div>

        <div
          v-show="!permissionLoadFailed"
          ref="permissionTreeViewportRef"
          class="permission-tree"
          :class="{ disabled: superPermission }"
          @scroll="handlePermissionTreeScroll"
        >
          <div class="permission-tree-spacer" :style="{ height: `${permissionVirtualTotalHeight}px` }">
            <div
              class="permission-tree-window"
              :style="{ transform: `translateY(${permissionVirtualOffsetY}px)` }"
            >
              <div
                v-for="row in virtualPermissionRows"
                :key="row.menu.id"
                class="permission-tree-row"
                :style="{ '--menu-depth': row.depth }"
                @click="row.hasChildren && togglePermissionMenu(row.menu.id)"
              >
                <div class="menu-node">
                  <div class="menu-info">
                    <button
                      v-if="row.hasChildren"
                      class="menu-expand-btn"
                      type="button"
                      :class="{ expanded: row.expanded }"
                      :aria-expanded="row.expanded"
                      :aria-label="`${row.expanded ? '收起' : '展开'} ${row.menu.name}`"
                    >
                      <el-icon><ArrowRight /></el-icon>
                    </button>
                    <span v-else class="menu-expand-placeholder"></span>
                    <el-checkbox
                      v-model="row.menu.checked"
                      :indeterminate="row.menu.indeterminate"
                      :disabled="superPermission"
                      @click.stop
                      @change="checked => handleMenuCheckChange(row.menu, checked)"
                    />
                    <button
                      v-if="row.hasChildren"
                      class="menu-name menu-name-btn"
                      type="button"
                      :title="row.menu.name"
                      :aria-expanded="row.expanded"
                    >
                      {{ row.menu.name }}
                    </button>
                    <span v-else class="menu-name" :title="row.menu.name">{{ row.menu.name }}</span>
                    <el-tag size="small" :type="row.menu.perms ? 'info' : 'warning'" disable-transitions>
                      {{ row.menu.perms || '仅菜单' }}
                    </el-tag>
                  </div>
                  <div v-if="row.menu.perms" class="permission-controls">
                    <el-checkbox
                      v-for="action in permissionActions"
                      :key="action"
                      v-model="row.menu.permissions[action]"
                      :title="permissionCode(row.menu, action)"
                      :disabled="superPermission"
                      @click.stop
                      @change="() => handlePermissionCheckChange(row.menu)"
                    >
                      {{ actionLabel(action) }}
                    </el-checkbox>
                  </div>
                </div>
              </div>
            </div>
          </div>
          <el-empty v-if="!permissionLoading && filteredMenuList.length === 0" description="没有匹配的菜单权限" />
        </div>
      </div>
      <div class="permission-footer">
        <el-button :disabled="permissionSaving" @click="handlePermissionDialogClose">取消</el-button>
        <el-button type="primary" :loading="permissionSaving" :disabled="permissionLoading || permissionLoadFailed" @click="handlePermissionSubmit">保存权限</el-button>
      </div>
    </component>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, onBeforeUnmount, computed, nextTick, watch } from 'vue'
import { ElDialog, ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Download, Filter, Delete, Lock, ArrowRight } from '@element-plus/icons-vue'
import { useRoute } from 'vue-router'
import { getRoleList, createRole, updateRole, changeRoleStatus, deleteRole, getRoleDetail, getRolePermissions, assignRolePermissions, getRoleCustomPermissionOptions } from '@/modules/user/api/role'
import { getMenuList } from '@/modules/system/api/menu'
import { hasPerm } from '@/platform/auth/permission'
import { useResponsive } from '@/common/composables/useResponsive'

const { isMobile, windowWidth, dialogWidth, dialogWidthLg, dialogWidthXl, formLabelPosition, paginationLayout } = useResponsive()
import dayjs from 'dayjs'

const route = useRoute()
const permissionOnly = computed(() => Number(route.query.permissionRoleId) > 0)
const permissionActions = ['query', 'create', 'update', 'delete', 'export']
const permissionActionLabels = {
  query: '查询',
  create: '新增',
  update: '修改',
  delete: '删除',
  export: '导出'
}
const searchForm = reactive({
  id: '',
  name: '',
  code: '',
  status: '',
  createTime: []
})

const isSearchExpanded = ref(false)
const selectedRows = ref([])

const form = reactive({
  id: null,
  name: '',
  code: '',
  description: '',
  status: 1
})

const rules = computed(() => {
  const baseRules = {
    name: [
      { required: true, message: '请输入角色名称', trigger: 'blur' }
    ],
    code: [
      { required: true, message: '请输入角色编码', trigger: 'blur' }
    ]
  }
  
  // 只有在新增时才验证编码唯一性
  if (!form.id) {
    baseRules.code.push({ 
      validator: (rule, value, callback) => {
        // 这里可以添加编码唯一性验证
        callback()
      }, 
      trigger: 'blur' 
    })
  }
  
  return baseRules
})

const tableData = ref([])
const dialogVisible = ref(false)
const editLoadingId = ref(null)
const dialogTitle = ref('')
const formRef = ref()
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)

// 权限相关
const permissionDialogVisible = ref(false)
const permissionLoading = ref(permissionOnly.value)
let permissionRequestId = 0
const permissionLoadFailed = ref(false)
const permissionSaving = ref(false)
const permissionTreeViewportRef = ref()
const menuList = ref([])
const currentRoleId = ref(null)
const currentPermissionRole = ref(null)
const superPermission = ref(false)
const customPermissions = ref([])
const customPermissionOptions = ref([])
const customPermissionOptionsLoading = ref(false)
const permissionKeywordInput = ref('')
const permissionKeyword = ref('')
const expandedPermissionMenuIds = ref(new Set())
const permissionTreeScrollTop = ref(0)
const permissionTreeViewportHeight = ref(520)
const permissionVirtualBuffer = 10
let permissionKeywordTimer = null


onMounted(async () => {
  if (!permissionOnly.value) {
    await loadData()
    return
  }

  try {
    const response = await getRoleDetail(Number(route.query.permissionRoleId))
    const role = response.role || response
    if (role?.id) {
      await handlePermission(role)
    } else {
      permissionLoadFailed.value = true
    }
  } catch (error) {
    permissionLoadFailed.value = true
    console.error('获取角色详情失败:', error)
    ElMessage.error('获取角色详情失败')
  } finally {
    permissionLoading.value = false
  }
})

onBeforeUnmount(() => {
  permissionRequestId++
  if (permissionKeywordTimer) {
    clearTimeout(permissionKeywordTimer)
  }
})

watch(permissionKeywordInput, value => {
  if (permissionKeywordTimer) {
    clearTimeout(permissionKeywordTimer)
  }
  permissionKeywordTimer = setTimeout(() => {
    permissionKeyword.value = value
  }, 160)
})

watch(permissionKeyword, () => {
  resetPermissionTreeScroll()
})

const loadData = async () => {
  try {
    const params = {
      page: currentPage.value,
      pageSize: pageSize.value,
      name: searchForm.name,
      code: searchForm.code,
      status: searchForm.status
    }
    
    const response = await getRoleList(params)
    tableData.value = response.list || []
    total.value = response.total || 0
  } catch (error) {
    console.error('获取角色列表失败:', error)
    ElMessage.error('获取角色列表失败')
  }
}

const handleSearch = () => {
  currentPage.value = 1
  loadData()
  ElMessage.success('搜索完成')
}

const handleReset = () => {
  Object.assign(searchForm, {
    id: '',
    name: '',
    code: '',
    status: '',
    createTime: []
  })
  currentPage.value = 1
  loadData()
}

const handleAdd = () => {
  dialogTitle.value = '添加角色'
  dialogVisible.value = true
  resetForm()
}

const handleExport = () => {
  ElMessage.success('导出功能开发中...')
}

const toggleSearchForm = () => {
  isSearchExpanded.value = !isSearchExpanded.value
}

const handleSelectionChange = (selection) => {
  selectedRows.value = selection
}

const handleBatchDelete = async () => {
  const ids = selectedRows.value.map(row => row.id)
  if (!ids.length) return
  try {
    await ElMessageBox.confirm(`确定要删除选中的 ${ids.length} 个角色吗？`, '批量删除', { type: 'warning' })
  } catch {
    return
  }
  const results = await Promise.allSettled(ids.map(deleteRole))
  const succeeded = results.filter(result => result.status === 'fulfilled').length
  if (succeeded === ids.length) {
    ElMessage.success(`成功删除 ${succeeded} 个角色`)
  } else {
    ElMessage.warning(`已删除 ${succeeded} 个角色，${ids.length - succeeded} 个失败`)
  }
  if (succeeded) {
    selectedRows.value = []
    await loadData()
  }
}

const handleBatchExport = () => {
  if (selectedRows.value.length === 0) return
  ElMessage.success(`批量导出 ${selectedRows.value.length} 个角色`)
}

const handleBatchDisable = async () => {
  const roles = [...selectedRows.value]
  if (!roles.length) return
  try {
    await ElMessageBox.confirm(`确定要禁用选中的 ${roles.length} 个角色吗？`, '批量禁用', { type: 'warning' })
  } catch {
    return
  }
  const results = await Promise.allSettled(roles.map(role => changeRoleStatus({ id: role.id, status: 0 })))
  const succeeded = results.filter(result => result.status === 'fulfilled').length
  if (succeeded === roles.length) {
    ElMessage.success(`成功禁用 ${succeeded} 个角色`)
  } else {
    ElMessage.warning(`已禁用 ${succeeded} 个角色，${roles.length - succeeded} 个失败`)
  }
  selectedRows.value = []
  await loadData()
}

const handleEdit = async (row) => {
  if (editLoadingId.value !== null) return
  editLoadingId.value = row.id
  try {
    const response = await getRoleDetail(row.id)

    const roleData = response.role || response
    
    dialogTitle.value = '编辑角色'
    dialogVisible.value = true
    
    // 填充表单数据
    Object.assign(form, {
      id: roleData.id,
      name: roleData.name,
      code: roleData.code,
      description: roleData.description || '',
      status: roleData.status
    })
  } catch (error) {
    console.error('获取角色详情失败:', error)
    ElMessage.error('获取角色详情失败')
  } finally {
    editLoadingId.value = null
  }
}

const handlePermission = async (row) => {
  if (permissionSaving.value) return
  const requestId = ++permissionRequestId
  resetPermissionState()
  currentRoleId.value = row.id
  currentPermissionRole.value = row
  permissionDialogVisible.value = true
  permissionLoading.value = true

  try {
    customPermissionOptionsLoading.value = true
    const [menuRes, permRes, customPermissionRes] = await Promise.all([
      getMenuList(),
      getRolePermissions(row.id),
      getRoleCustomPermissionOptions()
    ])
    if (requestId !== permissionRequestId) return

    const permissions = permRes.permissions || []
    superPermission.value = permissions.includes('admin:*')
    menuList.value = initPermissionMenus(menuRes.list || [], permissions, permRes.menuIds || [])
    expandedPermissionMenuIds.value = collectMenuIds(menuList.value)
    customPermissions.value = getCustomPermissions(permissions, menuRes.list || [])
    customPermissionOptions.value = normalizeCustomPermissionOptions(customPermissionRes.list || [], customPermissions.value)
    refreshAllMenuStatus(menuList.value)
    resetPermissionTreeScroll()
  } catch (error) {
    if (requestId !== permissionRequestId) return
    permissionLoadFailed.value = true
    console.error('获取权限数据失败:', error)
    ElMessage.error('获取权限数据失败')
  } finally {
    if (requestId === permissionRequestId) {
      permissionLoading.value = false
      customPermissionOptionsLoading.value = false
    }
  }
}

const handlePermissionDialogClose = (done) => {
  if (permissionSaving.value) return
  permissionRequestId++
  if (permissionOnly.value) {
    window.parent.postMessage({ type: 'adminx:closeIframe' }, window.location.origin)
    return
  }
  permissionDialogVisible.value = false
  if (typeof done === 'function') done()
}

const handlePermissionSubmit = async () => {
  if (!permissionDialogVisible.value || !currentRoleId.value || permissionLoading.value || permissionLoadFailed.value || permissionSaving.value) return

  try {
    permissionSaving.value = true
    const { permissions, menuIds } = collectRolePermissions(menuList.value)
    const nextPermissions = Array.from(new Set([...permissions, ...customPermissions.value]))

    await assignRolePermissions({
      id: currentRoleId.value,
      permissions: superPermission.value ? ['admin:*'] : nextPermissions,
      menuIds: superPermission.value ? [] : menuIds
    })
    
    ElMessage.success('权限配置成功')
    permissionDialogVisible.value = false
    if (permissionOnly.value) {
      window.parent.postMessage({ type: 'adminx:closeIframeAndRefreshList' }, window.location.origin)
    }
  } catch (error) {
    console.error('保存权限配置失败:', error)
    ElMessage.error('保存权限配置失败')
  } finally {
    permissionSaving.value = false
  }
}

const resetPermissionState = () => {
  permissionLoading.value = false
  permissionLoadFailed.value = false
  permissionSaving.value = false
  menuList.value = []
  currentRoleId.value = null
  currentPermissionRole.value = null
  superPermission.value = false
  customPermissions.value = []
  customPermissionOptions.value = []
  customPermissionOptionsLoading.value = false
  permissionKeywordInput.value = ''
  permissionKeyword.value = ''
  expandedPermissionMenuIds.value = new Set()
  permissionTreeScrollTop.value = 0
}

const initPermissionMenus = (menus, permissions, menuIds, parent = null) => {
  return menus.map(menu => {
    const next = {
      ...menu,
      parent,
      checked: menuIds.includes(menu.id),
      indeterminate: false,
      permissions: permissionActions.reduce((acc, action) => {
        acc[action] = permissions.includes(permissionCode(menu, action))
        return acc
      }, {})
    }

    if (menu.children && menu.children.length > 0) {
      next.children = initPermissionMenus(menu.children, permissions, menuIds, next)
    }

    if (Object.values(next.permissions).some(Boolean)) {
      next.checked = true
      checkParents(next)
    }

    return next
  })
}

const actionLabel = (action) => permissionActionLabels[action] || action

const permissionCode = (menu, action) => {
  return menu.perms ? `${menu.perms}:${action}` : ''
}

const getStandardPermissionCodes = (menus) => {
  const codes = []
  const walk = (items) => {
    items.forEach(menu => {
      if (menu.perms) {
        permissionActions.forEach(action => {
          codes.push(permissionCode(menu, action))
        })
      }
      if (menu.children && menu.children.length > 0) {
        walk(menu.children)
      }
    })
  }
  walk(menus)
  return new Set(codes)
}

const getCustomPermissions = (permissions, menus) => {
  const standardCodes = getStandardPermissionCodes(menus)
  return permissions.filter(permission => permission && permission !== 'admin:*' && !standardCodes.has(permission))
}

const normalizeCustomPermissionOptions = (options, selectedPermissions = []) => {
  const optionMap = new Map()
  options.forEach(permission => {
    if (!permission || !permission.code || permission.code === 'admin:*') return
    optionMap.set(permission.code, {
      id: permission.id,
      name: permission.name || permission.code,
      code: permission.code
    })
  })

  selectedPermissions.forEach(code => {
    if (code && !optionMap.has(code)) {
      optionMap.set(code, {
        id: `selected-${code}`,
        name: code,
        code
      })
    }
  })

  return Array.from(optionMap.values())
}

const permissionLabel = (permission) => {
  if (!permission) return ''
  return permission.name && permission.name !== permission.code
    ? `${permission.name}（${permission.code}）`
    : permission.code
}

const collectRolePermissions = (menus) => {
  const permissions = []
  const menuIds = []

  const walk = (items) => {
    items.forEach(menu => {
      if (menu.checked) {
        menuIds.push(menu.id)
      }

      if (menu.perms) {
        permissionActions.forEach(action => {
          if (menu.permissions[action]) {
            permissions.push(permissionCode(menu, action))
          }
        })
      }

      if (menu.children && menu.children.length > 0) {
        walk(menu.children)
      }
    })
  }

  walk(menus)
  return {
    permissions: Array.from(new Set(permissions)),
    menuIds: Array.from(new Set(menuIds))
  }
}

const collectMenuIds = (menus) => {
  const ids = new Set()
  const walk = (items) => {
    items.forEach(menu => {
      ids.add(menu.id)
      if (menu.children && menu.children.length > 0) {
        walk(menu.children)
      }
    })
  }
  walk(menus)
  return ids
}

const handleMenuCheckChange = (menu, checked) => {
  menu.checked = checked
  menu.indeterminate = false
  setMenuPermissions(menu, checked)
  setChildrenChecked(menu, checked)

  if (!checked) {
    clearMenuPermissions(menu)
  } else {
    checkParents(menu)
  }

  refreshMenuStatusUpward(menu)
}

const handlePermissionCheckChange = (menu) => {
  if (menu.perms && permissionActions.some(action => menu.permissions[action])) {
    menu.checked = true
    checkParents(menu)
  }
  refreshMenuStatusUpward(menu)
}

const setChildrenChecked = (menu, checked) => {
  if (!menu.children || menu.children.length === 0) return
  menu.children.forEach(child => {
    child.checked = checked
    child.indeterminate = false
    setMenuPermissions(child, checked)
    setChildrenChecked(child, checked)
  })
}

const setMenuPermissions = (menu, checked) => {
  if (!menu.perms) return
  permissionActions.forEach(action => {
    menu.permissions[action] = checked
  })
}

const clearMenuPermissions = (menu) => {
  if (menu.perms) {
    permissionActions.forEach(action => {
      menu.permissions[action] = false
    })
  }
  if (menu.children && menu.children.length > 0) {
    menu.children.forEach(child => clearMenuPermissions(child))
  }
}

const checkParents = (menu) => {
  let parent = menu.parent
  while (parent) {
    parent.checked = true
    parent = parent.parent
  }
}

const refreshAllMenuStatus = (menus) => {
  const refresh = (menu) => {
    if (menu.children && menu.children.length > 0) {
      menu.children.forEach(child => refresh(child))
    }
    return refreshMenuStatus(menu)
  }

  menus.forEach(menu => refresh(menu))
}

const refreshMenuStatus = (menu) => {
  if (!menu.children || menu.children.length === 0) {
    menu.indeterminate = false
    return menu.checked
  }

  const allChecked = menu.children.every(child => child.checked && !child.indeterminate)
  const someChecked = menu.children.some(child => child.checked || child.indeterminate)

  if (someChecked) {
    menu.checked = true
  } else {
    menu.checked = false
  }
  menu.indeterminate = someChecked && !allChecked
  return menu.checked
}

const refreshMenuStatusUpward = (menu) => {
  let current = menu
  while (current) {
    refreshMenuStatus(current)
    current = current.parent
  }
}

const handleSuperPermissionChange = () => {
}

const setAllMenuSelection = (checked) => {
  menuList.value.forEach(menu => {
    menu.checked = checked
    menu.indeterminate = false
    setMenuPermissions(menu, checked)
    setChildrenChecked(menu, checked)
  })
}

const clearPermissionSelection = () => {
  setAllMenuSelection(false)
}

const expandPermissionTree = (expanded) => {
  expandedPermissionMenuIds.value = expanded ? collectMenuIds(filteredMenuList.value) : new Set()
  resetPermissionTreeScroll()
}

const togglePermissionMenu = (menuId) => {
  const nextIds = new Set(expandedPermissionMenuIds.value)
  if (nextIds.has(menuId)) {
    nextIds.delete(menuId)
  } else {
    nextIds.add(menuId)
  }
  expandedPermissionMenuIds.value = nextIds
}

const menuMatchesKeyword = (menu, keyword) => {
  if (!keyword) return true
  const lowerKeyword = keyword.toLowerCase()
  const actionCodes = menu.perms
    ? permissionActions.map(action => permissionCode(menu, action).toLowerCase())
    : []
  return [menu.name, menu.perms, ...actionCodes]
    .filter(Boolean)
    .some(value => String(value).toLowerCase().includes(lowerKeyword))
}

const filterPermissionMenus = (menus, keyword) => {
  if (!keyword) return menus
  return menus
    .map(menu => {
      const children = menu.children ? filterPermissionMenus(menu.children, keyword) : []
      if (menuMatchesKeyword(menu, keyword) || children.length > 0) {
        return { ...menu, children }
      }
      return null
    })
    .filter(Boolean)
}

const filteredMenuList = computed(() => filterPermissionMenus(menuList.value, permissionKeyword.value.trim()))

const permissionMatchedMenuIds = computed(() => {
  const keyword = permissionKeyword.value.trim()
  if (!keyword) return null

  const ids = new Set()
  const walk = (items) => {
    let hasVisibleItem = false
    items.forEach(menu => {
      const childVisible = menu.children && menu.children.length > 0 ? walk(menu.children) : false
      const selfVisible = menuMatchesKeyword(menu, keyword)
      if (selfVisible || childVisible) {
        ids.add(menu.id)
        hasVisibleItem = true
      }
    })
    return hasVisibleItem
  }
  walk(menuList.value)
  return ids
})

const permissionTreeRows = computed(() => {
  const rows = []
  const keyword = permissionKeyword.value.trim()
  const forceExpanded = Boolean(keyword)
  const walk = (items, depth = 0) => {
    items.forEach(menu => {
      if (permissionMatchedMenuIds.value && !permissionMatchedMenuIds.value.has(menu.id)) return
      const hasChildren = Boolean(menu.children && menu.children.length > 0)
      const expanded = forceExpanded || expandedPermissionMenuIds.value.has(menu.id)
      rows.push({ menu, depth, hasChildren, expanded })
      if (hasChildren && expanded) {
        walk(menu.children, depth + 1)
      }
    })
  }
  walk(menuList.value)
  return rows
})

const permissionVirtualRowHeight = computed(() => (windowWidth.value <= 1100 ? 86 : 44))

const permissionVirtualStart = computed(() => {
  return Math.max(0, Math.floor(permissionTreeScrollTop.value / permissionVirtualRowHeight.value) - permissionVirtualBuffer)
})

const permissionVirtualEnd = computed(() => {
  return Math.min(
    permissionTreeRows.value.length,
    Math.ceil((permissionTreeScrollTop.value + permissionTreeViewportHeight.value) / permissionVirtualRowHeight.value) + permissionVirtualBuffer
  )
})

const virtualPermissionRows = computed(() => {
  return permissionTreeRows.value.slice(permissionVirtualStart.value, permissionVirtualEnd.value)
})

const permissionVirtualOffsetY = computed(() => permissionVirtualStart.value * permissionVirtualRowHeight.value)
const permissionVirtualTotalHeight = computed(() => permissionTreeRows.value.length * permissionVirtualRowHeight.value)

const handlePermissionTreeScroll = (event) => {
  const target = event.target
  permissionTreeScrollTop.value = target.scrollTop
  permissionTreeViewportHeight.value = target.clientHeight || permissionTreeViewportHeight.value
}

const resetPermissionTreeScroll = () => {
  nextTick(() => {
    const viewport = permissionTreeViewportRef.value
    if (viewport) {
      viewport.scrollTop = 0
      permissionTreeViewportHeight.value = viewport.clientHeight || permissionTreeViewportHeight.value
    }
    permissionTreeScrollTop.value = 0
  })
}

const selectableCustomPermissionOptions = computed(() => {
  const standardCodes = getStandardPermissionCodes(menuList.value)
  return customPermissionOptions.value.filter(permission => !standardCodes.has(permission.code))
})

const permissionDialogTitle = computed(() => {
  const name = currentPermissionRole.value?.name || '-'
  const code = currentPermissionRole.value?.code || '-'
  return `权限配置 - ${name}（${code}）`
})

const permissionEditorProps = computed(() => permissionOnly.value
  ? { class: 'permission-editor--embedded' }
  : {
      class: 'permission-dialog',
      modelValue: permissionDialogVisible.value,
      'onUpdate:modelValue': value => { permissionDialogVisible.value = value },
      title: permissionDialogTitle.value,
      width: '86vw',
      closeOnClickModal: false,
      beforeClose: handlePermissionDialogClose
    })

const permissionSummary = computed(() => {
  const { permissions, menuIds } = collectRolePermissions(menuList.value)
  return {
    menuCount: menuIds.length,
    permissionCount: permissions.length
  }
})

const allMenusSelected = computed(() => {
  const menuIds = collectMenuIds(menuList.value)
  return menuIds.size > 0 && permissionSummary.value.menuCount === menuIds.size &&
    permissionTreeRows.value.every(row => !row.menu.indeterminate)
})

const menuSelectionIndeterminate = computed(() => {
  return !allMenusSelected.value && permissionSummary.value.menuCount > 0
})

const handleDelete = (row) => {
  ElMessageBox.confirm(
    `确定要删除角色"${row.name}" 吗？`,
    '警告',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }
  ).then(async () => {
    try {
      await deleteRole(row.id)
      ElMessage.success('删除成功')
      loadData()
    } catch (error) {
      console.error('删除角色失败:', error)
      ElMessage.error('删除角色失败')
    }
  }).catch(() => {
    ElMessage.info('已取消删除')
  })
}

const handleSubmit = async () => {
  if (!formRef.value) return
  
  await formRef.value.validate(async (valid) => {
    if (valid) {
      try {
        if (form.id) {
          // 更新角色
          await updateRole({
            id: form.id,
            name: form.name,
            code: form.code,
            description: form.description,
            status: form.status
          })
          ElMessage.success('更新成功')
        } else {
          // 创建角色
          await createRole({
            name: form.name,
            code: form.code,
            description: form.description,
            status: form.status
          })
          ElMessage.success('添加成功')
        }
        
        dialogVisible.value = false
        loadData()
      } catch (error) {
        console.error('保存角色失败:', error)
        ElMessage.error('保存角色失败')
      }
    }
  })
}

const resetForm = () => {
  Object.assign(form, {
    id: null,
    name: '',
    code: '',
    description: '',
    status: 1
  })
}

const handleSizeChange = (val) => {
  pageSize.value = val
  loadData()
}

const handleCurrentChange = (val) => {
  currentPage.value = val
  loadData()
}

const formatDateTime = (dateTime) => {
  if (!dateTime) return ''
  
  // 使用dayjs处理时间格式
  const date = dayjs(dateTime)
  return date.isValid() ? date.format('YYYY-MM-DD HH:mm:ss') : ''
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
@radius-xs: 4px;
@shadow-sm: 0 1px 2px rgba(0, 0, 0, .03);

.role-management {
  width: 100%;
  min-height: calc(100vh - 84px);
  background: @bg-page;
  color: @text-body;

  :deep(.el-card) {
    border: 1px solid @border-light;
    border-radius: @radius;
    box-shadow: @shadow-sm;
  }

  .page-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 20px;
    margin-bottom: 16px;
    padding: 16px 20px;
    background: @bg-card;
    border: 1px solid @border-light;
    border-radius: @radius;
    box-shadow: @shadow-sm;

    &-left {
      display: flex;
      align-items: center;
    }

    &-right {
      display: flex;
      gap: 8px;
      flex-wrap: wrap;
    }
  }

  .filter-btn {
    color: @text-body;
  }

  .search-bar {
    margin-bottom: 16px;
    padding: 16px;
    background: #fafafa;
    border: 1px solid @border-light;
    border-radius: @radius;
  }

  .batch-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 12px;
    padding: 10px 14px;
    background: @primary-light;
    border-radius: @radius-sm;
    border: 1px solid #bae0ff;

    .selected-info {
      font-size: 14px;
      color: @text-body;
      margin-right: 16px;
    }
  }

  :deep(.el-card__body) {
    padding: 16px !important;
  }

  :deep(.el-table) {
    border-color: @border-light;
    color: @text-body;

    th.el-table__cell {
      background: #fafafa;
      color: @text-label;
      font-size: 13px;
      font-weight: 600;
    }

    .el-table__cell {
      border-color: @border-light;
    }
  }

  :deep(.el-button--primary) {
    background: @primary;
    border-color: @primary;

    &:hover {
      background: #4096ff;
      border-color: #4096ff;
    }
  }

  .search-form {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
    gap: 12px;
    align-items: end;

    .el-form-item {
      margin-bottom: 0;
      display: flex;
      align-items: center;

      &__content {
        flex: 1;
      }

      &__label {
        font-weight: 500;
        color: @text-label;
        padding-right: 8px;
        white-space: nowrap;
        min-width: 60px;
      }

      &:last-child {
        grid-column: span 2;
        justify-content: flex-start;

        .el-form-item__label {
          display: none;
        }
      }
    }

    .el-input {
      &__wrapper {
        height: 40px;
      }
    }

    .el-select {
      .el-input__wrapper {
        height: 40px;
      }
    }

    .el-date-editor {
      .el-input__wrapper {
        height: 40px;
      }
    }

    .el-input,
    .el-select,
    .el-date-editor {
      width: 100%;
    }
  }

  :deep(.el-input__wrapper),
  :deep(.el-select__wrapper),
  :deep(.el-textarea__inner),
  :deep(.el-date-editor.el-input__wrapper) {
    border-radius: @radius-sm;
    box-shadow: 0 0 0 1px @border inset;
    transition: box-shadow .2s, background-color .2s;

    &:hover,
    &.is-focus,
    &.is-focused {
      box-shadow: 0 0 0 1px @primary inset;
    }
  }


  .pagination {
    padding: 14px 16px;
    margin-top: 16px;
    display: flex;
    justify-content: flex-end;
    background: @bg-card;
    border: 1px solid @border-light;
    border-radius: @radius;

    :deep(.el-pagination.is-background .el-pager li:not(.is-disabled).is-active),
    :deep(.el-pager li.is-active) {
      background-color: @primary-light;
      border-color: #91caff;
      color: #0958d9;
      font-weight: 500;
    }

    :deep(.el-pagination__sizes) {
      .el-select {
        .el-input {
          width: 110px;
        }

        .el-input__wrapper {
          padding-right: 8px;
        }

        &-selected-item {
          font-size: 13px;
        }

        &__wrapper {
          width: 110px;
        }
      }
    }

    :deep(.el-select) {
      .el-input__inner {
        font-size: 13px;
      }

      &-dropdown__item {
        font-size: 13px;
      }
    }

    :deep(.el-pager) {
      li {
        font-size: 13px;
      }
    }

    :deep(.el-pagination__total) {
      font-size: 13px;
    }

    :deep(.el-pagination__jump) {
      .el-input__wrapper {
        width: 50px;
      }

      .el-input__inner {
        font-size: 13px;
      }
    }
  }
}

// 权限对话框样式
.permission-dialog {
  :deep(.el-dialog) {
    max-width: 1180px;
    min-width: 860px;
    border-radius: @radius;
    overflow: hidden;

    .el-dialog__header {
      padding: 18px 24px;
      border-bottom: 1px solid @border-light;
      
      .el-dialog__title {
        font-size: 16px;
        font-weight: 600;
        color: @text-title;
      }
    }
    
    .el-dialog__body {
      padding: 14px 16px;
      max-height: 76vh;
      overflow: hidden;
      background: #fafafa;
    }
    
  }
}

.permission-editor--embedded {
  display: flex;
  flex-direction: column;
  min-height: 420px;
  height: 100vh;
  padding: 12px 16px;

  .permission-content {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
  }

  .permission-content .permission-tree {
    flex: 1;
    height: auto;
    max-height: none;
  }
}

.permission-role-title {
  margin-bottom: 8px;
  color: @text-title;
  font-size: 16px;
  font-weight: 600;
  overflow-wrap: anywhere;
}

.permission-footer {
  display: flex;
  flex-shrink: 0;
  justify-content: flex-end;
  padding-top: 8px;
}

.permission-content {
  .permission-header-card {
    display: grid;
    grid-template-columns: 270px minmax(420px, 1fr);
    align-items: stretch;
    gap: 10px;
    margin-bottom: 8px;
  }

  .permission-toolbar {
    background: #fff;
    border: 1px solid @border-light;
    border-radius: 8px;
    box-shadow: @shadow-sm;
  }

  .permission-mode-card {
    min-height: 42px;
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 7px 12px;
    color: #5b6472;
    font-size: 12px;
    background: #eef6ff;
    border: 1px solid #bae0ff;
    border-radius: @radius;
    box-shadow: inset 3px 0 0 @primary;

    &.active {
      background: #e8f3ff;
      color: #337ecc;
      box-shadow: inset 3px 0 0 @primary;
    }

    :deep(.el-checkbox) {
      margin-right: 0;
      font-weight: 600;
      white-space: nowrap;
    }

    :deep(.el-checkbox__label) {
      font-size: 13px;
    }
  }

  .permission-toolbar {
    display: grid;
    grid-template-columns: minmax(260px, 1fr) auto 220px;
    gap: 8px;
    align-items: center;
    padding: 8px;
    margin-bottom: 8px;
  }

  .permission-search {
    width: 100%;
  }

  .permission-toolbar-actions {
    display: flex;
    align-items: center;
    gap: 4px;

    :deep(.el-checkbox) {
      margin-right: 4px;
      white-space: nowrap;
    }
  }

  .permission-summary {
    color: @text-label;
    font-size: 12px;
    text-align: right;
    white-space: nowrap;
  }

  .permission-tree {
    margin-bottom: 8px;
    height: 520px;
    max-height: 52vh;
    overflow-y: auto;
    background: #fff;
    border: 1px solid @border-light;
    border-radius: 8px;
    position: relative;

    &.disabled {
      opacity: 0.72;
    }

    .permission-tree-spacer {
      position: relative;
      min-height: 100%;
    }

    .permission-tree-window {
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      will-change: transform;
    }

    .permission-tree-row {
      height: 44px;
      padding: 4px 8px 4px calc(8px + var(--menu-depth) * 20px);
      border-bottom: 1px solid #f7f7f7;
      box-sizing: border-box;
      cursor: default;

      &:hover {
        background: #f5faff;
      }
    }
  }

  .custom-permission-panel {
    padding: 10px;

    &.inline {
      min-width: 0;
      min-height: 42px;
      padding: 7px 10px;
      display: flex;
      align-items: center;
      gap: 8px;
      position: relative;
      background: #f4f9f0;
      border: 1px solid #d9f7be;
      border-radius: @radius;
      box-shadow: inset 3px 0 0 #67c23a;
    }

    .custom-permission-title {
      flex-shrink: 0;
      font-size: 13px;
      font-weight: 600;
      color: #3f7f24;
    }

    &.disabled {
      opacity: 0.72;
    }


    .custom-permission-tags {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 6px;
      min-width: 0;
      flex: 1;
    }

    .custom-permission-select {
      width: 260px;
    }
  }
}

.menu-node {
  display: grid;
  grid-template-columns: minmax(240px, 1.25fr) minmax(280px, 1fr);
  gap: 8px;
  align-items: center;
  min-height: 36px;
  width: 100%;
  
  .menu-info {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    padding-top: 0;

    .menu-expand-btn,
    .menu-expand-placeholder {
      width: 20px;
      height: 20px;
      flex: 0 0 20px;
    }

    .menu-expand-btn {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      padding: 0;
      color: @text-label;
      background: transparent;
      border: 0;
      border-radius: @radius-xs;
      cursor: inherit;
      transition: background-color .2s, color .2s, transform .2s;

      &:hover {
        color: @primary;
        background: @primary-light;
      }

      :deep(.el-icon) {
        transition: transform .2s;
      }

      &.expanded :deep(.el-icon) {
        transform: rotate(90deg);
      }
    }
    
    .menu-name {
      font-weight: 500;
      color: @text-title;
      font-size: 13px;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    .menu-name-btn {
      padding: 0;
      border: none;
      font-family: inherit;
      line-height: inherit;
      background: transparent;
      cursor: inherit;
      text-align: left;
    }
    
    :deep(.el-tag) {
      flex-shrink: 0;
      font-weight: 400;
      font-size: 11px;
      padding: 1px 5px;
      border-radius: 3px;
    }
  }
  
  .permission-controls {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 4px;
    flex-wrap: wrap;
    
    :deep(.el-checkbox) {
      margin-right: 0;
      height: 26px;
      display: inline-flex;
      align-items: center;
      padding: 1px 8px 0;
      border-radius: 13px;
      background: @primary-light;
      border: 1px solid #bae0ff;
      
      .el-checkbox__input {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        width: 14px;
        height: 14px;
        line-height: 14px;
      }

      .el-checkbox__inner {
        width: 14px;
        height: 14px;
        border-radius: 3px;

        &::after {
          height: 7px;
          width: 3px;
          left: 6px;
          top: 6px;
        }
      }
      
      .el-checkbox__label {
        display: inline-flex;
        align-items: center;
        height: 14px;
        font-size: 12px;
        font-weight: 500;
        padding-left: 5px;
        color: #374151;
        line-height: 14px;
      }
    }
  }
}

@media (max-width: 1100px) {
  .permission-dialog :deep(.el-dialog) {
    min-width: 0;
    width: 94vw !important;
  }

  .permission-content .permission-header-card,
  .permission-content .permission-toolbar {
    grid-template-columns: 1fr;
  }

  .permission-content .permission-summary {
    text-align: left;
  }

  .menu-node {
    grid-template-columns: 1fr;
  }

  .permission-content .permission-tree .permission-tree-row {
    height: 86px;
  }
}
</style>
