<template>
  <el-form-item label="新密码">
    <el-input v-model="password" type="password" autocomplete="new-password" show-password placeholder="请设置与当前密码不同的新密码" />
    <PasswordPolicyHelp :help="policy?.help" />
  </el-form-item>
  <el-form-item label="确认密码">
    <el-input v-model="confirmation" type="password" autocomplete="new-password" show-password placeholder="再次输入新密码" />
  </el-form-item>
</template>

<script setup>
import { ref } from 'vue'
import { ElFormItem } from 'element-plus/es/components/form/index'
import { ElInput } from 'element-plus/es/components/input/index'
import PasswordPolicyHelp from './PasswordPolicyHelp.vue'
import { useAdminPasswordPolicy } from '../composables/useAdminPasswordPolicy'

const policy = useAdminPasswordPolicy()
const password = ref('')
const confirmation = ref('')

function readPassword(current) {
  if (!password.value) throw new Error('请设置新密码')
  if (current === password.value) throw new Error('新密码不能与原密码相同')
  if (password.value !== confirmation.value) throw new Error('两次输入的新密码不一致')
  return password.value
}

defineExpose({ readPassword })
</script>
