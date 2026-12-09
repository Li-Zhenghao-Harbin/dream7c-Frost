import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'

import { api } from '../api'
import { askConfirm } from '../composables/confirm'
import { restoreSelection, selectionOf } from '../composables/editorBridge'
import { toast } from '../composables/toast'
import { applyFileOrder, dirKey, dirPathKey } from '../fileTree'
import { defaultGeometryDraft } from '../tools/geometry'
import { defaultFunctionDraft } from '../tools/function'
import type {
  ComputeResult,
  DocPayload,
  FileEntry,
  FunctionDraft,
  GeneratePayload,
  GeometryDraft,
  LedgerOrderDraft,
  Settings,
  TextStats,
} from '../types'
import { useUi } from './ui'

export type Layout = 'single' | 'horizontal' | 'vertical'
export type OutputKind = 'ok' | 'error'

interface Snapshot {
  content: string
  start: number
  end: number
}

export type DocKind = 'text' | 'order' | 'groups' | 'stats' | 'geometry' | 'function'

export interface DocState {
  id: number
  name: string
  /** 文本文档，或分账订单页 / 几何页 / 函数页；工具页不写盘、不参与保存。 */
  kind: DocKind
  /** 订单页的草稿数据；其它类型为 null。 */
  order: LedgerOrderDraft | null
  /** 几何页的草稿数据；其它类型为 null。 */
  geometry: GeometryDraft | null
  /** 函数页的草稿数据；其它类型为 null。 */
  curve: FunctionDraft | null
  /** 原文件扩展名（含点）；临时文档为空。 */
  ext: string
  path: string
  content: string
  encoding: string
  size: number
  created: string
  modified: string
  temp: boolean
  dirty: boolean
  history: Snapshot[]
  histIndex: number
  histTime: number
}

export interface OutputState {
  label: string
  text: string
  kind: OutputKind
}

const HISTORY_LIMIT = 120
const HISTORY_BYTES = 8_000_000
const BURST_MS = 600

export function defaultSettings(): Settings {
  return {
    theme: 'light',
    folderPath: '',
    fontFamily: '微软雅黑',
    fontSize: 13,
    textColor: '#0f172a',
    backgroundColor: '#ffffff',
    wordWrap: false,
    decimalPlaces: 15,
    generateSeparator: ' ',
    matrixWithBrackets: false,
  }
}

const SCRIPT_KEY = 'frost.solsticeScript'

/** Solstice 脚本跟着面板走：上次写的内容下次打开还在。 */
function readScript(): string {
  try {
    return window.localStorage.getItem(SCRIPT_KEY) ?? ''
  } catch {
    return ''
  }
}

function writeScript(text: string): void {
  try {
    window.localStorage.setItem(SCRIPT_KEY, text)
  } catch {
    /* 存不进去不影响执行 */
  }
}

function stamp(): string {
  return new Date().toLocaleString('zh-CN', { hour12: false })
}

function emptyDoc(): DocState {
  return {
    id: 0,
    name: '',
    kind: 'text',
    order: null,
    geometry: null,
    curve: null,
    ext: '',
    path: '',
    content: '',
    encoding: 'UTF-8',
    size: 0,
    created: '',
    modified: '',
    temp: false,
    dirty: false,
    history: [],
    histIndex: 0,
    histTime: 0,
  }
}

/** 空窗格共用的只读占位，任何写路径都先确认窗格真的挂了文档。 */
const BLANK_DOC = emptyDoc()

/** 文件显示名：主名 + 原扩展名；临时文档没有扩展名就只显示主名。 */
export function docFileName(doc: { name: string; ext?: string }): string {
  return `${doc.name}${doc.ext ?? ''}`
}

export const useWorkspace = defineStore('workspace', () => {
  const version = ref('')
  const settings = ref<Settings>(defaultSettings())
  const fonts = ref<string[]>([])
  const files = ref<FileEntry[]>([])
  /** 工作目录下的全部子目录；空文件夹也要出现在文件树里。 */
  const folders = ref<string[]>([])
  /** 工作目录被删掉或所在盘不可用：文件栏改为提示重新选择，不再展示空列表。 */
  const folderMissing = ref(false)
  /** 手工拖出来的顺序：小写目录 → 文件名列表，来自 bootstrap 并随时回写。 */
  const fileOrder = ref<Record<string, string[]>>({})
  /** 刚拖进文件栏的外部文件：文件栏据此展开目标目录并选中第一份。 */
  const lastImport = ref<{ dir: string; paths: string[] } | null>(null)
  const docs = ref<DocState[]>([])
  const paneIndex = ref<[number, number]>([-1, -1])
  /** 每个窗格自己的标签列表，存的是文档池下标；同一份文档可以同时挂在两组。 */
  const paneTabs = ref<[number[], number[]]>([[], []])
  const layout = ref<Layout>('single')
  const active = ref(0)
  /** 正在拖的标签下标，两个标签栏共享。 */
  const draggingTab = ref(-1)
  const output = ref<OutputState>({ label: '', text: '', kind: 'ok' })
  const ans = ref('')
  const script = ref(readScript())
  let scriptTimer = 0
  watch(script, value => {
    window.clearTimeout(scriptTimer)
    scriptTimer = window.setTimeout(() => writeScript(value), 250)
  })
  window.addEventListener('beforeunload', () => writeScript(script.value))
  const stats = ref<TextStats>({ chars: 0, lines: 0, items: 0, numeric: false })
  const caret = ref({ line: 1, col: 1 })
  const warning = ref('')
  const busy = ref(false)

  let nextId = 1
  let nextLineId = 1
  let statsTimer = 0

  const docAt = (pane: number): DocState => {
    const index = paneIndex.value[pane] ?? -1
    return index >= 0 ? docs.value[index] ?? BLANK_DOC : BLANK_DOC
  }
  const activeDoc = computed<DocState>(() => docAt(active.value))
  const anyDirty = computed(() => docs.value.some(doc => doc.dirty))
  const hasDocs = computed(() => docs.value.length > 0)

  function ui() {
    return useUi()
  }

  function describeError(error: unknown): string {
    return error instanceof Error ? error.message : String(error)
  }

  function fail(error: unknown): void {
    toast(describeError(error), 'error')
  }

  function setOutput(label: string, text: string, kind: OutputKind = 'ok'): void {
    output.value = { label, text, kind }
    const panel = ui()
    panel.outputOpen = true
    if (kind === 'error') panel.outputHeight = Math.max(panel.outputHeight, 168)
  }

  function applyResult(result: ComputeResult): void {
    if (!result.ok) {
      setOutput(result.label || '计算', result.detail || '计算失败', 'error')
      return
    }
    const label = result.detail ? `${result.label}（${result.detail}）` : result.label
    setOutput(label, result.text, 'ok')
  }

  function scheduleStats(): void {
    window.clearTimeout(statsTimer)
    statsTimer = window.setTimeout(async () => {
      try {
        stats.value = await api.analyzeText(activeDoc.value.content)
      } catch {
        /* 统计失败不影响编辑 */
      }
    }, 220)
  }

  // ------------------------------------------------------------ 文档池

  function nextTempName(): string {
    const used = new Set(docs.value.map(doc => doc.name))
    if (!used.has('临时文件')) return '临时文件'
    let n = 2
    while (used.has(`临时文件 ${n}`)) n += 1
    return `临时文件 ${n}`
  }

  /** 新建一个文档并挂到指定窗格，返回它的 id。 */
  function mountDoc(pane: number, payload: DocPayload, temp: boolean): DocState {
    const doc = emptyDoc()
    doc.id = nextId
    nextId += 1
    doc.name = payload.name
    doc.ext = payload.ext || ''
    doc.path = payload.path
    doc.content = payload.content
    doc.encoding = payload.encoding || 'UTF-8'
    doc.size = payload.size
    doc.created = payload.created
    doc.modified = payload.modified
    doc.temp = temp
    doc.kind = 'text'
    doc.order = null
    doc.geometry = null
    doc.curve = null
    doc.history = [{ content: payload.content, start: 0, end: 0 }]
    doc.histIndex = 0
    doc.histTime = 0
    docs.value.push(doc)
    const index = docs.value.length - 1
    paneIndex.value[pane] = index
    paneTabs.value[pane].push(index)
    return doc
  }

  function mountTemp(pane: number, content: string): DocState {
    return mountDoc(
      pane,
      { name: nextTempName(), ext: '', path: '', content, encoding: 'UTF-8', size: 0, created: stamp(), modified: '' },
      true,
    )
  }

  /**
   * 订单页每次新开一份，名字按「订单 / 订单 2……」递增；群组留空，由用户在页内先选。
   * 传 seed 表示在改一张已有订单：id / date 一起带过来，保存时整批覆盖那一条。
   */
  function openOrderTab(seed?: LedgerOrderDraft, pane?: number): DocState {
    const target = pane ?? active.value
    const name = toolName('订单')
    const doc = mountDoc(
      target,
      { name, ext: '', path: '', content: '', encoding: '', size: 0, created: stamp(), modified: '' },
      true,
    )
    doc.kind = 'order'
    doc.order = seed
      ? {
          id: seed.id,
          date: seed.date,
          group: seed.group,
          payer: seed.payer,
          lines: seed.lines.map(line => ({
            id: nextLineId++,
            name: line.name,
            price: line.price,
            count: line.count,
            shares: [...line.shares],
          })),
        }
      : { id: '', date: '', group: '', payer: -1, lines: [] }
    if (!doc.order.lines.length) addOrderLine(doc.order)
    attach(target)
    return doc
  }

  /** 保存成功后收起「正在编辑的那张订单」标签页；两栏都开着就一起收。 */
  function closeOrderTab(id: string): void {
    if (!id) return
    const index = docs.value.findIndex(doc => doc.kind === 'order' && doc.order?.id === id)
    if (index < 0) return
    for (const pane of [1, 0] as const) {
      if (paneTabs.value[pane].includes(index)) void closeDoc(index, pane, true)
    }
  }

  /** 工具页命名：「几何 / 几何 2……」，与订单页一致，重名自动编号。 */
  function toolName(base: string): string {
    const used = new Set(docs.value.map(doc => doc.name))
    if (!used.has(base)) return base
    let n = 2
    while (used.has(`${base} ${n}`)) n += 1
    return `${base} ${n}`
  }

  /**
   * 分账的「群组」「统计」页：全局只有一份，再点功能区按钮就切回已经开着的那一个。
   * 和订单页一样是临时标签，不写盘、不参与保存。
   */
  function openLedgerToolTab(kind: 'groups' | 'stats', base: string, pane?: number): DocState {
    const existing = docs.value.findIndex(doc => doc.kind === kind)
    if (existing >= 0) {
      activateDoc(existing, pane)
      return docs.value[existing]
    }
    const target = pane ?? active.value
    const doc = mountDoc(
      target,
      { name: toolName(base), ext: '', path: '', content: '', encoding: '', size: 0, created: stamp(), modified: '' },
      true,
    )
    doc.kind = kind
    attach(target)
    return doc
  }

  function openGroupsTab(pane?: number): DocState {
    return openLedgerToolTab('groups', '群组', pane)
  }

  function openStatsTab(pane?: number): DocState {
    return openLedgerToolTab('stats', '统计', pane)
  }

  /** 几何 / 函数页：每次新开一份草稿，默认值由工具模块给出。 */
  function openToolTab(kind: 'geometry' | 'function', base: string, pane?: number): DocState {
    const target = pane ?? active.value
    const doc = mountDoc(
      target,
      { name: toolName(base), ext: '', path: '', content: '', encoding: '', size: 0, created: stamp(), modified: '' },
      true,
    )
    doc.kind = kind
    if (kind === 'geometry') doc.geometry = defaultGeometryDraft()
    else doc.curve = defaultFunctionDraft()
    attach(target)
    return doc
  }

  function openGeometryTab(pane?: number): DocState {
    return openToolTab('geometry', '几何', pane)
  }

  function openFunctionTab(pane?: number): DocState {
    return openToolTab('function', '函数', pane)
  }

  /** 订单页追加一行空数据；共享者留空，由用户显式选择。 */
  function addOrderLine(order: LedgerOrderDraft): void {
    order.lines.push({ id: nextLineId++, name: '', price: '', count: 1, shares: [] })
  }

  function attach(pane: number): void {
    if (pane === 1 && layout.value === 'single') layout.value = 'vertical'
    active.value = pane
    caret.value = { line: 1, col: 1 }
  }

  /**
   * 把第 index 个文档显示在指定窗格。
   * 同一份文档可以同时挂在两个组，两组看到的是同一个 DocState，编辑任何一边都同步。
   */
  function activateDoc(index: number, pane?: number): void {
    if (index < 0 || index >= docs.value.length) return
    const target = pane === 1 ? 1 : pane === 0 ? 0 : active.value
    const tabs = paneTabs.value[target]
    if (!tabs.includes(index)) tabs.push(index)
    if (target === 1 && layout.value === 'single') layout.value = 'vertical'
    paneIndex.value[target] = index
    active.value = target
    caret.value = { line: 1, col: 1 }
    scheduleStats()
    requestAnimationFrame(() => {
      document.querySelector<HTMLTextAreaElement>(`[data-editor="${target}"]`)?.focus()
    })
  }

  /** 在当前窗格的标签之间循环。 */
  function cycleDoc(delta: number): void {
    const tabs = paneTabs.value[active.value]
    if (tabs.length < 2) return
    const at = Math.max(0, tabs.indexOf(paneIndex.value[active.value]))
    activateDoc(tabs[(at + delta + tabs.length) % tabs.length], active.value)
  }

  /**
   * 把一条标签搬到另一组（或同组内换位）。
   * 目标组已经开着同一份文档时，只把这一处的标签收掉并切过去，不产生重复标签。
   */
  function moveTab(index: number, pane: number, before: number | null = null): void {
    const fromIsFirst = paneTabs.value[0].includes(index)
    if (!fromIsFirst && !paneTabs.value[1].includes(index)) return
    const from: 0 | 1 = fromIsFirst ? 0 : 1
    const to: 0 | 1 = pane === 1 ? 1 : 0
    const source = paneTabs.value[from]
    const fromAt = source.indexOf(index)

    if (from === to) {
      let at = before === null ? source.length : before
      if (fromAt < at) at -= 1
      at = Math.max(0, Math.min(at, source.length - 1))
      if (at === fromAt) return
      source.splice(fromAt, 1)
      source.splice(at, 0, index)
    } else {
      source.splice(fromAt, 1)
      const target = paneTabs.value[to]
      if (!target.includes(index)) {
        const at = Math.max(0, Math.min(before === null ? target.length : before, target.length))
        target.splice(at, 0, index)
      }
      if (paneIndex.value[from] === index) {
        paneIndex.value[from] = source.length ? source[Math.min(fromAt, source.length - 1)] : -1
      }
      if (to === 1 && layout.value === 'single') layout.value = 'vertical'
    }

    paneIndex.value[to] = index
    active.value = to
    caret.value = { line: 1, col: 1 }
    scheduleStats()
    requestAnimationFrame(() => {
      document.querySelector<HTMLTextAreaElement>(`[data-editor="${to}"]`)?.focus()
    })
  }

  /** 一组空了就收成单栏；另一组的标签（去重后）整体接过来，标签不丢。 */
  function collapseEmptyGroup(): void {
    if (layout.value === 'single') {
      active.value = 0
      return
    }
    if (paneTabs.value[0].length && paneTabs.value[1].length) return
    const keep: 0 | 1 = paneTabs.value[0].length ? 0 : 1
    const merged: number[] = []
    for (const item of [...paneTabs.value[0], ...paneTabs.value[keep]]) {
      if (!merged.includes(item)) merged.push(item)
    }
    paneTabs.value[0] = merged
    paneIndex.value[0] = paneIndex.value[keep] >= 0 ? paneIndex.value[keep] : merged[0] ?? -1
    paneTabs.value[1] = []
    paneIndex.value[1] = -1
    layout.value = 'single'
    active.value = 0
  }

  /** 从文档池里彻底移除一份文档，并收拾两组里指向它的下表。 */
  function removeDoc(index: number): void {
    docs.value.splice(index, 1)
    for (let pane = 0; pane < 2; pane += 1) {
      const tabs = paneTabs.value[pane]
      const at = tabs.indexOf(index)
      if (at >= 0) tabs.splice(at, 1)
      // 先按池下标左移，再挑接替的活动标签，避免指向已挪位的下标。
      const shifted = tabs.map(item => (item > index ? item - 1 : item))
      paneTabs.value[pane] = shifted
      if (paneIndex.value[pane] === index) {
        paneIndex.value[pane] = shifted.length ? shifted[Math.max(0, Math.min(at, shifted.length - 1))] : -1
      } else if (paneIndex.value[pane] > index) {
        paneIndex.value[pane] -= 1
      }
    }
    collapseEmptyGroup()
    caret.value = { line: 1, col: 1 }
    scheduleStats()
  }

  /**
   * 关闭一组里的标签。
   * 另一组还开着同一份文档时只收这一处，内容继续留在池里；两处都关了才真正关闭。
   */
  async function closeDoc(index: number, pane?: number, silent = false): Promise<boolean> {
    const doc = docs.value[index]
    if (!doc) return false
    const group = pane === 1 ? 1 : pane === 0 ? 0 : active.value
    const tabs = paneTabs.value[group]
    const at = tabs.indexOf(index)
    if (at < 0) return false
    const shared = paneTabs.value[group === 0 ? 1 : 0].includes(index)
    if (doc.dirty && !shared && !silent) {
      const label = docFileName(doc)
      const ok = await askConfirm({
        title: '关闭文档？',
        message: `${label} 有未保存的更改，关闭后会丢失。`,
        confirmText: '关闭',
        danger: true,
      })
      if (!ok) return false
    }
    tabs.splice(at, 1)
    if (paneIndex.value[group] === index) {
      paneIndex.value[group] = tabs.length ? tabs[Math.min(at, tabs.length - 1)] : -1
    }
    if (shared) {
      if (!tabs.length) collapseEmptyGroup()
      caret.value = { line: 1, col: 1 }
      scheduleStats()
    } else {
      removeDoc(index)
    }
    return true
  }

  async function closeActiveDoc(): Promise<void> {
    const index = paneIndex.value[active.value]
    if (index < 0) return
    await closeDoc(index, active.value)
  }

  /**
   * 一次关闭多条标签（关闭左侧 / 右侧 / 其他 / 所有）。
   * 未保存的只提示一次；随后从后往前收，下标不会因为移除而挪位。
   * 收掉一组最后一条会触发合并，剩下的标签可能被挪到另一组，所以每条重新找它现在所在的组。
   */
  async function closeDocs(indices: number[], pane?: number): Promise<void> {
    const group = pane === 1 ? 1 : pane === 0 ? 0 : active.value
    const tabs = paneTabs.value[group]
    const targets = [...new Set(indices)].filter(index => tabs.includes(index)).sort((a, b) => b - a)
    if (!targets.length) return
    const other = paneTabs.value[group === 0 ? 1 : 0]
    const dirty = targets.filter(index => docs.value[index]?.dirty && !other.includes(index))
    if (dirty.length) {
      const ok = await askConfirm({
        title: dirty.length === 1 ? '关闭文档？' : `关闭 ${dirty.length} 个文档？`,
        message:
          dirty.length === 1
            ? `${docFileName(docs.value[dirty[0]])} 有未保存的更改，关闭后会丢失。`
            : `其中 ${dirty.length} 个文档有未保存的更改，关闭后会丢失。`,
        confirmText: '关闭',
        danger: true,
      })
      if (!ok) return
    }
    for (const index of targets) {
      const where = paneTabs.value[group].includes(index)
        ? group
        : paneTabs.value[0].includes(index)
          ? 0
          : paneTabs.value[1].includes(index)
            ? 1
            : -1
      if (where < 0) continue
      await closeDoc(index, where, true)
    }
  }

  async function bootstrap(): Promise<void> {
    try {
      const boot = await api.getBootstrap()
      version.value = boot.version
      settings.value = boot.settings
      fonts.value = boot.fonts ?? []
      fileOrder.value = boot.order ?? {}
      files.value = sortFiles(boot.files ?? [])
      folders.value = boot.folders ?? []
      folderMissing.value = !boot.folderReady
      warning.value = boot.warning
      scheduleStats()
    } catch (error) {
      fail(error)
    }
  }

  function sortFiles(list: FileEntry[]): FileEntry[] {
    return applyFileOrder(list, fileOrder.value)
  }

  async function refreshFiles(): Promise<void> {
    try {
      const [list, dirs] = await Promise.all([api.listFiles(), api.listFolders()])
      files.value = sortFiles(list)
      folders.value = dirs
      folderMissing.value = false
    } catch (error) {
      // 列表失败时再问一次目录本身：目录没了就留给文件栏提示重新选择，
      // 其它错误（权限等）保留已有列表，免得一次抖动把面板清空。
      const ready = await api.folderReady().catch(() => false)
      folderMissing.value = !ready
      if (!ready) {
        files.value = []
        folders.value = []
      }
      fail(error)
    }
  }

  /** 目录可能被外部删掉：新建与保存前先确认，避免把文件写到兜底位置。 */
  async function checkFolder(): Promise<boolean> {
    const ready = await api.folderReady().catch(() => false)
    folderMissing.value = !ready
    if (!ready) {
      files.value = []
      folders.value = []
    }
    return ready
  }

  async function openFile(path: string, pane?: number): Promise<void> {
    const target = pane ?? active.value
    const existing = path ? docs.value.findIndex(doc => doc.path === path) : -1
    if (existing >= 0) {
      activateDoc(existing, target)
      return
    }
    try {
      const payload = await api.readFile(path)
      mountDoc(target, payload, false)
      attach(target)
      scheduleStats()
    } catch (error) {
      fail(error)
    }
  }

  /** 把标签拖进编辑面时按文档 id 定位：没落盘的临时文档也能在另一组再开一份。 */
  function openDocById(id: number, pane?: number): void {
    const index = docs.value.findIndex(doc => doc.id === id)
    if (index >= 0) activateDoc(index, pane)
  }

  /** 新建文件落盘到「文件栏里选中的目录」；没选就放工作目录根。 */
  function newFileDir(): string {
    return ui().selectedDir || settings.value.folderPath
  }

  async function createNewFile(pane?: number): Promise<void> {
    if (!(await checkFolder())) {
      toast('工作目录不存在，请先在文件夹面板选择目录', 'error')
      return
    }
    const target = pane ?? active.value
    try {
      const payload = await api.createTextFile(newFileDir())
      mountDoc(target, payload, false)
      attach(target)
      await refreshFiles()
      scheduleStats()
    } catch (error) {
      fail(error)
    }
  }

  /** 在指定目录（默认文件栏选中目录）新建子文件夹，成功后把它设为当前目录。 */
  async function createFolder(name: string, parent?: string): Promise<boolean> {
    if (!(await checkFolder())) {
      toast('工作目录不存在，请先在文件夹面板选择目录', 'error')
      return false
    }
    try {
      const created = await api.createFolder(parent || newFileDir(), name)
      await refreshFiles()
      ui().selectedDir = created
      ui().selection = []
      ui().selected = null
      return true
    } catch (error) {
      fail(error)
      return false
    }
  }

  // ------------------------------------------------------------ 保存

  async function saveIndex(index: number): Promise<void> {
    const doc = docs.value[index]
    if (!doc || doc.kind !== 'text') return
    if (!doc.path || doc.temp) {
      await saveIntoFolder(index)
      return
    }
    busy.value = true
    try {
      const payload = await api.writeFile(doc.path, doc.content, doc.encoding)
      doc.size = payload.size
      doc.modified = payload.modified
      doc.encoding = payload.encoding
      doc.dirty = false
      toast('已保存')
      await refreshFiles()
    } catch (error) {
      fail(error)
    } finally {
      busy.value = false
    }
  }

  /**
   * 没有路径的文档（临时文件、Solstice 生成的结果）直接落到文件栏当前目录：
   * 由后端把缺失的目录建出来，重名自动编号，不弹系统「另存为」。
   */
  async function saveIntoFolder(index: number): Promise<void> {
    const doc = docs.value[index]
    if (!doc) return
    if (!(await checkFolder())) {
      toast('工作目录不存在，请先在文件夹面板选择目录', 'error')
      return
    }
    busy.value = true
    try {
      const payload = await api.saveDocument(newFileDir(), doc.name || '未命名', doc.content, doc.encoding)
      doc.name = payload.name
      doc.ext = payload.ext || ''
      doc.path = payload.path
      doc.encoding = payload.encoding
      doc.size = payload.size
      doc.created = payload.created || doc.created
      doc.modified = payload.modified
      doc.temp = false
      doc.dirty = false
      toast('已保存')
      await refreshFiles()
    } catch (error) {
      fail(error)
    } finally {
      busy.value = false
    }
  }

  async function saveIndexAs(index: number): Promise<void> {
    const doc = docs.value[index]
    if (!doc || doc.kind !== 'text') return
    busy.value = true
    try {
      const defaultName = doc.ext ? docFileName(doc) : `${doc.name || '未命名'}.txt`
      const path = await api.chooseSavePath(defaultName)
      if (!path) return
      const payload = await api.saveAs(path, doc.content, doc.encoding)
      doc.name = payload.name
      doc.ext = payload.ext || ''
      doc.path = payload.path
      doc.encoding = payload.encoding
      doc.size = payload.size
      doc.created = payload.created || doc.created
      doc.modified = payload.modified
      doc.temp = false
      doc.dirty = false
      toast('已保存')
      await refreshFiles()
    } catch (error) {
      fail(error)
    } finally {
      busy.value = false
    }
  }

  async function save(pane?: number): Promise<void> {
    const index = paneIndex.value[pane ?? active.value]
    if (index < 0) return
    await saveIndex(index)
  }

  async function saveAs(pane?: number): Promise<void> {
    const index = paneIndex.value[pane ?? active.value]
    if (index < 0) return
    await saveIndexAs(index)
  }

  /** 关闭窗口前逐个保存，任一份没落盘就返回 false。 */
  async function saveAll(): Promise<boolean> {
    for (let index = 0; index < docs.value.length; index += 1) {
      const doc = docs.value[index]
      if (!doc.dirty) continue
      await saveIndex(index)
      if (docs.value[index] && docs.value[index].dirty) return false
    }
    return true
  }

  // ------------------------------------------------------------ 文件操作

  /** 打开工作目录之外的文件：原文件不搬动，保存写回原路径。 */
  async function openExternal(pane?: number): Promise<void> {
    const target = pane ?? active.value
    try {
      const payload = await api.pickOpenFile()
      if (!payload || !payload.path) return
      const existing = docs.value.findIndex(doc => doc.path === payload.path)
      if (existing >= 0) {
        activateDoc(existing, target)
        return
      }
      mountDoc(target, payload, false)
      attach(target)
      scheduleStats()
    } catch (error) {
      fail(error)
    }
  }

  async function renameFile(entry: FileEntry, name: string): Promise<void> {
    // 先记下旧路径：有的实现会就地改写 entry，等 await 回来再比对就晚了。
    const from = entry.path
    try {
      const payload = await api.renameFile(from, name)
      for (const doc of docs.value) {
        if (doc.path === from) {
          // 改名只动磁盘上的名字，内容没有写盘：dirty 保持原样，后缀按新名字算。
          doc.path = payload.path
          doc.name = payload.name
          doc.ext = payload.ext ?? ''
        }
      }
      await refreshFiles()
      ui().renameTarget = null
    } catch (error) {
      fail(error)
    }
  }

  /** 多选删除：一次确认，逐个落盘，最后统一收拾标签。 */
  async function deleteFiles(entries: FileEntry[]): Promise<void> {
    if (!entries.length) return
    const ok = await askConfirm({
      title: '确认删除？',
      message:
        entries.length === 1
          ? `${entries[0].name} 将被永久删除。`
          : `已选的 ${entries.length} 个文件将被永久删除。`,
      confirmText: '删除',
      danger: true,
    })
    if (!ok) return
    try {
      for (const entry of entries) {
        await api.deleteFile(entry.path)
      }
      const paths = new Set(entries.map(entry => entry.path.toLowerCase()))
      const opened = docs.value
        .map((doc, index) => (paths.has(doc.path.toLowerCase()) ? index : -1))
        .filter(index => index >= 0)
        .sort((a, b) => b - a)
      for (const index of opened) removeDoc(index)
      ui().selection = []
      ui().selected = null
      await refreshFiles()
      scheduleStats()
    } catch (error) {
      fail(error)
    }
  }

  async function deleteFile(entry: FileEntry): Promise<void> {
    await deleteFiles([entry])
  }

  /**
   * 拖拽落点：需要时先把文件移到目标目录，再按落点插到 anchor 前后。
   * anchor 为 null 表示只移动、不改顺序（拖到文件夹行或根目录上）。
   */
  async function dropFiles(
    entries: FileEntry[],
    targetDir: string,
    anchor: { name: string; after: boolean } | null = null,
  ): Promise<void> {
    if (!entries.length) return
    const key = dirPathKey(targetDir)
    const moving = entries.filter(entry => dirKey(entry.path) !== key)
    try {
      const landed: { name: string; path: string }[] = []
      for (const entry of entries) {
        if (dirKey(entry.path) === key) {
          landed.push({ name: entry.name, path: entry.path })
          continue
        }
        const payload = await api.moveFile(entry.path, targetDir)
        for (const doc of docs.value) {
          if (doc.path === entry.path) {
            doc.path = payload.path
            doc.name = payload.name
            doc.ext = payload.ext || doc.ext
          }
        }
        landed.push({ name: docFileName(payload), path: payload.path })
      }
      if (moving.length) {
        await refreshFiles()
        toast(`已移动 ${moving.length} 个文件`)
      }
      ui().selection = landed.map(item => item.path)
      ui().selected = files.value.find(file => file.path === landed[0]?.path) ?? null
      ui().selectedDir = targetDir
      if (!anchor) return

      const landedNames = new Set(landed.map(item => item.name.toLowerCase()))
      const siblings = files.value.filter(file => dirKey(file.path) === key)
      const rest = siblings.filter(file => !landedNames.has(file.name.toLowerCase())).map(file => file.name)
      let index = rest.findIndex(name => name.toLowerCase() === anchor.name.toLowerCase())
      if (index < 0) index = rest.length
      else if (anchor.after) index += 1
      const names = [...rest.slice(0, index), ...landed.map(item => item.name), ...rest.slice(index)]
      await reorderFiles(targetDir, names)
    } catch (error) {
      fail(error)
    }
  }

  /** 拖到文件夹行上：只移动，顺序按名称落在已知项之后。 */
  async function moveFiles(entries: FileEntry[], targetDir: string): Promise<void> {
    await dropFiles(entries, targetDir, null)
  }

  /** 拖拽排序：只影响同一目录内的显示顺序，落一份偏好到配置目录。 */
  async function reorderFiles(dir: string, names: string[]): Promise<void> {
    fileOrder.value = { ...fileOrder.value, [dirPathKey(dir)]: names }
    files.value = sortFiles(files.value)
    try {
      await api.setFileOrder(dir, names)
    } catch (error) {
      fail(error)
    }
  }

  async function duplicateFile(entry: FileEntry): Promise<void> {
    try {
      await api.duplicateFile(entry.path)
      await refreshFiles()
      toast('已创建副本')
    } catch (error) {
      fail(error)
    }
  }

  /** 窗口外拖进文件栏：按落点目录复制一份，原文件不动、也不自动打开。 */
  async function importFiles(dir: string, paths: string[]): Promise<void> {
    if (!paths.length) return
    if (!(await checkFolder())) {
      toast('工作目录不存在，请先在文件夹面板选择目录', 'error')
      return
    }
    try {
      const imported = await api.importFiles(dir, paths)
      await refreshFiles()
      if (!imported.length) {
        toast('文件已在目标文件夹中')
        return
      }
      const alive = new Set(files.value.map(file => file.path))
      const entries = imported.filter(entry => alive.has(entry.path))
      ui().selectedDir = dir
      ui().selection = entries.map(entry => entry.path)
      ui().selected = entries[0] ?? null
      lastImport.value = { dir, paths: entries.map(entry => entry.path) }
      const name = paths.length === 1 ? (paths[0].split(/[\\/]/).pop() ?? '') : ''
      toast(name ? `已复制 ${name}` : `已复制 ${paths.length} 个文件`)
    } catch (error) {
      fail(error)
    }
  }

  async function copyPath(entry: FileEntry): Promise<void> {
    await api.setClipboardText(entry.path)
    toast('路径已复制')
  }

  async function reveal(entry: FileEntry): Promise<void> {
    try {
      await api.reveal(entry.path)
    } catch (error) {
      fail(error)
    }
  }

  // ------------------------------------------------------------ 文件夹

  function pathUnder(path: string, dir: string): boolean {
    const p = path.toLowerCase()
    const d = dir.toLowerCase()
    return p === d || p.startsWith(`${d}\\`) || p.startsWith(`${d}/`)
  }

  function folderName(dir: string): string {
    const cut = Math.max(dir.lastIndexOf('\\'), dir.lastIndexOf('/'))
    return cut >= 0 ? dir.slice(cut + 1) : dir
  }

  /** 改目录名后，目录里所有文档的 path 一起搬过去，保存仍落在新位置。 */
  async function renameFolder(dir: string, name: string): Promise<void> {
    try {
      const next = await api.renameFolder(dir, name)
      for (const doc of docs.value) {
        if (pathUnder(doc.path, dir)) doc.path = next + doc.path.slice(dir.length)
      }
      if (pathUnder(ui().selectedDir, dir)) ui().selectedDir = next + ui().selectedDir.slice(dir.length)
      if (ui().selection.some(path => pathUnder(path, dir))) {
        ui().selection = ui().selection.map(path => (pathUnder(path, dir) ? next + path.slice(dir.length) : path))
      }
      const picked = ui().selected
      if (picked && pathUnder(picked.path, dir)) {
        ui().selected = { ...picked, path: next + picked.path.slice(dir.length) }
      }
      ui().renameFolder = null
      await refreshFiles()
    } catch (error) {
      fail(error)
    }
  }

  async function duplicateFolder(dir: string): Promise<void> {
    try {
      await api.duplicateFolder(dir)
      await refreshFiles()
      toast('已创建文件夹副本')
    } catch (error) {
      fail(error)
    }
  }

  /** 删目录连同里面全部文件；标签、选中项、当前目录一起收拾干净。 */
  async function deleteFolder(dir: string): Promise<void> {
    const inside = files.value.filter(entry => pathUnder(entry.path, dir))
    const label = folderName(dir)
    const ok = await askConfirm({
      title: '确认删除文件夹？',
      message: inside.length
        ? `文件夹「${label}」及其中 ${inside.length} 个文件将被永久删除。`
        : `文件夹「${label}」将被永久删除。`,
      confirmText: '删除',
      danger: true,
    })
    if (!ok) return
    try {
      await api.deleteFolder(dir)
      const opened = docs.value
        .map((doc, index) => (pathUnder(doc.path, dir) ? index : -1))
        .filter(index => index >= 0)
        .sort((a, b) => b - a)
      for (const index of opened) removeDoc(index)
      if (pathUnder(ui().selectedDir, dir)) {
        const cut = Math.max(dir.lastIndexOf('\\'), dir.lastIndexOf('/'))
        ui().selectedDir = cut > 0 ? dir.slice(0, cut) : settings.value.folderPath
      }
      ui().selection = []
      ui().selected = null
      await refreshFiles()
      scheduleStats()
    } catch (error) {
      fail(error)
    }
  }

  async function copyFolderPath(dir: string): Promise<void> {
    await api.setClipboardText(dir)
    toast('路径已复制')
  }

  async function revealFolder(dir: string): Promise<void> {
    try {
      await api.reveal(dir)
    } catch (error) {
      fail(error)
    }
  }

  // ------------------------------------------------------------ 编辑

  function trimHistory(doc: DocState): void {
    let total = 0
    for (const snap of doc.history) total += snap.content.length
    while (doc.history.length > HISTORY_LIMIT || (total > HISTORY_BYTES && doc.history.length > 2)) {
      const removed = doc.history.shift()
      if (!removed) break
      total -= removed.content.length
      doc.histIndex -= 1
    }
    if (doc.histIndex < 0) doc.histIndex = 0
  }

  function pushHistory(pane: number, force = false): void {
    const index = paneIndex.value[pane]
    if (index < 0) return
    const doc = docs.value[index]
    const now = Date.now()
    const sel = selectionOf(pane)
    const snap: Snapshot = { content: doc.content, start: sel.start, end: sel.end }
    const atTop = doc.histIndex === doc.history.length - 1
    if (force || !atTop || now - doc.histTime > BURST_MS) {
      doc.history.splice(doc.histIndex + 1)
      doc.history.push(snap)
      doc.histIndex = doc.history.length - 1
    } else {
      doc.history[doc.histIndex] = snap
    }
    doc.histTime = now
    trimHistory(doc)
  }

  function onInput(pane: number, value: string): void {
    const index = paneIndex.value[pane]
    if (index < 0) return
    const doc = docs.value[index]
    if (doc.content === value) return
    doc.content = value
    doc.dirty = true
    pushHistory(pane)
    scheduleStats()
  }

  function undo(pane?: number): void {
    const index = paneIndex.value[pane ?? active.value]
    if (index < 0) return
    const doc = docs.value[index]
    if (doc.histIndex <= 0) return
    doc.histIndex -= 1
    const snap = doc.history[doc.histIndex]
    doc.content = snap.content
    doc.dirty = true
    doc.histTime = 0
    scheduleStats()
    const target = pane ?? active.value
    requestAnimationFrame(() => restoreSelection(target, snap.start, snap.end))
  }

  function redo(pane?: number): void {
    const index = paneIndex.value[pane ?? active.value]
    if (index < 0) return
    const doc = docs.value[index]
    if (doc.histIndex >= doc.history.length - 1) return
    doc.histIndex += 1
    const snap = doc.history[doc.histIndex]
    doc.content = snap.content
    doc.dirty = true
    doc.histTime = 0
    scheduleStats()
    const target = pane ?? active.value
    requestAnimationFrame(() => restoreSelection(target, snap.start, snap.end))
  }

  function replaceRange(pane: number, start: number, end: number, text: string): void {
    const index = paneIndex.value[pane]
    if (index < 0) return
    const doc = docs.value[index]
    doc.content = doc.content.slice(0, start) + text + doc.content.slice(end)
    doc.dirty = true
    pushHistory(pane, true)
    scheduleStats()
    requestAnimationFrame(() => restoreSelection(pane, start + text.length, start + text.length))
  }

  function selectedText(pane?: number): string {
    const target = pane ?? active.value
    const index = paneIndex.value[target]
    if (index < 0) return ''
    const { start, end } = selectionOf(target)
    return docs.value[index].content.slice(start, end)
  }

  async function copy(pane?: number): Promise<void> {
    const text = selectedText(pane)
    if (!text) return
    await api.setClipboardText(text)
  }

  async function cut(pane?: number): Promise<void> {
    const target = pane ?? active.value
    const { start, end } = selectionOf(target)
    if (start === end) return
    const text = selectedText(target)
    await api.setClipboardText(text)
    replaceRange(target, start, end, '')
  }

  async function paste(pane?: number): Promise<void> {
    const target = pane ?? active.value
    if (paneIndex.value[target] < 0) return
    const text = await api.clipboardText()
    if (!text) return
    const { start, end } = selectionOf(target)
    replaceRange(target, start, end, text)
  }

  function deleteSelection(pane?: number): void {
    const target = pane ?? active.value
    const { start, end } = selectionOf(target)
    if (start === end) return
    replaceRange(target, start, end, '')
  }

  function selectAll(pane?: number): void {
    const target = pane ?? active.value
    const el = document.querySelector<HTMLTextAreaElement>(`[data-editor="${target}"]`)
    if (!el) return
    el.focus()
    el.select()
  }

  /** Alt+Enter：把选区（没有选区就取当前行）里的「起-止」「起-步长-止」换成数列。 */
  async function quickGenerate(pane?: number): Promise<void> {
    const target = pane ?? active.value
    const index = paneIndex.value[target]
    if (index < 0) {
      toast('先打开一个文档', 'error')
      return
    }
    const doc = docs.value[index]
    const sel = selectionOf(target)
    let start = sel.start
    let end = sel.end
    if (start === end) {
      start = doc.content.lastIndexOf('\n', Math.max(0, start - 1)) + 1
      const lineEnd = doc.content.indexOf('\n', start)
      end = lineEnd < 0 ? doc.content.length : lineEnd
    }
    while (start < end && /\s/.test(doc.content[start])) start += 1
    while (end > start && /\s/.test(doc.content[end - 1])) end -= 1
    const expr = doc.content.slice(start, end)
    if (!expr) {
      toast('先选中或输入「起-止」或「起-步长-止」', 'error')
      return
    }
    try {
      const result = await api.quickGenerate(expr)
      if (!result.ok) {
        toast(result.detail || '无法识别数列表达式', 'error')
        return
      }
      replaceRange(target, start, end, result.text)
    } catch (error) {
      fail(error)
    }
  }

  function transformSelection(pane: number, transform: (text: string) => string): void {
    const index = paneIndex.value[pane]
    if (index < 0) {
      toast('未打开文档')
      return
    }
    const { start, end } = selectionOf(pane)
    if (start === end) {
      toast('未选择文本')
      return
    }
    const doc = docs.value[index]
    const selected = doc.content.slice(start, end)
    const next = transform(selected)
    if (next === selected) return
    doc.content = doc.content.slice(0, start) + next + doc.content.slice(end)
    doc.dirty = true
    pushHistory(pane, true)
    scheduleStats()
    requestAnimationFrame(() => restoreSelection(pane, start, start + next.length))
  }

  // 分栏时把当前文件在第二组再开一次：同一份文档，两边同步编辑。
  function setLayout(next: Layout): void {
    if (next !== 'single') {
      if (!paneTabs.value[1].length) {
        const current = paneIndex.value[0]
        if (current >= 0) paneTabs.value[1] = [current]
      }
      if (paneIndex.value[1] < 0) paneIndex.value[1] = paneTabs.value[1][0] ?? -1
    } else {
      // 取消分栏时把第二组的标签并回第一组，同一份文档只留一个标签。
      for (const item of paneTabs.value[1]) {
        if (!paneTabs.value[0].includes(item)) paneTabs.value[0].push(item)
      }
      if (paneIndex.value[1] >= 0) paneIndex.value[0] = paneIndex.value[1]
      paneTabs.value[1] = []
      paneIndex.value[1] = -1
      active.value = 0
    }
    layout.value = next
    if (next === 'single') active.value = 0
    scheduleStats()
  }

  function setActive(pane: number): void {
    if (pane === 1 && layout.value === 'single') return
    active.value = pane
    caret.value = { line: 1, col: 1 }
    scheduleStats()
  }

  function updateCaret(position: number): void {
    const content = activeDoc.value.content
    const clamped = Math.max(0, Math.min(position, content.length))
    let line = 1
    let lastBreak = -1
    for (let i = 0; i < clamped; i += 1) {
      if (content.charCodeAt(i) === 10) {
        line += 1
        lastBreak = i
      }
    }
    caret.value = { line, col: clamped - lastBreak }
  }

  // ------------------------------------------------------------ 计算

  // 双矩阵操作固定用两组窗格：上面/左边是第一组，下面/右边是第二组。
  const PAIR_OPS = new Set(['madd', 'mmul'])

  async function runFormula(op: string): Promise<void> {
    const doc = activeDoc.value
    if (paneIndex.value[active.value] < 0) {
      setOutput('提示', '当前没有打开文档', 'error')
      return
    }
    const pairPane = active.value === 0 ? 1 : 0
    const pair = docAt(pairPane)

    if (PAIR_OPS.has(op) && (paneIndex.value[0] < 0 || paneIndex.value[1] < 0)) {
      setOutput('提示', '矩阵加法与矩阵乘法需要分栏后两边各打开一个文档', 'error')
      return
    }

    // 单参数操作优先算选中内容，和原版「对选中内容操作」一致。
    const selection = selectedText()
    const primary = selection.trim() ? selection : doc.content

    if (!primary.trim() && !PAIR_OPS.has(op)) {
      setOutput('提示', '当前文档没有内容', 'error')
      return
    }

    const left = PAIR_OPS.has(op) ? docAt(0).content : primary
    const right = PAIR_OPS.has(op) ? docAt(1).content : pair.content
    try {
      const result = await api.computeFormula(op, left, right)
      applyResult(result)
    } catch (error) {
      setOutput('计算失败', describeError(error), 'error')
    }
  }

  async function generate(payload: GeneratePayload): Promise<void> {
    try {
      const result = await api.generateData(payload)
      applyResult(result)
      if (result.ok) ui().generateKind = null
    } catch (error) {
      setOutput('生成失败', describeError(error), 'error')
    }
  }

  async function sample(size: number, repeat: boolean): Promise<void> {
    const doc = activeDoc.value
    try {
      const result = await api.sampleData(doc.content, size, repeat)
      applyResult(result)
      if (result.ok) ui().sampleOpen = false
    } catch (error) {
      setOutput('抽样失败', describeError(error), 'error')
    }
  }

  async function transform(op: string): Promise<void> {
    const doc = activeDoc.value
    if (!doc.content.trim()) {
      setOutput('提示', '当前文档没有内容', 'error')
      return
    }
    try {
      const result = await api.transformData(op, doc.content)
      applyResult(result)
    } catch (error) {
      setOutput('数据操作失败', describeError(error), 'error')
    }
  }

  async function runScript(): Promise<void> {
    const source = script.value.trim()
    if (!source) {
      toast('脚本是空的', 'error')
      return
    }
    try {
      const payload = await api.runSolstice(
        source,
        [docAt(0).content, docAt(1).content],
        active.value,
        output.value.text,
        ans.value,
      )
      if (payload.error) {
        setOutput('Solstice', payload.error, 'error')
        return
      }

      let clipboard: string | null = null
      let lastText = ''
      let lastError: string | null = null
      for (const step of payload.steps ?? []) {
        if (!step.ok) {
          lastError = `${step.command}：${step.error}`
          continue
        }
        lastText = step.text
        if (step.target === 'clipboard') clipboard = step.text
      }

      if (payload.docs) {
        // 两组可能开着同一份文档，写回按文档去重，后写的结果覆盖前面的。
        const writes = new Map<number, string>()
        payload.docs.forEach((content, pane) => {
          if (pane > 1) return
          const index = paneIndex.value[pane]
          if (index < 0) {
            if (!content) return
            const doc = mountTemp(pane, content)
            doc.dirty = true
            if (pane === 1 && layout.value === 'single') layout.value = 'vertical'
            return
          }
          writes.set(index, content)
        })
        for (const [index, content] of writes) {
          const doc = docs.value[index]
          if (!doc || doc.content === content) continue
          doc.content = content
          doc.dirty = true
        }
        scheduleStats()
      }

      if (clipboard !== null) {
        await api.setClipboardText(clipboard)
      }

      ans.value = payload.ans
      if (lastError) {
        setOutput('Solstice', lastError, 'error')
      } else if (lastText) {
        setOutput('Solstice', lastText, 'ok')
      }
    } catch (error) {
      setOutput('Solstice 失败', describeError(error), 'error')
    }
  }

  async function copyOutput(): Promise<void> {
    if (!output.value.text) return
    await api.setClipboardText(output.value.text)
    toast('已复制')
  }

  /** 工具页（几何 / 函数）把结果贴到剪贴板，走同一个绑定。 */
  async function copyText(text: string): Promise<void> {
    if (!text) return
    await api.setClipboardText(text)
    toast('已复制')
  }

  function clearOutput(): void {
    output.value = { label: '', text: '', kind: 'ok' }
  }

  // ------------------------------------------------------------ 设置

  async function applySettings(next: Settings, silent = false): Promise<Settings | null> {
    try {
      const before = settings.value.folderPath
      const saved = await api.saveSettings(next)
      settings.value = saved
      if (before !== saved.folderPath) {
        await refreshFiles()
      }
      if (!silent) toast('设置已保存')
      return saved
    } catch (error) {
      fail(error)
      return null
    }
  }

  async function toggleWordWrap(): Promise<void> {
    await applySettings({ ...settings.value, wordWrap: !settings.value.wordWrap }, true)
  }

  async function saveOutputAs(): Promise<void> {
    if (!output.value.text) return
    try {
      const path = await api.chooseSavePath('输出.txt')
      if (!path) return
      await api.saveAs(path, output.value.text, 'UTF-8')
      toast('已另存')
      await refreshFiles()
    } catch (error) {
      fail(error)
    }
  }

  async function resetFolder(): Promise<void> {
    try {
      settings.value = await api.resetFolder()
      await refreshFiles()
    } catch (error) {
      fail(error)
    }
  }

  async function chooseFolder(): Promise<void> {
    try {
      const folder = await api.chooseFolder()
      if (!folder) return
      await applySettings({ ...settings.value, folderPath: folder })
    } catch (error) {
      fail(error)
    }
  }

  return {
    version,
    settings,
    fonts,
    files,
    folders,
    folderMissing,
    lastImport,
    docs,
    paneTabs,
    draggingTab,
    layout,
    active,
    output,
    ans,
    script,
    stats,
    caret,
    warning,
    busy,
    activeDoc,
    anyDirty,
    hasDocs,
    docAt,
    paneIndex,
    bootstrap,
    refreshFiles,
    openFile,
    openDocById,
    openOrderTab,
    closeOrderTab,
    openGroupsTab,
    openStatsTab,
    openGeometryTab,
    openFunctionTab,
    addOrderLine,
    createNewFile,
    createFolder,
    closeDoc,
    closeDocs,
    closeActiveDoc,
    activateDoc,
    cycleDoc,
    moveTab,
    save,
    saveAs,
    saveAll,
    openExternal,
    renameFile,
    deleteFile,
    deleteFiles,
    dropFiles,
    moveFiles,
    reorderFiles,
    duplicateFile,
    importFiles,
    reveal,
    copyPath,
    renameFolder,
    duplicateFolder,
    deleteFolder,
    copyFolderPath,
    revealFolder,
    onInput,
    undo,
    redo,
    copy,
    cut,
    paste,
    deleteSelection,
    selectAll,
    quickGenerate,
    transformSelection,
    setLayout,
    setActive,
    updateCaret,
    runFormula,
    generate,
    sample,
    transform,
    runScript,
    copyOutput,
    copyText,
    clearOutput,
    applySettings,
    toggleWordWrap,
    saveOutputAs,
    resetFolder,
    chooseFolder,
    replaceRange,
    scheduleStats,
    setOutput,
  }
})
