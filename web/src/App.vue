<script setup>
import { RouterView } from 'vue-router'
import ReLoginDialog from '@/platform/auth/components/ReLoginDialog.vue'
</script>

<template>
  <RouterView />
  <ReLoginDialog />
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
