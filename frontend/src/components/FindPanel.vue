<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { askConfirm, confirmState } from '../composables/confirm'
import { editorFor } from '../composables/editorBridge'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'

const ui = useUi()
const workspace = useWorkspace()

const MAX_MATCHES = 5000

const current = ref(-1)
const message = ref('')
const messageKind = ref<'info' | 'ok' | 'warn'>('info')
const queryInput = ref<HTMLInputElement | null>(null)
const replaceInput = ref<HTMLInputElement | null>(null)

const isReplace = computed(() => ui.findMode === 'replace')

/** 面板不是模态：别的弹窗盖在上面时，Esc 属于那个弹窗。 */
const dialogOpen = computed(
  () =>
    ui.settingsOpen ||
    ui.aboutOpen ||
    Boolean(ui.renameTarget) ||
    Boolean(ui.renameFolder) ||
    Boolean(ui.generateKind) ||
    ui.sampleOpen ||
    ui.helpOpen ||
    ui.closeGuardOpen ||
    confirmState.open,
)

const matches = computed<number[]>(() => {
  const text = workspace.activeDoc.content
  if (!ui.findQuery) return []
  const haystack = ui.matchCase ? text : text.toLowerCase()
  const needle = ui.matchCase ? ui.findQuery : ui.findQuery.toLowerCase()
  const out: number[] = []
  let from = 0
  while (out.length < MAX_MATCHES) {
    const index = haystack.indexOf(needle, from)
    if (index < 0) break
    out.push(index)
    from = index + needle.length
  }
  return out
})

const matchLabel = computed(() => {
  if (!ui.findQuery) return ''
  if (!matches.value.length) return '没有匹配'
  const capped = matches.value.length >= MAX_MATCHES ? `${MAX_MATCHES}+` : String(matches.value.length)
  return `匹配 ${capped} 处`
})

function setMessage(text: string, kind: 'info' | 'ok' | 'warn' = 'info'): void {
  message.value = text
  messageKind.value = kind
}

function scrollTo(el: HTMLTextAreaElement, text: string, index: number): void {
  const line = text.slice(0, index).split('\n').length
  const style = window.getComputedStyle(el)
  const lineHeight = Number.parseFloat(style.lineHeight) || workspace.settings.fontSize * 1.72
  el.scrollTop = Math.max(0, (line - 3) * lineHeight)
}

function select(index: number): void {
  const el = editorFor(workspace.active)
  const list = matches.value
  if (!el || index < 0 || index >= list.length) return
  const start = list[index]
  el.focus()
  el.setSelectionRange(start, start + ui.findQuery.length)
  scrollTo(el, workspace.activeDoc.content, start)
  workspace.updateCaret(start)
  current.value = index
  setMessage(`第 ${index + 1} / ${list.length} 处`)
}

function findNext(backward = false): boolean {
  if (!ui.findQuery) {
    setMessage('请输入要查找的内容', 'warn')
    return false
  }
  const list = matches.value
  if (!list.length) {
    setMessage('没有找到匹配内容', 'warn')
    return false
  }
  const el = editorFor(workspace.active)
  const pos = el ? (backward ? el.selectionStart : el.selectionEnd) : 0
  let index = -1
  if (backward) {
    for (let i = list.length - 1; i >= 0; i -= 1) {
      if (list[i] < pos) {
        index = i
        break
      }
    }
    if (index < 0) index = list.length - 1
  } else {
    index = list.findIndex(start => start >= pos)
    if (index < 0) index = 0
  }
  select(index)
  return true
}

/** 当前选区正好是要查找的内容时就地替换。 */
function replaceSelection(): boolean {
  const el = editorFor(workspace.active)
  if (!el) return false
  const { selectionStart: start, selectionEnd: end } = el
  if (start === end) return false
  const selected = workspace.activeDoc.content.slice(start, end)
  const same = ui.matchCase ? selected === ui.findQuery : selected.toLowerCase() === ui.findQuery.toLowerCase()
  if (!same) return false
  workspace.replaceRange(workspace.active, start, end, ui.replaceQuery)
  current.value = -1
  setMessage('已替换 1 处', 'ok')
  return true
}

function replaceOne(): void {
  if (!ui.findQuery) {
    setMessage('请输入要查找的内容', 'warn')
    return
  }
  if (replaceSelection()) return
  if (findNext(false)) setMessage('已定位到匹配处，再点一次「替换」即可替换')
}

async function replaceAll(): Promise<void> {
  if (!ui.findQuery) {
    setMessage('请输入要查找的内容', 'warn')
    return
  }
  const total = matches.value.length
  if (!total) {
    setMessage('没有找到匹配内容', 'warn')
    return
  }
  const ok = await askConfirm({
    title: '替换全部',
    message: `将在当前文档中替换 ${total >= MAX_MATCHES ? `${MAX_MATCHES}+` : total} 处「${ui.findQuery}」。`,
    confirmText: '替换全部',
  })
  if (!ok) return

  const text = workspace.activeDoc.content
  const haystack = ui.matchCase ? text : text.toLowerCase()
  const needle = ui.matchCase ? ui.findQuery : ui.findQuery.toLowerCase()
  let output = ''
  let cursor = 0
  let count = 0
  let index = haystack.indexOf(needle)
  while (index >= 0) {
    output += text.slice(cursor, index) + ui.replaceQuery
    cursor = index + needle.length
    count += 1
    index = haystack.indexOf(needle, cursor)
  }
  output += text.slice(cursor)
  workspace.replaceRange(workspace.active, 0, text.length, output)
  current.value = -1
  setMessage(`已替换 ${count} 处`, 'ok')
}

function close(): void {
  ui.findOpen = false
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key !== 'Escape') return
  if (dialogOpen.value) return
  event.preventDefault()
  event.stopPropagation()
  close()
}

watch(
  () => [ui.findQuery, ui.matchCase] as const,
  () => {
    current.value = -1
    message.value = ''
  },
)

watch(
  () => ui.findMode,
  async mode => {
    await nextTick()
    if (mode === 'replace') replaceInput.value?.focus()
    else queryInput.value?.focus()
  },
)

onMounted(async () => {
  window.addEventListener('keydown', onKeydown, true)
  await nextTick()
  queryInput.value?.focus()
  queryInput.value?.select()
})

onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown, true))
</script>

<template>
  <section class="find-panel" role="dialog" aria-label="查找与替换">
    <div class="panel-head">
      <div class="tabs">
        <button type="button" :class="{ active: ui.findMode === 'find' }" @click="ui.findMode = 'find'">查找</button>
        <button type="button" :class="{ active: ui.findMode === 'replace' }" @click="ui.findMode = 'replace'">替换</button>
      </div>
      <button class="fr-icon-btn panel-close" type="button" aria-label="关闭" @click="close">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M18 6L6 18M6 6l12 12" stroke-linecap="round" />
        </svg>
      </button>
    </div>

    <input
      ref="queryInput"
      v-model="ui.findQuery"
      class="fr-input field"
      autocomplete="off"
      spellcheck="false"
      placeholder="查找内容"
      aria-label="查找内容"
      @keydown.enter.prevent="findNext(false)"
    />

    <input
      v-if="isReplace"
      ref="replaceInput"
      v-model="ui.replaceQuery"
      class="fr-input field"
      autocomplete="off"
      spellcheck="false"
      placeholder="替换为"
      aria-label="替换为"
      @keydown.enter.prevent="replaceOne"
    />

    <div class="options">
      <label class="fr-switch">
        <input v-model="ui.matchCase" type="checkbox" />
        <span class="track" />
        <span>区分大小写</span>
      </label>
      <label class="fr-switch">
        <input v-model="ui.findBackwards" type="checkbox" />
        <span class="track" />
        <span>反向</span>
      </label>
    </div>

    <div class="result-line">
      <span v-if="matchLabel" class="fr-badge blue">{{ matchLabel }}</span>
      <span v-if="message" class="message" :class="messageKind">{{ message }}</span>
    </div>

    <div class="panel-foot">
      <button class="fr-btn" type="button" @click="findNext(true)">上一个</button>
      <button class="fr-btn primary" type="button" @click="findNext(false)">下一个</button>
      <template v-if="isReplace">
        <button class="fr-btn" type="button" @click="replaceOne">替换</button>
        <button class="fr-btn" type="button" @click="replaceAll">替换全部</button>
      </template>
    </div>
  </section>
</template>

<style scoped>
.find-panel {
  position: absolute;
  top: calc(100% + 9px);
  right: 0;
  z-index: 24;
  width: 356px;
  padding: 12px;
  border: 1px solid var(--fr-border);
  border-radius: 12px;
  background: var(--fr-surface);
  box-shadow: var(--fr-shadow-lg);
  animation: find-pop .14s ease-out;
  transform-origin: top right;
}

@keyframes find-pop {
  from {
    opacity: 0;
    transform: translateY(-4px);
  }
}

.panel-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 9px;
}

.tabs {
  display: inline-flex;
  gap: 2px;
  padding: 2px;
  border-radius: 8px;
  background: var(--fr-surface-alt);
}

.tabs button {
  height: 24px;
  padding: 0 11px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--fr-muted);
  font-size: 12px;
  cursor: pointer;
}

.tabs button.active {
  background: var(--fr-surface);
  color: var(--fr-text);
  font-weight: 600;
  box-shadow: var(--fr-shadow);
}

.panel-close {
  width: 26px;
  height: 26px;
  margin-left: auto;
}

.field {
  height: 30px;
  padding: 0 9px;
  font-size: 12.5px;
  margin-bottom: 8px;
}

.options {
  display: flex;
  align-items: center;
  gap: 16px;
  margin: 2px 0 8px;
}

.options .fr-switch {
  gap: 6px;
  font-size: 11.5px;
  color: var(--fr-muted);
  white-space: nowrap;
}

.options .track {
  width: 30px;
  height: 18px;
}

.options .track::after {
  width: 14px;
  height: 14px;
}

.options input:checked + .track::after {
  transform: translateX(12px);
}

.result-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  min-height: 20px;
}

.fr-badge {
  height: 20px;
  padding: 0 7px;
  font-size: 10.5px;
}

.fr-badge.blue {
  background: var(--fr-primary-soft);
  color: var(--fr-primary-dark);
}

.message {
  font-size: 11.5px;
  color: var(--fr-muted);
}

.message.ok {
  color: var(--fr-success);
}

.message.warn {
  color: var(--fr-warn);
}

.panel-foot {
  display: flex;
  gap: 6px;
  margin-top: 9px;
}

.panel-foot .fr-btn {
  flex: 1;
  height: 28px;
  padding: 0 6px;
  font-size: 12px;
}
</style>
