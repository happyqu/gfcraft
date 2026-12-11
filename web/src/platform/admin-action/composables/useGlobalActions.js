import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getGlobalActionSchema, runGlobalAction } from '@/platform/admin-action/api/globalAction'
import { useAdminActionForm } from '@/platform/admin-action/composables/useAdminActionForm'
import { useResponsive } from '@/common/composables/useResponsive'
import { useAdminActionResult } from '@/platform/adminx/composables/useAdminActionResult'

export function useGlobalActions({ refreshPage = () => {} } = {}) {
  const router = useRouter()
  const { isMobile, dialogWidth } = useResponsive()
  const actions = ref([])
  const loadingAction = ref('')
  const actionSubmitting = ref(false)
  const actionForm = useAdminActionForm()
  const {
    visible: actionResultVisible,
    dialog: actionResultDialog,
    show: showActionResultDialog,
    reset: resetActionResultDialog,
    handleClosed: handleActionResultClosed
  } = useAdminActionResult(refreshPage)

  const visibleGlobalActions = computed(() => {
    return actions.value.filter(action => {
      return isVisibleByConditions(action.visibleWhen || [], {})
    })
  })

  const loadGlobalActions = async () => {
    try {
      const response = await getGlobalActionSchema()
      actions.value = response.actions || []
    } catch (error) {
      console.error('加载全局操作失败:', error)
      actions.value = []
    }
  }

  const handleGlobalAction = async (action) => {
    if (action.link?.path) {
      await handleGlobalActionLink(action)
      return
    }

    if (action.form?.fields?.length) {
      actionForm.openActionForm(action)
      return
    }

    await submitGlobalAction(action, {})
  }

  const handleGlobalActionLink = async (action) => {
    try {
      if (action.confirm) {
        await confirmAction(action)
      }
      if (isExternalLinkAction(action)) {
        window.open(action.link.path, '_blank', 'noopener,noreferrer')
        return
      }
      await router.push({
        path: action.link.path,
        query: action.link.query || {}
      })
    } catch (error) {
      if (error !== 'cancel') {
        console.error('打开全局操作链接失败:', error)
      }
    }
  }

  const handleGlobalActionSubmit = async () => {
    const action = actionForm.currentAction.value
    if (!action || !actionForm.actionFormVisible.value) {
      return
    }
    try {
      await actionForm.actionFormRef.value?.validate()
    } catch {
      return
    }
    if (!actionForm.actionFormVisible.value || actionForm.currentAction.value !== action) return
    await submitGlobalAction(action, {
      payload: actionForm.buildActionPayload()
    })
  }

  const submitGlobalAction = async (action, data) => {
    loadingAction.value = action.name
    actionSubmitting.value = true
    try {
      if (action.confirm) {
        await confirmAction(action)
      }
      const response = await runGlobalAction(action.name, {
        scope: action.scope || 'global',
        ...data
      })
      const redirect = response?.redirect || response?.Redirect
      actionForm.actionFormVisible.value = false
      if (redirect) {
        await router.push(redirect)
        return
      }
      if (showActionResultDialog(response)) {
        return
      }
      const message = response?.message || response?.Message
      if (message) {
        ElMessage.success(message)
      }
      if (response?.refreshGrid || response?.RefreshGrid) {
        refreshPage()
      }
    } catch (error) {
      if (error !== 'cancel') {
        console.error('全局操作失败:', error)
      }
    } finally {
      loadingAction.value = ''
      actionSubmitting.value = false
    }
  }

  const confirmAction = (action) => {
    return ElMessageBox.confirm(action.confirm, '提示', {
      type: 'warning',
      confirmButtonText: '确认',
      cancelButtonText: '取消'
    })
  }

  const isGlobalActionLoading = (action) => loadingAction.value === action.name
  const isExternalLinkAction = (action) => /^https?:\/\//i.test(action?.link?.path || '')

  onMounted(loadGlobalActions)
  watch(
    () => router.currentRoute.value.fullPath,
    () => resetActionResultDialog()
  )

  return {
    isMobile,
    dialogWidth,
    actionResultVisible,
    actionResultDialog,
    visibleGlobalActions,
    actionSubmitting,
    actionForm,
    handleActionResultClosed,
    loadGlobalActions,
    handleGlobalAction,
    handleGlobalActionSubmit,
    isGlobalActionLoading
  }
}

function isVisibleByConditions(conditions, row) {
  return conditions.every(condition => compareCondition(row[condition.field], condition.operator, condition.value))
}

function compareCondition(actual, operator, expected) {
  switch (operator) {
    case '=':
    case '==':
    case 'eq':
      return String(actual) === String(expected)
    case '!=':
    case '<>':
    case 'ne':
      return String(actual) !== String(expected)
    default:
      return true
  }
}
