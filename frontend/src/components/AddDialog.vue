<script setup lang="ts">
import { computed, ref } from 'vue'

import { api } from '../api'
import { toast } from '../composables/toast'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import BaseModal from './BaseModal.vue'

const ui = useUi()
const workspace = useWorkspace()

const name = ref('')
const content = ref('')
const sourcePath = ref('')
const busy = ref(false)

const isImport = computed(() => ui.addTab === 'import')

function switchTab(tab: 'new' | 'import'): void {
  ui.addTab = tab
  name.value = ''
  content.value = ''
  sourcePath.value = ''
}

async function pickFile(): Promise<void> {
  try {
    const picked = await api.chooseTextFile()
    if (!picked || !picked.path) return
    sourcePath.value = picked.path
    name.value = picked.name
    content.value = picked.content
  } catch (error) {
    toast(error instanceof Error ? error.message : String(error), 'error')
  }
}

async function pasteContent(): Promise<void> {
  const text = await api.clipboardText()
  if (!text) {
    toast('剪贴板里没有文本', 'error')
    return
  }
  content.value = text
}

async function submit(): Promise<void> {
  if (busy.value) return
  const title = name.value.trim()
  if (!title) {
    toast(isImport.value ? '先选择要导入的文件' : '请输入文件名', 'error')
    return
  }
  if (isImport.value && !sourcePath.value) {
    toast('先选择要导入的文件', 'error')
    return
  }
  busy.value = true
  try {
    await workspace.createFile(title, content.value)
    toast(isImport.value ? '已导入' : '已创建')
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <BaseModal title="添加文件" @close="ui.addOpen = false">
    <div class="tabs">
      <button class="tab" :class="{ on: ui.addTab === 'new' }" type="button" @click="switchTab('new')">新建</button>
      <button class="tab" :class="{ on: ui.addTab === 'import' }" type="button" @click="switchTab('import')">导入</button>
    </div>

    <div v-if="isImport" class="fr-field">
      <label class="fr-label">路径</label>
      <div class="picker">
        <input class="fr-input" :value="sourcePath" readonly placeholder="未选择" />
        <button class="fr-btn" type="button" @click="pickFile">选择文件</button>
      </div>
    </div>

    <div class="fr-field">
      <label class="fr-label">标题</label>
      <input v-model="name" class="fr-input" spellcheck="false" placeholder="不含扩展名" @keydown.enter.prevent="submit" />
    </div>

    <div class="fr-field">
      <div class="label-row">
        <label class="fr-label">内容</label>
        <button v-if="!isImport" class="fr-btn ghost tiny" type="button" @click="pasteContent">从剪切板粘贴</button>
      </div>
      <textarea v-model="content" class="fr-textarea content" spellcheck="false" />
    </div>

    <template #footer>
      <button class="fr-btn" type="button" @click="ui.addOpen = false">取消</button>
      <button class="fr-btn primary" type="button" :disabled="busy" @click="submit">确认</button>
    </template>
  </BaseModal>
</template>

<style scoped>
.tabs {
  display: flex;
  gap: 2px;
  margin-bottom: 14px;
  padding: 3px;
  border-radius: 9px;
  background: var(--fr-surface-alt);
}

.tab {
  flex: 1;
  height: 28px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--fr-muted);
  font-size: 12.5px;
  cursor: pointer;
}

.tab.on {
  background: var(--fr-surface);
  color: var(--fr-primary-dark);
  font-weight: 600;
  box-shadow: var(--fr-shadow);
}

.picker {
  display: flex;
  gap: 8px;
}

.picker .fr-input {
  flex: 1;
  min-width: 0;
}

.label-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.label-row .fr-label {
  margin-bottom: 5px;
}

.tiny {
  height: 22px;
  padding: 0 8px;
  font-size: 11.5px;
}

.content {
  min-height: 168px;
  font-family: Consolas, "Courier New", "Microsoft YaHei UI", monospace;
  font-size: 12.5px;
}
</style>
