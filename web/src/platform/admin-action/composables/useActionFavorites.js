import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { favoriteActions } from './actionCenter'

export function useActionFavorites(scope, pageKey, actions, limit, defaultFilter) {
  const saved = ref(null)
  const key = computed(() => {
    try {
      const id = JSON.parse(localStorage.getItem('userInfo'))?.id
      if (id == null || (scope !== 'global' && !pageKey.value)) return null
      return 'gfcraft:action-favorites:' + id + (scope === 'global' ? ':global' : ':' + scope + ':' + pageKey.value)
    } catch { return null }
  })

  watch(key, value => {
    saved.value = null
    if (!value) return
    try {
      const names = JSON.parse(localStorage.getItem(value))
      if (Array.isArray(names)) saved.value = names
    } catch { /* Storage unavailable, use defaults. */ }
  }, { immediate: true })

  const favorites = computed(() => favoriteActions(actions.value, saved.value, limit.value, defaultFilter))
  function toggle(item) {
    const names = favorites.value.map(a => a.name)
    const index = names.indexOf(item.name)
    if (index >= 0) names.splice(index, 1)
    else if (names.length < limit.value) names.push(item.name)
    else return ElMessage.warning('最多收藏 ' + limit.value + ' 个常用操作，请先取消其他收藏')
    saved.value = names
    if (key.value) {
      try { localStorage.setItem(key.value, JSON.stringify(names)) }
      catch { ElMessage.warning('无法保存收藏，本次页面有效') }
    }
  }

  return { favorites, saved, toggle }
}
