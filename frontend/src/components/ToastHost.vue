<script setup lang="ts">
import { toastState } from '../composables/toast'
</script>

<template>
  <div class="toasts">
    <div v-for="item in toastState.items" :key="item.id" class="toast" :class="item.kind">
      {{ item.text }}
    </div>
  </div>
</template>

<style scoped>
.toasts {
  position: fixed;
  right: 20px;
  bottom: 44px;
  z-index: 80;
  display: flex;
  flex-direction: column;
  gap: 8px;
  pointer-events: none;
}

.toast {
  max-width: 380px;
  padding: 9px 14px;
  border: 1px solid var(--fr-border);
  border-radius: 10px;
  background: var(--fr-surface);
  box-shadow: var(--fr-shadow-lg);
  color: var(--fr-text);
  font-size: 12.5px;
  animation: toast-in .18s ease-out;
}

.toast.error {
  border-color: var(--fr-danger-border);
  background: var(--fr-danger-soft);
  color: var(--fr-danger);
}

@keyframes toast-in {
  from {
    opacity: 0;
    transform: translateY(6px);
  }
}
</style>
