import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { FileEntry } from '../types'

export type RibbonTab = 'edit' | 'formula' | 'data' | 'code'
export type FindMode = 'find' | 'replace'
export type AddTab = 'new' | 'import'

export const useUi = defineStore('ui', () => {
  const ribbon = ref<RibbonTab>('edit')
  const sidebar = ref(true)
  const sidebarWidth = ref(268)
  const outputOpen = ref(false)
  const outputHeight = ref(196)
  const solsticeOpen = ref(false)
  const splitRatio = ref(50)

  const selected = ref<FileEntry | null>(null)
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
  const addOpen = ref(false)
  const addTab = ref<AddTab>('new')
  const renameTarget = ref<FileEntry | null>(null)
  const generateKind = ref<string | null>(null)
  const sampleOpen = ref(false)
  const helpOpen = ref(false)
  const closeGuardOpen = ref(false)

  function openFind(mode: FindMode = 'find'): void {
    findMode.value = mode
    findOpen.value = true
  }

  function openAdd(tab: AddTab = 'new'): void {
    addTab.value = tab
    addOpen.value = true
  }

  function closeAll(): void {
    settingsOpen.value = false
    aboutOpen.value = false
    addOpen.value = false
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
    addOpen,
    addTab,
    renameTarget,
    generateKind,
    sampleOpen,
    helpOpen,
    closeGuardOpen,
    openFind,
    openAdd,
    closeAll,
  }
})
