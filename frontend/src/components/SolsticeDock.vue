<script setup lang="ts">
import { computed } from 'vue'

import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'

const ui = useUi()
const workspace = useWorkspace()

/** 只跟字号走；字体固定等宽，设置里的字体名不影响到这块。 */
const codeStyle = computed(() => ({ fontSize: `${workspace.settings.fontSize}px` }))

function run(): void {
  void workspace.runScript()
}
</script>

<template>
  <aside class="dock" :style="{ width: `${ui.solsticeWidth}px` }">
    <div class="tools bar-head">
      <button class="fr-btn primary small" type="button" @click="run">执行</button>
      <span class="spacer" />
      <button class="fr-btn ghost small" type="button" @click="workspace.script = ''">清空</button>
      <button class="fr-icon-btn tiny" type="button" title="收起" @click="ui.solsticeOpen = false">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M9 6l6 6-6 6" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </button>
    </div>
    <textarea
      v-model="workspace.script"
      class="code"
      :style="codeStyle"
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
  background: var(--fr-surface);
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
  gap: 6px;
  /* 与编辑组标签栏（DocTabs .tabbar）同高，两条横条在视线上对齐。 */
  height: 36px;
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
  /* 与编辑面同色，中间只靠面板左侧那 1 px 边框分隔。 */
  background: var(--fr-surface);
  color: var(--fr-text);
  /* 字体名固定等宽；字号由设置里的字号决定（行内 style 注入）。 */
  font-family: Consolas, "Courier New", "Microsoft YaHei UI", monospace;
  line-height: 1.8;
}
</style>
