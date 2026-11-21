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
      <span class="spacer" />
      <button class="fr-icon-btn tiny" type="button" title="收起" @click="ui.solsticeOpen = false">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M9 6l6 6-6 6" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </button>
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
    <div class="foot">
      <button class="fr-btn ghost small" type="button" @click="ui.helpOpen = true">语法</button>
      <span class="spacer" />
      <button class="fr-btn primary small" type="button" @click="run">执行</button>
    </div>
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

.spacer {
  flex: 1;
}

.tiny {
  width: 26px;
  height: 26px;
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

.foot {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 42px;
  padding: 0 10px;
  border-top: 1px solid var(--fr-border);
  background: var(--fr-surface-alt);
}

.small {
  height: 27px;
  padding: 0 10px;
  font-size: 12px;
}
</style>
