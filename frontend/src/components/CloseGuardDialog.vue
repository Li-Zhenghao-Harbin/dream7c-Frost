<script setup lang="ts">
import BaseModal from './BaseModal.vue'

const emit = defineEmits<{
  (e: 'save'): void
  (e: 'discard'): void
  (e: 'cancel'): void
}>()
</script>

<template>
  <BaseModal title="有未保存的改动" :esc="false" @close="emit('cancel')">
    <p class="message">关闭前要保存当前修改吗？</p>
    <template #footer>
      <button class="fr-btn" type="button" @click="emit('cancel')">取消</button>
      <button class="fr-btn danger" type="button" @click="emit('discard')">放弃改动</button>
      <button class="fr-btn primary" type="button" @click="emit('save')">保存并退出</button>
    </template>
  </BaseModal>
</template>

<style scoped>
.message {
  margin: 0;
  color: var(--fr-text);
  font-size: 13.5px;
  line-height: 1.8;
}
</style>
