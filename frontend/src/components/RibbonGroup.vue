<script setup lang="ts">
defineProps<{ label?: string }>()
</script>

<template>
  <div class="ribbon-group">
    <!-- 没有标题也保留占位，切换页签时按钮行不会上下跳。 -->
    <span class="ribbon-group-label" :class="{ ghost: !label }" aria-hidden="true">{{ label }}</span>
    <div class="ribbon-group-grid">
      <slot />
    </div>
  </div>
</template>

<style scoped>
.ribbon-group {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-width: 100%;
  padding: 0 15px;
  border-right: 1px solid var(--fr-border);
}

.ribbon-group:first-child {
  padding-left: 0;
}

.ribbon-group:last-child {
  border-right: 0;
  padding-right: 0;
}

.ribbon-group-label {
  display: block;
  height: 11px;
  padding-left: 3px;
  color: var(--fr-faint);
  font-size: 10.5px;
  line-height: 1;
  letter-spacing: .3px;
  white-space: nowrap;
  user-select: none;
}

.ribbon-group-label.ghost {
  visibility: hidden;
}

.ribbon-group-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 6px;
}
</style>
