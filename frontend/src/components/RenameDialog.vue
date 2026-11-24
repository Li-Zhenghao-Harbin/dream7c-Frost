<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'

import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import BaseModal from './BaseModal.vue'

const ui = useUi()
const workspace = useWorkspace()

const folder = ui.renameFolder
const target = ui.renameTarget
const initial = folder
  ? folder.slice(Math.max(folder.lastIndexOf('\\'), folder.lastIndexOf('/')) + 1)
  : target?.name ?? ''
const title = computed(() => (folder ? '重命名文件夹' : '重命名'))
const label = computed(() => (folder ? '文件夹名' : '文件名'))
/** 文件行显示的是完整文件名，后缀长度用来决定默认选中多少。 */
const tail = folder ? 0 : (target?.ext ?? '').length

const name = ref(initial)
const input = ref<HTMLInputElement | null>(null)
const busy = ref(false)

/**
 * 输入框放完整文件名：默认只选中主名，直接打字就是改名字、后缀留着；
 * 想换后缀（.txt → .json）再点到末尾改，两边都能改。
 */
onMounted(() => {
  const el = input.value
  if (!el) return
  el.focus()
  el.setSelectionRange(0, Math.max(0, initial.length - tail))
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
      <label class="fr-label">{{ label }}</label>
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
