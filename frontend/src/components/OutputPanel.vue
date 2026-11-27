<script setup lang="ts">
/**
 * 输出窗口：两个页签，「输出」放命令结果，「终端」是 CGFC 命令行。
 * 工具条跟着页签走：输出有复制 / 另存为 / 清空，终端只有清空。
 */
import { computed, nextTick, onMounted, ref } from 'vue'

import { useTerminal } from '../stores/terminal'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import TerminalView from './TerminalView.vue'

const ui = useUi()
const workspace = useWorkspace()
const term = useTerminal()

const tab = computed(() => ui.outputTab)
const output = computed(() => workspace.output)
const termView = ref<InstanceType<typeof TerminalView> | null>(null)

/** 正文字号跟设置走；字体固定等宽，不受设置里的字体影响。 */
const bodyStyle = computed(() => ({ fontSize: `${workspace.settings.fontSize}px` }))

async function setTab(next: 'output' | 'terminal'): Promise<void> {
  ui.outputTab = next
  if (next !== 'terminal') return
  await nextTick()
  termView.value?.focus()
}

function closeTerminal(): void {
  ui.outputOpen = false
}

/** 面板一打开就落在终端页时，光标直接落在命令行上。 */
onMounted(async () => {
  if (tab.value !== 'terminal') return
  await nextTick()
  termView.value?.focus()
})
</script>

<template>
  <section class="output" :style="{ height: `${ui.outputHeight}px` }">
    <div class="head bar-head">
      <div class="tabs" role="tablist" aria-label="输出窗口">
        <button
          class="tab"
          :class="{ on: tab === 'output' }"
          type="button"
          role="tab"
          :aria-selected="tab === 'output'"
          @click="setTab('output')"
        >
          输出
        </button>
        <button
          class="tab"
          :class="{ on: tab === 'terminal' }"
          type="button"
          role="tab"
          :aria-selected="tab === 'terminal'"
          @click="setTab('terminal')"
        >
          终端
        </button>
      </div>
      <span class="spacer" />
      <template v-if="tab === 'output'">
        <button class="fr-btn ghost small" type="button" :disabled="!output.text" @click="workspace.copyOutput()">复制</button>
        <button class="fr-btn ghost small" type="button" :disabled="!output.text" @click="workspace.saveOutputAs()">另存为</button>
        <button class="fr-btn ghost small" type="button" @click="workspace.clearOutput()">清空</button>
      </template>
      <button v-else class="fr-btn ghost small" type="button" @click="term.clear()">清空</button>
      <button class="fr-icon-btn small" type="button" title="收起" @click="ui.outputOpen = false">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M6 9l6 6 6-6" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </button>
    </div>

    <div v-if="tab === 'output'" class="body" :class="{ bad: output.kind === 'error' }" :style="bodyStyle">
      <pre v-if="output.text">{{ output.text }}</pre>
      <p v-else class="empty">暂无输出</p>
    </div>
    <TerminalView v-else ref="termView" @exit="closeTerminal" />
  </section>
</template>

<style scoped>
.output {
  display: flex;
  flex-direction: column;
  border-top: 1px solid var(--fr-border);
  background: var(--fr-surface);
  flex: 0 0 auto;
  min-height: 120px;
}

.head {
  gap: 4px;
  height: 34px;
}

.tabs {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 0 6px;
}

.tab {
  height: 24px;
  padding: 0 10px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--fr-muted);
  font-family: inherit;
  font-size: 12px;
  cursor: pointer;
  transition: background .13s, color .13s;
}

.tab:hover {
  color: var(--fr-primary-dark);
}

.tab.on {
  background: var(--fr-primary-soft);
  color: var(--fr-primary-dark);
  font-weight: 600;
}

.spacer {
  flex: 1;
}

.small {
  height: 25px;
  padding: 0 8px;
  font-size: 12px;
}

.body {
  flex: 1;
  min-height: 0;
  padding: 10px 16px 14px;
  overflow: auto;
  background: var(--fr-surface);
}

.body.bad {
  background: var(--fr-danger-soft);
}

pre {
  margin: 0;
  color: var(--fr-text);
  /* 字体固定等宽；字号继承 .body 上的设置字号。 */
  font-family: Consolas, "Courier New", "Microsoft YaHei UI", monospace;
  font-size: inherit;
  line-height: 1.7;
  white-space: pre-wrap;
  word-break: break-all;
}

.body.bad pre {
  color: var(--fr-danger);
}

.empty {
  margin: 14px 0 0;
  color: var(--fr-faint);
  font-size: inherit;
}
</style>
