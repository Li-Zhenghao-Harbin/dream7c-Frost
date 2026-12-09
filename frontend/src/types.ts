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

// ---------------------------------------------------------------- 分账

/** 订单表格里的一行；id 只用于渲染时定位，提交前会去掉。 */
export interface LedgerLineDraft {
  id: number
  name: string
  price: string
  count: number
  shares: number[]
}

/** 一个群组：名称 + 自己的成员名单。 */
export interface LedgerGroup {
  name: string
  members: string[]
}

export interface LedgerOrderDraft {
  /** 编辑已有订单时为它的 id；空串表示新订单（保存时新开一张）。 */
  id: string
  /** 原订单的结账日期；编辑时结算弹窗默认用它，新订单为空串。 */
  date: string
  /** 订单所属群组名；空串表示还没选。 */
  group: string
  /** 支付者在群组成员里的下标；-1 表示还没选。 */
  payer: number
  lines: LedgerLineDraft[]
}

export interface LedgerLine {
  name: string
  price: string
  count: number
  shares: number[]
}

export interface LedgerOrder {
  /** 非空表示覆盖这张已有订单。 */
  id: string
  group: string
  payer: number
  lines: LedgerLine[]
}

export interface LedgerRow {
  member: string
  amount: string
  payer: boolean
}

export interface LedgerSettlement {
  group: string
  payer: string
  total: string
  rows: LedgerRow[]
  text: string
  saved: number
}

export interface LedgerData {
  groups: LedgerGroup[]
  years: number[]
  entries: number
}

/** 统计明细里的一条历史记录；order 指向产生它的订单。 */
export interface LedgerRecord {
  date: string
  member: string
  amount: string
  order: string
}

/** 订单详情里的一行；共享者存名字，群组后来改动也看得懂原订单。 */
export interface LedgerOrderLine {
  name: string
  price: string
  count: number
  shares: string[]
}

/** 统计里点开一条记录看到的订单详情；legacy 为真表示旧数据，没有商品明细。 */
export interface LedgerOrderDetail {
  id: string
  date: string
  group: string
  payer: string
  total: string
  lines: LedgerOrderLine[]
  rows: LedgerRow[]
  legacy: boolean
}

/** 饼图的一块：某个成员在当前筛选范围内的支出。 */
export interface LedgerSlice {
  member: string
  amount: string
}

/** 「全部年份」视图里某一年该成员的支出合计，给柱状图用。 */
export interface LedgerYear {
  year: number
  amount: string
}

export interface LedgerStats {
  members: string[]
  groups: string[]
  years: number[]
  member: string
  group: string
  year: number
  month: number
  months: string[]
  days: string[]
  /** 只在 year 为 0（全部年份）时填充，按年份升序。 */
  yearly: LedgerYear[]
  records: LedgerRecord[]
  /** 当前群组各成员的支出分布，给饼图用；与明细同一年月口径。 */
  slices: LedgerSlice[]
  sliceTotal: string
  total: string
  empty: boolean
}

// ---------------------------------------------------------------- 几何 / 函数

/** 几何页草稿：图形、方法、已知量；纯前端状态，不落盘。 */
export interface GeometryDraft {
  shape: string
  method: string
  inputs: Record<string, string>
}

/** 函数页草稿：函数类型、形态（原式 / |f(x)| / f(|x|)）、参数与求值点。 */
export interface FunctionDraft {
  type: string
  abs: number
  params: Record<string, string>
  x: string
}

