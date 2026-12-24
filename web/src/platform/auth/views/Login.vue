<template>
  <div class="login-container">
    <el-card class="login-card">
      <template #header>
        <h2 class="login-title">系统登录</h2>
      </template>
      
      <el-form :model="loginForm" :rules="rules" ref="loginFormRef" label-width="80px">
        <el-form-item label="用户名" prop="username">
          <el-input 
            v-model="loginForm.username" 
            placeholder="请输入用户名"
            :prefix-icon="User"
          />
        </el-form-item>
        
        <el-form-item label="密码" prop="password">
          <el-input 
            v-model="loginForm.password" 
            type="password" 
            placeholder="请输入密码"
            :prefix-icon="Lock"
            show-password
          />
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="handleLogin" :loading="loading" style="width: 100%">
            登录
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElButton } from 'element-plus/es/components/button/index'
import { ElCard } from 'element-plus/es/components/card/index'
import { ElForm, ElFormItem } from 'element-plus/es/components/form/index'
import { ElInput } from 'element-plus/es/components/input/index'
import { ElMessage } from 'element-plus/es/components/message/index'
import { Lock, User } from '@element-plus/icons-vue'
import { login } from '@/platform/auth/api/auth'

const router = useRouter()
const loginFormRef = ref()
const loading = ref(false)

const loginForm = reactive({
  username: '',
  password: ''
})

const rules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
  ]
}

const handleLogin = async () => {
  if (!loginFormRef.value || loading.value) return
  loading.value = true
  try {
    const valid = await loginFormRef.value.validate().catch(() => false)
    if (!valid) return
    const response = await login({
      username: loginForm.username,
      password: loginForm.password
    })
    localStorage.setItem('token', response.token)
    localStorage.setItem('userInfo', JSON.stringify(response.userInfo))
    ElMessage.success('登录成功')
    router.push('/dashboard')
  } catch (error) {
    console.error('登录失败:', error)
    ElMessage.error(error.message || '登录失败')
  } finally {
    loading.value = false
  }
}
</script>

<style lang="less" scoped>
.login-container {
  --login-card-max-width: 400px;
  --login-card-radius: 8px;

  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100vh;
  min-height: 100dvh;
  width: 100%;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: env(safe-area-inset-top) env(safe-area-inset-right) env(safe-area-inset-bottom) env(safe-area-inset-left);
}

.login-card {
  width: var(--login-card-max-width);
  max-width: calc(100vw - 32px);
  border-radius: var(--login-card-radius);
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  box-sizing: border-box;
  overflow: hidden;

  @media screen and (max-width: 480px) {
    max-width: calc(100vw - 24px);
    border-radius: 12px;
    margin: 16px 0;
  }

  @media screen and (max-width: 360px) {
    max-width: calc(100vw - 16px);
    margin: 12px 0;
  }
}

.login-title {
  text-align: center;
  margin: 0;
  color: #303133;
  font-size: 24px;
  font-weight: 600;

  @media screen and (max-width: 480px) {
    font-size: 20px;
  }
}

:deep(.el-form) {
  @media screen and (max-width: 480px) {
    .el-form-item {
      margin-bottom: 22px;
    }

    .el-form-item__label {
      float: none;
      display: block;
      text-align: left;
      padding-bottom: 8px;
      line-height: 1.4;
    }

    .el-form-item__content {
      margin-left: 0 !important;
    }

    .el-input__wrapper {
      min-height: 44px;
    }

    .el-input__inner {
      font-size: 16px; // Prevents iOS zoom on focus
    }
  }
}

:deep(.el-button) {
  @media screen and (max-width: 480px) {
    min-height: 48px;
    font-size: 16px;
  }
}

:deep(.el-card__header) {
  @media screen and (max-width: 480px) {
    padding: 16px;
  }
}

:deep(.el-card__body) {
  @media screen and (max-width: 480px) {
    padding: 16px;
  }
}
</style>
