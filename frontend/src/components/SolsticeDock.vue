<script setup lang="ts">
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'

const ui = useUi()
const workspace = useWorkspace()

function run(): void {
  void workspace.runScript()
}
</script>

<template>
  <aside class="dock">
    <div class="head">
      <span class="title">Solstice</span>
      <button class="ask" type="button" title="语法" aria-label="语法" @click="ui.helpOpen = true">?</button>
      <span class="spacer" />
      <button class="fr-icon-btn tiny" type="button" title="收起" @click="ui.solsticeOpen = false">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M9 6l6 6-6 6" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </button>
    </div>
    <div class="tools">
      <button class="fr-btn primary small" type="button" @click="run">执行</button>
      <button class="fr-btn ghost small" type="button" @click="workspace.script = ''">清空</button>
    </div>
    <textarea
      v-model="workspace.script"
      class="code"
      spellcheck="false"
      autocapitalize="off"
      autocomplete="off"
      @keydown.ctrl.enter.prevent="run"
      @keydown.meta.enter.prevent="run"
    />
  </aside>
</template>

<style scoped>
.dock {
  display: flex;
  flex-direction: column;
  width: 330px;
  min-width: 260px;
  border-left: 1px solid var(--fr-border);
  background: var(--fr-surface);
  flex: 0 0 auto;
}

.head {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 36px;
  padding: 0 8px 0 12px;
  border-bottom: 1px solid var(--fr-border);
}

.title {
  font-size: 12.5px;
  font-weight: 650;
  letter-spacing: .2px;
}

.ask {
  display: grid;
  place-items: center;
  width: 18px;
  height: 18px;
  padding: 0;
  border: 1px solid var(--fr-border);
  border-radius: 50%;
  background: transparent;
  color: var(--fr-muted);
  font: inherit;
  font-size: 11.5px;
  font-weight: 600;
  line-height: 1;
  cursor: pointer;
  transition: border-color .13s, color .13s;
}

.ask:hover {
  border-color: var(--fr-primary);
  color: var(--fr-primary);
}

.spacer {
  flex: 1;
}

.tiny {
  width: 26px;
  height: 26px;
}

.tools {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 34px;
  padding: 0 10px;
  border-bottom: 1px solid var(--fr-border);
  background: var(--fr-surface-alt);
}

.small {
  height: 25px;
  padding: 0 11px;
  font-size: 12px;
}

.code {
  flex: 1;
  width: 100%;
  min-height: 0;
  padding: 12px;
  border: 0;
  outline: none;
  resize: none;
  background: var(--fr-surface);
  color: var(--fr-text);
  font-family: Consolas, "Courier New", "Microsoft YaHei UI", monospace;
  font-size: 12.5px;
  line-height: 1.8;
}
</style>
