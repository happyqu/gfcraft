<template>
  <div class="list-loading-status" role="status">
    <span class="list-loading-mark" aria-hidden="true" />
    <span>正在加载…</span>
  </div>
</template>

<style scoped>
.list-loading-status {
  display: grid;
  justify-items: center;
  gap: 12px;
  padding: 24px;
  color: #475569;
  font-size: 14px;
  line-height: 20px;
}

.list-loading-mark {
  width: 28px;
  height: 28px;
  border: 2px solid #bfdbfe;
  border-top-color: #1677ff;
  border-radius: 50%;
  animation: list-loading-spin 900ms linear infinite;
}

@keyframes list-loading-spin {
  to { transform: rotate(360deg); }
}

@media (prefers-reduced-motion: reduce) {
  .list-loading-mark {
    animation: none;
  }
}
</style>
