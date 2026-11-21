<script setup lang="ts">
import { onMounted, ref } from 'vue'

import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import BaseModal from './BaseModal.vue'

const ui = useUi()
const workspace = useWorkspace()

const target = ui.renameTarget!
const name = ref(target.name)
const input = ref<HTMLInputElement | null>(null)
const busy = ref(false)

onMounted(() => {
  input.value?.focus()
  input.value?.select()
})

async function submit(): Promise<void> {
  const value = name.value.trim()
  if (!value) return
  if (value === target.name) {
    ui.renameTarget = null
    return
  }
  busy.value = true
  try {
    await workspace.renameFile(target, value)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <BaseModal title="重命名" @close="ui.renameTarget = null">
    <div class="fr-field">
      <label class="fr-label">标题</label>
      <input
        ref="input"
        v-model="name"
        class="fr-input"
        spellcheck="false"
        @keydown.enter.prevent="submit"
      />
    </div>
    <template #footer>
      <button class="fr-btn" type="button" @click="ui.renameTarget = null">取消</button>
      <button class="fr-btn primary" type="button" :disabled="busy || !name.trim()" @click="submit">确认</button>
    </template>
  </BaseModal>
</template>
