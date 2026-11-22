<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'

const props = withDefaults(defineProps<{ title: string; wide?: boolean; esc?: boolean }>(), {
  wide: false,
  esc: true,
})

const emit = defineEmits<{ (e: 'close'): void }>()

function onKey(event: KeyboardEvent): void {
  if (event.key === 'Escape' && props.esc) {
    event.stopPropagation()
    emit('close')
  }
}

onMounted(() => window.addEventListener('keydown', onKey, true))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey, true))
</script>

<template>
  <Teleport to="body">
    <div class="fr-backdrop">
      <div class="fr-modal" :class="{ wide }" role="dialog" aria-modal="true">
        <div class="fr-modal-head">
          <h2>{{ props.title }}</h2>
          <button class="fr-icon-btn" type="button" aria-label="关闭" @click="emit('close')">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M6 6l12 12M18 6L6 18" stroke-linecap="round" />
            </svg>
          </button>
        </div>
        <div class="fr-modal-body">
          <slot />
        </div>
        <div v-if="$slots.footer" class="fr-modal-foot">
          <slot name="footer" />
        </div>
      </div>
    </div>
  </Teleport>
</template>
