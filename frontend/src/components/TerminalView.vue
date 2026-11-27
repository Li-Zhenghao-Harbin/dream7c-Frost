<script setup lang="ts">
/**
 * 终端：一行一条 CGFC 命令，回车执行，↑↓ 翻历史，输出按行追加。
 */
import { nextTick, ref, watch } from 'vue'

import { useTerminal } from '../stores/terminal'

const emit = defineEmits<{ (e: 'exit'): void }>()

const term = useTerminal()
const cmd = ref('')
const scroller = ref<HTMLElement | null>(null)
const input = ref<HTMLInputElement | null>(null)

/** 历史游标：等于 history.length 时表示正在输入新命令。 */
let cursor = -1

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
}

function nextHistory(): void {
  if (cursor < 0) return
  cursor += 1
  if (cursor >= term.history.length) {
    cursor = -1
    cmd.value = ''
    return
  }
  cmd.value = term.history[cursor] ?? ''
}

function focus(): void {
  input.value?.focus()
}

defineExpose({ focus })
</script>

<template>
  <div class="term" @click="focus">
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
        @keydown.enter.prevent="submit"
        @keydown.up.prevent="prevHistory"
        @keydown.down.prevent="nextHistory"
      />
    </div>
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

.log {
  flex: 1;
  min-height: 0;
  padding: 8px 14px 6px;
  overflow: auto;
  font-family: Consolas, "Courier New", "Microsoft YaHei UI", monospace;
  font-size: 12.5px;
  line-height: 1.65;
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
  font-size: 12px;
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
  height: 30px;
  padding: 0 14px;
  border-top: 1px solid var(--fr-border);
  background: var(--fr-surface);
  font-family: Consolas, "Courier New", "Microsoft YaHei UI", monospace;
  font-size: 12.5px;
}

.ps {
  color: var(--fr-primary-dark);
  font-weight: 600;
  letter-spacing: .02em;
}

.cmd {
  flex: 1;
  min-width: 0;
  height: 24px;
  padding: 0;
  border: 0;
  outline: none;
  background: transparent;
  color: var(--fr-text);
  font-family: inherit;
  font-size: inherit;
}
</style>
