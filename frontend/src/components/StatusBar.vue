<script setup lang="ts">
import { computed } from 'vue'
import { useUi } from '../stores/ui'
import { useWorkspace, type Layout } from '../stores/workspace'

const ui = useUi()
const workspace = useWorkspace()

const doc = computed(() => workspace.activeDoc)
const items = computed(() => (workspace.stats.items < 0 ? '—' : String(workspace.stats.items)))
const state = computed(() => {
  if (!doc.value.name) return { text: '—', kind: 'idle' }
  return doc.value.dirty ? { text: '未保存', kind: 'warn' } : { text: '已保存', kind: 'ok' }
})

const layouts: { key: Layout; label: string }[] = [
  { key: 'single', label: '单文档' },
  { key: 'horizontal', label: '横向分栏' },
  { key: 'vertical', label: '纵向分栏' },
]

function setLayout(next: Layout): void {
  workspace.setLayout(next)
}
</script>

<template>
  <footer class="status">
    <span class="path" :title="workspace.settings.folderPath">{{ workspace.settings.folderPath || '未设置目录' }}</span>
    <span class="sep" />
    <span>{{ workspace.files.length }} 个文件</span>
    <span class="spacer" />
    <template v-if="doc.name">
      <span>行 {{ workspace.caret.line }} 列 {{ workspace.caret.col }}</span>
      <span class="sep" />
      <span>字符 {{ workspace.stats.chars }}</span>
      <span class="sep" />
      <span>项 {{ items }}</span>
      <span class="sep" />
      <span>{{ doc.encoding || '—' }}</span>
      <span class="pill" :class="state.kind">{{ state.text }}</span>
    </template>
    <span v-else class="pill idle">未打开文档</span>

    <div class="seg" role="group" aria-label="文档布局">
      <button
        v-for="item in layouts"
        :key="item.key"
        class="seg-btn"
        :class="{ on: workspace.layout === item.key }"
        type="button"
        :title="item.label"
        :aria-label="item.label"
        @click="setLayout(item.key)"
      >
        <svg v-if="item.key === 'single'" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
          <rect x="3.6" y="5" width="16.8" height="14" rx="2" />
        </svg>
        <svg v-else-if="item.key === 'horizontal'" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
          <rect x="3.6" y="4" width="16.8" height="6.6" rx="1.6" />
          <rect x="3.6" y="13.4" width="16.8" height="6.6" rx="1.6" />
        </svg>
        <svg v-else width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
          <rect x="3.6" y="4" width="6.6" height="16" rx="1.6" />
          <rect x="13.8" y="4" width="6.6" height="16" rx="1.6" />
        </svg>
      </button>
    </div>

    <button class="chip" :class="{ on: ui.readonly }" type="button" title="只读" @click="ui.readonly = !ui.readonly">
      <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <rect x="5" y="11" width="14" height="9" rx="2" />
        <path d="M8.5 11V8a3.5 3.5 0 0 1 7 0v3" stroke-linecap="round" />
      </svg>
      只读
    </button>
    <button class="chip" :class="{ on: workspace.settings.wordWrap }" type="button" title="自动换行" @click="workspace.toggleWordWrap()">
      <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <path d="M4 6h11a4 4 0 0 1 0 8H8" stroke-linecap="round" />
        <path d="M10.5 10.5L7.5 14l3 3.5" stroke-linecap="round" stroke-linejoin="round" />
      </svg>
      自动换行
    </button>
    <button
      class="chip props-toggle"
      :class="{ on: ui.propsOpen }"
      type="button"
      title="文档属性"
      @click="ui.propsOpen = !ui.propsOpen"
    >
      <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <circle cx="12" cy="12" r="9" />
        <path d="M12 11v5.5M12 7.8v.4" stroke-linecap="round" />
      </svg>
      属性
    </button>

    <button class="toggle" type="button" :class="{ on: ui.outputOpen }" @click="ui.outputOpen = !ui.outputOpen">
      输出
    </button>
  </footer>
</template>

<style scoped>
.status {
  display: flex;
  align-items: center;
  gap: 10px;
  height: var(--fr-status-h);
  padding: 0 12px;
  border-top: 1px solid var(--fr-border);
  background: var(--fr-surface);
  color: var(--fr-muted);
  font-size: 11.5px;
  flex: 0 0 auto;
  white-space: nowrap;
}

.path {
  max-width: 32vw;
  overflow: hidden;
  text-overflow: ellipsis;
  direction: rtl;
  text-align: left;
}

.sep {
  width: 1px;
  height: 12px;
  background: var(--fr-border);
  flex: 0 0 auto;
}

.spacer {
  flex: 1;
}

.pill {
  display: inline-flex;
  align-items: center;
  height: 19px;
  padding: 0 8px;
  border-radius: 999px;
  background: var(--fr-surface-alt);
  font-size: 11px;
}

.pill.ok {
  background: #f0fdf4;
  color: #15803d;
}

.pill.warn {
  background: #fffbeb;
  color: var(--fr-warn);
}

.pill.idle {
  color: var(--fr-faint);
}

.seg {
  display: inline-flex;
  gap: 1px;
  padding: 1px;
  border: 1px solid var(--fr-border);
  border-radius: 7px;
  background: var(--fr-surface-alt);
  flex: 0 0 auto;
}

.seg-btn {
  display: inline-grid;
  place-items: center;
  width: 22px;
  height: 18px;
  padding: 0;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: var(--fr-faint);
  cursor: pointer;
  transition: background .13s, color .13s, box-shadow .13s;
}

.seg-btn:hover {
  color: var(--fr-primary);
}

.seg-btn.on {
  background: var(--fr-surface);
  color: var(--fr-primary-dark);
  box-shadow: var(--fr-shadow);
}

.chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 19px;
  padding: 0 7px;
  border: 1px solid transparent;
  border-radius: 999px;
  background: transparent;
  color: var(--fr-muted);
  font-size: 11px;
  cursor: pointer;
  flex: 0 0 auto;
}

.chip:hover {
  color: var(--fr-primary);
}

.chip.on {
  border-color: #cfe0f7;
  background: var(--fr-primary-soft);
  color: var(--fr-primary-dark);
}

.toggle {
  height: 19px;
  padding: 0 9px;
  border: 1px solid var(--fr-border);
  border-radius: 999px;
  background: var(--fr-surface);
  color: var(--fr-muted);
  font-size: 11px;
  cursor: pointer;
  flex: 0 0 auto;
}

.toggle:hover {
  border-color: var(--fr-primary);
  color: var(--fr-primary);
}

.toggle.on {
  border-color: #cfe0f7;
  background: var(--fr-primary-soft);
  color: var(--fr-primary-dark);
}
</style>
