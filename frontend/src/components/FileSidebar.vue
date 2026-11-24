<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { buildFileTree, dirKey, dirPathKey, flattenTree, searchRows, type TreeRow } from '../fileTree'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import type { FileEntry } from '../types'

const ui = useUi()
const workspace = useWorkspace()

const query = ref('')
/** 右键菜单：文件行给整组文件操作，文件夹行给目录操作，空白处只给新建。 */
type MenuState =
  | { kind: 'file'; entry: FileEntry; x: number; y: number }
  | { kind: 'dir'; dir: string; root: boolean; x: number; y: number }
const menu = ref<MenuState | null>(null)
const listEl = ref<HTMLElement | null>(null)
const collapsed = ref<Set<string>>(new Set())
const focused = ref('')
/** 正在拖的文件路径，drop 前一直保留，方便统计整批。 */
const dragging = ref<string[]>([])
const drop = ref<{ path: string; pos: 'before' | 'after' | 'inside' | 'root' } | null>(null)
/** 窗口外文件拖进来时的落点目录：文件夹行即自身，文件行取其所在目录，空白处为工作目录。 */
const externalDir = ref('')
/** 鼠标正悬停的那一行，只给这一行画落点提示。 */
const externalRow = ref('')
const externalRoot = computed(
  () =>
    Boolean(externalDir.value) &&
    !externalRow.value &&
    externalDir.value.toLowerCase() === workspace.settings.folderPath.toLowerCase(),
)

const tree = computed(() => buildFileTree(workspace.files, workspace.folders, workspace.settings.folderPath))
const rows = computed<TreeRow[]>(() =>
  query.value.trim()
    ? searchRows(workspace.files, workspace.settings.folderPath, query.value)
    : flattenTree(tree.value, collapsed.value),
)

const currentPath = computed(() => workspace.activeDoc.path)

/**
 * 切换文本框 / 标签后，文件栏的焦点与选中跟着当前文档走。
 * 否则上一份文件还留着 picked + sel，两个行同时像被选中，但删除只按一批算。
 * 文件藏在折叠的目录里时，这里把整条路径展开并滚到那一行，否则面板上看不出当前文档在哪。
 */
watch(currentPath, path => {
  if (!path) {
    focused.value = ''
    return
  }
  focused.value = path
  if (!ui.selection.includes(path)) {
    const hit = workspace.files.find(file => file.path === path)
    if (hit) {
      ui.selection = [path]
      ui.selected = hit
    } // 外部文件不在文件栏里，别清掉面板上的选择
  }
  void revealRow(path)
})

/** 窗口外文件刚复制进来：展开落点目录并选中新文件，避免复制进折叠目录后看不见。 */
watch(
  () => workspace.lastImport,
  info => {
    if (!info) return
    expandTo(info.dir)
    const first = info.paths[0]
    if (!first) return
    focused.value = first
    ui.selection = info.paths
    ui.selected = workspace.files.find(file => file.path === first) ?? null
    void revealRow(first)
  },
)

/** 未保存的文档路径，用来在文件行右侧点一个和标签一致的橙点。 */
const dirtyPaths = computed(
  () => new Set(workspace.docs.filter(doc => doc.dirty && doc.path).map(doc => doc.path)),
)

function isDirty(path: string): boolean {
  return dirtyPaths.value.has(path)
}

function dirOf(filePath: string): string {
  const cut = Math.max(filePath.lastIndexOf('\\'), filePath.lastIndexOf('/'))
  return cut > 0 ? filePath.slice(0, cut) : ''
}

function isOpen(row: TreeRow): boolean {
  return !collapsed.value.has(row.node.path)
}

function isSelected(path: string): boolean {
  return ui.selection.includes(path)
}

function toggle(path: string): void {
  const next = new Set(collapsed.value)
  if (next.has(path)) next.delete(path)
  else next.add(path)
  collapsed.value = next
}

function selectedEntries(): FileEntry[] {
  return workspace.files.filter(file => isSelected(file.path))
}

function draggedEntries(): FileEntry[] {
  return workspace.files.filter(file => dragging.value.includes(file.path))
}

function fileRows(): TreeRow[] {
  return rows.value.filter(row => !row.node.dir)
}

/** 右键、Delete、拖拽都按整批算；普通单击只留一个。 */
function selectOnly(entry: FileEntry): void {
  ui.selection = [entry.path]
  ui.selected = entry
}

function toggleSelection(entry: FileEntry): void {
  ui.selection = isSelected(entry.path)
    ? ui.selection.filter(path => path !== entry.path)
    : [...ui.selection, entry.path]
  ui.selected = workspace.files.find(file => file.path === ui.selection[0]) ?? null
}

function selectRange(entry: FileEntry, anchor: string): void {
  const files = fileRows()
  const anchorIndex = files.findIndex(row => row.node.path === anchor)
  const index = files.findIndex(row => row.node.path === entry.path)
  if (anchorIndex < 0 || index < 0) {
    selectOnly(entry)
    return
  }
  const [start, end] = anchorIndex <= index ? [anchorIndex, index] : [index, anchorIndex]
  const picked = files.slice(start, end + 1).flatMap(row => (row.node.entry ? [row.node.entry] : []))
  ui.selection = picked.map(file => file.path)
  ui.selected = entry
}

function onRowClick(event: MouseEvent, row: TreeRow): void {
  if (row.node.dir) {
    focused.value = row.node.path
    ui.selectedDir = row.node.path
    // 点文件夹等于把焦点从文件上挪走，免得随后按 Delete 误删原来选中的文件。
    ui.selection = []
    ui.selected = null
    if (!event.ctrlKey && !event.metaKey && !event.shiftKey) toggle(row.node.path)
    return
  }
  const entry = row.node.entry
  if (!entry) return
  const anchor = focused.value
  focused.value = row.node.path
  ui.selectedDir = dirOf(entry.path)
  if (event.shiftKey) {
    selectRange(entry, anchor)
    return
  }
  if (event.ctrlKey || event.metaKey) {
    toggleSelection(entry)
    return
  }
  selectOnly(entry)
  void workspace.openFile(entry.path)
}

function menuPos(event: MouseEvent, height: number): { x: number; y: number } {
  return {
    x: Math.min(event.clientX, window.innerWidth - 190),
    y: Math.min(event.clientY, window.innerHeight - height),
  }
}

function openMenu(event: MouseEvent, entry: FileEntry): void {
  if (!isSelected(entry.path)) {
    selectOnly(entry)
  } else {
    ui.selected = entry
  }
  ui.selectedDir = dirOf(entry.path)
  focused.value = entry.path
  menu.value = { kind: 'file', entry, ...menuPos(event, 360) }
}

function openDirMenu(event: MouseEvent, dir: string, root = false): void {
  menu.value = { kind: 'dir', dir, root, ...menuPos(event, root ? 130 : 340) }
}

/** 行上的右键：文件行给文件菜单，文件夹行给目录菜单。 */
function onRowMenu(event: MouseEvent, row: TreeRow): void {
  event.preventDefault()
  event.stopPropagation()
  if (row.node.dir) {
    focused.value = row.node.path
    ui.selectedDir = row.node.path
    ui.selection = []
    ui.selected = null
    openDirMenu(event, row.node.path)
    return
  }
  if (row.node.entry) openMenu(event, row.node.entry)
}

/** 列表空白处代表工作目录根，与「拖到空白处回根」同一语义。 */
function openBlankMenu(event: MouseEvent): void {
  // 工作目录不可用时不给新建入口，先把目录选回来。
  if (workspace.folderMissing) return
  const target = event.target as HTMLElement | null
  if (target?.closest('.row')) return
  focused.value = ''
  ui.selectedDir = workspace.settings.folderPath
  ui.selection = []
  ui.selected = null
  openDirMenu(event, workspace.settings.folderPath, true)
}

/** 工作目录被删掉/不可达时，在面板里直接换一个。 */
async function chooseFolder(): Promise<void> {
  await workspace.chooseFolder()
}

/** 展开目标目录的整条路径，免得新建的东西落在折叠的目录里看不见。 */
function expandTo(dir: string): void {
  const target = dir.toLowerCase()
  if (!target) return
  const next = new Set<string>()
  for (const path of collapsed.value) {
    const lower = path.toLowerCase()
    if (lower === target || target.startsWith(`${lower}\\`) || target.startsWith(`${lower}/`)) continue
    next.add(path)
  }
  collapsed.value = next
}

/** 当前文档如果藏在折叠目录里，把整条路径展开并滚到那一行。 */
async function revealRow(path: string): Promise<void> {
  if (query.value.trim()) return // 搜索结果本来就是平铺的，不需要展开
  const dir = dirOf(path)
  if (dir) expandTo(dir)
  await nextTick()
  listEl.value
    ?.querySelector<HTMLElement>(`[data-path="${CSS.escape(path)}"]`)
    ?.scrollIntoView({ block: 'nearest' })
}

/** 面板上的刷新：重新读一遍工作目录，外部新建 / 删除的文件立刻反映出来。 */
async function refresh(): Promise<void> {
  closeMenu()
  await workspace.refreshFiles()
}

/** 新建文件前把目标目录展开。 */
function createHere(): void {
  expandTo(ui.selectedDir)
  void workspace.createNewFile()
}

function newFileHere(dir: string): void {
  closeMenu()
  ui.selectedDir = dir
  expandTo(dir)
  void workspace.createNewFile()
}

function newFolderHere(dir: string): void {
  closeMenu()
  ui.selectedDir = dir
  expandTo(dir)
  ui.newFolderDir = dir
}

function closeMenu(): void {
  menu.value = null
}

function renameFolderHere(dir: string): void {
  closeMenu()
  ui.renameFolder = dir
}

async function duplicateFolderHere(dir: string): Promise<void> {
  closeMenu()
  await workspace.duplicateFolder(dir)
}

async function deleteFolderHere(dir: string): Promise<void> {
  closeMenu()
  await workspace.deleteFolder(dir)
}

async function copyFolderPathHere(dir: string): Promise<void> {
  closeMenu()
  await workspace.copyFolderPath(dir)
}

async function revealFolderHere(dir: string): Promise<void> {
  closeMenu()
  await workspace.revealFolder(dir)
}

function act(action: 'open' | 'save' | 'saveAs' | 'rename' | 'delete' | 'duplicate' | 'reveal' | 'path'): void {
  const entry = menu.value?.kind === 'file' ? menu.value.entry : null
  closeMenu()
  if (!entry) return
  switch (action) {
    case 'open':
      selectOnly(entry)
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
      deleteSelected()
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

function deleteSelected(): void {
  const entries = selectedEntries()
  if (entries.length) void workspace.deleteFiles(entries)
}

function move(delta: number): void {
  if (!rows.value.length) return
  const index = rows.value.findIndex(row => row.node.path === focused.value)
  const next = index < 0 ? 0 : (index + delta + rows.value.length) % rows.value.length
  const row = rows.value[next]
  focused.value = row.node.path
  ui.selectedDir = row.node.dir ? row.node.path : dirOf(row.node.path)
  if (row.node.entry) {
    ui.selected = row.node.entry
    ui.selection = [row.node.entry.path]
  } else {
    ui.selection = []
    ui.selected = null
  }
  listEl.value?.querySelector<HTMLElement>(`[data-path="${CSS.escape(row.node.path)}"]`)?.scrollIntoView({ block: 'nearest' })
}

function focusedRow(): TreeRow | null {
  return rows.value.find(row => row.node.path === focused.value) ?? null
}

function activateFocused(): void {
  const row = focusedRow() ?? rows.value[0] ?? null
  if (row) activate(row)
}

function activate(row: TreeRow): void {
  focused.value = row.node.path
  ui.selectedDir = row.node.dir ? row.node.path : dirOf(row.node.path)
  if (row.node.dir) {
    ui.selection = []
    ui.selected = null
    toggle(row.node.path)
    return
  }
  if (row.node.entry) {
    selectOnly(row.node.entry)
    void workspace.openFile(row.node.path)
  }
}

function selectAllFiles(): void {
  const entries = fileRows().flatMap(row => (row.node.entry ? [row.node.entry] : []))
  ui.selection = entries.map(entry => entry.path)
  ui.selected = entries[entries.length - 1] ?? null
}

function onKey(event: KeyboardEvent): void {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'a') {
    event.preventDefault()
    selectAllFiles()
    return
  }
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
    deleteSelected()
  }
}

// ------------------------------------------------------------ 拖拽

/** 系统文件拖进窗口：dataTransfer 里带 Files，文件栏内部拖动不带。 */
function carriesFiles(event: DragEvent): boolean {
  return Boolean(event.dataTransfer && Array.from(event.dataTransfer.types).includes('Files'))
}

/** 落到这一行时文件该复制进哪个目录。 */
function rowDir(row: TreeRow): string {
  return row.node.dir ? row.node.path : dirOf(row.node.path)
}

function onDragStart(event: DragEvent, row: TreeRow): void {
  const entry = row.node.entry
  if (!entry) {
    event.preventDefault()
    return
  }
  if (!isSelected(entry.path)) selectOnly(entry)
  dragging.value = ui.selection.slice()
  ui.selectedDir = dirOf(entry.path)
  focused.value = entry.path
  if (event.dataTransfer) {
    // 既能被文件栏内部当作移动，也能被编辑区识别为「打开到这里」。
    event.dataTransfer.effectAllowed = 'copyMove'
    event.dataTransfer.setData('application/x-frost-file', entry.path)
    event.dataTransfer.setData('text/plain', dragging.value.join('\n'))
  }
}

function onDragOver(event: DragEvent, row: TreeRow): void {
  // 窗口外的文件：只提示落点，复制动作由系统拖放回调统一处理。
  if (carriesFiles(event)) {
    if (workspace.folderMissing) return
    event.preventDefault()
    if (event.dataTransfer) event.dataTransfer.dropEffect = 'copy'
    externalDir.value = rowDir(row)
    externalRow.value = row.node.path
    return
  }
  if (!dragging.value.length) return
  if (row.node.dir) {
    const target = row.node.path
    const movable = draggedEntries().some(entry => dirKey(entry.path) !== dirPathKey(target))
    if (!movable) {
      drop.value = null
      return
    }
    event.preventDefault()
    if (event.dataTransfer) event.dataTransfer.dropEffect = 'move'
    drop.value = { path: target, pos: 'inside' }
    return
  }
  const entry = row.node.entry
  if (!entry) {
    drop.value = null
    return
  }
  // 跨目录也允许落在文件行上：先移进它所在目录，再插到它前/后。
  event.preventDefault()
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'move'
  const box = (event.currentTarget as HTMLElement).getBoundingClientRect()
  const pos = event.clientY < box.top + box.height / 2 ? 'before' : 'after'
  drop.value = { path: entry.path, pos }
}

/** 列表空白处是工作目录根：把文件从子目录拖出来最顺手的地方。 */
function onListDragOver(event: DragEvent): void {
  if (carriesFiles(event)) {
    if (workspace.folderMissing) return
    if ((event.target as HTMLElement | null)?.closest('.row')) return
    event.preventDefault()
    if (event.dataTransfer) event.dataTransfer.dropEffect = 'copy'
    externalDir.value = workspace.settings.folderPath
    externalRow.value = ''
    return
  }
  if (!dragging.value.length) return
  if ((event.target as HTMLElement | null)?.closest('.row')) return
  event.preventDefault()
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'move'
  drop.value = { path: workspace.settings.folderPath, pos: 'root' }
}

async function onListDrop(event: DragEvent): Promise<void> {
  if (carriesFiles(event)) {
    // 只拦下浏览器的默认行为；真正的复制由 wails:file-drop 带真实路径完成。
    event.preventDefault()
    externalDir.value = ''
    externalRow.value = ''
    return
  }
  if (drop.value?.pos !== 'root') return
  event.preventDefault()
  const moving = draggedEntries()
  dragging.value = []
  drop.value = null
  if (moving.length) await workspace.dropFiles(moving, workspace.settings.folderPath)
}

function onDragLeave(event: DragEvent, row: TreeRow): void {
  const next = event.relatedTarget as Node | null
  if (next && (event.currentTarget as HTMLElement).contains(next)) return
  if (externalDir.value) {
    externalDir.value = ''
    externalRow.value = ''
  }
  if (drop.value?.path === row.node.path) drop.value = null
}

function onListDragLeave(event: DragEvent): void {
  const next = event.relatedTarget as Node | null
  if (next && (event.currentTarget as HTMLElement).contains(next)) return
  externalDir.value = ''
  externalRow.value = ''
}

function onDragEnd(): void {
  dragging.value = []
  drop.value = null
  externalDir.value = ''
  externalRow.value = ''
}

async function onDrop(event: DragEvent, row: TreeRow): Promise<void> {
  if (carriesFiles(event)) {
    event.preventDefault()
    externalDir.value = ''
    externalRow.value = ''
    return
  }
  event.preventDefault()
  const target = drop.value
  const moving = draggedEntries()
  dragging.value = []
  drop.value = null
  if (!target || !moving.length) return

  if (target.pos === 'inside') {
    await workspace.moveFiles(moving, row.node.path)
    return
  }
  if (target.pos === 'root') {
    await workspace.dropFiles(moving, workspace.settings.folderPath)
    return
  }

  const entry = row.node.entry
  if (!entry) return
  await workspace.dropFiles(moving, dirOf(entry.path), { name: entry.name, after: target.pos === 'after' })
}

function dropClass(row: TreeRow): string {
  if (externalRow.value && row.node.path === externalRow.value) return 'drop-copy'
  const target = drop.value
  return target && target.path === row.node.path ? `drop-${target.pos}` : ''
}

watch(
  () => workspace.files,
  files => {
    const alive = new Set(files.map(file => file.path))
    if (ui.selection.some(path => !alive.has(path))) {
      ui.selection = ui.selection.filter(path => alive.has(path))
    }
    if (ui.selected && !alive.has(ui.selected.path)) {
      ui.selected = null
    }
    if (focused.value && !alive.has(focused.value)) {
      focused.value = ''
    }
  },
)

onMounted(() => document.addEventListener('mousedown', closeMenu))
onBeforeUnmount(() => document.removeEventListener('mousedown', closeMenu))
</script>

<template>
  <aside class="sidebar" :style="{ width: `${ui.sidebarWidth}px` }">
    <div class="search-bar">
      <div class="search">
        <svg class="search-icon" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="11" cy="11" r="6.5" />
          <path d="M16 16l4 4" stroke-linecap="round" />
        </svg>
        <input
          id="file-search"
          v-model="query"
          class="search-input"
          placeholder="搜索"
          spellcheck="false"
          :disabled="workspace.folderMissing"
          @keydown.down.prevent="move(1)"
          @keydown.up.prevent="move(-1)"
          @keydown.enter.prevent="activateFocused()"
          @keydown.esc="query = ''"
        />
        <button v-if="query" class="search-clear" type="button" aria-label="清空搜索" @click="query = ''">
          <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4">
            <path d="M18 6L6 18M6 6l12 12" stroke-linecap="round" />
          </svg>
        </button>
      </div>
      <button
        class="fr-icon-btn tiny"
        type="button"
        :title="workspace.folderMissing ? '工作目录不存在' : '刷新'"
        :disabled="workspace.folderMissing"
        @click="refresh()"
      >
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1">
          <path d="M20.5 12a8.5 8.5 0 1 1-2.6-6.1" stroke-linecap="round" />
          <path d="M20.5 3.6v5h-5" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </button>
      <button
        class="fr-icon-btn tiny"
        type="button"
        :title="workspace.folderMissing ? '工作目录不存在' : '新建文件'"
        :disabled="workspace.folderMissing"
        @click="createHere()"
      >
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1">
          <path d="M12 5v14M5 12h14" stroke-linecap="round" />
        </svg>
      </button>
    </div>

    <div
      ref="listEl"
      class="list"
      :class="{ 'root-drop': drop?.pos === 'root' || externalRoot }"
      tabindex="0"
      @keydown="onKey"
      @contextmenu.prevent="openBlankMenu"
      @dragover="onListDragOver"
      @dragleave="onListDragLeave"
      @drop="onListDrop"
    >
      <div v-if="workspace.folderMissing" class="missing">
        <p class="missing-title">工作目录不存在</p>
        <button class="fr-btn primary" type="button" @click="chooseFolder()">选择文件夹</button>
      </div>

      <template v-else>
        <button
          v-for="row in rows"
          :key="row.node.path"
          class="row"
          :class="[
            {
              dir: row.node.dir,
              on: currentPath === row.node.path,
              picked: focused === row.node.path,
              sel: isSelected(row.node.path),
            },
            dropClass(row),
          ]"
          type="button"
          :data-path="row.node.path"
          :data-dir="row.node.dir ? '1' : '0'"
          :draggable="!row.node.dir"
          :style="{ paddingLeft: `${8 + row.depth * 14}px` }"
          @click="onRowClick($event, row)"
          @contextmenu="onRowMenu($event, row)"
          @dragstart="onDragStart($event, row)"
          @dragend="onDragEnd"
          @dragover="onDragOver($event, row)"
          @dragleave="onDragLeave($event, row)"
          @drop="onDrop($event, row)"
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
          <span class="tail">
            <span v-if="row.hint" class="row-hint">{{ row.hint }}</span>
            <span v-if="!row.node.dir && isDirty(row.node.path)" class="dot" />
          </span>
        </button>
        <p v-if="!rows.length" class="empty">{{ query.trim() ? '没有匹配' : '没有文件' }}</p>
      </template>
      <div v-if="dragging.length" class="root-hint">拖到空白处移到工作目录</div>
    </div>

    <Teleport to="body">
      <div v-if="menu" class="ctx" :style="{ left: `${menu.x}px`, top: `${menu.y}px` }" @mousedown.stop>
        <template v-if="menu.kind === 'file'">
          <button type="button" @click="act('open')">打开</button>
          <button type="button" @click="act('save')">保存</button>
          <button type="button" @click="act('saveAs')">另存为</button>
          <span class="ctx-sep" />
          <button type="button" @click="act('rename')">重命名</button>
          <button type="button" @click="act('duplicate')">复制副本</button>
          <button type="button" @click="act('path')">复制路径</button>
          <button type="button" @click="act('reveal')">在文件夹中打开</button>
          <span class="ctx-sep" />
          <button type="button" @click="refresh()">刷新</button>
          <span class="ctx-sep" />
          <button class="danger" type="button" @click="act('delete')">删除</button>
        </template>
        <template v-else>
          <button type="button" @click="newFileHere(menu.dir)">新建文件</button>
          <button type="button" @click="newFolderHere(menu.dir)">新建文件夹</button>
          <span class="ctx-sep" />
          <button type="button" @click="refresh()">刷新</button>
          <template v-if="!menu.root">
            <span class="ctx-sep" />
            <button type="button" @click="renameFolderHere(menu.dir)">重命名</button>
            <button type="button" @click="duplicateFolderHere(menu.dir)">复制副本</button>
            <button type="button" @click="copyFolderPathHere(menu.dir)">复制路径</button>
            <button type="button" @click="revealFolderHere(menu.dir)">在文件夹中打开</button>
            <span class="ctx-sep" />
            <button class="danger" type="button" @click="deleteFolderHere(menu.dir)">删除</button>
          </template>
        </template>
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
  background: var(--fr-bg);
  flex: 0 0 auto;
}

.search-bar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 10px 12px 8px;
}

.search {
  position: relative;
  display: flex;
  align-items: center;
  flex: 1;
  min-width: 0;
}

.search-icon {
  position: absolute;
  left: 9px;
  color: var(--fr-faint);
  pointer-events: none;
}

.search-input {
  width: 100%;
  height: 32px;
  padding: 0 30px;
  border: 1px solid var(--fr-border);
  border-radius: var(--fr-radius-sm);
  /* 输入框用面板白，在浅灰外壳上才看得出是个可点的框 */
  background: var(--fr-surface);
  color: var(--fr-text);
  font-size: 12.5px;
  outline: none;
  transition: border-color .15s, box-shadow .15s, background .15s;
}

.search-input:focus {
  border-color: var(--fr-primary);
  box-shadow: 0 0 0 3px var(--fr-primary-ring);
}

.search-input:disabled {
  color: var(--fr-faint);
  cursor: not-allowed;
}

.search-input::placeholder {
  color: var(--fr-faint);
}

.search-clear {
  position: absolute;
  right: 6px;
  display: grid;
  place-items: center;
  width: 20px;
  height: 20px;
  padding: 0;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: var(--fr-faint);
  cursor: pointer;
}

.search-clear:hover {
  background: var(--fr-surface-alt);
  color: var(--fr-text);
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
  transition: background .12s, box-shadow .12s;
}

.list.root-drop {
  background: var(--fr-primary-soft);
  box-shadow: inset 0 0 0 1px var(--fr-primary);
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
  user-select: none;
}

.row:hover {
  background: var(--fr-surface-alt);
}

.row.picked {
  border-color: var(--fr-border);
}

.row.sel {
  background: var(--fr-primary-soft);
  color: var(--fr-primary-dark);
}

.row.on {
  border-color: var(--fr-accent-border);
  background: var(--fr-primary-soft);
  color: var(--fr-primary-dark);
  font-weight: 600;
}

.row.drop-before {
  box-shadow: inset 0 2px 0 var(--fr-primary);
}

.row.drop-after {
  box-shadow: inset 0 -2px 0 var(--fr-primary);
}

.row.drop-inside,
.row.drop-copy {
  border-color: var(--fr-primary);
  background: var(--fr-primary-soft);
}

.row.drop-copy {
  border-style: dashed;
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

.tail {
  display: flex;
  align-items: center;
  gap: 5px;
  margin-left: auto;
  min-width: 0;
  flex: 0 1 auto;
}

.row-hint {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--fr-faint);
  font-size: 11px;
}

.dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--fr-warn);
  flex: 0 0 auto;
}

.empty {
  margin: 26px 0 0;
  color: var(--fr-faint);
  font-size: 12.5px;
  text-align: center;
}

/* 工作目录被删掉或盘不在：只留一行提示与重新选择的入口，不加卡片外框 */
.missing {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  margin-top: 26px;
  text-align: center;
}

.missing-title {
  margin: 0;
  color: var(--fr-text);
  font-size: 13px;
  font-weight: 600;
}

.root-hint {
  margin: 10px 4px 0;
  padding: 9px 8px;
  border: 1px dashed var(--fr-border);
  border-radius: 7px;
  color: var(--fr-faint);
  font-size: 11.5px;
  text-align: center;
  pointer-events: none;
}

.list.root-drop .root-hint {
  border-color: var(--fr-primary);
  color: var(--fr-primary-dark);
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
