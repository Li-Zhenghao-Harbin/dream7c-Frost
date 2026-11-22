<script setup lang="ts">
import { onMounted, ref } from 'vue'

import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import BaseModal from './BaseModal.vue'

const ui = useUi()
const workspace = useWorkspace()

const parent = ui.newFolderDir ?? ''
const name = ref('新建文件夹')
const input = ref<HTMLInputElement | null>(null)
const busy = ref(false)

onMounted(() => {
  input.value?.focus()
  input.value?.select()
})

async function submit(): Promise<void> {
  const value = name.value.trim()
  if (!value || busy.value) return
  busy.value = true
  try {
    if (await workspace.createFolder(value, parent)) ui.newFolderDir = null
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <BaseModal title="新建文件夹" @close="ui.newFolderDir = null">
    <div class="fr-field">
      <label class="fr-label">名称</label>
      <input
        ref="input"
        v-model="name"
        class="fr-input"
        spellcheck="false"
        @keydown.enter.prevent="submit"
      />
    </div>
    <template #footer>
      <button class="fr-btn" type="button" @click="ui.newFolderDir = null">取消</button>
      <button class="fr-btn primary" type="button" :disabled="busy || !name.trim()" @click="submit">确认</button>
    </template>
  </BaseModal>
</template>
