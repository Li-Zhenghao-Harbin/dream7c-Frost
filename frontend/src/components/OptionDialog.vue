<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import { api } from '../api'
import { applyTheme, normalizeTheme, THEME_OPTIONS, withThemeColors } from '../composables/theme'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import type { Settings, ThemeName } from '../types'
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

// 改颜色时编辑区即时跟着变，取消再回滚。
watch(
  () => [draft.value.textColor, draft.value.backgroundColor] as const,
  ([textColor, backgroundColor]) => {
    ui.previewColors = { textColor, backgroundColor }
  },
)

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

/** 主题即时预览：外壳换配色，编辑器也跟着换成新主题的默认色。 */
function pickTheme(next: ThemeName): void {
  if (draft.value.theme === next) return
  draft.value = withThemeColors(draft.value, next)
  applyTheme(next)
  ui.previewColors = {
    textColor: draft.value.textColor,
    backgroundColor: draft.value.backgroundColor,
  }
}

function close(): void {
  applyTheme(normalizeTheme(workspace.settings.theme))
  ui.previewColors = null
  ui.settingsOpen = false
}

async function submit(): Promise<void> {
  if (busy.value) return
  busy.value = true
  try {
    const saved = await workspace.applySettings({ ...draft.value })
    if (saved) {
      ui.previewColors = null
      ui.settingsOpen = false
    }
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <BaseModal title="选项" wide @close="close">
    <section class="block">
      <h3 class="head">外观</h3>
      <div class="themes" role="group" aria-label="主题">
        <button
          v-for="item in THEME_OPTIONS"
          :key="item.value"
          class="theme-btn"
          :class="{ on: draft.theme === item.value }"
          type="button"
          @click="pickTheme(item.value)"
        >
          {{ item.label }}
        </button>
      </div>
    </section>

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
    </section>

    <section class="block">
      <h3 class="head">文档</h3>
      <label class="fr-switch line">
        <input v-model="draft.wordWrap" type="checkbox" />
        <span class="track" />
        自动换行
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
      <button class="fr-btn" type="button" @click="close">取消</button>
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

.themes {
  display: inline-flex;
  gap: 2px;
  padding: 2px;
  border: 1px solid var(--fr-border);
  border-radius: 9px;
  background: var(--fr-surface-alt);
}

.theme-btn {
  height: 28px;
  padding: 0 18px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--fr-muted);
  font: inherit;
  font-size: 12.5px;
  cursor: pointer;
  transition: background .13s, color .13s, box-shadow .13s;
}

.theme-btn:hover {
  color: var(--fr-primary);
}

.theme-btn.on {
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

.line {
  display: flex;
  margin-bottom: 9px;
}

.line:last-child {
  margin-bottom: 0;
}
</style>
