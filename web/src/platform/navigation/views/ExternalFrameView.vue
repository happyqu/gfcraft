<template>
  <div class="external-frame-page">
    <iframe
      v-if="frameUrl"
      ref="iframe"
      :key="frameKey"
      class="external-frame"
      :src="frameUrl"
      referrerpolicy="no-referrer-when-downgrade"
    />
    <el-alert
      v-else
      title="外链地址不存在"
      type="warning"
      show-icon
      :closable="false"
    />
  </div>
</template>

<script setup>
import { computed, onActivated, onBeforeUnmount, onDeactivated, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTabsStore } from '@/platform/navigation/stores/tabs'

defineOptions({
  name: 'ExternalFrameView'
})

const route = useRoute()
const router = useRouter()
const tabsStore = useTabsStore()
const frameKey = ref(Date.now())
const iframe = ref(null)

const frameUrl = computed(() => route.meta?.externalUrl || route.query.url || '')

const closeCurrentTab = async () => {
  const currentTab = tabsStore.visitedTabs.find(tab => tab.path === route.path)
  if (currentTab && !currentTab.affix) {
    tabsStore.delVisitedTab(currentTab)
  }
  const latestTab = tabsStore.visitedTabs.slice(-1)[0]
  await router.push(latestTab?.path || '/dashboard')
}

const refreshCurrentTab = () => {
  frameKey.value = Date.now()
  tabsStore.refreshPage(route.path)
}

const handleFrameMessage = async (event) => {
  if (!isTrustedFrameMessage(event)) {
    return
  }
  const payload = normalizeFrameMessage(event.data)
  if (!payload) {
    return
  }

  switch (payload.action) {
    case 'close':
    case 'closeAndRefreshList':
    case 'closeAndRefreshTab':
      await closeCurrentTab()
      break
    case 'refreshList':
    case 'refreshTab':
      refreshCurrentTab()
      break
    default:
      return
  }

  sendFrameAck(event, payload.action)
}

const isTrustedFrameMessage = (event) => {
  const frameWindow = iframe.value?.contentWindow
  if (!frameUrl.value || !frameWindow || event.source !== frameWindow) {
    return false
  }
  return event.origin === getUrlOrigin(frameUrl.value)
}

const normalizeFrameMessage = (data) => {
  const message = typeof data === 'string' ? parseJsonMessage(data) : data
  if (!message || typeof message !== 'object') {
    return null
  }
  if (message.type === 'adminx:closeIframe') {
    return { action: 'close' }
  }
  if (message.type === 'adminx:refreshList') {
    return { action: 'refreshList' }
  }
  if (message.type === 'adminx:refreshTab') {
    return { action: 'refreshTab' }
  }
  if (message.type === 'adminx:closeIframeAndRefreshList') {
    return { action: 'closeAndRefreshList' }
  }
  if (message.type === 'adminx:closeIframeAndRefreshTab') {
    return { action: 'closeAndRefreshTab' }
  }
  if (message.type === 'adminx:iframe' && typeof message.action === 'string') {
    return { action: message.action }
  }
  return null
}

const parseJsonMessage = (data) => {
  try {
    return JSON.parse(data)
  } catch {
    return null
  }
}

const getUrlOrigin = (url) => {
  try {
    return new URL(url, window.location.origin).origin
  } catch {
    return ''
  }
}

const sendFrameAck = (event, action) => {
  try {
    event.source?.postMessage({
      type: 'adminx:iframeAck',
      action
    }, event.origin)
  } catch {
    // ack 只用于第三方页面调试，失败不影响主流程。
  }
}

const listen = () => window.addEventListener('message', handleFrameMessage)
const unlisten = () => window.removeEventListener('message', handleFrameMessage)
onMounted(listen)
onActivated(listen)
onDeactivated(unlisten)
onBeforeUnmount(unlisten)
</script>

<style scoped lang="less">
.external-frame-page {
  min-height: calc(100vh - 76px);
  background: #f0f2f5;
}

.external-frame {
  display: block;
  width: 100%;
  height: calc(100vh - 76px);
  border: 0;
  background: #fff;
}
</style>
