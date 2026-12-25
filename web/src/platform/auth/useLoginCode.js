import { onScopeDispose, ref, watch } from 'vue'

export function useLoginCode(username) {
  const mfaRequired = ref(false)
  const emailCode = ref('')
  const maskedEmail = ref('')
  const remaining = ref(0)
  // 只缓存当前登录流程的发送记录，验证码本身不跨账号保留。
  const sentCodes = new Map()
  let timer

  function restoreCode() {
    clearInterval(timer)
    emailCode.value = ''
    const now = Date.now()
    for (const [name, record] of sentCodes) {
      if (now - record.sentAt >= 300000) sentCodes.delete(name)
    }
    const record = sentCodes.get(username())
    mfaRequired.value = !!record
    maskedEmail.value = record?.address || ''
    remaining.value = 0
    if (!record) return

    const deadline = record.sentAt + 60000
    function updateRemaining() {
      remaining.value = Math.max(0, Math.ceil((deadline - Date.now()) / 1000))
      if (!remaining.value) clearInterval(timer)
    }
    updateRemaining()
    if (remaining.value) timer = setInterval(updateRemaining, 1000)
  }

  function resetCode() {
    sentCodes.clear()
    restoreCode()
  }

  function codeSent(address) {
    sentCodes.set(username(), { address: address || '绑定邮箱', sentAt: Date.now() })
    restoreCode()
  }

  watch(username, restoreCode)
  onScopeDispose(() => clearInterval(timer))
  return { mfaRequired, emailCode, maskedEmail, remaining, resetCode, codeSent }
}
