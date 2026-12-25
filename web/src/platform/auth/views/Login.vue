<template>
  <div class="login-container">
    <section class="login-card" aria-labelledby="login-title">
      <header>
        <svg viewBox="0 0 64 64" width="42" height="42" aria-hidden="true">
          <path d="M47 20H26a10 10 0 0 0-10 10v4a10 10 0 0 0 10 10h13V32H28"
            fill="none" stroke="white" stroke-width="6" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
        <h1 id="login-title">{{ recovering ? '找回密码' : '系统登录' }}</h1>
      </header>

      <RecoverPassword v-if="recovering" :username="loginForm.username" @back="recovering = false" />
      <el-form v-else :model="loginForm" :rules="rules" ref="loginFormRef" label-position="left" hide-required-asterisk
        @submit.prevent="handleLogin()">
        <el-form-item label="用户名" prop="username">
          <el-input
            v-model="loginForm.username" :readonly="loading"
            placeholder="请输入用户名"
            :prefix-icon="User" autocomplete="username"
          />
        </el-form-item>

        <el-form-item label="密码" prop="password">
          <el-input
            v-model="loginForm.password"
            type="password"
            :prefix-icon="Lock" autocomplete="current-password"
            placeholder="请输入密码"
            show-password
          />
        </el-form-item>

        <RequiredPasswordChange v-if="changeRequired" ref="changeForm" />
        <el-form-item v-if="mfaRequired" label="验证码">
          <el-input v-model="emailCode" maxlength="6" inputmode="numeric" :prefix-icon="Key" autocomplete="one-time-code" placeholder="6 位邮箱验证码">
            <template #append>
              <el-button :disabled="loading || remaining > 0" @click="resendCode">
                {{ remaining ? remaining + ' 秒后重发' : '重新发送' }}
              </el-button>
            </template>
          </el-input>
          <small role="status" style="overflow-wrap: anywhere; line-height: 1.6; margin-top: 6px; color: #596781">
            验证码已发送至 {{ maskedEmail }}，5 分钟内有效
          </small>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" native-type="submit" :loading="loading">
            {{ changeRequired ? '修改密码并登录' : '登录' }}
          </el-button>
        </el-form-item>
        <el-button v-if="forgotPasswordEnabled" link type="primary" :disabled="loading" @click="startRecovery">忘记密码？</el-button>
      </el-form>
    </section>
  </div>
</template>

<script setup>
import { User, Lock, Key } from '@element-plus/icons-vue'
import { getAdminConfig, getCachedAdminConfig } from '@/platform/config/api/config'
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElButton } from 'element-plus/es/components/button/index'
import { ElForm, ElFormItem } from 'element-plus/es/components/form/index'
import { ElInput } from 'element-plus/es/components/input/index'
import { ElMessage } from 'element-plus/es/components/message/index'
import { useLoginCode } from '../useLoginCode'
import RequiredPasswordChange from '../components/RequiredPasswordChange.vue'
import { login } from '@/platform/auth/api/auth'

import RecoverPassword from '../components/RecoverPassword.vue'

const forgotPasswordEnabled = ref(getCachedAdminConfig().forgotPasswordEnabled === true)
onMounted(async () => {
  const config = await getAdminConfig().catch(getCachedAdminConfig)
  forgotPasswordEnabled.value = config.forgotPasswordEnabled === true
})
const recovering = ref(false)

function startRecovery() {
  if (!forgotPasswordEnabled.value) return
  changeRequired.value = false
  resetCode()
  loginForm.password = ''
  recovering.value = true
}

const router = useRouter()
const loginFormRef = ref()
const loading = ref(false)
const changeRequired = ref(false)
const changeForm = ref()

function resendCode() {
  if (loading.value || remaining.value) return
  return handleLogin(true)
}

const loginForm = reactive({
  username: '',
  password: ''
})

const { mfaRequired, emailCode, maskedEmail, remaining, resetCode, codeSent } =
  useLoginCode(() => loginForm.username)

const rules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
  ]
}

const handleLogin = async (resend = false) => {
  if (!loginFormRef.value || loading.value) return
  loading.value = true
  try {
    const valid = await loginFormRef.value.validate().catch(() => false)
    if (!valid) return
    if (mfaRequired.value && !resend && !/^[0-9]{6}$/.test(emailCode.value)) {
      return ElMessage.warning('请输入 6 位邮箱验证码')
    }
    const newPassword = changeRequired.value && resend !== true
      ? changeForm.value.readPassword(loginForm.password)
      : undefined
    const response = await login({
      ...(newPassword && { newPassword }),
      username: loginForm.username,
      password: loginForm.password,
      ...(!resend && emailCode.value && { emailCode: emailCode.value })
    })
    changeRequired.value = !!response.passwordChangeRequired
    if (response.mfaRequired) {
      if (resend || !emailCode.value) codeSent(response.maskedEmail)
      return
    }
    if (changeRequired.value) {
      ElMessage.info('请先修改密码再登录')
      return
    }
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

<style scoped>
.login-container {
  box-sizing: border-box;
  display: grid;
  place-items: center;
  min-height: 100vh;
  min-height: 100dvh;
  padding: max(24px, env(safe-area-inset-top)) max(16px, env(safe-area-inset-right))
    max(24px, env(safe-area-inset-bottom)) max(16px, env(safe-area-inset-left));
  background:
    radial-gradient(ellipse at 5% 0%, #d5e6ff, transparent 60%),
    radial-gradient(ellipse at 100% 95%, #e3dfff, transparent 58%),
    #f5f8ff;
}

.login-card {
  --el-color-primary: #345de0;
  --el-border-radius-base: 10px;
  box-sizing: border-box;
  width: 100%;
  max-width: 448px;
  min-width: 0;
  padding: 40px clamp(20px, 7vw, 44px) 32px;
  background: white;
  border-radius: 22px;
  box-shadow: 0 20px 64px #263e831a, 0 2px 8px #263e8308;
  text-align: center;
}

header {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 14px;
  margin-bottom: 36px;
}

svg {
  display: block;
  border-radius: 10px;
  background: linear-gradient(135deg, #478aff, #4149da);
  box-shadow: 0 6px 14px #345de038;
}

h1 {
  margin: 0;
  color: #172441;
  font-size: 27px;
  font-weight: 600;
  line-height: 1.4;
}

.login-card :deep(.el-form-item) {
  margin-bottom: 24px;
  text-align: left;
}

.login-card :deep(.el-form-item__label) {
  /* 保留字段与输入框的关联，供读屏软件使用。 */
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}

.login-card :deep(.el-input__prefix) {
  color: #7385a3;
  font-size: 18px;
}

.login-card :deep(.el-input__inner) {
  font-size: 16px;
  --el-input-placeholder-color: #8491a8;
}

.login-card :deep(.el-input__wrapper) {
  min-height: 46px;
  padding: 0 14px;
}

.login-card :deep(.el-input__wrapper.is-focus) {
  box-shadow: inset 0 0 0 1px var(--el-color-primary), 0 0 0 3px #345de014;
}

.login-card :deep(.el-input-group__append) {
  color: var(--el-color-primary);
  background: #f4f7ff;
  padding-inline: 12px;
}

.login-card :deep(.el-form-item__content > .el-button) {
  flex: 1;
  height: 48px;
  font-size: 16px;
}

.login-card :deep(.el-button[type="submit"]) {
  margin-top: 4px;
  font-weight: 600;
  border: none;
  background: linear-gradient(110deg, #2869e9, #494bd9);
  box-shadow: 0 6px 16px #345de030;
}

.login-card :deep(.el-button[type="submit"]:hover) {
  filter: brightness(1.07);
}

.login-card :deep(.el-input-group__append .el-button) {
  margin-inline: -12px;
  padding-inline: 12px;
}

@media (max-width: 380px), (max-height: 650px) {
  .login-card {
    padding: 28px 18px 22px;
  }

  header {
    margin-bottom: 26px;
  }

  .login-card :deep(.el-form-item) {
    margin-bottom: 20px;
  }
}
</style>
