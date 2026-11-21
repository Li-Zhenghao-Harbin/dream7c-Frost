<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { buildFileTree, flattenTree, searchRows, type TreeRow } from '../fileTree'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import type { FileEntry } from '../types'

const ui = useUi()
const workspace = useWorkspace()

const query = ref('')
const menu = ref<{ entry: FileEntry; x: number; y: number } | null>(null)
const listEl = ref<HTMLElement | null>(null)
const collapsed = ref<Set<string>>(new Set())
const focused = ref('')

const tree = computed(() => buildFileTree(workspace.files, workspace.settings.folderPath))
const rows = computed<TreeRow[]>(() =>
  query.value.trim()
    ? searchRows(workspace.files, workspace.settings.folderPath, query.value)
    : flattenTree(tree.value, collapsed.value),
)

const currentPath = computed(() => workspace.activeDoc.path)

function dirOf(filePath: string): string {
  const cut = Math.max(filePath.lastIndexOf('\\'), filePath.lastIndexOf('/'))
  return cut > 0 ? filePath.slice(0, cut) : ''
}

function isOpen(row: TreeRow): boolean {
  return !collapsed.value.has(row.node.path)
}

function toggle(path: string): void {
  const next = new Set(collapsed.value)
  if (next.has(path)) next.delete(path)
  else next.add(path)
  collapsed.value = next
}

function pick(entry: FileEntry): void {
  ui.selected = entry
  ui.selectedDir = dirOf(entry.path)
  void workspace.openFile(entry.path)
}

function focusRow(row: TreeRow): void {
  focused.value = row.node.path
  ui.selectedDir = row.node.dir ? row.node.path : dirOf(row.node.path)
  if (row.node.entry) ui.selected = row.node.entry
}

function activate(row: TreeRow): void {
  focusRow(row)
  if (row.node.dir) {
    toggle(row.node.path)
    return
  }
  if (row.node.entry) pick(row.node.entry)
}

function openMenu(event: MouseEvent, entry: FileEntry): void {
  ui.selected = entry
  ui.selectedDir = dirOf(entry.path)
  focused.value = entry.path
  const x = Math.min(event.clientX, window.innerWidth - 190)
  const y = Math.min(event.clientY, window.innerHeight - 330)
  menu.value = { entry, x, y }
}

/** 新建文件前把目标目录的整条路径展开，免得文件落在折叠的目录里看不见。 */
function createHere(): void {
  const target = ui.selectedDir.toLowerCase()
  if (target) {
    const next = new Set<string>()
    for (const path of collapsed.value) {
      const lower = path.toLowerCase()
      if (lower === target || target.startsWith(`${lower}\\`) || target.startsWith(`${lower}/`)) continue
      next.add(path)
    }
    collapsed.value = next
  }
  void workspace.createNewFile()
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
  if (!rows.value.length) return
  const index = rows.value.findIndex(row => row.node.path === focused.value)
  const next = index < 0 ? 0 : (index + delta + rows.value.length) % rows.value.length
  const row = rows.value[next]
  focusRow(row)
  listEl.value?.querySelector<HTMLElement>(`[data-path="${CSS.escape(row.node.path)}"]`)?.scrollIntoView({ block: 'nearest' })
}

function focusedRow(): TreeRow | null {
  return rows.value.find(row => row.node.path === focused.value) ?? null
}

function activateFocused(): void {
  const row = focusedRow() ?? rows.value[0] ?? null
  if (row) activate(row)
}

function onKey(event: KeyboardEvent): void {
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    move(1)
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    move(-1)
  } else if (event.key === 'ArrowRight') {
    const row = focusedRow()
    if (row?.node.dir && !isOpen(row)) {
      event.preventDefault()
      toggle(row.node.path)
    }
  } else if (event.key === 'ArrowLeft') {
    const row = focusedRow()
    if (row?.node.dir && isOpen(row)) {
      event.preventDefault()
      toggle(row.node.path)
    }
  } else if (event.key === 'Enter') {
    event.preventDefault()
    activateFocused()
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
    if (focused.value && !files.some(file => file.path === focused.value)) {
      focused.value = ''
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
        @keydown.enter.prevent="activateFocused()"
        @keydown.esc="query = ''"
      />
      <button class="fr-icon-btn tiny" type="button" title="新建文件" @click="createHere()">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1">
          <path d="M12 5v14M5 12h14" stroke-linecap="round" />
        </svg>
      </button>
    </div>

    <div ref="listEl" class="list" tabindex="0" @keydown="onKey">
      <button
        v-for="row in rows"
        :key="row.node.path"
        class="row"
        :class="{
          dir: row.node.dir,
          on: currentPath === row.node.path,
          picked: focused === row.node.path,
        }"
        type="button"
        :data-path="row.node.path"
        :style="{ paddingLeft: `${8 + row.depth * 14}px` }"
        @click="activate(row)"
        @contextmenu.prevent="row.node.entry && openMenu($event, row.node.entry)"
      >
        <span class="chev" :class="{ open: row.node.dir && isOpen(row) }">
          <svg
            v-if="row.node.dir"
            width="9"
            height="9"
            viewBox="0 0 10 10"
            fill="none"
            stroke="currentColor"
            stroke-width="1.5"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M3.4 1.6L6.8 5l-3.4 3.4" />
          </svg>
        </span>
        <svg
          v-if="row.node.dir"
          class="glyph folder"
          width="13"
          height="13"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.7"
        >
          <path d="M3.5 7.4a1.6 1.6 0 0 1 1.6-1.6h3.6l1.7 2h8.5a1.6 1.6 0 0 1 1.6 1.6v7.8a1.6 1.6 0 0 1-1.6 1.6H5.1a1.6 1.6 0 0 1-1.6-1.6z" />
        </svg>
        <svg
          v-else
          class="glyph"
          width="13"
          height="13"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.7"
        >
          <path d="M6.5 3.5h7l4.5 4.5v12.5h-11.5z" stroke-linejoin="round" />
          <path d="M13.5 3.5V8h4.5" stroke-linejoin="round" />
        </svg>
        <span class="row-name">{{ row.node.name }}</span>
        <span v-if="row.hint" class="row-hint">{{ row.hint }}</span>
      </button>
      <p v-if="!rows.length" class="empty">{{ query.trim() ? '没有匹配' : '没有文件' }}</p>
    </div>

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
  gap: 6px;
  width: 100%;
  height: 30px;
  padding: 0 9px 0 0;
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

.row.dir {
  color: var(--fr-muted);
}

.row.dir:hover {
  color: var(--fr-text);
}

.chev {
  display: inline-grid;
  place-items: center;
  width: 9px;
  flex: 0 0 auto;
  color: var(--fr-faint);
  transition: transform .13s;
}

.chev.open {
  transform: rotate(90deg);
}

.glyph {
  flex: 0 0 auto;
  color: var(--fr-faint);
}

.glyph.folder {
  color: var(--fr-primary);
}

.row.on .glyph.folder,
.row.on .glyph {
  color: var(--fr-primary-dark);
}

.row-name {
  flex: 0 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.row-hint {
  margin-left: auto;
  flex: 0 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding-left: 8px;
  color: var(--fr-faint);
  font-size: 11px;
}

.empty {
  margin: 26px 0 0;
  color: var(--fr-faint);
  font-size: 12.5px;
  text-align: center;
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
