<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'

import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import BaseModal from './BaseModal.vue'

const ui = useUi()
const workspace = useWorkspace()

const folder = ui.renameFolder
const target = ui.renameTarget
const initial = folder ? folder.slice(Math.max(folder.lastIndexOf('\\'), folder.lastIndexOf('/')) + 1) : target?.name ?? ''
const title = computed(() => (folder ? '重命名文件夹' : '重命名'))

const name = ref(initial)
const input = ref<HTMLInputElement | null>(null)
const busy = ref(false)

onMounted(() => {
  input.value?.focus()
  input.value?.select()
})

function close(): void {
  ui.renameTarget = null
  ui.renameFolder = null
}

async function submit(): Promise<void> {
  const value = name.value.trim()
  if (!value) return
  if (value === initial) {
    close()
    return
  }
  busy.value = true
  try {
    if (folder) await workspace.renameFolder(folder, value)
    else if (target) await workspace.renameFile(target, value)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <BaseModal :title="title" @close="close">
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
      <button class="fr-btn" type="button" @click="close">取消</button>
      <button class="fr-btn primary" type="button" :disabled="busy || !name.trim()" @click="submit">确认</button>
    </template>
  </BaseModal>
</template>
