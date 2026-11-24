<script setup lang="ts">
import { computed } from 'vue'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'

const ui = useUi()
const workspace = useWorkspace()

const output = computed(() => workspace.output)
</script>

<template>
  <section class="output" :style="{ height: `${ui.outputHeight}px` }">
    <div class="head">
      <span class="title">输出</span>
      <span class="spacer" />
      <button class="fr-btn ghost small" type="button" :disabled="!output.text" @click="workspace.copyOutput()">复制</button>
      <button class="fr-btn ghost small" type="button" :disabled="!output.text" @click="workspace.saveOutputAs()">另存为</button>
      <button class="fr-btn ghost small" type="button" @click="workspace.clearOutput()">清空</button>
      <button class="fr-icon-btn small" type="button" title="收起" @click="ui.outputOpen = false">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M6 9l6 6 6-6" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </button>
    </div>

    <div class="body" :class="{ bad: output.kind === 'error' }">
      <pre v-if="output.text">{{ output.text }}</pre>
      <p v-else class="empty">暂无输出</p>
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

.title {
  padding: 0 9px;
  color: var(--fr-primary-dark);
  font-size: 12px;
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
  font-family: Consolas, "Courier New", "Microsoft YaHei UI", monospace;
  font-size: 12.5px;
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
  font-size: 12.5px;
}
</style>
