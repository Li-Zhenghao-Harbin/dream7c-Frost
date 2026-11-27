import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { FileEntry } from '../types'

export type RibbonTab = 'file' | 'edit' | 'formula' | 'data' | 'geometry' | 'ledger'
export type FindMode = 'find' | 'replace'

export const useUi = defineStore('ui', () => {
  const ribbon = ref<RibbonTab>('edit')
  const sidebar = ref(true)
  const sidebarWidth = ref(268)
  const outputOpen = ref(false)
  /** 输出窗口的两个页签：普通输出 / CGFC 终端。 */
  const outputTab = ref<'output' | 'terminal'>('output')
  const outputHeight = ref(196)
  const solsticeOpen = ref(false)
  /** Solstice 面板宽度；拖动它与编辑区之间的分隔条调整。 */
  const solsticeWidth = ref(330)
  const splitRatio = ref(50)

  const selected = ref<FileEntry | null>(null)
  /** 文件栏多选：存完整路径，顺序即点击顺序。 */
  const selection = ref<string[]>([])
  /** 文件栏里鼠标当前指向的目录，新建文件落在它下面。 */
  const selectedDir = ref('')
  const readonly = ref(false)
  const propsOpen = ref(false)
  /** 设置弹窗里切换主题时的编辑器配色预览；null 表示按已保存的设置来。 */
  const previewColors = ref<{ textColor: string; backgroundColor: string } | null>(null)

  const findOpen = ref(false)
  const findMode = ref<FindMode>('find')
  const findQuery = ref('')
  const replaceQuery = ref('')
  const matchCase = ref(false)
  const findBackwards = ref(false)

  const settingsOpen = ref(false)
  const aboutOpen = ref(false)
  const renameTarget = ref<FileEntry | null>(null)
  /** 右键文件夹触发的重命名；与 renameTarget 二选一。 */
  const renameFolder = ref<string | null>(null)
  /** 新建文件夹的目标父目录；null 表示没有打开输入框。 */
  const newFolderDir = ref<string | null>(null)
  const generateKind = ref<string | null>(null)
  const sampleOpen = ref(false)
  const closeGuardOpen = ref(false)

  function openFind(mode: FindMode = 'find'): void {
    findMode.value = mode
    findOpen.value = true
  }

  function closeAll(): void {
    settingsOpen.value = false
    aboutOpen.value = false
    renameTarget.value = null
    renameFolder.value = null
    newFolderDir.value = null
    generateKind.value = null
    sampleOpen.value = false
  }

  return {
    ribbon,
    sidebar,
    sidebarWidth,
    selected,
    selection,
    selectedDir,
    readonly,
    propsOpen,
    previewColors,
    outputOpen,
    outputTab,
    outputHeight,
    solsticeOpen,
    solsticeWidth,
    splitRatio,
    findOpen,
    findMode,
    findQuery,
    replaceQuery,
    matchCase,
    findBackwards,
    settingsOpen,
    aboutOpen,
    renameTarget,
    renameFolder,
    newFolderDir,
    generateKind,
    sampleOpen,
    closeGuardOpen,
    openFind,
    closeAll,
  }
})
