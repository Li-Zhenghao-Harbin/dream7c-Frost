<script setup lang="ts">
import { computed } from 'vue'

import { registerEditor } from '../composables/editorBridge'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'

const props = defineProps<{ pane: number }>()
const workspace = useWorkspace()
const ui = useUi()

const doc = computed(() => workspace.docAt(props.pane))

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
</script>

<template>
  <section class="pane" @mousedown="focus">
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
  </section>
</template>

<style scoped>
.pane {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  flex: 1;
  background: var(--fr-surface);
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
