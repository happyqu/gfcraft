<template>
  <div v-if="help" class="password-help">{{ help }}</div>
</template>

<script setup>
defineProps({ help: String })
</script>

<style scoped>
.password-help {
  width: 100%;
  margin-top: 4px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.4;
  overflow-wrap: anywhere;
}
</style>
