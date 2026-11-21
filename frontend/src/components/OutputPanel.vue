<script setup lang="ts">
import { computed } from 'vue'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'

const ui = useUi()
const workspace = useWorkspace()

const output = computed(() => workspace.output)
const isLog = computed(() => output.value.tab === 'log')

function setTab(tab: 'output' | 'log'): void {
  workspace.output = { ...workspace.output, tab }
}
</script>

<template>
  <section class="output" :style="{ height: `${ui.outputHeight}px` }">
    <div class="head">
      <button class="tab" :class="{ on: !isLog }" type="button" @click="setTab('output')">输出</button>
      <button class="tab" :class="{ on: isLog }" type="button" @click="setTab('log')">日志</button>
      <span class="label" :class="{ bad: output.kind === 'error' }">
        {{ isLog ? `共 ${workspace.logs.length} 条` : output.label }}
      </span>
      <span class="spacer" />
      <button v-if="!isLog" class="fr-btn ghost small" type="button" :disabled="!output.text" @click="workspace.copyOutput()">复制</button>
      <button v-if="!isLog" class="fr-btn ghost small" type="button" :disabled="!output.text" @click="workspace.copyOutputToDoc()">存入文档</button>
      <button v-if="!isLog" class="fr-btn ghost small" type="button" :disabled="!output.text" @click="workspace.saveOutputAs()">另存为</button>
      <button class="fr-btn ghost small" type="button" @click="isLog ? workspace.clearLog() : workspace.clearOutput()">清空</button>
      <button class="fr-icon-btn small" type="button" title="收起" @click="ui.outputOpen = false">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M6 9l6 6 6-6" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </button>
    </div>

    <div v-if="!isLog" class="body" :class="{ bad: output.kind === 'error' }">
      <pre v-if="output.text">{{ output.text }}</pre>
      <p v-else class="empty">暂无输出</p>
    </div>
    <div v-else class="body log">
      <p v-for="(line, index) in workspace.logs" :key="index" class="log-line">{{ line }}</p>
      <p v-if="!workspace.logs.length" class="empty">暂无日志</p>
    </div>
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
  display: flex;
  align-items: center;
  gap: 4px;
  height: 34px;
  padding: 0 8px 0 10px;
  border-bottom: 1px solid var(--fr-border);
  background: var(--fr-surface-alt);
  flex: 0 0 auto;
}

.tab {
  height: 24px;
  padding: 0 9px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--fr-muted);
  font-size: 12px;
  cursor: pointer;
}

.tab:hover {
  color: var(--fr-text);
}

.tab.on {
  background: var(--fr-surface);
  color: var(--fr-primary-dark);
  font-weight: 600;
  box-shadow: inset 0 0 0 1px var(--fr-border);
}

.label {
  max-width: 320px;
  margin-left: 6px;
  overflow: hidden;
  color: var(--fr-muted);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.label.bad {
  color: var(--fr-danger);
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
  background: #fffafa;
}

pre {
  margin: 0;
  color: var(--fr-text);
  font-family: Consolas, "Courier New", "Microsoft YaHei UI", monospace;
  font-size: 12.5px;
  line-height: 1.7;
  white-space: pre-wrap;
  word-break: break-all;
}

.body.bad pre {
  color: var(--fr-danger);
}

.body.log {
  padding: 8px 16px 12px;
}

.log-line {
  margin: 0;
  color: var(--fr-muted);
  font-family: Consolas, "Courier New", monospace;
  font-size: 11.5px;
  line-height: 1.8;
  white-space: pre-wrap;
  word-break: break-all;
}

.empty {
  margin: 14px 0 0;
  color: var(--fr-faint);
  font-size: 12.5px;
}
</style>
