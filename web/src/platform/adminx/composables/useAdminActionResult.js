import { ref } from 'vue'

export function useAdminActionResult(loadList) {
  const visible = ref(false)
  const dialog = ref(null)

  const show = (response) => {
    if (!response?.dialog) {
      return false
    }
    dialog.value = response.dialog
    visible.value = true
    return true
  }

  const reset = () => {
    visible.value = false
    dialog.value = null
  }

  const handleClosed = (closedDialog) => {
    // 资源切换或新的动作会先清空 dialog，旧弹窗的关闭事件不能触发刷新。
    if (closedDialog !== dialog.value) {
      return
    }
    const shouldRefresh = dialog.value?.refreshOnClose === true
    dialog.value = null
    if (shouldRefresh) {
      loadList?.()
    }
  }

  return {
    dialog,
    handleClosed,
    reset,
    show,
    visible
  }
}
