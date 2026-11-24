export interface FileEntry {
  /** 完整文件名，含扩展名；文件栏直接显示它。 */
  name: string
  /** 小写扩展名（含点），没有扩展名时为空。 */
  ext: string
  path: string
  size: number
  created: string
  modified: string
}

export interface DocPayload {
  /** 主名，不含扩展名。 */
  name: string
  /** 原文件扩展名（含点）；临时文档为空。 */
  ext: string
  path: string
  content: string
  encoding: string
  size: number
  created: string
  modified: string
}

export type ThemeName = 'light' | 'dark'

export interface Settings {
  theme: ThemeName
  folderPath: string
  fontFamily: string
  fontSize: number
  textColor: string
  backgroundColor: string
  wordWrap: boolean
  decimalPlaces: number
  generateSeparator: string
  matrixWithBrackets: boolean
}

export interface Bootstrap {
  version: string
  settings: Settings
  fonts: string[]
  files: FileEntry[]
  /** 工作目录下的全部子目录（绝对路径），用来把空文件夹也画进文件树。 */
  folders: string[]
  /** 手工拖出来的文件顺序：小写目录 → 文件名列表。 */
  order: Record<string, string[]>
  warning: string
  /** 工作目录当前是否可用；false 时文件栏提示重新选择。 */
  folderReady: boolean
}

export interface TextStats {
  chars: number
  lines: number
  items: number
  numeric: boolean
}

export interface ComputeResult {
  ok: boolean
  label: string
  kind: 'number' | 'list' | 'matrix' | 'text' | ''
  text: string
  values: string[] | null
  detail: string
}

export interface SolsticeStep {
  command: string
  ok: boolean
  error: string
  label: string
  target: string
  kind: string
  text: string
  ans: string
}

export interface SolsticePayload {
  steps: SolsticeStep[]
  docs: string[] | null
  output: string
  ans: string
  error: string
}

export interface GeneratePayload {
  kind: string
  min: string
  max: string
  count: number
  text: string
  init: string
  step: string
  value: string
  rows: number
  cols: number
  square: boolean
}
