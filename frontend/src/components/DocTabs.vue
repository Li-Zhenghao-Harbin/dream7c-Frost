<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'

import { useWorkspace } from '../stores/workspace'

const workspace = useWorkspace()
const scroller = ref<HTMLElement | null>(null)

function isOn(index: number): boolean {
  return workspace.docIndexOf(workspace.active) === index
}

function pick(index: number): void {
  workspace.activateDoc(index)
}

function close(index: number, event: MouseEvent): void {
  event.preventDefault()
  event.stopPropagation()
  void workspace.closeDoc(index)
}

function wheel(event: WheelEvent): void {
  const el = scroller.value
  if (!el) return
  if (el.scrollWidth <= el.clientWidth) return
  event.preventDefault()
  el.scrollLeft += event.deltaY + event.deltaX
}

// 切换文档后把活动标签滚进可视区，标签多到溢出时不会「消失」。
watch(
  () => [workspace.docIndexOf(workspace.active), workspace.docs.length] as const,
  async () => {
    await nextTick()
    const el = scroller.value
    if (!el) return
    const tab = el.querySelector<HTMLElement>('.tab.on')
    tab?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
  },
)
</script>

<template>
  <div class="tabbar">
    <div ref="scroller" class="scroller" @wheel="wheel">
      <button
        v-for="(doc, index) in workspace.docs"
        :key="doc.id"
        class="tab"
        :class="{ on: isOn(index) }"
        type="button"
        :title="doc.path || doc.name"
        @click="pick(index)"
        @mousedown.middle.prevent="close(index, $event)"
        @auxclick.middle.prevent="close(index, $event)"
      >
        <span class="name">{{ doc.name }}</span>
        <span v-if="doc.dirty" class="dot" />
        <span class="close" role="button" aria-label="关闭" @click="close(index, $event)">
          <svg width="9" height="9" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3">
            <path d="M18 6L6 18M6 6l12 12" stroke-linecap="round" />
          </svg>
        </span>
      </button>
      <span v-if="!workspace.docs.length" class="hint">未打开文档</span>
    </div>

    <span class="spacer" />
    <span v-if="workspace.activeDoc.name" class="encoding">{{ workspace.activeDoc.encoding || '—' }}</span>
  </div>
</template>

<style scoped>
.tabbar {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 36px;
  padding: 0 10px;
  border-bottom: 1px solid var(--fr-border);
  background: var(--fr-surface-alt);
  flex: 0 0 auto;
}

.scroller {
  display: flex;
  align-items: center;
  gap: 3px;
  min-width: 0;
  overflow-x: auto;
  overflow-y: hidden;
  scrollbar-width: none;
}

.scroller::-webkit-scrollbar {
  height: 0;
}

.tab {
  display: flex;
  align-items: center;
  gap: 6px;
  max-width: 200px;
  height: 26px;
  padding: 0 7px 0 10px;
  border: 1px solid transparent;
  border-radius: 7px;
  background: transparent;
  color: var(--fr-muted);
  font-size: 12.5px;
  cursor: pointer;
  flex: 0 0 auto;
  transition: background .12s, color .12s, border-color .12s;
}

.tab:hover {
  background: var(--fr-surface);
  color: var(--fr-text);
}

.tab.on {
  border-color: #cfe0f7;
  background: var(--fr-surface);
  color: var(--fr-primary-dark);
  font-weight: 600;
  box-shadow: var(--fr-shadow);
}

.name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dot {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--fr-warn);
  flex: 0 0 auto;
}

.close {
  display: grid;
  place-items: center;
  width: 16px;
  height: 16px;
  border-radius: 4px;
  color: var(--fr-faint);
  opacity: 0;
  flex: 0 0 auto;
  transition: opacity .12s, background .12s, color .12s;
}

.tab:hover .close,
.tab.on .close {
  opacity: 1;
}

.close:hover {
  background: var(--fr-primary-soft);
  color: var(--fr-primary-dark);
}

.hint {
  margin: 0;
  padding-left: 2px;
  color: var(--fr-faint);
  font-size: 12.5px;
}

.spacer {
  flex: 1;
}

.encoding {
  color: var(--fr-faint);
  font-size: 11px;
  flex: 0 0 auto;
}
</style>
