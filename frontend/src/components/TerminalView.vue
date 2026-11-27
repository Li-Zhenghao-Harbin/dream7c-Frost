<script setup lang="ts">
/**
 * 终端：一行一条 CGFC 命令，回车执行，↑↓ 翻历史，输出按行追加。
 *
 * 输入命令时在输入框上方给出提示：命令名可补全，g.shape / g.method / f.type /
 * f.abs 这类固定取值的命令直接列出全部参数，↑↓ 切换、Tab 或回车填入。
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { useTerminal } from '../stores/terminal'
import { useWorkspace } from '../stores/workspace'
import { cgfcHint } from '../tools/cgfc'

const emit = defineEmits<{ (e: 'exit'): void }>()

const term = useTerminal()
const workspace = useWorkspace()
const cmd = ref('')
const scroller = ref<HTMLElement | null>(null)
const input = ref<HTMLInputElement | null>(null)
const tips = ref<HTMLElement | null>(null)

/** 历史游标：等于 history.length 时表示正在输入新命令。 */
let cursor = -1

/** 提示条：Esc 收起、继续打字重新出现。 */
const dismissed = ref(false)
const active = ref(0)
const box = ref({ left: 12, bottom: 40, width: 380, maxHeight: 240 })

const hint = computed(() => cgfcHint(cmd.value, term.state))
const items = computed(() => hint.value)
const open = computed(() => !dismissed.value && items.value.length > 0)

/** 日志与命令行跟着设置字号走；字体固定等宽，设置里的字体名不影响到这里。 */
const rootStyle = computed(() => ({ fontSize: `${workspace.settings.fontSize}px` }))

function place(): void {
  const el = input.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  const width = Math.min(460, Math.max(280, rect.width - 30))
  box.value = {
    left: Math.max(10, rect.left - 30),
    bottom: window.innerHeight - rect.top + 6,
    width,
    maxHeight: Math.max(120, rect.top - 14),
  }
}

function keepActiveVisible(): void {
  const el = tips.value?.querySelector('.tip.on') as HTMLElement | null
  el?.scrollIntoView({ block: 'nearest' })
}

watch(open, async value => {
  if (!value) return
  await nextTick()
  place()
})

watch(items, async () => {
  if (!open.value) return
  await nextTick()
  place()
  keepActiveVisible()
})

onMounted(() => window.addEventListener('resize', place))
onBeforeUnmount(() => window.removeEventListener('resize', place))

function scrollToEnd(): void {
  const el = scroller.value
  if (el) el.scrollTop = el.scrollHeight
}

watch(
  () => term.lines.length,
  async () => {
    await nextTick()
    scrollToEnd()
  },
  { immediate: true },
)

function submit(): void {
  const text = cmd.value
  cmd.value = ''
  cursor = -1
  dismissed.value = false
  active.value = 0
  if (term.run(text)) {
    emit('exit')
    return
  }
  void nextTick(scrollToEnd)
}

function prevHistory(): void {
  if (!term.history.length) return
  cursor = cursor < 0 ? term.history.length - 1 : Math.max(0, cursor - 1)
  cmd.value = term.history[cursor] ?? ''
  dismissed.value = false
  active.value = 0
}

function nextHistory(): void {
  if (cursor < 0) return
  cursor += 1
  if (cursor >= term.history.length) {
    cursor = -1
    cmd.value = ''
  } else {
    cmd.value = term.history[cursor] ?? ''
  }
  dismissed.value = false
  active.value = 0
}

function move(step: number): void {
  if (!items.value.length) return
  active.value = (active.value + step + items.value.length) % items.value.length
  void nextTick(keepActiveVisible)
}

/** 把提示里的那一条填进输入框；插入后继续给下一步的提示。 */
function apply(index = active.value): void {
  const item = items.value[index]
  if (!item) return
  cmd.value = item.insert
  active.value = 0
  dismissed.value = false
  void nextTick(() => {
    place()
    const el = input.value
    if (!el) return
    el.focus()
    el.setSelectionRange(el.value.length, el.value.length)
  })
}

function onInput(): void {
  dismissed.value = false
  active.value = 0
  void nextTick(place)
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape') {
    if (!open.value) return
    event.preventDefault()
    dismissed.value = true
    return
  }
  if (open.value) {
    if (event.key === 'ArrowDown') {
      event.preventDefault()
      move(1)
      return
    }
    if (event.key === 'ArrowUp') {
      event.preventDefault()
      move(-1)
      return
    }
    if (event.key === 'Tab') {
      event.preventDefault()
      if (items.value.length) apply()
      return
    }
    if (event.key === 'Enter') {
      event.preventDefault()
      if (items.value.length) apply()
      else submit()
      return
    }
  }
  if (event.key === 'Enter') {
    event.preventDefault()
    submit()
    return
  }
  if (event.key === 'ArrowUp') {
    event.preventDefault()
    prevHistory()
    return
  }
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    nextHistory()
  }
}

function focus(): void {
  input.value?.focus()
}

/** 点空白处聚焦输入框；正在拖选文字时不要抢焦点，否则选不中。 */
function focusIfIdle(): void {
  const selection = window.getSelection()
  if (selection && selection.toString().trim()) return
  focus()
}

defineExpose({ focus })
</script>

<template>
  <div class="term" :style="rootStyle" @click="focusIfIdle">
    <div ref="scroller" class="log">
      <p v-for="(line, i) in term.lines" :key="i" :class="line.kind">
        <span v-if="line.kind === 'in'" class="arrow">›</span>{{ line.text }}
      </p>
    </div>
    <div class="prompt">
      <span class="ps">CGFC&gt;</span>
      <input
        ref="input"
        v-model="cmd"
        class="cmd"
        type="text"
        spellcheck="false"
        autocomplete="off"
        autocapitalize="off"
        aria-label="CGFC 命令"
        @input="onInput"
        @keydown="onKeydown"
      />
    </div>

    <Teleport to="body">
      <div
        v-if="open"
        ref="tips"
        class="tips"
        role="listbox"
        :style="{
          left: `${box.left}px`,
          bottom: `${box.bottom}px`,
          width: `${box.width}px`,
          maxHeight: `${box.maxHeight}px`,
        }"
      >
        <button
          v-for="(item, i) in items"
          :key="item.insert"
          type="button"
          class="tip"
          :class="{ on: i === active }"
          role="option"
          :aria-selected="i === active"
          @mousedown.prevent="apply(i)"
          @mouseenter="active = i"
        >
          <span class="tip-main">{{ item.label }}</span>
          <span class="tip-detail">{{ item.detail }}</span>
        </button>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.term {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  background: var(--fr-surface);
}

/* 终端里的输出允许直接拖选复制，和「输出」页签一致 */
.log {
  flex: 1;
  min-height: 0;
  padding: 8px 14px 6px;
  overflow: auto;
  /* 字体固定等宽；字号继承 .term 上的设置字号。 */
  font-family: Consolas, "Courier New", "Microsoft YaHei UI", monospace;
  font-size: inherit;
  line-height: 1.65;
  user-select: text;
  -webkit-user-select: text;
  cursor: text;
}

.log p {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  color: var(--fr-text);
}

.log p.in {
  color: var(--fr-muted);
}

.log p.in .arrow {
  margin-right: 6px;
  color: var(--fr-primary);
}

.log p.hint,
.log p.err {
  font-size: 0.96em;
}

.log p.hint {
  color: var(--fr-faint);
}

.log p.err {
  color: var(--fr-danger);
}

.prompt {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 0 0 auto;
  /* 高度跟着字号走：小字号仍是 30 px 的横条，字号调大时不裁字。 */
  min-height: 30px;
  padding: 3px 14px;
  border-top: 1px solid var(--fr-border);
  background: var(--fr-surface);
  /* 字体固定等宽；字号继承 .term 上的设置字号。 */
  font-family: Consolas, "Courier New", "Microsoft YaHei UI", monospace;
  font-size: inherit;
}

.ps {
  color: var(--fr-primary-dark);
  font-weight: 600;
  letter-spacing: .02em;
}

.cmd {
  flex: 1;
  min-width: 0;
  /* 行高跟字号，别用固定 px，大字号时会被裁掉上下沿。 */
  height: 1.7em;
  padding: 0;
  border: 0;
  outline: none;
  background: transparent;
  color: var(--fr-text);
  font-family: inherit;
  font-size: inherit;
}

/* 命令提示：贴在输入框上方，↑↓ 切换当前项 */
.tips {
  position: fixed;
  z-index: 60;
  display: flex;
  flex-direction: column;
  padding: 4px;
  border: 1px solid var(--fr-border);
  border-radius: 8px;
  background: var(--fr-surface);
  box-shadow: var(--fr-shadow-lg);
  overflow: auto;
}

.tip {
  display: flex;
  align-items: baseline;
  gap: 10px;
  flex: 0 0 auto;
  padding: 3px 8px;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: var(--fr-text);
  font-family: Consolas, "Courier New", "Microsoft YaHei UI", monospace;
  font-size: 12.5px;
  line-height: 1.5;
  text-align: left;
  white-space: nowrap;
  cursor: pointer;
}

.tip.on {
  background: var(--fr-primary-soft);
}

.tip-main {
  color: var(--fr-primary-dark);
}

.tip-detail {
  min-width: 0;
  color: var(--fr-muted);
  font-family: inherit;
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
