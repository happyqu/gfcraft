<template>
  <div class="profile">
    <el-row justify="center">
      <el-col :xs="24" :sm="20" :md="14" :lg="10">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>修改密码</span>
            </div>
          </template>
          
          <el-form :model="passwordForm" :rules="passwordRules" ref="passwordFormRef" :label-width="isMobile ? 'auto' : '120px'" :label-position="formLabelPosition">
            <el-form-item label="新密码" prop="newPassword">
              <el-input 
                v-model="passwordForm.newPassword" 
                type="password" 
                placeholder="请输入新密码"
                show-password
                clearable
              />
              <PasswordPolicyHelp :help="passwordPolicy?.help" />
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
            
            <el-form-item>
              <el-button type="primary" @click="handlePasswordChange" :loading="passwordLoading" size="large">
                修改密码
              </el-button>
              <el-button @click="resetPasswordForm" size="large">重置</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, reactive, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { changeCurrentUserPassword } from '@/modules/user/api/user'
import { useResponsive } from '@/common/composables/useResponsive'
import PasswordPolicyHelp from '@/platform/auth/components/PasswordPolicyHelp.vue'
import { newPasswordLengthRule, useAdminPasswordPolicy } from '@/platform/auth/composables/useAdminPasswordPolicy'

const { isMobile, formLabelPosition } = useResponsive()
const passwordPolicy = useAdminPasswordPolicy()

const passwordFormRef = ref()
const passwordLoading = ref(false)

const passwordForm = reactive({
  newPassword: '',
  confirmPassword: ''
})

const passwordRules = computed(() => ({
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    newPasswordLengthRule(passwordPolicy.value)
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
}))



const handlePasswordChange = async () => {
  if (!passwordFormRef.value) return
  
  await passwordFormRef.value.validate(async (valid) => {
    if (valid) {
      passwordLoading.value = true
      
      try {
        await changeCurrentUserPassword({
          newPassword: passwordForm.newPassword
        })
        
        ElMessage.success('密码修改成功')
        Object.assign(passwordForm, {
          newPassword: '',
          confirmPassword: ''
        })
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
</script>

<style lang="less" scoped>
.profile {
  padding: 20px;
  width: 100%;
  
  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 16px;
    font-weight: 600;
  }
  
  :deep(.el-card) {
    border-radius: 8px;
    box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  }
  
  :deep(.el-card__header) {
    padding: 20px;
    border-bottom: 1px solid #f0f0f0;
  }
  
  :deep(.el-card__body) {
    padding: 30px;
  }
  
  :deep(.el-form-item) {
    margin-bottom: 24px;
  }
  
  :deep(.el-input__wrapper) {
    height: 44px;
  }
  
  :deep(.el-button) {
    height: 44px;
    padding: 0 20px;
    font-size: 14px;
  }
}
</style>
