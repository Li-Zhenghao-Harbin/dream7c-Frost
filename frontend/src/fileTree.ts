// 把工作目录的扁平文件列表折成文件夹树。
// 层级不单独请求后端，全部由文件路径相对工作目录还原。

import type { FileEntry } from './types'

export interface TreeNode {
  name: string
  path: string
  dir: boolean
  children: TreeNode[]
  entry: FileEntry | null
}

export interface TreeRow {
  node: TreeNode
  depth: number
  hint: string
}

function trimRoot(root: string): string {
  return root.replace(/[\\/]+$/, '')
}

/** 目录路径本身的小写键（去掉末尾分隔符）。 */
export function dirPathKey(dir: string): string {
  return dir.replace(/[\\/]+$/, '').toLowerCase()
}

/** 文件所在目录的小写键；顺序表与它对齐。 */
export function dirKey(filePath: string): string {
  const cut = Math.max(filePath.lastIndexOf('\\'), filePath.lastIndexOf('/'))
  return dirPathKey(cut > 0 ? filePath.slice(0, cut) : '')
}

/**
 * 按手工顺序重排：同一目录内的已知文件按记录顺序，
 * 不在记录里的（新文件、改名后的旧名）按名称补在后面。
 */
export function applyFileOrder(files: FileEntry[], order: Record<string, string[]>): FileEntry[] {
  if (!order || !Object.keys(order).length) return files
  const buckets = new Map<string, { list: FileEntry[]; rank: Map<string, number> }>()
  for (const file of files) {
    const key = dirKey(file.path)
    let bucket = buckets.get(key)
    if (!bucket) {
      const rank = new Map<string, number>()
      const stored = order[key] ?? []
      stored.forEach((name, index) => rank.set(name.toLowerCase(), index))
      bucket = { list: [], rank }
      buckets.set(key, bucket)
    }
    bucket.list.push(file)
  }
  const out: FileEntry[] = []
  for (const bucket of buckets.values()) {
    bucket.list.sort((a, b) => {
      const ra = bucket.rank.get(a.name.toLowerCase())
      const rb = bucket.rank.get(b.name.toLowerCase())
      if (ra !== undefined || rb !== undefined) {
        const va = ra ?? Number.MAX_SAFE_INTEGER
        const vb = rb ?? Number.MAX_SAFE_INTEGER
        if (va !== vb) return va - vb
      }
      return a.name.localeCompare(b.name, 'zh-CN', { numeric: true, sensitivity: 'base' })
    })
    out.push(...bucket.list)
  }
  return out
}

/** 取文件相对工作目录的路径片段；不在目录下（例如拖进来的外部文件）返回 null。 */
function relativeSegments(filePath: string, root: string): string[] | null {
  const base = trimRoot(root)
  if (!base) return null
  if (!filePath.toLowerCase().startsWith(base.toLowerCase())) return null
  if (!/[\\/]/.test(filePath.charAt(base.length))) return null
  return filePath.slice(base.length).split(/[\\/]+/).filter(Boolean)
}

/**
 * 把文件与目录折成树。目录单独传是为了让**空文件夹**也能显示出来——
 * 只靠文件路径还原的话，刚建好的空文件夹会立刻消失。
 */
export function buildFileTree(files: FileEntry[], folders: string[], root: string): TreeNode[] {
  const top: TreeNode[] = []
  const dirs = new Map<string, TreeNode>()
  const base = trimRoot(root)

  const levelOf = (segments: string[]): TreeNode[] => {
    let level = top
    let path = base
    for (const segment of segments) {
      path = path ? `${path}\\${segment}` : segment
      const key = path.toLowerCase()
      let node = dirs.get(key)
      if (!node) {
        node = { name: segment, path, dir: true, children: [], entry: null }
        dirs.set(key, node)
        level.push(node)
      }
      level = node.children
    }
    return level
  }

  for (const folder of folders) {
    const segments = relativeSegments(folder, root)
    if (!segments || !segments.length) continue
    levelOf(segments)
  }

  const filesSeen = new Set<string>()
  for (const file of files) {
    const segments = relativeSegments(file.path, root)
    if (!segments) continue
    const name = segments.pop()
    if (!name) continue
    // 防御：同一路径只挂一个节点，列表异常重复时也不会在树里显示两份。
    const key = file.path.toLowerCase()
    if (filesSeen.has(key)) continue
    filesSeen.add(key)
    levelOf(segments).push({
      // 文件名原样显示，连扩展名一起，方便区分同名不同类的文件。
      name,
      path: file.path,
      dir: false,
      children: [],
      entry: file,
    })
  }

  sortLevel(top)
  return top
}

/** 文件夹按名称排在前面；文件保持传入顺序（由 applyFileOrder 决定）。 */
function sortLevel(nodes: TreeNode[]): void {
  const dirs = nodes
    .filter(node => node.dir)
    .sort((a, b) => a.name.localeCompare(b.name, 'zh-CN', { numeric: true, sensitivity: 'base' }))
  const files = nodes.filter(node => !node.dir)
  nodes.splice(0, nodes.length, ...dirs, ...files)
  for (const dir of dirs) sortLevel(dir.children)
}

/** 按折叠状态铺平成可渲染、可上下键移动的行。 */
export function flattenTree(nodes: TreeNode[], collapsed: Set<string>, depth = 0, out: TreeRow[] = []): TreeRow[] {
  for (const node of nodes) {
    out.push({ node, depth, hint: '' })
    if (node.dir && !collapsed.has(node.path)) flattenTree(node.children, collapsed, depth + 1, out)
  }
  return out
}

/** 搜索时把命中项平铺，并带上所在子目录，避免同名文件分不清。 */
export function searchRows(files: FileEntry[], root: string, keyword: string): TreeRow[] {
  const needle = keyword.trim().toLowerCase()
  if (!needle) return []
  const rows: TreeRow[] = []
  const seen = new Set<string>()
  for (const file of files) {
    if (!file.name.toLowerCase().includes(needle)) continue
    const key = file.path.toLowerCase()
    if (seen.has(key)) continue
    seen.add(key)
    const segments = relativeSegments(file.path, root)
    if (!segments) continue
    segments.pop()
    rows.push({
      node: { name: file.name, path: file.path, dir: false, children: [], entry: file },
      depth: 0,
      hint: segments.join(' / '),
    })
  }
  return rows
}
