<template>
  <div class="user-list">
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
            筛选
          </el-button>
        </div>
        <div class="page-header-right">
          <el-button v-if="hasPerm('sys:user:export')" type="success" @click="handleExport">
            <el-icon><Download /></el-icon>
            导出
          </el-button>
          <el-button v-if="hasPerm('sys:user:create')" type="primary" :disabled="editLoadingId !== null" @click="handleAdd">
            <el-icon><Plus /></el-icon>
            添加用户
          </el-button>
        </div>
      </div>
      
      <div class="search-bar" v-show="isSearchExpanded">
        <div class="search-form-container">
          <el-form :inline="true" :model="searchForm" class="search-form">
            <el-form-item label="ID">
              <el-input v-model="searchForm.id" placeholder="请输入ID" clearable />
            </el-form-item>
            <el-form-item label="用户名">
              <el-input v-model="searchForm.username" placeholder="请输入用户名" clearable />
            </el-form-item>
            <el-form-item label="邮箱">
              <el-input v-model="searchForm.email" placeholder="请输入邮箱" clearable />
            </el-form-item>
            <el-form-item label="角色">
              <el-select v-model="searchForm.role" placeholder="请选择角色" clearable>
                <el-option 
                  v-for="role in roleList" 
                  :key="role.id" 
                  :label="role.name" 
                  :value="role.id" 
                />
              </el-select>
            </el-form-item>
            <el-form-item label="状态">
              <el-select v-model="searchForm.status" placeholder="请选择状态" clearable>
                <el-option label="启用" value="active" />
                <el-option label="禁用" value="inactive" />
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
            <el-form-item label="更新时间">
              <el-date-picker
                v-model="searchForm.updateTime"
                type="daterange"
                range-separator="至"
                start-placeholder="开始日期"
                end-placeholder="结束日期"
                clearable
              />
            </el-form-item>
            <el-form-item label="部门">
              <el-select v-model="searchForm.department" placeholder="请选择部门" clearable>
                <el-option label="技术部" value="tech" />
                <el-option label="市场部" value="marketing" />
                <el-option label="人事部" value="hr" />
                <el-option label="财务部" value="finance" />
              </el-select>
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
          <el-button v-if="hasPerm('sys:user:delete')" size="small" type="danger" @click="handleBatchDelete">
            <el-icon><Delete /></el-icon>
            批量删除
          </el-button>
          <el-button size="small" type="warning" @click="handleBatchExport">
            <el-icon><Download /></el-icon>
            批量导出
          </el-button>
          <el-button v-if="hasPerm('sys:user:update')" size="small" @click="handleBatchDisable">
            <el-icon><Lock /></el-icon>
            批量禁用
          </el-button>
        </div>
        <el-table v-loading="tableLoading" :data="tableData" border style="width: 100%" @selection-change="handleSelectionChange">
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="用户名" />
        <el-table-column prop="nickname" label="昵称" />
        <el-table-column prop="email" label="邮箱" />
        <el-table-column prop="phone" label="电话" />
        <el-table-column label="角色">
          <template #default="scope">
            {{ getRoleNames(scope.row.roleIds) }}
          </template>
        </el-table-column>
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
        <el-table-column label="操作" width="280">
          <template #default="scope">
            <el-button v-if="hasPerm('sys:user:update')" size="small" :loading="editLoadingId === scope.row.id" :disabled="editLoadingId !== null" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button v-if="hasPerm('sys:user:update')" size="small" type="warning" @click="handleChangePassword(scope.row)">修改密码</el-button>
            <el-button v-if="hasPerm('sys:user:delete')" size="small" type="danger" @click="handleDelete(scope.row)">删除</el-button>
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
        <el-form-item label="用户名" prop="username">
          <el-input v-model="form.username" :disabled="!!form.id" />
        </el-form-item>
        <el-form-item label="密码" prop="password" v-if="!form.id">
          <el-input v-model="form.password" type="password" show-password />
          <PasswordPolicyHelp :help="passwordPolicy?.help" />
        </el-form-item>
        <el-form-item label="昵称" prop="nickname">
          <el-input v-model="form.nickname" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="form.email" />
        </el-form-item>
        <el-form-item label="电话" prop="phone">
          <el-input v-model="form.phone" />
        </el-form-item>
        <el-form-item label="角色" prop="roleIds">
          <el-select v-model="form.roleIds" placeholder="请选择角色" multiple>
            <el-option 
              v-for="role in roleList" 
              :key="role.id" 
              :label="role.name" 
              :value="role.id" 
            />
          </el-select>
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
    
    <!-- 修改密码对话框 -->
    <el-dialog
      v-model="passwordDialogVisible"
      title="修改密码"
      width="400px"
    >
      <el-form :model="passwordForm" :rules="passwordRules" ref="passwordFormRef" label-width="80px">
        <el-form-item label="用户名">
          <el-input v-model="passwordForm.username" disabled />
        </el-form-item>
        <el-form-item label="新密码" prop="newPassword">
          <el-input v-model="passwordForm.newPassword" type="password" show-password placeholder="请输入新密码" />
          <PasswordPolicyHelp :help="passwordPolicy?.help" />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirmPassword">
          <el-input v-model="passwordForm.confirmPassword" type="password" show-password placeholder="请确认新密码" />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="passwordDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handlePasswordSubmit">确定</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Download, Filter, Delete, Lock } from '@element-plus/icons-vue'
import { getUserList, createUser, updateUser, changeUserStatus, deleteUser, getUserDetail, changeUserPassword } from '@/modules/user/api/user'
import { getRoleList } from '@/modules/user/api/role'
import { hasPerm } from '@/platform/auth/permission'
import PasswordPolicyHelp from '@/platform/auth/components/PasswordPolicyHelp.vue'
import { newPasswordLengthRule, useAdminPasswordPolicy } from '@/platform/auth/composables/useAdminPasswordPolicy'
import { useResponsive } from '@/common/composables/useResponsive'

const { isMobile, dialogWidth, dialogWidthLg, dialogWidthXl, formLabelPosition, paginationLayout } = useResponsive()
import dayjs from 'dayjs'

const passwordPolicy = useAdminPasswordPolicy()

const searchForm = reactive({
  id: '',
  username: '',
  email: '',
  role: '',
  status: '',
  createTime: [],
  updateTime: [],
  department: ''
})

const isSearchExpanded = ref(false)
const selectedRows = ref([])
const tableLoading = ref(false)

const form = reactive({
  id: null,
  username: '',
  password: '',
  nickname: '',
  avatar: '',
  email: '',
  phone: '',
  status: 1,
  roleIds: []
})

const rules = computed(() => {
  const baseRules = {
    username: [
      { required: true, message: '请输入用户名', trigger: 'blur' }
    ],
    email: [
      { required: true, message: '请输入邮箱', trigger: 'blur' },
      { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
    ]
  }
  
  // 只有在新增时才验证密码
  if (!form.id) {
    baseRules.password = [
      { required: true, message: '请输入密码', trigger: 'blur' },
      newPasswordLengthRule(passwordPolicy.value)
    ]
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
const roleList = ref([])

// 密码修改相关
const passwordDialogVisible = ref(false)
const passwordFormRef = ref()
const passwordForm = reactive({
  id: null,
  username: '',
  newPassword: '',
  confirmPassword: ''
})

const passwordRules = computed(() => {
  return {
    newPassword: [
      { required: true, message: '请输入新密码', trigger: 'blur' },
      newPasswordLengthRule(passwordPolicy.value)
    ],
    confirmPassword: [
      { required: true, message: '请确认密码', trigger: 'blur' },
      {
        validator: (rule, value, callback) => {
          if (value !== passwordForm.newPassword) {
            callback(new Error('两次输入密码不一致'))
          } else {
            callback()
          }
        },
        trigger: 'blur'
      }
    ]
  }
})

const mockData = [
  {
    id: 1,
    username: 'admin',
    email: 'admin@example.com',
    role: '管理员',
    status: 'active',
    createTime: '2023-01-01 10:00:00'
  },
  {
    id: 2,
    username: 'user1',
    email: 'user1@example.com',
    role: '用户',
    status: 'active',
    createTime: '2023-01-02 10:00:00'
  },
  {
    id: 3,
    username: 'user2',
    email: 'user2@example.com',
    role: '用户',
    status: 'inactive',
    createTime: '2023-01-03 10:00:00'
  }
]

onMounted(() => {
  loadData()
  loadRoleList()
})

const loadData = async () => {
  tableLoading.value = true
  try {
    const params = {
      page: currentPage.value,
      pageSize: pageSize.value,
      username: searchForm.username,
      status: searchForm.status === 'active' ? 1 : searchForm.status === 'inactive' ? 0 : undefined
    }
    
    const response = await getUserList(params)
    // 处理新的数据结构 {user: {...}, roleIds: [...]}
    tableData.value = (response.list || []).map(item => ({
      ...item.user,
      roleIds: item.roleIds
    }))
    total.value = response.total || 0
  } catch (error) {
    console.error('获取用户列表失败:', error)
    ElMessage.error('获取用户列表失败')
  } finally {
    tableLoading.value = false
  }
}

const loadRoleList = async () => {
  try {
    const response = await getRoleList({ page: 1, pageSize: 100 })
    roleList.value = response.list || []
  } catch (error) {
    console.error('获取角色列表失败:', error)
    ElMessage.error('获取角色列表失败')
  }
}

const refreshList = async () => {
  await Promise.all([loadData(), loadRoleList()])
}

defineExpose({ refreshList })

const getRoleNames = (roleIds) => {
  if (!roleIds || !Array.isArray(roleIds)) return ''
  return roleIds.map(id => {
    const role = roleList.value.find(r => r.id === id)
    return role ? role.name : ''
  }).filter(name => name).join(', ')
}

const formatDateTime = (dateTime) => {
  if (!dateTime) return ''
  
  // 使用dayjs处理时间格式
  const date = dayjs(dateTime)
  return date.isValid() ? date.format('YYYY-MM-DD HH:mm:ss') : ''
}

const handleSearch = () => {
  // 重置分页到第一页
  currentPage.value = 1
  // 重新加载数据
  loadData()
  ElMessage.success('搜索完成')
}

const handleReset = () => {
  Object.assign(searchForm, {
    id: '',
    username: '',
    email: '',
    role: '',
    status: '',
    createTime: [],
    updateTime: [],
    department: ''
  })
  currentPage.value = 1
  loadData()
}

const handleAdd = () => {
  dialogTitle.value = '添加用户'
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
  if (selectedRows.value.length === 0) return
  
  ElMessageBox.confirm(
    `确定要删除选中的 ${selectedRows.value.length} 个用户吗？`,
    '批量删除',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }
  ).then(async () => {
    try {
      const deletePromises = selectedRows.value.map(user => deleteUser(user.id))
      await Promise.all(deletePromises)
      ElMessage.success(`成功删除 ${selectedRows.value.length} 个用户`)
      selectedRows.value = []
      loadData()
    } catch (error) {
      console.error('批量删除用户失败:', error)
      ElMessage.error('批量删除用户失败')
    }
  }).catch(() => {
    // 用户取消
  })
}

const handleBatchExport = () => {
  if (selectedRows.value.length === 0) return
  ElMessage.success(`批量导出 ${selectedRows.value.length} 个用户`)
}

const handleBatchDisable = async () => {
  const users = [...selectedRows.value]
  if (!users.length) return
  try {
    await ElMessageBox.confirm(`确定要禁用选中的 ${users.length} 个用户吗？`, '批量禁用', { type: 'warning' })
  } catch {
    return
  }
  const results = await Promise.allSettled(users.map(user => changeUserStatus({ id: user.id, status: 0 })))
  const succeeded = results.filter(result => result.status === 'fulfilled').length
  if (succeeded === users.length) {
    ElMessage.success(`成功禁用 ${succeeded} 个用户`)
  } else {
    ElMessage.warning(`已禁用 ${succeeded} 个用户，${users.length - succeeded} 个失败`)
  }
  selectedRows.value = []
  await loadData()
}

const handleEdit = async (row) => {
  if (editLoadingId.value !== null) return
  editLoadingId.value = row.id
  try {
    const response = await getUserDetail(row.id)
    const userData = response.user
    
    dialogTitle.value = '编辑用户'
    dialogVisible.value = true
    
    // 填充表单数据
    Object.assign(form, {
      id: userData.user.id,
      username: userData.user.username,
      password: '', // 编辑时不显示密码
      nickname: userData.user.nickname,
      avatar: userData.user.avatar,
      email: userData.user.email,
      phone: userData.user.phone,
      status: userData.user.status,
      roleIds: userData.roleIds || []
    })
  } catch (error) {
    console.error('获取用户详情失败:', error)
    ElMessage.error('获取用户详情失败')
  } finally {
    editLoadingId.value = null
  }
}

const handleDelete = (row) => {
  ElMessageBox.confirm(
    `确定要删除用户 "${row.username}" 吗？`,
    '警告',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }
  ).then(async () => {
    try {
      await deleteUser(row.id)
      ElMessage.success('删除成功')
      loadData()
    } catch (error) {
      console.error('删除用户失败:', error)
      ElMessage.error('删除用户失败')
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
          // 更新用户
          await updateUser({
            id: form.id,
            nickname: form.nickname,
            avatar: form.avatar,
            email: form.email,
            phone: form.phone,
            status: form.status,
            roleIds: form.roleIds
          })
          ElMessage.success('更新成功')
        } else {
          // 创建用户
          await createUser({
            username: form.username,
            password: form.password,
            nickname: form.nickname,
            avatar: form.avatar,
            email: form.email,
            phone: form.phone,
            status: form.status,
            roleIds: form.roleIds
          })
          ElMessage.success('添加成功')
        }
        
        dialogVisible.value = false
        loadData()
      } catch (error) {
        console.error('保存用户失败:', error)
        ElMessage.error('保存用户失败')
      }
    }
  })
}

const resetForm = () => {
  Object.assign(form, {
    id: null,
    username: '',
    password: '',
    nickname: '',
    avatar: '',
    email: '',
    phone: '',
    status: 1,
    roleIds: []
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

// 修改密码相关函数
const handleChangePassword = (row) => {
  passwordForm.id = row.id
  passwordForm.username = row.username
  passwordForm.newPassword = ''
  passwordForm.confirmPassword = ''
  passwordDialogVisible.value = true
}

const handlePasswordSubmit = () => {
  if (!passwordFormRef.value) return
  
  passwordFormRef.value.validate(async (valid) => {
    if (valid) {
      try {
        await changeUserPassword({
          id: passwordForm.id,
          newPassword: passwordForm.newPassword
        })
        ElMessage.success('密码修改成功')
        passwordDialogVisible.value = false
      } catch (error) {
        console.error('修改密码失败:', error)
        ElMessage.error('修改密码失败')
      }
    }
  })
}
</script>

<style lang="less" scoped>
.user-list {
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

    .selected-info {
      font-size: 14px;
      color: #606266;
      margin-right: 16px;
    }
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

      .el-input,
      .el-select,
      .el-date-editor {
        width: 100%;
      }

      .el-input__wrapper {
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

      .el-select-dropdown__item {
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
