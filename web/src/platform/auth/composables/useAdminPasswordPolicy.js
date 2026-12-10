import { onMounted, ref } from 'vue'
import { getAdminConfig, getCachedAdminConfig } from '@/platform/config/api/config'

export function useAdminPasswordPolicy() {
  const passwordPolicy = ref(getCachedAdminConfig().passwordPolicy)
  onMounted(async () => {
    const config = await getAdminConfig().catch(getCachedAdminConfig)
    passwordPolicy.value = config.passwordPolicy
  })
  return passwordPolicy
}

export function newPasswordLengthRule(policy = {}) {
  const { minLength = 6, maxLength = 100 } = policy
  return { min: minLength, max: maxLength, message: `密码长度必须为 ${minLength}–${maxLength} 位`, trigger: 'blur' }
}
