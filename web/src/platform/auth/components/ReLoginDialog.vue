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
      @keyup.enter="handleLogin()"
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
      <RequiredPasswordChange v-if="changeRequired" ref="changeForm" />
      <el-form-item v-if="mfaRequired" label="验证码">
        <el-input v-model="emailCode" maxlength="6" inputmode="numeric" autocomplete="one-time-code" placeholder="6 位邮箱验证码">
          <template #append>
            <el-button :disabled="loading" @click="resendCode">重新发送</el-button>
          </template>
        </el-input>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button :disabled="loading" @click="goLoginPage">返回登录页</el-button>
      <el-button type="primary" :loading="loading" @click="handleLogin()">
        {{ changeRequired ? '修改密码并登录' : '重新登录' }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElButton } from 'element-plus/es/components/button/index'
import { ElDialog } from 'element-plus/es/components/dialog/index'
import { ElForm, ElFormItem } from 'element-plus/es/components/form/index'
import { ElInput } from 'element-plus/es/components/input/index'
import { ElMessage } from 'element-plus/es/components/message/index'
import { Lock, User } from '@element-plus/icons-vue'
import RequiredPasswordChange from '../components/RequiredPasswordChange.vue'
import { login } from '@/platform/auth/api/auth'
import { useTabsStore } from '@/platform/navigation/stores/tabs'

const router = useRouter()
const route = useRoute()
const tabsStore = useTabsStore()
defineProps({ tip: { type: String, required: true } })
const formRef = ref()
const visible = defineModel({ type: Boolean, required: true })
const loading = ref(false)
const changeRequired = ref(false)
const changeForm = ref()
const mfaRequired = ref(false)
const emailCode = ref('')

function resendCode() {
  emailCode.value = ''
  handleLogin(true)
}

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

watch(visible, opened => {
  if (!opened) return
  changeRequired.value = false
  mfaRequired.value = false
  emailCode.value = ''
  form.username = form.username || readStoredUsername()
  form.password = ''
}, { immediate: true })

async function handleLogin(resend = false) {
  if (!visible.value || !formRef.value || loading.value) return
  loading.value = true
  try {
    const valid = await formRef.value.validate().catch(() => false)
    if (!valid) return
    const newPassword = changeRequired.value && resend !== true
      ? changeForm.value.readPassword(form.password)
      : undefined
    const response = await login({
      ...(newPassword && { newPassword }),
      username: form.username,
      password: form.password,
      ...(emailCode.value && { emailCode: emailCode.value })
    })
    changeRequired.value = !!response.passwordChangeRequired
    if (response.mfaRequired) {
      mfaRequired.value = true
      emailCode.value = ''
      ElMessage.success('验证码已发送至绑定邮箱，5 分钟内有效，1 分钟后可重新发送')
      return
    }

    if (changeRequired.value) {
      ElMessage.info('请先修改密码再登录')
      return
    }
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
