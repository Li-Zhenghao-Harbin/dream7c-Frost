<script setup lang="ts">
import { ref } from 'vue'

import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import BaseModal from './BaseModal.vue'

const ui = useUi()
const workspace = useWorkspace()

const size = ref(10)
const repeat = ref(false)

async function submit(): Promise<void> {
  await workspace.sample(size.value, repeat.value)
}
</script>

<template>
  <BaseModal title="随机抽样" @close="ui.sampleOpen = false">
    <div class="fr-field">
      <label class="fr-label">抽取数量</label>
      <input v-model.number="size" class="fr-input" type="number" min="1" step="1" @keydown.enter.prevent="submit" />
    </div>
    <label class="fr-switch">
      <input v-model="repeat" type="checkbox" />
      <span class="track" />
      允许重复
    </label>
    <template #footer>
      <button class="fr-btn" type="button" @click="ui.sampleOpen = false">取消</button>
      <button class="fr-btn primary" type="button" @click="submit">确认</button>
    </template>
  </BaseModal>
</template>
