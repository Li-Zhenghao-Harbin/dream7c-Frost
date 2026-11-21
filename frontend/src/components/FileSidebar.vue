<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import type { FileEntry } from '../types'

const ui = useUi()
const workspace = useWorkspace()

const query = ref('')
const menu = ref<{ entry: FileEntry; x: number; y: number } | null>(null)
const listEl = ref<HTMLElement | null>(null)

const filtered = computed(() => {
  const keyword = query.value.trim().toLowerCase()
  if (!keyword) return workspace.files
  return workspace.files.filter(file => file.name.toLowerCase().includes(keyword))
})

const currentPath = computed(() => workspace.activeDoc.path)

const folderLabel = computed(() => {
  const path = workspace.settings.folderPath
  if (!path) return '未设置目录'
  const parts = path.split(/[\\/]/).filter(Boolean)
  return parts.slice(-2).join(' / ')
})

function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

function pick(file: FileEntry): void {
  ui.selected = file
  void workspace.openFile(file.path)
}

function openMenu(event: MouseEvent, file: FileEntry): void {
  ui.selected = file
  const x = Math.min(event.clientX, window.innerWidth - 190)
  const y = Math.min(event.clientY, window.innerHeight - 330)
  menu.value = { entry: file, x, y }
}

function closeMenu(): void {
  menu.value = null
}

function act(action: 'open' | 'save' | 'saveAs' | 'rename' | 'delete' | 'duplicate' | 'reveal' | 'path'): void {
  const entry = menu.value?.entry
  closeMenu()
  if (!entry) return
  switch (action) {
    case 'open':
      ui.selected = entry
      void workspace.openFile(entry.path)
      break
    case 'save':
      void workspace.save()
      break
    case 'saveAs':
      void workspace.saveAs()
      break
    case 'rename':
      ui.renameTarget = entry
      break
    case 'delete':
      void workspace.deleteFile(entry)
      break
    case 'duplicate':
      void workspace.duplicateFile(entry)
      break
    case 'reveal':
      void workspace.reveal(entry)
      break
    case 'path':
      void workspace.copyPath(entry)
      break
  }
}

function move(delta: number): void {
  if (!filtered.value.length) return
  const index = filtered.value.findIndex(file => file.path === ui.selected?.path)
  const next = index < 0 ? 0 : (index + delta + filtered.value.length) % filtered.value.length
  ui.selected = filtered.value[next]
  listEl.value?.querySelector<HTMLElement>(`[data-path="${CSS.escape(filtered.value[next].path)}"]`)?.scrollIntoView({ block: 'nearest' })
}

function onKey(event: KeyboardEvent): void {
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    move(1)
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    move(-1)
  } else if (event.key === 'Enter') {
    if (ui.selected) pick(ui.selected)
  } else if (event.key === 'Delete') {
    if (ui.selected) void workspace.deleteFile(ui.selected)
  }
}

watch(
  () => workspace.files,
  files => {
    if (ui.selected && !files.some(file => file.path === ui.selected?.path)) {
      ui.selected = null
    }
  },
)

onMounted(() => document.addEventListener('mousedown', closeMenu))
onBeforeUnmount(() => document.removeEventListener('mousedown', closeMenu))
</script>

<template>
  <aside class="sidebar" :style="{ width: `${ui.sidebarWidth}px` }">
    <div class="search">
      <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <circle cx="11" cy="11" r="6.4" />
        <path d="M16 16l4.6 4.6" stroke-linecap="round" />
      </svg>
      <input
        id="file-search"
        v-model="query"
        class="search-input"
        placeholder="搜索"
        spellcheck="false"
        @keydown.down.prevent="move(1)"
        @keydown.up.prevent="move(-1)"
        @keydown.enter.prevent="ui.selected && pick(ui.selected)"
        @keydown.esc="query = ''"
      />
      <button class="fr-icon-btn tiny" type="button" title="添加文件" @click="ui.openAdd('new')">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1">
          <path d="M12 5v14M5 12h14" stroke-linecap="round" />
        </svg>
      </button>
    </div>

    <div ref="listEl" class="list" tabindex="0" @keydown="onKey">
      <button
        v-for="file in filtered"
        :key="file.path"
        class="row"
        :class="{ on: currentPath === file.path, picked: ui.selected?.path === file.path }"
        type="button"
        :data-path="file.path"
        @click="pick(file)"
        @contextmenu.prevent="openMenu($event, file)"
      >
        <span class="row-name">{{ file.name }}</span>
        <span class="row-size">{{ formatSize(file.size) }}</span>
      </button>
      <p v-if="!filtered.length" class="empty">没有文件</p>
    </div>

    <button class="foot" type="button" @click="ui.settingsOpen = true">
      <span class="folder">{{ folderLabel }}</span>
      <span class="count">{{ workspace.files.length }}</span>
    </button>

    <Teleport to="body">
      <div v-if="menu" class="ctx" :style="{ left: `${menu.x}px`, top: `${menu.y}px` }" @mousedown.stop>
        <button type="button" @click="act('open')">打开</button>
        <button type="button" @click="act('save')">保存</button>
        <button type="button" @click="act('saveAs')">另存为</button>
        <span class="ctx-sep" />
        <button type="button" @click="act('rename')">重命名</button>
        <button type="button" @click="act('duplicate')">复制副本</button>
        <button type="button" @click="act('path')">复制路径</button>
        <button type="button" @click="act('reveal')">定位</button>
        <span class="ctx-sep" />
        <button class="danger" type="button" @click="act('delete')">删除</button>
      </div>
    </Teleport>
  </aside>
</template>

<style scoped>
.sidebar {
  display: flex;
  flex-direction: column;
  min-width: 200px;
  border-right: 1px solid var(--fr-border);
  background: var(--fr-surface);
  flex: 0 0 auto;
}

.search {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 10px 10px 8px 12px;
  color: var(--fr-faint);
}

.search-input {
  flex: 1;
  min-width: 0;
  height: 28px;
  padding: 0 4px;
  border: 0;
  border-bottom: 1px solid var(--fr-border);
  background: transparent;
  color: var(--fr-text);
  font-size: 13px;
  outline: none;
}

.search-input:focus {
  border-bottom-color: var(--fr-primary);
}

.tiny {
  width: 26px;
  height: 26px;
}

.list {
  flex: 1;
  min-height: 0;
  padding: 2px 8px 10px;
  overflow: auto;
  outline: none;
}

.row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  height: 32px;
  padding: 0 9px;
  border: 1px solid transparent;
  border-radius: 7px;
  background: transparent;
  color: var(--fr-text);
  font-size: 13px;
  text-align: left;
  cursor: pointer;
}

.row:hover {
  background: var(--fr-surface-alt);
}

.row.picked {
  border-color: var(--fr-border);
}

.row.on {
  border-color: #cfe0f7;
  background: var(--fr-primary-soft);
  color: var(--fr-primary-dark);
  font-weight: 600;
}

.row-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.row-size {
  flex: 0 0 auto;
  color: var(--fr-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}

.empty {
  margin: 26px 0 0;
  color: var(--fr-faint);
  font-size: 12.5px;
  text-align: center;
}

.foot {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 38px;
  padding: 0 12px;
  border: 0;
  border-top: 1px solid var(--fr-border);
  background: var(--fr-surface-alt);
  color: var(--fr-muted);
  font-size: 11.5px;
  cursor: pointer;
  text-align: left;
}

.foot:hover {
  color: var(--fr-primary);
}

.folder {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.count {
  flex: 0 0 auto;
  font-variant-numeric: tabular-nums;
}

.ctx {
  position: fixed;
  z-index: 60;
  width: 182px;
  padding: 5px;
  border: 1px solid var(--fr-border);
  border-radius: 10px;
  background: var(--fr-surface);
  box-shadow: var(--fr-shadow-lg);
}

.ctx button {
  display: block;
  width: 100%;
  padding: 7px 9px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--fr-text);
  font: inherit;
  font-size: 12.5px;
  text-align: left;
  cursor: pointer;
}

.ctx button:hover {
  background: var(--fr-primary-soft);
  color: var(--fr-primary-dark);
}

.ctx button.danger:hover {
  background: var(--fr-danger-soft);
  color: var(--fr-danger);
}

.ctx-sep {
  display: block;
  height: 1px;
  margin: 4px 6px;
  background: var(--fr-border);
}
</style>
