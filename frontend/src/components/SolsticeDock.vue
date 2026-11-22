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
  <aside class="dock" :style="{ width: `${ui.solsticeWidth}px` }">
    <div class="tools">
      <button class="fr-btn primary small" type="button" @click="run">执行</button>
      <button class="fr-btn ghost small" type="button" @click="workspace.script = ''">清空</button>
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
  </aside>
</template>

<style scoped>
.dock {
  display: flex;
  flex-direction: column;
  min-width: 240px;
  max-width: min(600px, 55vw);
  /* 比常规分隔线深一档：右侧面板与编辑区同处白色系，浅线在视觉上会糊成一片。 */
  border-left: 1px solid var(--fr-border-strong);
  background: var(--fr-bg);
  flex: 0 0 auto;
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
  /* 与编辑组标签栏（DocTabs .tabbar）同高，两条横条在视线上对齐。 */
  height: 36px;
  padding: 0 8px 0 10px;
  border-bottom: 1px solid var(--fr-border);
  background: var(--fr-surface-alt);
  flex: 0 0 auto;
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
  /* 与编辑面的纯白拉开一档，左侧 1 px 边框才不会看着像一根浮线。 */
  background: var(--fr-bg);
  color: var(--fr-text);
  font-family: Consolas, "Courier New", "Microsoft YaHei UI", monospace;
  font-size: 12.5px;
  line-height: 1.8;
}
</style>
