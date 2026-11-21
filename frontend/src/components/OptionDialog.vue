<script setup lang="ts">
import { computed, ref } from 'vue'

import { api } from '../api'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import type { Settings } from '../types'
import BaseModal from './BaseModal.vue'

const ui = useUi()
const workspace = useWorkspace()

const draft = ref<Settings>({ ...workspace.settings })
const busy = ref(false)

const fontOptions = computed(() => {
  const list = [...workspace.fonts]
  if (draft.value.fontFamily && !list.includes(draft.value.fontFamily)) {
    list.unshift(draft.value.fontFamily)
  }
  return list
})

const separators = [
  { value: ' ', label: '空格' },
  { value: ',', label: '逗号' },
  { value: '\t', label: '制表符' },
  { value: ';', label: '分号' },
]

async function chooseFolder(): Promise<void> {
  try {
    const folder = await api.chooseFolder()
    if (folder) draft.value.folderPath = folder
  } catch {
    /* 取消选择时保持原值 */
  }
}

async function resetFolder(): Promise<void> {
  try {
    const saved = await api.resetFolder()
    draft.value.folderPath = saved.folderPath
  } catch {
    /* 恢复失败时保持原值 */
  }
}

async function submit(): Promise<void> {
  if (busy.value) return
  busy.value = true
  try {
    const saved = await workspace.applySettings({ ...draft.value })
    if (saved) ui.settingsOpen = false
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <BaseModal title="选项" wide @close="ui.settingsOpen = false">
    <section class="block">
      <h3 class="head">目录</h3>
      <div class="picker">
        <input class="fr-input" :value="draft.folderPath" readonly />
        <button class="fr-btn" type="button" @click="chooseFolder">选择文件夹</button>
        <button class="fr-btn ghost" type="button" @click="resetFolder">默认</button>
      </div>
    </section>

    <section class="block">
      <h3 class="head">字体和颜色</h3>
      <div class="grid">
        <div class="fr-field">
          <label class="fr-label">字体</label>
          <select v-model="draft.fontFamily" class="fr-select">
            <option v-for="font in fontOptions" :key="font" :value="font">{{ font }}</option>
          </select>
        </div>
        <div class="fr-field">
          <label class="fr-label">大小</label>
          <input v-model.number="draft.fontSize" class="fr-input" type="number" min="9" max="32" step="1" />
        </div>
        <div class="fr-field">
          <label class="fr-label">前景色</label>
          <div class="color">
            <input v-model="draft.textColor" class="swatch" type="color" />
            <input v-model="draft.textColor" class="fr-input" spellcheck="false" maxlength="7" />
          </div>
        </div>
        <div class="fr-field">
          <label class="fr-label">背景色</label>
          <div class="color">
            <input v-model="draft.backgroundColor" class="swatch" type="color" />
            <input v-model="draft.backgroundColor" class="fr-input" spellcheck="false" maxlength="7" />
          </div>
        </div>
      </div>
      <div class="preview" :style="{ fontFamily: draft.fontFamily, fontSize: `${draft.fontSize}px`, color: draft.textColor, background: draft.backgroundColor }">
        1 2 3 4 5 · Aa 文字预览
      </div>
    </section>

    <section class="block">
      <h3 class="head">文档</h3>
      <label class="fr-switch line">
        <input v-model="draft.wordWrap" type="checkbox" />
        <span class="track" />
        自动换行
      </label>
      <label class="fr-switch line">
        <input v-model="draft.keepNewDocContent" type="checkbox" />
        <span class="track" />
        新建临时文件时继承内容
      </label>
      <label class="fr-switch line">
        <input v-model="draft.keepPairDocContent" type="checkbox" />
        <span class="track" />
        临时文件创建文档组时继承内容
      </label>
    </section>

    <section class="block">
      <h3 class="head">数据生成</h3>
      <div class="grid">
        <div class="fr-field">
          <label class="fr-label">保留有效位数</label>
          <input v-model.number="draft.decimalPlaces" class="fr-input" type="number" min="0" max="15" step="1" />
        </div>
        <div class="fr-field">
          <label class="fr-label">生成分隔符</label>
          <select v-model="draft.generateSeparator" class="fr-select">
            <option v-for="item in separators" :key="item.value" :value="item.value">{{ item.label }}</option>
          </select>
        </div>
      </div>
      <label class="fr-switch line">
        <input v-model="draft.matrixWithBrackets" type="checkbox" />
        <span class="track" />
        生成矩阵带括号
      </label>
    </section>

    <template #footer>
      <button class="fr-btn" type="button" @click="ui.settingsOpen = false">取消</button>
      <button class="fr-btn primary" type="button" :disabled="busy" @click="submit">确认</button>
    </template>
  </BaseModal>
</template>

<style scoped>
.block {
  padding-bottom: 16px;
  margin-bottom: 16px;
  border-bottom: 1px solid var(--fr-border);
}

.block:last-of-type {
  margin-bottom: 0;
  padding-bottom: 0;
  border-bottom: 0;
}

.head {
  margin: 0 0 10px;
  color: var(--fr-text);
  font-size: 12.5px;
  font-weight: 650;
}

.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 14px;
}

.picker {
  display: flex;
  gap: 8px;
}

.picker .fr-input {
  flex: 1;
  min-width: 0;
}

.color {
  display: flex;
  gap: 8px;
}

.swatch {
  flex: 0 0 34px;
  width: 34px;
  height: 32px;
  padding: 2px;
  border: 1px solid var(--fr-border);
  border-radius: var(--fr-radius-sm);
  background: var(--fr-surface);
  cursor: pointer;
}

.preview {
  margin-top: 2px;
  padding: 12px 14px;
  border: 1px solid var(--fr-border);
  border-radius: var(--fr-radius-sm);
  line-height: 1.7;
}

.line {
  display: flex;
  margin-bottom: 9px;
}

.line:last-child {
  margin-bottom: 0;
}
</style>
