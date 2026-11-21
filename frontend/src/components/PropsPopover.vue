<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted } from 'vue'

import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'

const ui = useUi()
const workspace = useWorkspace()

const doc = computed(() => workspace.activeDoc)

function formatSize(bytes: number): string {
  if (!bytes) return '—'
  if (bytes < 1024) return `${bytes} 字节`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB（${bytes} 字节）`
  return `${(bytes / 1024 / 1024).toFixed(2)} MB（${bytes} 字节）`
}

function onPointerDown(event: MouseEvent): void {
  const target = event.target as HTMLElement | null
  if (!target) return
  if (target.closest('.props-pop') || target.closest('.props-toggle')) return
  ui.propsOpen = false
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape') ui.propsOpen = false
}

onMounted(() => {
  document.addEventListener('mousedown', onPointerDown)
  window.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onPointerDown)
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <div class="props-pop" role="dialog" aria-label="文档属性">
    <div class="head">
      <span class="title">文档属性</span>
      <button class="fr-icon-btn tiny" type="button" aria-label="关闭" @click="ui.propsOpen = false">
        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2">
          <path d="M18 6L6 18M6 6l12 12" stroke-linecap="round" />
        </svg>
      </button>
    </div>

    <p v-if="!doc.name" class="empty">未打开文档</p>

    <dl v-else>
      <dt>文件名称</dt>
      <dd>{{ doc.path ? `${doc.name}.txt` : doc.name }}</dd>
      <template v-if="doc.path">
        <dt>文件路径</dt>
        <dd class="path">{{ doc.path }}</dd>
      </template>
      <dt>创建时间</dt>
      <dd>{{ doc.created || '—' }}</dd>
      <dt>修改时间</dt>
      <dd>{{ doc.modified || '—' }}</dd>
      <dt>文件大小</dt>
      <dd>{{ formatSize(doc.size) }}</dd>
      <dt>编码</dt>
      <dd>{{ doc.encoding || '—' }}</dd>
      <dt>内容统计</dt>
      <dd>{{ workspace.stats.chars }} 字符 · {{ workspace.stats.lines }} 行 · {{ workspace.stats.items < 0 ? '—' : workspace.stats.items }} 项</dd>
    </dl>
  </div>
</template>

<style scoped>
.props-pop {
  position: fixed;
  right: 10px;
  bottom: calc(var(--fr-status-h) + 8px);
  z-index: 30;
  width: 330px;
  padding: 10px 12px 12px;
  border: 1px solid var(--fr-border);
  border-radius: 12px;
  background: var(--fr-surface);
  box-shadow: var(--fr-shadow-lg);
  animation: props-pop .13s ease-out;
  transform-origin: bottom right;
}

@keyframes props-pop {
  from {
    opacity: 0;
    transform: translateY(4px);
  }
}

.head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}

.title {
  flex: 1;
  color: var(--fr-text);
  font-size: 12.5px;
  font-weight: 650;
}

.tiny {
  width: 22px;
  height: 22px;
}

.empty {
  margin: 4px 0 2px;
  color: var(--fr-faint);
  font-size: 12px;
}

dl {
  display: grid;
  grid-template-columns: 62px minmax(0, 1fr);
  gap: 7px 12px;
  margin: 0;
  align-items: baseline;
}

dt {
  color: var(--fr-muted);
  font-size: 11.5px;
  white-space: nowrap;
}

dd {
  margin: 0;
  overflow-wrap: anywhere;
  color: var(--fr-text);
  font-size: 12px;
}

dd.path {
  color: var(--fr-muted);
  font-family: Consolas, "Courier New", monospace;
  font-size: 11.5px;
}
</style>
