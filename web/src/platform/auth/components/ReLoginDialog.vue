<template>
  <el-dialog
    v-model="visible"
    title="登录已过期"
    width="420px"
    :close-on-click-modal="false"
    :close-on-press-escape="false"
    :show-close="false"
    class="relogin-dialog"
  >
    <p class="relogin-tip">{{ tip }}</p>

    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="72px"
      @keyup.enter="handleLogin"
    >
      <el-form-item label="用户名" prop="username">
        <el-input
          v-model="form.username"
          autocomplete="username"
          placeholder="请输入用户名"
          :prefix-icon="User"
        />
      </el-form-item>

      <el-form-item label="密码" prop="password">
        <el-input
          v-model="form.password"
          type="password"
          autocomplete="current-password"
          placeholder="请输入密码"
          :prefix-icon="Lock"
          show-password
        />
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button :disabled="loading" @click="goLoginPage">返回登录页</el-button>
      <el-button type="primary" :loading="loading" @click="handleLogin">
        重新登录
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElButton } from 'element-plus/es/components/button/index'
import { ElDialog } from 'element-plus/es/components/dialog/index'
import { ElForm, ElFormItem } from 'element-plus/es/components/form/index'
import { ElInput } from 'element-plus/es/components/input/index'
import { ElMessage } from 'element-plus/es/components/message/index'
import { Lock, User } from '@element-plus/icons-vue'
import { login } from '@/platform/auth/api/auth'
import { useTabsStore } from '@/platform/navigation/stores/tabs'

const router = useRouter()
const route = useRoute()
const tabsStore = useTabsStore()
const formRef = ref()
const visible = ref(false)
const loading = ref(false)
const tip = ref('当前登录状态已失效，请重新登录后继续操作。')

const form = reactive({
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

function readStoredUsername() {
  try {
    const userInfo = JSON.parse(localStorage.getItem('userInfo') || '{}')
    return userInfo.username || ''
  } catch (error) {
    return ''
  }
}

function openDialog(event) {
  if (route.path === '/login' || visible.value) return
  tip.value = event?.detail?.message || '当前登录状态已失效，请重新登录后继续操作。'
  form.username = form.username || readStoredUsername()
  form.password = ''
  visible.value = true
}

async function handleLogin() {
  if (!visible.value || !formRef.value || loading.value) return
  loading.value = true
  try {
    const valid = await formRef.value.validate().catch(() => false)
    if (!valid) return
    const response = await login({
      username: form.username,
      password: form.password
    })

    localStorage.setItem('token', response.token)
    localStorage.setItem('userInfo', JSON.stringify(response.userInfo))
    ElMessage.success('登录成功')
    visible.value = false
    form.password = ''

    if (route.path === '/login') {
      router.push('/dashboard')
    } else {
      tabsStore.refreshPage(route.path)
    }
  } catch (error) {
    console.error('重新登录失败:', error)
    ElMessage.error(error.message || '重新登录失败')
  } finally {
    loading.value = false
  }
}

function goLoginPage() {
  if (loading.value) return
  visible.value = false
  form.password = ''
  localStorage.removeItem('token')
  localStorage.removeItem('userInfo')
  router.push('/login')
}

onMounted(() => {
  window.addEventListener('auth:expired', openDialog)
})

onBeforeUnmount(() => {
  window.removeEventListener('auth:expired', openDialog)
})
</script>

<style lang="less" scoped>
.relogin-tip {
  margin: 0 0 18px;
  color: #606266;
  line-height: 1.6;
}

:deep(.el-dialog) {
  max-width: calc(100vw - 32px);
  border-radius: 8px;
}

:deep(.el-dialog__footer) {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

@media screen and (max-width: 480px) {
  :deep(.el-form-item__label) {
    float: none;
    display: block;
    width: auto !important;
    text-align: left;
    padding-bottom: 8px;
    line-height: 1.4;
  }

  :deep(.el-form-item__content) {
    margin-left: 0 !important;
  }

  :deep(.el-input__wrapper) {
    min-height: 44px;
  }

  :deep(.el-dialog__footer) {
    flex-direction: column-reverse;
  }

  :deep(.el-dialog__footer .el-button) {
    width: 100%;
    margin-left: 0;
  }
}
</style>
