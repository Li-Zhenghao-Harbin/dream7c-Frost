import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { FileEntry } from '../types'

export type RibbonTab = 'edit' | 'formula' | 'data'
export type FindMode = 'find' | 'replace'

export const useUi = defineStore('ui', () => {
  const ribbon = ref<RibbonTab>('edit')
  const sidebar = ref(true)
  const sidebarWidth = ref(268)
  const outputOpen = ref(false)
  const outputHeight = ref(196)
  const solsticeOpen = ref(false)
  const splitRatio = ref(50)

  const selected = ref<FileEntry | null>(null)
  /** 文件栏多选：存完整路径，顺序即点击顺序。 */
  const selection = ref<string[]>([])
  /** 文件栏里鼠标当前指向的目录，新建文件落在它下面。 */
  const selectedDir = ref('')
  const readonly = ref(false)
  const propsOpen = ref(false)

  const findOpen = ref(false)
  const findMode = ref<FindMode>('find')
  const findQuery = ref('')
  const replaceQuery = ref('')
  const matchCase = ref(false)
  const findBackwards = ref(false)

  const settingsOpen = ref(false)
  const aboutOpen = ref(false)
  const renameTarget = ref<FileEntry | null>(null)
  const generateKind = ref<string | null>(null)
  const sampleOpen = ref(false)
  const helpOpen = ref(false)
  const closeGuardOpen = ref(false)

  function openFind(mode: FindMode = 'find'): void {
    findMode.value = mode
    findOpen.value = true
  }

  function closeAll(): void {
    settingsOpen.value = false
    aboutOpen.value = false
    renameTarget.value = null
    generateKind.value = null
    sampleOpen.value = false
    helpOpen.value = false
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
    outputOpen,
    outputHeight,
    solsticeOpen,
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
    generateKind,
    sampleOpen,
    helpOpen,
    closeGuardOpen,
    openFind,
    closeAll,
  }
})
