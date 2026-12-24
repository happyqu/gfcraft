<template>
  <template v-if="actions.length">
    <slot v-for="action in shown" :key="action.name" :action="action" />
    <el-button v-if="collapsed" :text="global" :type="global ? 'default' : 'primary'"
      :title="title" :aria-label="title" @click="open = true">
      <el-icon v-if="global"><Grid /></el-icon>
      <template v-else>全部操作 ···</template>
    </el-button>
    <ActionCenterDialog v-model="open" :actions="actions" :title="title" :favorites="favorites"
      :limit="limit" :mobile="mobile" :loading="loading" @toggle="toggle" @execute="$emit('execute', $event)" />
  </template>
</template>

<script setup>
import { computed, ref, toRef, watch } from 'vue'
import { Grid } from '@element-plus/icons-vue'
import ActionCenterDialog from './ActionCenterDialog.vue'
import { useActionFavorites } from '../composables/useActionFavorites'

const props = defineProps({
  actions: { type: Array, required: true },
  pageKey: String,
  toolbarWidth: Number,
  global: Boolean,
  mobile: Boolean,
  loading: { type: Function, required: true }
})
defineEmits(['execute'])
const open = ref(false)
const title = computed(() => props.global ? '全局操作' : '全部操作')
const limit = computed(() => props.global ? 3 : 5)
const { favorites, saved, toggle } = useActionFavorites(
  props.global ? 'global' : 'page', toRef(props, 'pageKey'), toRef(props, 'actions'), limit
)
watch(() => props.pageKey, () => { open.value = false })

// Reserve space for search, built-in buttons and the action dialog trigger.
const capacity = computed(() => {
  if (props.mobile) return 0
  if (props.global || !props.toolbarWidth) return limit.value
  const pinnedCount = props.actions.filter(a => a.pinned).length
  return Math.max(0, Math.min(limit.value, Math.floor((props.toolbarWidth - 540) / 120) - pinnedCount))
})
// Global buttons are 32px icons; allow for gaps, built-in controls, tabs and menu.
const globalCapacity = computed(() => props.toolbarWidth == null ? Infinity :
  Math.max(0, Math.floor((props.toolbarWidth - 440) / 48)))
const mobileGlobal = computed(() => props.global && props.mobile)
const collapsed = computed(() => mobileGlobal.value || (props.global && props.actions.length > globalCapacity.value) || (props.actions.some(a => !a.pinned) && (
  props.mobile || saved.value !== null || props.actions.some(a => a.group?.trim()) ||
  props.actions.filter(a => !a.pinned).length > capacity.value
)))
const shown = computed(() => {
  if (mobileGlobal.value) return []
  if (!collapsed.value) return props.actions
  const pinned = props.actions.filter(a => a.pinned)
  if (props.global) {
    const visiblePinned = pinned.slice(0, globalCapacity.value)
    const remaining = Math.max(0, globalCapacity.value - visiblePinned.length)
    return [...visiblePinned, ...favorites.value.slice(0, Math.min(capacity.value, remaining))]
  }
  return [...pinned, ...favorites.value.slice(0, capacity.value)]
})
</script>
