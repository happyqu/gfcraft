<template>
  <div class="user-auth-permission">
    <el-card>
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
            筛选          </el-button>
        </div>
        <div class="page-header-right">
          <el-button type="success" @click="handleExport">
            <el-icon><Download /></el-icon>
            导出
          </el-button>
          <el-button type="primary" @click="handleAdd">
            <el-icon><Plus /></el-icon>
            分配权限
          </el-button>
        </div>
      </div>
      
      <div class="search-bar" v-show="isSearchExpanded">
        <div class="search-form-container">
          <el-form :inline="true" :model="searchForm" class="search-form">
            <el-form-item label="用户名">
              <el-input v-model="searchForm.username" placeholder="请输入用户名" clearable />
            </el-form-item>
            <el-form-item label="角色">
              <el-select v-model="searchForm.role" placeholder="请选择角色" clearable>
                <el-option label="管理员" value="admin" />
                <el-option label="用户" value="user" />
                <el-option label="访客" value="guest" />
              </el-select>
            </el-form-item>
            <el-form-item label="权限">
              <el-select v-model="searchForm.permission" placeholder="请选择权限" clearable>
                <el-option label="查看" value="view" />
                <el-option label="创建" value="create" />
                <el-option label="编辑" value="edit" />
                <el-option label="删除" value="delete" />
              </el-select>
            </el-form-item>
            <el-form-item label="分配时间">
              <el-date-picker
                v-model="searchForm.assignTime"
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
          <el-button size="small" type="danger" @click="handleBatchRevoke">
            <el-icon><Delete /></el-icon>
            批量撤销
          </el-button>
          <el-button size="small" type="warning" @click="handleBatchExport">
            <el-icon><Download /></el-icon>
            批量导出
          </el-button>
        </div>
        <el-table :data="tableData" border style="width: 100%" @selection-change="handleSelectionChange">
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="用户名" width="120" />
        <el-table-column prop="role" label="角色" width="100">
          <template #default="scope">
            <el-tag type="primary">{{ getRoleName(scope.row.role) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="permission" label="权限" width="120">
          <template #default="scope">
            <el-tag :type="getPermissionType(scope.row.permission)">
              {{ getPermissionName(scope.row.permission) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="resource" label="资源" />
        <el-table-column prop="assignTime" label="分配时间" width="160" />
        <el-table-column prop="status" label="状态" width="80">
          <template #default="scope">
            <el-tag :type="scope.row.status === 'active' ? 'success' : 'danger'">
              {{ scope.row.status === 'active' ? '有效' : '已撤销' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="scope">
            <el-button size="small" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleRevoke(scope.row)">撤销</el-button>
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
      v-model="dialogVisible"
      :title="dialogTitle"
      :width="dialogWidth"
    >
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item label="用户" prop="username">
          <el-select v-model="form.username" placeholder="请选择用户" filterable>
            <el-option
              v-for="user in userOptions"
              :key="user.value"
              :label="user.label"
              :value="user.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="角色" prop="role">
          <el-select v-model="form.role" placeholder="请选择角色">
            <el-option label="管理员" value="admin" />
            <el-option label="用户" value="user" />
            <el-option label="访客" value="guest" />
          </el-select>
        </el-form-item>
        <el-form-item label="权限" prop="permission">
          <el-select v-model="form.permission" placeholder="请选择权限">
            <el-option label="查看" value="view" />
            <el-option label="创建" value="create" />
            <el-option label="编辑" value="edit" />
            <el-option label="删除" value="delete" />
          </el-select>
        </el-form-item>
        <el-form-item label="资源" prop="resource">
          <el-input v-model="form.resource" placeholder="请输入资源路径" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="form.status">
            <el-radio value="active">有效</el-radio>
            <el-radio value="revoked">已撤销</el-radio>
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
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Download, Filter, Delete } from '@element-plus/icons-vue'
import { useResponsive } from '@/common/composables/useResponsive'

const { isMobile, dialogWidth, dialogWidthLg, dialogWidthXl, formLabelPosition, paginationLayout } = useResponsive()

const searchForm = reactive({
  username: '',
  role: '',
  permission: '',
  assignTime: []
})

const isSearchExpanded = ref(false)
const selectedRows = ref([])

const form = reactive({
  id: null,
  username: '',
  role: '',
  permission: '',
  resource: '',
  status: 'active'
})

const rules = {
  username: [
    { required: true, message: '请选择用户', trigger: 'change' }
  ],
  role: [
    { required: true, message: '请选择角色', trigger: 'change' }
  ],
  permission: [
    { required: true, message: '请选择权限', trigger: 'change' }
  ],
  resource: [
    { required: true, message: '请输入资源路径', trigger: 'blur' }
  ]
}

const tableData = ref([])
const dialogVisible = ref(false)
const dialogTitle = ref('')
const formRef = ref()
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)

const userOptions = ref([
  { label: 'admin', value: 'admin' },
  { label: 'user1', value: 'user1' },
  { label: 'user2', value: 'user2' },
  { label: 'user3', value: 'user3' }
])

const mockData = [
  {
    id: 1,
    username: 'admin',
    role: 'admin',
    permission: 'view',
    resource: '/system/user',
    assignTime: '2023-12-01 09:00:00',
    status: 'active'
  },
  {
    id: 2,
    username: 'admin',
    role: 'admin',
    permission: 'create',
    resource: '/system/user',
    assignTime: '2023-12-01 09:00:00',
    status: 'active'
  },
  {
    id: 3,
    username: 'user1',
    role: 'user',
    permission: 'view',
    resource: '/content/article',
    assignTime: '2023-12-01 10:00:00',
    status: 'active'
  },
  {
    id: 4,
    username: 'user1',
    role: 'user',
    permission: 'edit',
    resource: '/content/article',
    assignTime: '2023-12-01 10:00:00',
    status: 'revoked'
  },
  {
    id: 5,
    username: 'user2',
    role: 'guest',
    permission: 'view',
    resource: '/dashboard',
    assignTime: '2023-12-01 11:00:00',
    status: 'active'
  }
]

onMounted(() => {
  loadData()
})

const loadData = () => {
  tableData.value = mockData
  total.value = mockData.length
}

const getRoleName = (role) => {
  const roleMap = {
    admin: '管理员',
    user: '用户',
    guest: '访客'
  }
  return roleMap[role] || role
}

const getPermissionName = (permission) => {
  const permissionMap = {
    view: '查看',
    create: '创建',
    edit: '编辑',
    delete: '删除'
  }
  return permissionMap[permission] || permission
}

const getPermissionType = (permission) => {
  const typeMap = {
    view: 'info',
    create: 'success',
    edit: 'warning',
    delete: 'danger'
  }
  return typeMap[permission] || 'info'
}

const handleSearch = () => {
  currentPage.value = 1
  loadData()
  ElMessage.success('搜索完成')
}

const handleReset = () => {
  Object.assign(searchForm, {
    username: '',
    role: '',
    permission: '',
    assignTime: []
  })
}

const handleAdd = () => {
  dialogTitle.value = '分配权限'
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

const handleBatchRevoke = () => {
  if (selectedRows.value.length === 0) return
  
  ElMessageBox.confirm(
    `确定要撤销选中${selectedRows.value.length} 个权限吗？`,
    '批量撤销',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }
  ).then(() => {
    ElMessage.success(`成功撤销 ${selectedRows.value.length} 个权限`)
    selectedRows.value = []
    loadData()
  }).catch(() => {
    // 用户取消
  })
}

const handleBatchExport = () => {
  if (selectedRows.value.length === 0) return
  ElMessage.success(`批量导出 ${selectedRows.value.length} 个权限`)
}

const handleEdit = (row) => {
  dialogTitle.value = '编辑权限'
  dialogVisible.value = true
  Object.assign(form, row)
}

const handleRevoke = (row) => {
  ElMessageBox.confirm(
    `确定要撤销用户的权限吗？`,
    '撤销权限',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }
  ).then(() => {
    ElMessage.success('权限撤销成功')
    loadData()
  }).catch(() => {
    ElMessage.info('已取消撤销')
  })
}

const handleSubmit = async () => {
  if (!formRef.value) return
  
  await formRef.value.validate((valid) => {
    if (valid) {
      dialogVisible.value = false
      ElMessage.success(form.id ? '更新成功' : '分配成功')
      loadData()
    }
  })
}

const resetForm = () => {
  Object.assign(form, {
    id: null,
    username: '',
    role: '',
    permission: '',
    resource: '',
    status: 'active'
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
</script>

<style lang="less" scoped>
.user-auth-permission {
  padding: 0;
  width: 100%;

  h2 {
    margin-bottom: 16px;
    color: #303133;
    font-size: 18px;
    font-weight: 600;
  }

  .page-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
    padding: 0;

    &-left {
      display: flex;
      align-items: center;
    }

    &-right {
      display: flex;
      gap: 2px;
    }
  }

  .filter-btn {
    color: #606266;
  }

  .search-bar {
    margin-bottom: 12px;
    padding: 12px;
    background-color: #f8f9fa;
    border-radius: 6px;
    border: 1px solid #e9ecef;
  }

  .batch-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 12px;
    padding: 8px 12px;
    background-color: #f5f7fa;
    border-radius: 4px;
    border: 1px solid #e4e7ed;
  }

  .selected-info {
    font-size: 14px;
    color: #606266;
    margin-right: 16px;
  }

  :deep(.el-card__body) {
    padding-top: 12px !important;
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
        color: #606266;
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

    .el-input__wrapper {
      height: 40px;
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

  .action-buttons {
    display: flex;
    gap: 8px;
    justify-content: flex-end;
  }

  .pagination {
    margin-top: 16px;
    display: flex;
    justify-content: center;

    :deep(.el-pagination__sizes) {
      .el-select {
        .el-input {
          width: 110px;
        }

        .el-input__wrapper {
          padding-right: 8px;
        }

        .el-select__wrapper {
          width: 110px;
        }

        .el-select-selected-item {
          font-size: 13px;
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
</style>