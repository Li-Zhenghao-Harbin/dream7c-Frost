// 浏览器预览（vite dev / 静态截图）时的假后端。
// 只在 window.go 不存在时启用，桌面版永远走真实 Go 绑定。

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
  LedgerRecord,
  LedgerSettlement,
  LedgerStats,
  Settings,
  SolsticePayload,
  TextStats,
} from './types'

const folder = 'C:\\Users\\Anthony\\Documents\\柒幻 霜降'

/** 预览用的种子文件：故意混入 md / csv / png，验证文件栏收录全部类型。 */
const seeds: { stem: string; ext: string; dirs: string[]; content: string }[] = [
  {
    stem: '气温记录',
    ext: '.txt',
    dirs: [],
    content: '12.5 13.1 9.8 11.2 14.6 15.3 10.4 8.9 12.2 13.7\n7.5 6.8 9.1 10.3 11.8 12.4 8.2 7.9 9.6 10.1',
  },
  { stem: '矩阵', ext: '.txt', dirs: [], content: '4 7 2\n3 6 1\n2 5 9' },
  { stem: '数列', ext: '.txt', dirs: [], content: '1 2 3 4 5 6 7 8 9 10' },
  {
    stem: 'Solstice示例',
    ext: '.txt',
    dirs: [],
    content: 'sum 1 2 3 4 5\\\nsort from f1\\\nsplit from f1 by 5',
  },
  {
    stem: '说明',
    ext: '.md',
    dirs: [],
    content: '# 柒幻 霜降\n\n- 文件栏会列出工作目录里的全部文件\n- 文件名保留后缀\n- 点开 Markdown 也能直接编辑',
  },
  { stem: '十月汇总', ext: '.txt', dirs: ['数据', '2026'], content: '18.2 17.6 16.4 15.1 14.9 13.2 12.8 12.1' },
  { stem: '九月汇总', ext: '.txt', dirs: ['数据', '2026'], content: '21.4 20.8 19.6 18.3 17.5 16.9' },
  { stem: '采样表', ext: '.csv', dirs: ['数据'], content: '日期,温度\n11-01,12.5\n11-02,13.1' },
  {
    stem: '配置',
    ext: '.json',
    dirs: [],
    content: '{\n  "theme": "light",\n  "decimalPlaces": 15\n}',
  },
  {
    stem: '界面',
    ext: '.xml',
    dirs: ['数据'],
    content: '<?xml version="1.0" encoding="UTF-8"?>\n<window title="柒幻 霜降" />',
  },
  { stem: '旧版草稿', ext: '.txt', dirs: ['归档'], content: '1 2 3 4 5 6' },
  // 二进制用真 NUL 表示：预览里也按内容判定，和桌面端一致，不看扩展名。
  { stem: '地形图', ext: '.png', dirs: ['归档'], content: '\u0000PNG\r\n\u001a\n' },
]

const contents = new Map<string, string>()

const state: {
  files: FileEntry[]
  folders: string[]
  order: Record<string, string[]>
  settings: Settings
} = {
  files: [],
  folders: [],
  order: {},
  settings: {
    theme: 'light',
    folderPath: folder,
    fontFamily: '微软雅黑',
    fontSize: 13,
    textColor: '#0f172a',
    backgroundColor: '#ffffff',
    wordWrap: false,
    decimalPlaces: 15,
    generateSeparator: ' ',
    matrixWithBrackets: false,
  },
}

/** 拆主名与后缀；以点开头的隐藏文件整体当主名。 */
function splitName(name: string): { stem: string; ext: string } {
  const raw = /\.[^.]+$/.exec(name)?.[0] ?? ''
  const stem = raw ? name.slice(0, name.length - raw.length) : name
  return stem ? { stem, ext: raw.toLowerCase() } : { stem: name, ext: '' }
}

function init() {
  if (state.files.length) return
  for (const seed of seeds) {
    let dir = folder
    for (const segment of seed.dirs) dir = `${dir}\\${segment}`
    const name = `${seed.stem}${seed.ext}`
    const path = `${dir}\\${name}`
    state.files.push({
      name,
      ext: seed.ext,
      path,
      size: seed.content.length,
      created: '2026-11-18 09:20:14',
      modified: '2026-11-20 11:05:32',
    })
    contents.set(path.toLowerCase(), seed.content)
  }
  const dirs = new Set<string>()
  for (const seed of seeds) {
    let path = folder
    for (const segment of seed.dirs) {
      path = `${path}\\${segment}`
      dirs.add(path)
    }
  }
  state.folders = [...dirs]
}
init()

// ------------------------------------------------------------ 分账

interface MockHistory {
  user: string
  date: string
  price: string
  /** 产生这条记录的订单；旧数据没有。 */
  order: string
}

interface MockGroup {
  name: string
  members: string[]
}

/** 一张已入历史的订单，详情弹窗直接读它。 */
interface MockOrder {
  id: string
  date: string
  group: string
  payer: string
  total: string
  lines: { name: string; price: string; count: number; shares: string[] }[]
  rows: LedgerSettlement['rows']
  legacy?: boolean
}

const ledgerState: { groups: MockGroup[]; history: MockHistory[]; orders: MockOrder[] } = {
  groups: [
    { name: '家', members: ['张三', '李四', '王五'] },
    { name: '同事', members: ['赵六', '钱七'] },
  ],
  history: [],
  orders: [],
}

/** 金额统一两位小数，和后端 decimal 的显示保持一致。 */
function money(value: number): string {
  return (Math.round(value * 100) / 100).toFixed(2)
}

function today(): string {
  const now = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`
}

function ledgerData(): LedgerData {
  const years = [...new Set(ledgerState.history.map(item => Number(item.date.slice(0, 4))))]
    .filter(year => year > 0)
    .sort((a, b) => b - a)
  return {
    groups: ledgerState.groups.map(group => ({ name: group.name, members: [...group.members] })),
    years,
    entries: ledgerState.history.length,
  }
}

function settleOrder(order: LedgerOrder): LedgerSettlement {
  if (!ledgerState.groups.length) throw new Error('还没有群组，请先在「群组」里新建一个')
  const group =
    ledgerState.groups.find(item => item.name === order.group) ??
    (order.group.trim() ? undefined : ledgerState.groups.length === 1 ? ledgerState.groups[0] : undefined)
  if (!group) throw new Error(order.group.trim() ? `群组「${order.group}」不存在，请重新选择` : '请选择群组')
  const members = group.members
  if (!members.length) throw new Error(`群组「${group.name}」还没有成员，请先在「群组」里添加`)
  if (order.payer < 0 || order.payer >= members.length) throw new Error('未选择支付者')
  if (!order.lines.length) throw new Error('订单不能为空')

  const costs = members.map(() => 0)
  let totalRaw = 0
  order.lines.forEach((line, index) => {
    const price = Number(line.price)
    if (line.price.trim() === '' || Number.isNaN(price)) throw new Error(`第 ${index + 1} 行价格不是数字`)
    if (price < 0) throw new Error(`第 ${index + 1} 行价格不能为负`)
    if (line.count < 0) throw new Error(`第 ${index + 1} 行数目不能为负`)
    const shares = [...new Set(line.shares)].filter(at => at >= 0 && at < members.length)
    if (!shares.length) throw new Error(`第 ${index + 1} 行还没有选择共享者`)
    const lineTotal = price * line.count
    totalRaw += lineTotal
    shares.forEach(at => {
      costs[at] += lineTotal / shares.length
    })
  })

  const total = Math.round(totalRaw * 100) / 100
  const payer = members[order.payer]
  const rounded = costs.map(value => Math.round(value * 100) / 100)
  // 取整误差由支付者吸收；万一把他算成负数，就从最大份额的人身上扣回。
  let others = rounded.reduce((sum, value, index) => (index === order.payer ? sum : sum + value), 0)
  if (total - others < 0) {
    let need = Math.round((others - total) * 100) / 100
    while (need > 0) {
      let target = -1
      for (let i = 0; i < rounded.length; i += 1) {
        if (i === order.payer || rounded[i] <= 0) continue
        if (target < 0 || rounded[i] > rounded[target]) target = i
      }
      if (target < 0) break
      const take = Math.min(need, rounded[target])
      rounded[target] = Math.round((rounded[target] - take) * 100) / 100
      others = Math.round((others - take) * 100) / 100
      need = Math.round((need - take) * 100) / 100
    }
  }
  const rows: LedgerSettlement['rows'] = []
  const lines: string[] = [`群组：${group.name}；支付者：${payer}；总金额：${money(total)}`]
  members.forEach((name, index) => {
    if (index === order.payer) return
    const amount = rounded[index]
    rows.push({ member: name, amount: money(amount), payer: false })
    lines.push(amount === 0 ? `${name} 无需支付` : `${name} 向 ${payer} 支付 ${money(amount)}`)
  })
  const self = Math.max(0, Math.round((total - others) * 100) / 100)
  rows.push({ member: payer, amount: money(self), payer: true })
  lines.push(self > 0 ? `${payer}（支付者）承担 ${money(self)}` : `${payer}（支付者）无需承担`)
  return { group: group.name, payer, total: money(total), rows, text: lines.join('\n'), saved: 0 }
}

function ledgerStatistics(member: string, group: string, year: number, month: number): LedgerStats {
  const years = ledgerData().years
  const groups = ledgerState.groups.map(item => item.name)
  const stats: LedgerStats = {
    members: [],
    groups,
    years,
    member: '',
    group: groups[0] ?? '',
    year: 0,
    month: 0,
    months: Array.from({ length: 12 }, () => '0.00'),
    days: Array.from({ length: 31 }, () => '0.00'),
    yearly: [],
    records: [],
    slices: [],
    sliceTotal: '0.00',
    total: '0.00',
    empty: true,
  }
  stats.group = groups.includes(group) ? group : groups[0] ?? ''
  const groupMembers = ledgerState.groups.find(item => item.name === stats.group)?.members ?? []
  // 统计按群组看：成员下拉只列这个群组的人。
  stats.members = [...groupMembers]
  if (!stats.members.length) return stats
  stats.member = stats.members.includes(member) ? member : stats.members[0]
  // year === 0 表示全部年份；负数回落到最新年份。
  stats.year = year >= 0 ? year : years[0] ?? 0
  stats.month = month > 0 && month <= 12 ? month : 0
  if (!ledgerState.history.length) {
    stats.slices = groupMembers.map(name => ({ member: name, amount: '0.00' }))
    return stats
  }
  // 每条记录归到它指向的订单所在的群组；旧数据没有订单群组，按付款人是否在该群里认。
  const orderGroups = new Map(ledgerState.orders.map(item => [item.id, item.group]))

  const perMember = new Map<string, number>()
  groupMembers.forEach(name => perMember.set(name, 0))
  const months = Array.from({ length: 12 }, () => 0)
  const days = Array.from({ length: 31 }, () => 0)
  const yearTotals = new Map<number, number>()
  const records: LedgerRecord[] = []
  let total = 0
  ledgerState.history.forEach(item => {
    const owner = orderGroups.get(item.order)
    if (owner !== undefined) {
      if (owner !== stats.group) return
    } else if (!groupMembers.includes(item.user)) {
      return
    }
    const [y, m, d] = item.date.split('-').map(Number)
    if ((stats.year > 0 && y !== stats.year) || m < 1 || m > 12) return
    if (stats.month && m !== stats.month) return
    const amount = Number(item.price) || 0
    if (perMember.has(item.user)) perMember.set(item.user, (perMember.get(item.user) ?? 0) + amount)
    if (item.user !== stats.member) return
    months[m - 1] += amount
    if (d >= 1 && d <= 31) days[d - 1] += amount
    if (stats.year === 0) yearTotals.set(y, (yearTotals.get(y) ?? 0) + amount)
    total += amount
    records.push({ date: item.date, member: item.user, amount: money(amount), order: item.order })
  })
  records.sort((a, b) => (a.date < b.date ? 1 : a.date > b.date ? -1 : 0))
  const slices = groupMembers.map(name => ({ member: name, amount: money(perMember.get(name) ?? 0) }))
  stats.months = months.map(money)
  stats.days = days.map(money)
  if (stats.year === 0) {
    stats.yearly = [...years]
      .sort((a, b) => a - b)
      .map(year => ({ year, amount: money(yearTotals.get(year) ?? 0) }))
  }
  stats.records = records
  stats.slices = slices
  stats.sliceTotal = money(
    slices.reduce((sum, item) => sum + Math.round(Number(item.amount) * 100), 0) / 100,
  )
  stats.total = money(total)
  stats.empty = records.length === 0
  return stats
}

function contentOf(path: string): string {
  return contents.get(path.toLowerCase()) ?? ''
}

function saveContent(path: string, content: string): void {
  contents.set(path.toLowerCase(), content)
}

function docOf(path: string): DocPayload {
  const entry = state.files.find(f => f.path.toLowerCase() === path.toLowerCase())
  const full = entry?.name || baseOf(path) || '临时文件'
  const { stem, ext } = splitName(full)
  return {
    name: stem,
    ext,
    path,
    content: contentOf(path),
    encoding: 'UTF-8',
    size: entry?.size ?? 0,
    created: entry?.created ?? '2026-11-21 06:30:00',
    modified: entry?.modified ?? '2026-11-21 06:30:00',
  }
}

function addFile(dir: string, rawStem: string, ext: string, content: string): DocPayload {
  let stem = rawStem
  let path = `${dir}\\${stem}${ext}`
  for (let i = 2; state.files.some(f => f.path.toLowerCase() === path.toLowerCase()); i += 1) {
    stem = `${rawStem} (${i})`
    path = `${dir}\\${stem}${ext}`
  }
  state.files.push({
    name: `${stem}${ext}`,
    ext,
    path,
    size: content.length,
    created: '2026-11-21 06:30:00',
    modified: '2026-11-21 06:30:00',
  })
  saveContent(path, content)
  return docOf(path)
}

function numbers(text: string): number[] {
  return text
    .split(/[\s,;]+/)
    .filter(Boolean)
    .map(Number)
}

function fmt(n: number): string {
  if (!Number.isFinite(n)) return '结果不是实数'
  const fixed = n.toFixed(10).replace(/0+$/, '').replace(/\.$/, '')
  return fixed === '-0' ? '0' : fixed
}

function ok(label: string, text: string, kind: ComputeResult['kind'] = 'number'): ComputeResult {
  return { ok: true, label, kind, text, values: text.split(' '), detail: '' }
}

function dirOf(path: string): string {
  const cut = path.lastIndexOf('\\')
  return cut > 0 ? path.slice(0, cut) : folder
}

function baseOf(path: string): string {
  const cut = Math.max(path.lastIndexOf('\\'), path.lastIndexOf('/'))
  return cut >= 0 ? path.slice(cut + 1) : path
}

function isUnder(path: string, dir: string): boolean {
  const p = path.toLowerCase()
  const d = dir.toLowerCase()
  return p === d || p.startsWith(`${d}\\`) || p.startsWith(`${d}/`)
}

export const mock = {
  getBootstrap(): Bootstrap {
    return {
      version: '4.0.0',
      settings: state.settings,
      fonts: ['微软雅黑', '宋体', '等线', 'Consolas'],
      files: state.files,
      folders: [...state.folders],
      order: state.order,
      warning: '',
      folderReady: true,
    }
  },
  folderReady(): boolean {
    return true
  },
  setFileOrder(dir: string, names: string[]): void {
    state.order[dir.toLowerCase()] = names
  },
  moveFile(path: string, dir: string): DocPayload {
    const entry = state.files.find(f => f.path.toLowerCase() === path.toLowerCase())
    if (!entry) return docOf(path)
    const { stem, ext } = splitName(entry.name)
    const payload = addFile(dir, stem, ext, contentOf(path))
    state.files = state.files.filter(f => f !== entry)
    contents.delete(path.toLowerCase())
    return payload
  },
  listFiles(): FileEntry[] {
    return [...state.files]
  },
  listFolders(): string[] {
    return [...state.folders]
  },
  createFolder(parent: string, name: string): string {
    const dir = parent || folder
    const target = `${dir}\\${name}`
    if (state.folders.some(path => path.toLowerCase() === target.toLowerCase())) {
      throw new Error(`已存在同名文件夹：${name}`)
    }
    state.folders.push(target)
    return target
  },
  renameFolder(path: string, name: string): string {
    const trimmed = name.trim().replace(/[. ]+$/, '')
    if (!trimmed) throw new Error('标题不能为空')
    const target = `${dirOf(path)}\\${trimmed}`
    if (target.toLowerCase() !== path.toLowerCase() && state.folders.some(f => f.toLowerCase() === target.toLowerCase())) {
      throw new Error(`已存在同名文件夹：${trimmed}`)
    }
    const remap = (value: string) => (isUnder(value, path) ? target + value.slice(path.length) : value)
    state.folders = state.folders.map(remap)
    const moved = [...contents].map(([key, content]) => [remap(key), content] as const)
    contents.clear()
    for (const [key, content] of moved) contents.set(key, content)
    for (const file of state.files) file.path = remap(file.path)
    return target
  },
  duplicateFolder(path: string): string {
    const parent = dirOf(path)
    const base = baseOf(path)
    let name = `${base} - 副本`
    for (let i = 2; state.folders.some(f => f.toLowerCase() === `${parent}\\${name}`.toLowerCase()); i += 1) {
      name = `${base} - 副本 (${i})`
    }
    const target = `${parent}\\${name}`
    const dirs = state.folders.filter(f => isUnder(f, path)).map(f => target + f.slice(path.length))
    state.folders = [...state.folders, target, ...dirs]
    const copies = state.files.filter(f => isUnder(f.path, path)).map(f => {
      const { stem, ext } = splitName(f.name)
      const copyPath = target + f.path.slice(path.length)
      contents.set(copyPath.toLowerCase(), contentOf(f.path))
      return { ...f, name: `${stem} - 副本${ext}`, ext, path: copyPath }
    })
    state.files = [...state.files, ...copies]
    return target
  },
  deleteFolder(path: string): void {
    for (const file of state.files) {
      if (isUnder(file.path, path)) contents.delete(file.path.toLowerCase())
    }
    state.folders = state.folders.filter(f => !isUnder(f, path))
    state.files = state.files.filter(f => !isUnder(f.path, path))
  },
  readFile(path: string): DocPayload {
    const name = baseOf(path)
    // 和 textio.Read 一样看内容：出现 NUL 才当二进制，扩展名不参与判断。
    if (contentOf(path).includes('\u0000')) {
      throw new Error(`「${name}」不是文本文件，无法在这里打开`)
    }
    return docOf(path)
  },
  writeFile(path: string, content: string, encoding: string): DocPayload {
    const entry = state.files.find(f => f.path.toLowerCase() === path.toLowerCase())
    if (entry) {
      entry.size = content.length
      entry.modified = '2026-11-21 06:31:00'
    }
    saveContent(path, content)
    return { ...docOf(path), content, encoding }
  },
  createTextFile(dir: string): DocPayload {
    return addFile(dir || folder, '新建文件', '.txt', '')
  },
  pickOpenFile(): DocPayload | null {
    // 浏览器里没有系统对话框，返回一份工作目录之外的文件，验证「打开不复制」。
    const path = 'C:\\Users\\Anthony\\Desktop\\外部摘录.md'
    if (!contents.has(path.toLowerCase())) {
      contents.set(path.toLowerCase(), '3 1 4 1 5 9 2 6\n2 7 1 8 2 8 1 8')
    }
    return {
      name: '外部摘录',
      ext: '.md',
      path,
      content: contentOf(path),
      encoding: 'UTF-8',
      size: 32,
      created: '2026-11-10 08:12:40',
      modified: '2026-11-20 21:08:05',
    }
  },
  renameFile(path: string, name: string): DocPayload {
    const entry = state.files.find(f => f.path.toLowerCase() === path.toLowerCase())
    if (!entry) return docOf(path)
    // 传进来的是完整文件名：后缀写什么就是什么，不补也不留旧值。
    const full = name.trim().replace(/[. ]+$/, '')
    if (!full) throw new Error('名称不能为空')
    if (/[<>:"/\\|?*]/.test(full)) throw new Error('名称不能包含 <>:"/\\|?*')
    const target = `${dirOf(path)}\\${full}`
    if (target.toLowerCase() !== path.toLowerCase()) {
      if (state.files.some(f => f.path.toLowerCase() === target.toLowerCase())) {
        throw new Error(`已存在同名文件：${full}`)
      }
      saveContent(target, contentOf(path))
      contents.delete(path.toLowerCase())
    }
    const { ext } = splitName(full)
    entry.name = full
    entry.ext = ext
    entry.path = target
    return docOf(target)
  },
  deleteFile(path: string): void {
    state.files = state.files.filter(f => f.path.toLowerCase() !== path.toLowerCase())
    contents.delete(path.toLowerCase())
  },
  duplicateFile(path: string): DocPayload {
    const src = state.files.find(f => f.path.toLowerCase() === path.toLowerCase())
    if (!src) return docOf(path)
    const { stem, ext } = splitName(src.name)
    return addFile(dirOf(path), `${stem} - 副本`, ext, contentOf(path))
  },
  /** 浏览器预览拿不到系统文件路径，拖进来的文件没有可复制的源。 */
  importFiles(): FileEntry[] {
    return []
  },
  chooseFolder(): string {
    return folder
  },
  chooseSavePath(name: string): string {
    return `${folder}\\${name}`
  },
  saveAs(path: string, content: string, encoding: string): DocPayload {
    const existing = state.files.find(f => f.path.toLowerCase() === path.toLowerCase())
    if (existing) {
      saveContent(existing.path, content)
      existing.size = content.length
      existing.modified = '2026-11-21 06:31:00'
      return { ...docOf(existing.path), content, encoding }
    }
    const { stem, ext } = splitName(baseOf(path))
    const payload = addFile(dirOf(path), stem || '未命名', ext || '.txt', content)
    return { ...payload, content, encoding }
  },
  saveDocument(dir: string, name: string, content: string, encoding: string): DocPayload {
    const { stem, ext } = splitName(name || '临时文件')
    const payload = addFile(dir || folder, stem, ext || '.txt', content)
    return { ...payload, content, encoding }
  },
  saveSettings(next: Settings): Settings {
    state.settings = { ...next }
    return state.settings
  },
  resetFolder(): Settings {
    state.settings.folderPath = folder
    return state.settings
  },
  analyzeText(text: string): TextStats {
    return {
      chars: [...text].length,
      lines: text ? text.split('\n').length : 0,
      items: text.split(/[\s,;]+/).filter(Boolean).length,
      numeric: true,
    }
  },
  computeFormula(op: string, a: string, b: string): ComputeResult {
    const v = numbers(a)
    const w = numbers(b)
    if (!v.length) return { ok: false, label: '', kind: '', text: '', values: null, detail: '没有可用的数据' }
    const sum = v.reduce((x, y) => x + y, 0)
    const mean = sum / v.length
    const sorted = [...v].sort((x, y) => x - y)
    switch (op) {
      case 'sum':
        return ok('求和', fmt(sum))
      case 'max':
        return ok('最大值', fmt(Math.max(...v)))
      case 'min':
        return ok('最小值', fmt(Math.min(...v)))
      case 'range':
        return ok('极差', fmt(Math.max(...v) - Math.min(...v)))
      case 'mean':
        return ok('平均值', fmt(mean))
      case 'median':
        return ok('中位值', fmt(sorted.length % 2 ? sorted[(sorted.length - 1) / 2] : (sorted[sorted.length / 2 - 1] + sorted[sorted.length / 2]) / 2))
      case 'mode': {
        const counts = new Map<number, number>()
        v.forEach(x => counts.set(x, (counts.get(x) ?? 0) + 1))
        const best = Math.max(...counts.values())
        const modes = [...counts.entries()].filter(([, n]) => n === best).map(([x]) => x)
        return ok('众数', `${modes.map(fmt).join(' ')}\n（出现次数：${best}）`, 'list')
      }
      case 'pvariance':
      case 'svariance': {
        const div = op === 'pvariance' ? v.length : Math.max(1, v.length - 1)
        return ok(op === 'pvariance' ? '总体方差' : '样本方差', fmt(v.reduce((s, x) => s + (x - mean) ** 2, 0) / div))
      }
      case 'pstddev':
      case 'sstddev': {
        const div = op === 'pstddev' ? v.length : Math.max(1, v.length - 1)
        return ok(op === 'pstddev' ? '总体标准差' : '样本标准差', fmt(Math.sqrt(v.reduce((s, x) => s + (x - mean) ** 2, 0) / div)))
      }
      case 'abs':
        return ok('绝对值', v.map(x => fmt(Math.abs(x))).join(' '), 'list')
      case 'neg':
        return ok('相反数', v.map(x => fmt(-x)).join(' '), 'list')
      case 'ceil':
        return ok('向上取整', v.map(x => fmt(Math.ceil(x))).join(' '), 'list')
      case 'floor':
        return ok('向下取整', v.map(x => fmt(Math.floor(x))).join(' '), 'list')
      case 'round':
        return ok('四舍五入', v.map(x => fmt(Math.round(x))).join(' '), 'list')
      case 'mtrace': {
        const n = Math.sqrt(v.length)
        let t = 0
        for (let i = 0; i < n; i++) t += v[i * n + i]
        return ok('矩阵的迹', fmt(t))
      }
      case 'mmul': {
        const n = Math.sqrt(v.length)
        const m = Math.sqrt(w.length)
        if (n * n !== v.length || m * m !== w.length || n !== m) return { ok: false, label: '矩阵乘法', kind: '', text: '', values: null, detail: '两矩阵无法相乘' }
        const out: string[] = []
        for (let i = 0; i < n; i++) {
          for (let j = 0; j < n; j++) {
            let s = 0
            for (let k = 0; k < n; k++) s += v[i * n + k] * w[k * n + j]
            out.push(fmt(s))
          }
        }
        const rows: string[] = []
        for (let i = 0; i < n; i++) rows.push(out.slice(i * n, i * n + n).join(' '))
        return ok('矩阵乘法', rows.join('\n'), 'matrix')
      }
      default:
        return { ok: false, label: '', kind: '', text: '', values: null, detail: '浏览器预览只支持部分操作' }
    }
  },
  generateData(req: GeneratePayload): ComputeResult {
    if (req.kind === 'arithmetic' || req.kind === 'geometric') {
      const init = Number(req.init) || 0
      const step = Number(req.step) || 1
      const out: string[] = []
      let cur = init
      for (let i = 0; i < Math.min(req.count, 200); i++) {
        out.push(fmt(cur))
        cur = req.kind === 'arithmetic' ? cur + step : cur * step
      }
      return ok('生成数列', out.join(' '), 'list')
    }
    if (req.kind === 'matrix' || req.kind === 'identity') {
      const rows = Math.max(1, Math.min(req.rows || 3, 20))
      const cols = req.square ? rows : Math.max(1, Math.min(req.cols || 3, 20))
      const lines: string[] = []
      for (let i = 0; i < rows; i++) {
        const row: string[] = []
        for (let j = 0; j < cols; j++) {
          row.push(req.kind === 'identity' ? (i === j ? '1' : '0') : String(req.value || '0'))
        }
        lines.push(row.join(' '))
      }
      return ok('生成矩阵', lines.join('\n'), 'matrix')
    }
    return { ok: false, label: '生成数据', kind: '', text: '', values: null, detail: '浏览器预览只支持数列与矩阵' }
  },
  quickGenerate(text: string): ComputeResult {
    const bad = (detail: string): ComputeResult => ({ ok: false, label: '快速生成', kind: '', text: '', values: null, detail })
    const parts = text.trim().split('-').map(part => part.trim())
    if (parts.length !== 2 && parts.length !== 3) return bad('格式应为「起-止」或「起-步长-止」')
    if (parts.some(part => part === '' || !Number.isFinite(Number(part)))) return bad('格式里只能是数字')
    const nums = parts.map(Number)
    const start = nums[0]
    const end = nums[nums.length - 1]
    const step = nums.length === 3 ? Math.abs(nums[1]) : 1
    if (step === 0) return bad('步长不能为 0')
    const asc = start < end
    const delta = asc ? step : -step
    const out: string[] = []
    for (let value = start; ; value += delta) {
      out.push(fmt(value))
      if (Math.abs(value - end) < 1e-12) break
      if (out.length >= 100000) return bad('快速生成最多 100000 项')
      const next = value + delta
      if (asc && next > end + 1e-12) break
      if (!asc && next < end - 1e-12) break
    }
    return ok('快速生成', out.join(state.settings.generateSeparator), 'list')
  },
  sampleData(): ComputeResult {
    return { ok: false, label: '随机抽样', kind: '', text: '', values: null, detail: '浏览器预览不支持抽样' }
  },
  transformData(op: string, text: string): ComputeResult {
    const v = numbers(text)
    const labels: Record<string, string> = { sortasc: '升序排序', sortdesc: '降序排序', reverse: '逆序', shuffle: '乱序', distinct: '删除重复' }
    let out: number[]
    switch (op) {
      case 'sortasc':
        out = [...v].sort((a, b) => a - b)
        break
      case 'sortdesc':
        out = [...v].sort((a, b) => b - a)
        break
      case 'distinct':
        out = [...new Set(v)]
        break
      default:
        out = [...v].reverse()
    }
    return ok(labels[op] ?? '数据操作', out.map(fmt).join(' '), 'list')
  },
  runSolstice(): SolsticePayload {
    return { steps: [], docs: null, output: '', ans: '', error: '浏览器预览不支持 Solstice，请在桌面版运行' }
  },
  clipboardText(): string {
    return ''
  },
  setClipboardText(): void {},
  reveal(): void {},
  openExternal(): void {},
  setDirty(): void {},
  forceClose(): void {},
  quit(): void {},

  getLedger(): LedgerData {
    return ledgerData()
  },
  saveLedgerGroups(groups: LedgerGroup[]): LedgerData {
    const clean: MockGroup[] = []
    const names = new Set<string>()
    for (const raw of groups) {
      const name = raw.name.trim()
      if (!name) throw new Error('群组名称不能为空')
      if (names.has(name)) throw new Error(`群组「${name}」重名`)
      names.add(name)
      const members: string[] = []
      const seen = new Set<string>()
      for (const rawMember of raw.members) {
        const member = rawMember.trim()
        if (!member) continue
        if (seen.has(member)) throw new Error(`群组「${name}」：成员「${member}」重复`)
        seen.add(member)
        members.push(member)
      }
      clean.push({ name, members })
    }
    ledgerState.groups = clean
    return ledgerData()
  },
  settleLedgerOrder(order: LedgerOrder): LedgerSettlement {
    return settleOrder(order)
  },
  saveLedgerSettlement(order: LedgerOrder, date: string): LedgerSettlement {
    const result = settleOrder(order)
    // 与后端一致：日期为空或格式不对时用今天。
    const day = /^\d{4}-\d{2}-\d{2}$/.test(date.trim()) ? date.trim() : today()
    const id = order.id.trim() || `o${Date.now()}${ledgerState.orders.length}`
    if (order.id.trim() && !ledgerState.orders.some(item => item.id === id)) {
      throw new Error('要编辑的订单已不存在，请重新打开')
    }
    // 覆盖：这张订单旧的历史先摘掉，再按这次结果重写。
    ledgerState.history = ledgerState.history.filter(item => item.order !== id)
    let saved = 0
    for (const row of result.rows) {
      if (Number(row.amount) <= 0) continue
      ledgerState.history.push({ user: row.member, date: day, price: row.amount, order: id })
      saved += 1
    }
    const group = ledgerState.groups.find(item => item.name === result.group)
    const names = group?.members ?? []
    const bank: MockOrder = {
      id,
      date: day,
      group: result.group,
      payer: result.payer,
      total: result.total,
      lines: order.lines.map(line => ({
        name: line.name.trim(),
        price: line.price.trim(),
        count: line.count,
        shares: [...new Set(line.shares)].sort((a, b) => a - b).map(at => names[at]).filter(Boolean),
      })),
      rows: result.rows.map(row => ({ ...row })),
    }
    const at = ledgerState.orders.findIndex(item => item.id === id)
    if (at >= 0) ledgerState.orders[at] = bank
    else ledgerState.orders.push(bank)
    return { ...result, saved }
  },

  getLedgerOrder(id: string): LedgerOrderDetail {
    const bank = ledgerState.orders.find(item => item.id === id.trim())
    if (!bank) throw new Error('订单已不存在')
    return {
      id: bank.id,
      date: bank.date,
      group: bank.group,
      payer: bank.payer,
      total: bank.total,
      lines: bank.lines.map(line => ({ ...line, shares: [...line.shares] })),
      rows: bank.rows.map(row => ({ ...row })),
      legacy: Boolean(bank.legacy),
    }
  },

  deleteLedgerOrder(id: string): LedgerData {
    const key = id.trim()
    const before = ledgerState.orders.length
    ledgerState.orders = ledgerState.orders.filter(item => item.id !== key)
    const rest = ledgerState.history.filter(item => item.order !== key)
    const removed = rest.length !== ledgerState.history.length
    ledgerState.history = rest
    if (before === ledgerState.orders.length && !removed) throw new Error('订单已不存在')
    return ledgerData()
  },
  ledgerStatistics(member: string, group: string, year: number, month: number): LedgerStats {
    return ledgerStatistics(member, group, year, month)
  },
}
