// 绑定封装：桌面版走 Wails 注入的 window.go，浏览器预览走 mock。
// 组件只认这里的类型，不直接碰生成代码，也不碰 window.go。

import * as bind from '../wailsjs/go/main/App'
import { model as bindModel } from '../wailsjs/go/models'
import { mock } from './mock'
import type {
  Bootstrap,
  ComputeResult,
  DocPayload,
  FileEntry,
  GeneratePayload,
  LedgerData,
  LedgerGroup,
  LedgerOrder,
  LedgerOrderDetail,
  LedgerSettlement,
  LedgerStats,
  Settings,
  SolsticePayload,
  TextStats,
} from './types'

export const isDesktop = typeof window !== 'undefined' && Boolean((window as unknown as { go?: unknown }).go)

function errorMessage(error: unknown): string {
  if (typeof error === 'string') return error
  if (error instanceof Error) return error.message
  return '操作失败'
}

async function invoke<T>(fn: () => Promise<unknown>): Promise<T> {
  try {
    return (await fn()) as T
  } catch (error) {
    throw new Error(errorMessage(error))
  }
}

function pick<T>(value: T): Promise<T> {
  return Promise.resolve(value)
}

export const api = {
  getBootstrap(): Promise<Bootstrap> {
    return isDesktop ? invoke(() => bind.GetBootstrap()) : pick(mock.getBootstrap())
  },

  folderReady(): Promise<boolean> {
    return isDesktop ? invoke(() => bind.FolderReady()) : pick(mock.folderReady())
  },

  /** 原生标题栏与窗口底色跟随界面主题；浏览器预览没有原生窗口，静默跳过。 */
  setWindowTheme(theme: 'light' | 'dark'): Promise<void> {
    return isDesktop ? invoke(() => bind.SetWindowTheme(theme)) : pick(undefined)
  },

  listFiles(): Promise<FileEntry[]> {
    return isDesktop ? invoke(() => bind.ListFiles()) : pick(mock.listFiles() as FileEntry[])
  },

  listFolders(): Promise<string[]> {
    return isDesktop ? invoke(() => bind.ListFolders()) : pick(mock.listFolders())
  },

  createFolder(parent: string, name: string): Promise<string> {
    return isDesktop ? invoke(() => bind.CreateFolder(parent, name)) : pick(mock.createFolder(parent, name))
  },

  renameFolder(path: string, name: string): Promise<string> {
    return isDesktop ? invoke(() => bind.RenameFolder(path, name)) : pick(mock.renameFolder(path, name))
  },

  duplicateFolder(path: string): Promise<string> {
    return isDesktop ? invoke(() => bind.DuplicateFolder(path)) : pick(mock.duplicateFolder(path))
  },

  deleteFolder(path: string): Promise<void> {
    return isDesktop ? invoke(() => bind.DeleteFolder(path)) : pick(mock.deleteFolder(path))
  },

  setFileOrder(dir: string, names: string[]): Promise<void> {
    return isDesktop ? invoke(() => bind.SetFileOrder(dir, names)) : pick(mock.setFileOrder(dir, names))
  },

  moveFile(path: string, dir: string): Promise<DocPayload> {
    return isDesktop ? invoke(() => bind.MoveFile(path, dir)) : pick(mock.moveFile(path, dir))
  },

  readFile(path: string): Promise<DocPayload> {
    return isDesktop ? invoke(() => bind.ReadFile(path)) : pick(mock.readFile(path))
  },

  createTextFile(dir: string): Promise<DocPayload> {
    return isDesktop ? invoke(() => bind.CreateTextFile(dir)) : pick(mock.createTextFile(dir))
  },

  writeFile(path: string, content: string, encoding: string): Promise<DocPayload> {
    return isDesktop ? invoke(() => bind.WriteFile(path, content, encoding)) : pick(mock.writeFile(path, content, encoding))
  },

  pickOpenFile(): Promise<DocPayload | null> {
    return isDesktop ? invoke(() => bind.PickOpenFile()) : pick(mock.pickOpenFile())
  },

  renameFile(path: string, name: string): Promise<DocPayload> {
    return isDesktop ? invoke(() => bind.RenameFile(path, name)) : pick(mock.renameFile(path, name))
  },

  deleteFile(path: string): Promise<void> {
    return isDesktop ? invoke(() => bind.DeleteFile(path)) : pick(mock.deleteFile(path))
  },

  duplicateFile(path: string): Promise<DocPayload> {
    return isDesktop ? invoke(() => bind.DuplicateFile(path)) : pick(mock.duplicateFile(path))
  },

  /** 把窗口外拖进来的文件复制到文件栏落点目录。 */
  importFiles(dir: string, paths: string[]): Promise<FileEntry[]> {
    return isDesktop ? invoke(() => bind.ImportFiles(dir, paths)) : pick(mock.importFiles())
  },

  chooseFolder(): Promise<string> {
    return isDesktop ? invoke(() => bind.ChooseFolder()) : pick(mock.chooseFolder())
  },

  chooseSavePath(name: string): Promise<string> {
    return isDesktop ? invoke(() => bind.ChooseSavePath(name)) : pick(mock.chooseSavePath(name))
  },

  saveAs(path: string, content: string, encoding: string): Promise<DocPayload> {
    return isDesktop ? invoke(() => bind.SaveAs(path, content, encoding)) : pick(mock.saveAs(path, content, encoding))
  },

  saveDocument(dir: string, name: string, content: string, encoding: string): Promise<DocPayload> {
    return isDesktop
      ? invoke(() => bind.SaveDocument(dir, name, content, encoding))
      : pick(mock.saveDocument(dir, name, content, encoding))
  },

  saveSettings(settings: Settings): Promise<Settings> {
    return isDesktop ? invoke(() => bind.SaveSettings(settings)) : pick(mock.saveSettings(settings))
  },

  resetFolder(): Promise<Settings> {
    return isDesktop ? invoke(() => bind.ResetFolder()) : pick(mock.resetFolder())
  },

  analyzeText(text: string): Promise<TextStats> {
    return isDesktop ? invoke(() => bind.AnalyzeText(text)) : pick(mock.analyzeText(text))
  },

  computeFormula(op: string, a: string, b = ''): Promise<ComputeResult> {
    return isDesktop ? invoke(() => bind.ComputeFormula({ op, a, b })) : pick(mock.computeFormula(op, a, b))
  },

  generateData(payload: GeneratePayload): Promise<ComputeResult> {
    return isDesktop ? invoke(() => bind.GenerateData(payload)) : pick(mock.generateData(payload))
  },

  quickGenerate(text: string): Promise<ComputeResult> {
    return isDesktop ? invoke(() => bind.QuickGenerate(text)) : pick(mock.quickGenerate(text))
  },

  sampleData(text: string, size: number, repeat: boolean): Promise<ComputeResult> {
    return isDesktop ? invoke(() => bind.SampleData({ text, size, repeat })) : pick(mock.sampleData())
  },

  transformData(op: string, text: string): Promise<ComputeResult> {
    return isDesktop ? invoke(() => bind.TransformData({ op, text })) : pick(mock.transformData(op, text))
  },

  runSolstice(source: string, docs: string[], active: number, output: string, ans: string): Promise<SolsticePayload> {
    return isDesktop
      ? invoke(() => bind.RunSolstice({ source, docs, active, output, ans }))
      : pick(mock.runSolstice())
  },

  clipboardText(): Promise<string> {
    return isDesktop ? invoke(() => bind.ClipboardText()) : pick(mock.clipboardText())
  },

  setClipboardText(text: string): Promise<void> {
    return isDesktop ? invoke(() => bind.SetClipboardText(text)) : pick(mock.setClipboardText())
  },

  reveal(path: string): Promise<void> {
    return isDesktop ? invoke(() => bind.RevealInExplorer(path)) : pick(mock.reveal())
  },

  openExternal(url: string): Promise<void> {
    return isDesktop ? invoke(() => bind.OpenExternal(url)) : pick(mock.openExternal())
  },

  setDirty(value: boolean): Promise<void> {
    return isDesktop ? invoke(() => bind.SetDirty(value)) : pick(mock.setDirty())
  },

  forceClose(): Promise<void> {
    return isDesktop ? invoke(() => bind.ForceClose()) : pick(mock.forceClose())
  },

  quit(): Promise<void> {
    return isDesktop ? invoke(() => bind.Quit()) : pick(mock.quit())
  },

  // ------------------------------------------------------------ 分账

  getLedger(): Promise<LedgerData> {
    return isDesktop ? invoke(() => bind.GetLedger()) : pick(mock.getLedger())
  },

  saveLedgerGroups(groups: LedgerGroup[]): Promise<LedgerData> {
    return isDesktop
      ? invoke(() => bind.SaveLedgerGroups(groups.map(group => bindModel.LedgerGroup.createFrom(group))))
      : pick(mock.saveLedgerGroups(groups))
  },

  settleLedgerOrder(order: LedgerOrder): Promise<LedgerSettlement> {
    return isDesktop
      ? invoke(() => bind.SettleLedgerOrder(bindModel.LedgerOrder.createFrom(order)))
      : pick(mock.settleLedgerOrder(order))
  },

  /** date 是结账日期（YYYY-MM-DD），写进每条历史记录；空串由后端回落到今天。 */
  saveLedgerSettlement(order: LedgerOrder, date: string): Promise<LedgerSettlement> {
    return isDesktop
      ? invoke(() => bind.SaveLedgerSettlement(bindModel.LedgerOrder.createFrom(order), date))
      : pick(mock.saveLedgerSettlement(order, date))
  },

  ledgerStatistics(member: string, group: string, year: number, month: number): Promise<LedgerStats> {
    return isDesktop
      ? invoke(() => bind.LedgerStatistics(member, group, year, month))
      : pick(mock.ledgerStatistics(member, group, year, month))
  },

  /** 统计里点开一行时查这张订单的详情。 */
  getLedgerOrder(id: string): Promise<LedgerOrderDetail> {
    return isDesktop ? invoke(() => bind.LedgerOrderDetail(id)) : pick(mock.getLedgerOrder(id))
  },

  /** 删掉一张订单与它的全部历史记录，返回删除后的概览。 */
  deleteLedgerOrder(id: string): Promise<LedgerData> {
    return isDesktop ? invoke(() => bind.DeleteLedgerOrder(id)) : pick(mock.deleteLedgerOrder(id))
  },
}
