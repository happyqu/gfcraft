<script setup>
import { defineAsyncComponent, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterView, useRoute } from 'vue-router'

const ReLoginDialog = defineAsyncComponent(() => import('@/platform/auth/components/ReLoginDialog.vue'))
const route = useRoute()
const reloginVisible = ref(false)
const reloginTip = ref()

function onAuthExpired(event) {
  if (route.path === '/login' || reloginVisible.value) return
  reloginTip.value = event.detail?.message || '当前登录状态已失效，请重新登录后继续操作。'
  reloginVisible.value = true
}

watch(() => route.path, path => {
  if (path === '/login') reloginVisible.value = false
})

onMounted(() => window.addEventListener('auth:expired', onAuthExpired))
onBeforeUnmount(() => window.removeEventListener('auth:expired', onAuthExpired))
</script>

<template>
  <RouterView />
  <ReLoginDialog v-if="reloginTip" v-model="reloginVisible" :tip="reloginTip" />
</template>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: 'Helvetica Neue', Helvetica, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', '微软雅黑', Arial, sans-serif;
  background: transparent;
}

#app {
  height: 100vh;
  width: 100%;
  overflow-x: hidden;
  background: transparent;
}

html, body {
  width: 100%;
  height: 100%;
  overflow-x: hidden;
  background: transparent;
}
</style>
