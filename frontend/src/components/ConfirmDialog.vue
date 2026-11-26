<script setup lang="ts">
import BaseModal from './BaseModal.vue'
import { confirmState, resolveConfirm } from '../composables/confirm'
</script>

<template>
  <BaseModal v-if="confirmState.open" :title="confirmState.title" :esc="false" @close="resolveConfirm(false)">
    <p class="message">{{ confirmState.message }}</p>
    <template #footer>
      <button v-if="!confirmState.hideCancel" class="fr-btn" type="button" @click="resolveConfirm(false)">
        {{ confirmState.cancelText }}
      </button>
      <button
        class="fr-btn"
        :class="confirmState.danger ? 'danger solid' : 'primary'"
        type="button"
        @click="resolveConfirm(true)"
      >
        {{ confirmState.confirmText }}
      </button>
    </template>
  </BaseModal>
</template>

<style scoped>
.message {
  margin: 0;
  color: var(--fr-text);
  font-size: 13.5px;
  line-height: 1.8;
  overflow-wrap: anywhere;
}
</style>
