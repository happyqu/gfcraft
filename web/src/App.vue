<script setup>
import { defineAsyncComponent, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterView, useRoute, useRouter } from 'vue-router'

const ReLoginDialog = defineAsyncComponent(() => import('@/platform/auth/components/ReLoginDialog.vue'))
const route = useRoute()
const router = useRouter()
const failure = ref(null)
// 独立于异步页面、主题和 Element Plus，首屏分包失败时也能显示。
const stopError = router.onError((error, to) => {
  failure.value = {
    forbidden: error.response?.status === 403 || error.status === 403,
    href: router.resolve(to.fullPath).href
  }
})
function retryNavigation() {
  // 同一地址带锚点时，普通链接只会滚动页面。
  window.history.replaceState(null, '', failure.value.href)
  window.location.reload()
}

const stopAfter = router.afterEach((to, from, error) => {
  if (!error) failure.value = null
})
onBeforeUnmount(() => {
  stopError()
  stopAfter()
})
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
  <section v-if="failure" class="gf-load-error" role="alert">
    <h2>{{ failure.forbidden ? '没有访问权限' : '页面加载失败' }}</h2>
    <p>{{ failure.forbidden ? '当前账号无法访问此页面。' : '请检查网络连接，或稍后重新加载页面。' }}</p>
    <button @click="retryNavigation">重新加载</button>
    <button v-if="route.matched.length" @click="failure = null">返回当前页面</button>
  </section>
  <ReLoginDialog v-if="reloginTip" v-model="reloginVisible" :tip="reloginTip" />
</template>

<style>
.gf-load-error {
  position: fixed;
  inset: 0;
  z-index: 10000;
  background: white;
  color: #303133;
  padding: 25vh 20px 0;
  text-align: center;
}
.gf-load-error p { margin: 16px 0; }
.gf-load-error button { margin-left: 16px; padding: 4px 8px; }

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
