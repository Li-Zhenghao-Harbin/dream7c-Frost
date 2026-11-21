<script setup lang="ts">
const props = withDefaults(
  defineProps<{ label: string; primary?: boolean; active?: boolean; disabled?: boolean; danger?: boolean }>(),
  { primary: false, active: false, disabled: false, danger: false },
)

const emit = defineEmits<{ (e: 'click'): void }>()
</script>

<template>
  <button
    class="ribbon-btn"
    :class="{ primary: props.primary, active: props.active, danger: props.danger }"
    type="button"
    :disabled="props.disabled"
    @click="emit('click')"
  >
    {{ props.label }}
  </button>
</template>

<style scoped>
.ribbon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 29px;
  padding: 0 10px;
  border: 1px solid transparent;
  border-radius: 7px;
  background: transparent;
  color: var(--fr-text);
  font-size: 12.5px;
  white-space: nowrap;
  cursor: pointer;
  transition: background .13s, border-color .13s, color .13s;
}

.ribbon-btn:hover {
  border-color: var(--fr-border);
  background: var(--fr-surface);
  color: var(--fr-primary-dark);
}

.ribbon-btn:focus-visible {
  outline: none;
  box-shadow: 0 0 0 3px var(--fr-primary-ring);
}

.ribbon-btn.active {
  border-color: var(--fr-border);
  background: var(--fr-primary-soft);
  color: var(--fr-primary);
}

.ribbon-btn.primary {
  border-color: var(--fr-border);
  background: var(--fr-surface);
  color: var(--fr-primary-dark);
  font-weight: 600;
}

.ribbon-btn.primary:hover {
  border-color: var(--fr-btn-primary);
  background: var(--fr-primary-soft);
}

.ribbon-btn.danger:hover {
  border-color: var(--fr-danger);
  background: var(--fr-danger-soft);
  color: var(--fr-danger);
}

.ribbon-btn:disabled {
  opacity: .38;
  cursor: not-allowed;
  border-color: transparent;
  background: transparent;
  color: var(--fr-text);
}
</style>
