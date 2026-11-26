<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, watch } from 'vue'

import { EventsOn, OnFileDrop, OnFileDropOff } from '../wailsjs/runtime/runtime'
import { api, isDesktop } from './api'
import { applyTheme, normalizeTheme, restoreTheme } from './composables/theme'
import AboutDialog from './components/AboutDialog.vue'
import AppHeader from './components/AppHeader.vue'
import CloseGuardDialog from './components/CloseGuardDialog.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
import DocTabs from './components/DocTabs.vue'
import EditorPane from './components/EditorPane.vue'
import FileSidebar from './components/FileSidebar.vue'
import GenerateDialog from './components/GenerateDialog.vue'
import GroupDialog from './components/GroupDialog.vue'
import NewFolderDialog from './components/NewFolderDialog.vue'
import OptionDialog from './components/OptionDialog.vue'
import OutputPanel from './components/OutputPanel.vue'
import PropsPopover from './components/PropsPopover.vue'
import RenameDialog from './components/RenameDialog.vue'
import RibbonBar from './components/RibbonBar.vue'
import SampleDialog from './components/SampleDialog.vue'
import SettlementDialog from './components/SettlementDialog.vue'
import StatsDialog from './components/StatsDialog.vue'
import SolsticeDock from './components/SolsticeDock.vue'
import StatusBar from './components/StatusBar.vue'
import ToastHost from './components/ToastHost.vue'
import { useLedger } from './stores/ledger'
import { useUi } from './stores/ui'
import { useWorkspace } from './stores/workspace'

const ui = useUi()
const workspace = useWorkspace()
const ledger = useLedger()

// 先按上次用的主题铺底，等 bootstrap 拿到设置后再以设置为准。
restoreTheme()

let stopCloseEvent: (() => void) | null = null
let fileDropReady = false

const splitStyle = computed(() => {
  if (workspace.layout === 'single') return [{}, {}]
  const ratio = Math.min(80, Math.max(20, ui.splitRatio))
  return [{ flex: `0 0 calc(${ratio}% - 3px)` }, { flex: '1 1 0' }]
})

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value))
}

function beginDrag(onMove: (event: MouseEvent) => void): void {
  document.body.classList.add('dragging')
  const move = (event: MouseEvent) => onMove(event)
  const stop = () => {
    document.body.classList.remove('dragging')
    window.removeEventListener('mousemove', move)
    window.removeEventListener('mouseup', stop)
  }
  window.addEventListener('mousemove', move)
  window.addEventListener('mouseup', stop)
}

function dragSidebar(event: MouseEvent): void {
  event.preventDefault()
  const startX = event.clientX
  const startWidth = ui.sidebarWidth
  beginDrag(now => {
    ui.sidebarWidth = clamp(startWidth + now.clientX - startX, 188, 460)
  })
}

function dragSplit(event: MouseEvent): void {
  event.preventDefault()
  const host = (event.currentTarget as HTMLElement).parentElement
  if (!host) return
  const box = host.getBoundingClientRect()
  const horizontal = workspace.layout === 'horizontal'
  beginDrag(now => {
    const ratio = horizontal
      ? ((now.clientY - box.top) / Math.max(1, box.height)) * 100
      : ((now.clientX - box.left) / Math.max(1, box.width)) * 100
    ui.splitRatio = clamp(ratio, 20, 80)
  })
}

function dragOutput(event: MouseEvent): void {
  event.preventDefault()
  const startY = event.clientY
  const startHeight = ui.outputHeight
  beginDrag(now => {
    ui.outputHeight = clamp(startHeight - (now.clientY - startY), 120, window.innerHeight * 0.7)
  })
}

/** Solstice 在右侧，向左拖变宽。 */
function dragSolstice(event: MouseEvent): void {
  event.preventDefault()
  const startX = event.clientX
  const startWidth = ui.solsticeWidth
  beginDrag(now => {
    const max = Math.min(600, window.innerWidth * 0.55)
    ui.solsticeWidth = clamp(startWidth + startX - now.clientX, 240, max)
  })
}

// ------------------------------------------------------------ 快捷键

function typingInField(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null
  if (!el) return false
  const tag = el.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || el.isContentEditable
}

function onKeydown(event: KeyboardEvent): void {
  const ctrl = event.ctrlKey || event.metaKey
  if (!ctrl) {
    if (event.key === '/' && !typingInField(event.target)) {
      const search = document.querySelector<HTMLInputElement>('#file-search')
      if (search) {
        event.preventDefault()
        search.focus()
      }
    }
    return
  }

  const key = event.key.toLowerCase()
  const shift = event.shiftKey

  if (key === 's') {
    event.preventDefault()
    void (shift ? workspace.saveAs() : workspace.save())
    return
  }
  if (key === 'n') {
    event.preventDefault()
    void workspace.createNewFile()
    return
  }
  if (key === 'o') {
    event.preventDefault()
    void workspace.openExternal()
    return
  }
  if (key === 'f') {
    event.preventDefault()
    ui.openFind('find')
    return
  }
  if (key === 'h') {
    event.preventDefault()
    ui.openFind('replace')
    return
  }
  if (key === 'z' && !typingInField(event.target)) {
    event.preventDefault()
    if (shift) workspace.redo()
    else workspace.undo()
    return
  }
  if (key === 'y') {
    event.preventDefault()
    workspace.redo()
    return
  }
  if (key === 'w') {
    event.preventDefault()
    void workspace.closeActiveDoc()
    return
  }
  if (key === 'tab') {
    event.preventDefault()
    workspace.cycleDoc(shift ? -1 : 1)
  }
}

// ------------------------------------------------------------ 关闭守卫

async function saveAllThenQuit(): Promise<void> {
  const ok = await workspace.saveAll()
  if (!ok) return
  ui.closeGuardOpen = false
  await api.forceClose()
}

async function discardAndQuit(): Promise<void> {
  ui.closeGuardOpen = false
  await api.forceClose()
}

watch(
  () => workspace.anyDirty,
  value => {
    void api.setDirty(value)
  },
  { immediate: true },
)

// 整体替换 settings 时触发：无论主题值变没变，都以磁盘上的设置为准。
watch(
  () => workspace.settings,
  value => applyTheme(normalizeTheme(value.theme)),
)

// ------------------------------------------------------------ 系统拖放

/**
 * 落点在文件栏里时返回要复制进的目录：
 * 文件夹行就是它自己，文件行取其所在目录，搜索框/空白处回工作目录根。
 * 不在文件栏（编辑区等）返回 null。
 */
function sidebarDropDir(x: number, y: number): string | null {
  const element = document.elementFromPoint(x, y)
  if (!element?.closest('.sidebar')) return null
  const row = element.closest<HTMLElement>('.row')
  if (!row) return workspace.settings.folderPath
  const path = row.dataset.path ?? ''
  if (!path) return workspace.settings.folderPath
  if (row.dataset.dir === '1') return path
  const cut = Math.max(path.lastIndexOf('\\'), path.lastIndexOf('/'))
  return cut > 0 ? path.slice(0, cut) : workspace.settings.folderPath
}

/** 无论落在哪里都拦掉浏览器的默认行为（下载 / 导航），复制与打开都由应用处理。 */
function swallowFileDrag(event: DragEvent): void {
  if (!event.dataTransfer) return
  if (!Array.from(event.dataTransfer.types).includes('Files')) return
  event.preventDefault()
}

onMounted(() => {
  window.addEventListener('keydown', onKeydown)
  window.addEventListener('dragover', swallowFileDrag, true)
  window.addEventListener('drop', swallowFileDrag, true)
  if (isDesktop) {
    stopCloseEvent = EventsOn('app:close-request', () => {
      ui.closeGuardOpen = true
    })
    // useDropTarget = false：整扇窗口都收事件，再按坐标决定是「复制进文件栏」还是「打开」。
    OnFileDrop((x, y, paths) => {
      const files = paths.filter(Boolean)
      if (!files.length) return
      const dir = sidebarDropDir(x, y)
      if (dir !== null) {
        void workspace.importFiles(dir, files)
        return
      }
      // 落在编辑区：任何文件都尝试打开，二进制与文件夹由后端给出提示。
      void workspace.openFile(files[0])
    }, false)
    fileDropReady = true
  }
  void workspace.bootstrap()
  void ledger.load()
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  window.removeEventListener('dragover', swallowFileDrag, true)
  window.removeEventListener('drop', swallowFileDrag, true)
  stopCloseEvent?.()
  if (fileDropReady) OnFileDropOff()
})
</script>

<template>
  <div class="shell">
    <AppHeader />
    <RibbonBar />

    <div class="main">
      <FileSidebar v-if="ui.sidebar" />
      <div v-if="ui.sidebar" class="vbar" role="separator" @mousedown="dragSidebar" />

      <div class="work">
        <div class="panes" :class="workspace.layout">
          <section
            class="group"
            :style="splitStyle[0]"
            @mousedown="workspace.setActive(0)"
          >
            <DocTabs :pane="0" />
            <EditorPane :pane="0" />
          </section>
          <template v-if="workspace.layout !== 'single'">
            <div class="hbar" :class="workspace.layout" role="separator" @mousedown="dragSplit" />
            <section
              class="group"
              :style="splitStyle[1]"
              @mousedown="workspace.setActive(1)"
            >
              <DocTabs :pane="1" />
              <EditorPane :pane="1" />
            </section>
          </template>
        </div>

        <template v-if="ui.outputOpen">
          <div class="hresize" role="separator" @mousedown="dragOutput" />
          <OutputPanel />
        </template>
      </div>

      <div v-if="ui.solsticeOpen" class="sbar" role="separator" @mousedown="dragSolstice" />
      <SolsticeDock v-if="ui.solsticeOpen" />
    </div>

    <StatusBar />

    <PropsPopover v-if="ui.propsOpen" />

    <RenameDialog v-if="ui.renameTarget || ui.renameFolder" />
    <NewFolderDialog v-if="ui.newFolderDir !== null" />
    <OptionDialog v-if="ui.settingsOpen" />
    <GenerateDialog v-if="ui.generateKind" />
    <SampleDialog v-if="ui.sampleOpen" />
    <GroupDialog v-if="ledger.groupOpen" />
    <SettlementDialog v-if="ledger.settlementOpen" />
    <StatsDialog v-if="ledger.statsOpen" />
    <AboutDialog v-if="ui.aboutOpen" />
    <CloseGuardDialog v-if="ui.closeGuardOpen" @save="saveAllThenQuit" @discard="discardAndQuit" @cancel="ui.closeGuardOpen = false" />
    <ConfirmDialog />
    <ToastHost />
  </div>
</template>

<style scoped>
.shell {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
}

.main {
  display: flex;
  flex: 1;
  min-height: 0;
  min-width: 0;
}

.work {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
  min-height: 0;
  background: var(--fr-surface);
}

.panes {
  display: flex;
  flex: 1;
  min-width: 0;
  min-height: 0;
}

.panes.horizontal {
  flex-direction: column;
}

.panes.vertical {
  flex-direction: row;
}

/* 一组 = 自己的标签栏 + 编辑面，和 VS Code 的编辑组一致 */
.group {
  display: flex;
  flex-direction: column;
  flex: 1 1 0;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
  background: var(--fr-surface);
}

.vbar {
  width: 5px;
  margin-left: -2px;
  margin-right: -2px;
  z-index: 2;
  cursor: col-resize;
  background: transparent;
  flex: 0 0 auto;
  transition: background .12s;
}

.vbar:hover {
  background: var(--fr-primary-ring);
}

/* Solstice 在右侧，拖拽条整条压在编辑区右缘上，接缝只留面板那 1 px 边框 */
.sbar {
  width: 5px;
  margin-left: -5px;
  z-index: 2;
  cursor: col-resize;
  background: transparent;
  flex: 0 0 auto;
  transition: background .12s;
}

.sbar:hover {
  background: var(--fr-primary-ring);
}

.hbar {
  background: var(--fr-border);
  flex: 0 0 auto;
  transition: background .12s;
}

.hbar.vertical {
  width: 1px;
  cursor: col-resize;
}

.hbar.horizontal {
  height: 1px;
  cursor: row-resize;
}

.hbar:hover {
  background: var(--fr-primary);
}

.hresize {
  height: 5px;
  margin-top: -2px;
  margin-bottom: -2px;
  z-index: 2;
  cursor: row-resize;
  background: transparent;
  flex: 0 0 auto;
}

.hresize:hover {
  background: var(--fr-primary-ring);
}
</style>
