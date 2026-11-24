// 浏览器预览（vite dev / 静态截图）时的假后端。
// 只在 window.go 不存在时启用，桌面版永远走真实 Go 绑定。

import type {
  Bootstrap,
  ComputeResult,
  DocPayload,
  FileEntry,
  GeneratePayload,
  Settings,
  SolsticePayload,
  TextStats,
} from './types'

const folder = 'C:\\Users\\Anthony\\Documents\\柒幻 霜降'

const samples: Record<string, string> = {
  气温记录:
    '12.5 13.1 9.8 11.2 14.6 15.3 10.4 8.9 12.2 13.7\n7.5 6.8 9.1 10.3 11.8 12.4 8.2 7.9 9.6 10.1',
  矩阵:
    '4 7 2\n3 6 1\n2 5 9',
  数列:
    '1 2 3 4 5 6 7 8 9 10',
  Solstice示例:
    'sum 1 2 3 4 5\\\nsort from f1\\\nsplit from f1 by 5',
  十月汇总:
    '18.2 17.6 16.4 15.1 14.9 13.2 12.8 12.1',
  九月汇总:
    '21.4 20.8 19.6 18.3 17.5 16.9',
  旧版草稿:
    '1 2 3 4 5 6',
}

const layout: { name: string; dirs: string[] }[] = [
  { name: '气温记录', dirs: [] },
  { name: '矩阵', dirs: [] },
  { name: '数列', dirs: [] },
  { name: 'Solstice示例', dirs: [] },
  { name: '十月汇总', dirs: ['数据', '2026'] },
  { name: '九月汇总', dirs: ['数据', '2026'] },
  { name: '旧版草稿', dirs: ['归档'] },
]

const state: {
  files: FileEntry[]
  folders: string[]
  order: Record<string, string[]>
  settings: Settings
  seq: number
} = {
  files: [],
  folders: [],
  order: {},
  seq: 0,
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

function init() {
  if (state.files.length) return
  state.files = layout.map((item, i) => ({
    name: item.name,
    path: [folder, ...item.dirs, `${item.name}.txt`].join('\\'),
    size: samples[item.name].length + 8,
    created: '2026-11-18 09:2' + i + ':14',
    modified: '2026-11-20 1' + i + ':05:32',
  }))
  const dirs = new Set<string>()
  for (const item of layout) {
    let path = folder
    for (const segment of item.dirs) {
      path = `${path}\\${segment}`
      dirs.add(path)
    }
  }
  state.folders = [...dirs]
}
init()

function docOf(path: string): DocPayload {
  const entry = state.files.find(f => f.path === path)
  const name = entry?.name ?? '临时文件'
  return {
    name,
    path,
    content: samples[name] ?? '',
    encoding: 'UTF-8',
    size: entry?.size ?? 0,
    created: entry?.created ?? '2026-11-21 06:30:00',
    modified: entry?.modified ?? '2026-11-21 06:30:00',
  }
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

function addFile(dir: string, base: string, content: string): DocPayload {
  let name = base
  let path = `${dir}\\${name}.txt`
  for (let i = 2; state.files.some(f => f.path.toLowerCase() === path.toLowerCase()); i += 1) {
    name = `${base} (${i})`
    path = `${dir}\\${name}.txt`
  }
  samples[name] = content
  state.files.push({ name, path, size: content.length, created: '2026-11-21 06:30:00', modified: '2026-11-21 06:30:00' })
  return docOf(path)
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
    const entry = state.files.find(f => f.path === path)
    if (!entry) return docOf(path)
    const base = entry.name
    let name = base
    let target = `${dir}\\${name}.txt`
    for (let i = 2; state.files.some(f => f.path.toLowerCase() === target.toLowerCase()); i += 1) {
      name = `${base} (${i})`
      target = `${dir}\\${name}.txt`
    }
    const content = samples[base] ?? ''
    if (name !== base) {
      samples[name] = content
      delete samples[base]
    }
    entry.name = name
    entry.path = target
    return docOf(target)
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
      const copyName = `${f.name} - 副本`
      samples[copyName] = samples[f.name] ?? ''
      return { ...f, name: copyName, path: target + f.path.slice(path.length) }
    })
    state.files = [...state.files, ...copies]
    return target
  },
  deleteFolder(path: string): void {
    state.folders = state.folders.filter(f => !isUnder(f, path))
    state.files = state.files.filter(f => !isUnder(f.path, path))
  },
  readFile(path: string): DocPayload {
    return docOf(path)
  },
  writeFile(path: string, content: string, encoding: string): DocPayload {
    const entry = state.files.find(f => f.path === path)
    if (entry) {
      entry.size = content.length
      entry.modified = '2026-11-21 06:31:00'
    }
    const name = entry?.name ?? '临时文件'
    samples[name] = content
    return { ...docOf(path), content, encoding }
  },
  createTextFile(dir: string): DocPayload {
    return addFile(dir || folder, '新建文件', '')
  },
  pickOpenFile(): DocPayload | null {
    // 浏览器里没有系统对话框，返回一份工作目录之外的文件，验证「打开不复制」。
    const path = 'C:\\Users\\Anthony\\Desktop\\外部摘录.txt'
    samples['外部摘录'] = samples['外部摘录'] ?? '3 1 4 1 5 9 2 6\n2 7 1 8 2 8 1 8'
    return {
      name: '外部摘录',
      path,
      content: samples['外部摘录'],
      encoding: 'UTF-8',
      size: 32,
      created: '2026-11-10 08:12:40',
      modified: '2026-11-20 21:08:05',
    }
  },
  renameFile(path: string, name: string): DocPayload {
    const entry = state.files.find(f => f.path === path)
    if (!entry) return docOf(path)
    const dir = path.slice(0, path.lastIndexOf('\\'))
    const old = entry.name
    entry.name = name
    entry.path = `${dir}\\${name}.txt`
    samples[name] = samples[old] ?? ''
    delete samples[old]
    return docOf(entry.path)
  },
  deleteFile(path: string): void {
    state.files = state.files.filter(f => f.path !== path)
  },
  duplicateFile(path: string): DocPayload {
    const src = state.files.find(f => f.path === path)
    return addFile(dirOf(path), `${src?.name ?? '文件'} - 副本`, samples[src?.name ?? ''] ?? '')
  },
  chooseFolder(): string {
    return folder
  },
  chooseSavePath(name: string): string {
    return `${folder}\\${name}.txt`
  },
  saveAs(path: string, content: string, encoding: string): DocPayload {
    const existing = state.files.find(f => f.path.toLowerCase() === path.toLowerCase())
    if (existing) {
      samples[existing.name] = content
      existing.size = content.length
      existing.modified = '2026-11-21 06:31:00'
      return { ...docOf(existing.path), content, encoding }
    }
    const name = path.replace(/^.*\\/, '').replace(/\.txt$/i, '')
    return addFile(dirOf(path), name, content)
  },
  saveDocument(dir: string, name: string, content: string, encoding: string): DocPayload {
    const payload = addFile(dir || folder, name || '临时文件', content)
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
        return ok('众数', modes.map(fmt).join(' '), 'list')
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
}
