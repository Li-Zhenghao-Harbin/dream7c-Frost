<script setup lang="ts">
import { computed, ref } from 'vue'

import { registerEditor } from '../composables/editorBridge'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'

const props = defineProps<{ pane: number }>()
const workspace = useWorkspace()
const ui = useUi()

const doc = computed(() => workspace.docAt(props.pane))

/** 分栏时只有鼠标所在的一组亮蓝边，用来看清计算取的是哪一边的数据。 */
const paneActive = computed(() => workspace.layout !== 'single' && workspace.active === props.pane)

const colors = computed(
  () =>
    ui.previewColors ?? {
      textColor: workspace.settings.textColor,
      backgroundColor: workspace.settings.backgroundColor,
    },
)

const editorStyle = computed(() => ({
  fontFamily: `"${workspace.settings.fontFamily}", "Microsoft YaHei UI", monospace`,
  fontSize: `${workspace.settings.fontSize}px`,
  color: colors.value.textColor,
  background: colors.value.backgroundColor,
}))

function setEditor(el: unknown): void {
  registerEditor(props.pane, (el as HTMLTextAreaElement | null) ?? null)
}

function onInput(event: Event): void {
  const el = event.target as HTMLTextAreaElement
  workspace.onInput(props.pane, el.value)
  workspace.updateCaret(el.selectionStart)
}

function syncCaret(event: Event): void {
  const el = event.target as HTMLTextAreaElement
  workspace.updateCaret(el.selectionStart)
}

function focus(): void {
  workspace.setActive(props.pane)
}

/** Alt+Enter：把「起-止」/「起-步长-止」直接换成数列。 */
function onKeydown(event: KeyboardEvent): void {
  if (event.altKey && event.key === 'Enter') {
    event.preventDefault()
    void workspace.quickGenerate(props.pane)
  }
}

// ------------------------------------------------------------ 拖文件进来分栏

/** 落点：first = 第一组（左/上），second = 第二组（右/下）。 */
const dropSide = ref<'first' | 'second' | null>(null)

function carriesFile(event: DragEvent): boolean {
  const types = event.dataTransfer?.types
  return !!types && Array.from(types).includes('application/x-frost-file')
}

function sideAt(event: DragEvent): 'first' | 'second' {
  const box = (event.currentTarget as HTMLElement).getBoundingClientRect()
  const ratio =
    workspace.layout === 'horizontal'
      ? (event.clientY - box.top) / Math.max(1, box.height)
      : (event.clientX - box.left) / Math.max(1, box.width)
  return ratio < 0.5 ? 'first' : 'second'
}

function onFileDragOver(event: DragEvent): void {
  if (!carriesFile(event)) return
  event.preventDefault()
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'copy'
  dropSide.value = sideAt(event)
}

function onFileDragLeave(event: DragEvent): void {
  const next = event.relatedTarget as Node | null
  if (next && (event.currentTarget as HTMLElement).contains(next)) return
  dropSide.value = null
}

async function onFileDrop(event: DragEvent): Promise<void> {
  if (!carriesFile(event)) return
  event.preventDefault()
  const side = dropSide.value ?? sideAt(event)
  dropSide.value = null
  const data = event.dataTransfer
  const path = data?.getData('application/x-frost-file') || data?.getData('text/plain') || ''
  if (!path) return
  await workspace.openFile(path, side === 'second' ? 1 : 0)
}

const hintClass = computed(() => {
  if (!dropSide.value) return ''
  const first = dropSide.value === 'first'
  if (workspace.layout === 'horizontal') return first ? 'top' : 'bottom'
  return first ? 'left' : 'right'
})

const hintLabel = computed(() => {
  if (!dropSide.value) return ''
  const map: Record<string, string> = { left: '左侧', right: '右侧', top: '上方', bottom: '下方' }
  return `在${map[hintClass.value]}打开`
})
</script>

<template>
  <section
    class="pane"
    :class="{ focused: paneActive }"
    @mousedown="focus"
    @dragover="onFileDragOver"
    @dragleave="onFileDragLeave"
    @drop="onFileDrop"
  >
    <div v-if="!doc.name" class="empty">
      <p>选择一个文件</p>
      <div class="empty-actions">
        <button class="fr-btn" type="button" @click.stop="workspace.createNewFile(pane)">新建</button>
        <button class="fr-btn" type="button" @click.stop="workspace.openExternal(pane)">打开</button>
      </div>
    </div>

    <textarea
      v-else
      :ref="setEditor"
      :data-editor="pane"
      class="editor"
      :style="editorStyle"
      :value="doc.content"
      :readonly="ui.readonly"
      :wrap="workspace.settings.wordWrap ? 'soft' : 'off'"
      spellcheck="false"
      autocapitalize="off"
      autocomplete="off"
      @input="onInput"
      @keydown="onKeydown"
      @click="syncCaret"
      @keyup="syncCaret"
      @select="syncCaret"
      @focus="focus"
    />

    <div v-if="dropSide" class="drop-hint" :class="hintClass">
      <span>{{ hintLabel }}</span>
    </div>
  </section>
</template>

<style scoped>
.pane {
  position: relative;
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  flex: 1;
  background: var(--fr-surface);
}

/* outline 参与绘制在子元素之上，textarea 的底色盖不住它。 */
.pane.focused {
  outline: 1px solid var(--fr-primary);
  outline-offset: -1px;
}

.drop-hint {
  position: absolute;
  z-index: 5;
  display: grid;
  place-items: center;
  border: 1px dashed var(--fr-primary);
  background: color-mix(in srgb, var(--fr-primary-soft) 78%, transparent);
  color: var(--fr-primary-dark);
  font-size: 12.5px;
  font-weight: 600;
  pointer-events: none;
}

.drop-hint.left {
  inset: 0 50% 0 0;
  border-left: 0;
}

.drop-hint.right {
  inset: 0 0 0 50%;
  border-right: 0;
}

.drop-hint.top {
  inset: 0 0 50% 0;
  border-top: 0;
}

.drop-hint.bottom {
  inset: 50% 0 0 0;
  border-bottom: 0;
}

.editor {
  flex: 1;
  width: 100%;
  min-height: 0;
  padding: 14px 18px 24px;
  border: 0;
  border-radius: 0;
  outline: none;
  resize: none;
  line-height: 1.72;
  tab-size: 4;
}

.editor::selection {
  background: var(--fr-selection);
}

.empty {
  flex: 1;
  display: grid;
  place-content: center;
  justify-items: center;
  gap: 12px;
  color: var(--fr-faint);
}

.empty p {
  margin: 0;
  font-size: 13px;
}

.empty-actions {
  display: flex;
  gap: 8px;
}
</style>
