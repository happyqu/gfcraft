<template>
  <el-form label-position="left" @submit.prevent="submit(false)">
    <p>未绑定邮箱的账号，请联系管理员重置密码。</p>
    <el-form-item label="用户名">
      <el-input v-model.trim="form.username" :prefix-icon="User" autocomplete="username" placeholder="请输入用户名" />
    </el-form-item>
    <el-form-item label="邮箱">
      <el-input v-model.trim="form.email" :prefix-icon="Message" autocomplete="email" placeholder="请输入绑定邮箱" />
    </el-form-item>
    <el-form-item label="验证码">
      <el-input v-model.trim="form.emailCode" maxlength="6" inputmode="numeric" :prefix-icon="Key" autocomplete="one-time-code" placeholder="6 位验证码">
        <template #append>
          <el-button :disabled="busy || remaining > 0" @click="submit(true)">
            {{ remaining ? remaining + ' 秒' : '发送验证码' }}
          </el-button>
        </template>
      </el-input>
    </el-form-item>
    <el-form-item label="新密码">
      <el-input v-model="form.newPassword" placeholder="请输入新密码" type="password" :prefix-icon="Lock" autocomplete="new-password" show-password />
      <PasswordPolicyHelp :help="policy?.help" />
    </el-form-item>
    <el-form-item label="确认密码">
      <el-input v-model="confirmation" placeholder="请再次输入新密码" type="password" :prefix-icon="Lock" autocomplete="new-password" show-password />
    </el-form-item>
    <el-form-item label-width="0">
      <el-button type="primary" native-type="submit" :loading="busy">重置密码</el-button>
    </el-form-item>
    <el-button link type="primary" :disabled="busy" @click="emit('back')">返回登录</el-button>
  </el-form>
</template>

<script setup>
import { User, Lock, Key, Message } from '@element-plus/icons-vue'
import { onUnmounted, reactive, ref } from 'vue'
import { ElButton } from 'element-plus/es/components/button/index'
import { ElForm, ElFormItem } from 'element-plus/es/components/form/index'
import { ElInput } from 'element-plus/es/components/input/index'
import { ElMessage } from 'element-plus/es/components/message/index'
import { recoverPassword } from '../api/auth'
import { useAdminPasswordPolicy } from '../composables/useAdminPasswordPolicy'
import PasswordPolicyHelp from './PasswordPolicyHelp.vue'

const props = defineProps({ username: String })
const emit = defineEmits(['back'])
const policy = useAdminPasswordPolicy()
const form = reactive({ username: props.username, email: '', emailCode: '', newPassword: '' })
const confirmation = ref('')
const busy = ref(false)
const remaining = ref(0)
let timer
onUnmounted(() => clearInterval(timer))

async function submit(sendOnly) {
  if (busy.value) return
  const { username, email, emailCode, newPassword } = form
  if (!username || !email) return ElMessage.warning('请输入用户名和绑定邮箱')
  if (!sendOnly) {
    if (!/^[0-9]{6}$/.test(emailCode)) return ElMessage.warning('请输入六位邮箱验证码')
    if (!newPassword || newPassword !== confirmation.value) return ElMessage.warning('请填写新密码并确保两次输入一致')
  }
  busy.value = true
  try {
    const result = await recoverPassword(sendOnly ? { username, email } : { ...form })
    if (result.reset) {
      ElMessage.success('密码已重置，请使用新密码登录')
      emit('back')
      return
    }
    ElMessage.success('如用户名和邮箱匹配，请查收验证码，5 分钟内有效')
    remaining.value = 60
    timer = setInterval(() => {
      if (--remaining.value <= 0) clearInterval(timer)
    }, 1000)
  } catch (error) {
    ElMessage.error(error.message || '找回密码失败')
  } finally {
    busy.value = false
  }
}
</script>
