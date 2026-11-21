// 把工作目录的扁平 .txt 列表折成文件夹树。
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

/** 取文件相对工作目录的路径片段；不在目录下（例如拖进来的外部文件）返回 null。 */
function relativeSegments(filePath: string, root: string): string[] | null {
  const base = trimRoot(root)
  if (!base) return null
  if (!filePath.toLowerCase().startsWith(base.toLowerCase())) return null
  if (!/[\\/]/.test(filePath.charAt(base.length))) return null
  return filePath.slice(base.length).split(/[\\/]+/).filter(Boolean)
}

export function buildFileTree(files: FileEntry[], root: string): TreeNode[] {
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

  for (const file of files) {
    const segments = relativeSegments(file.path, root)
    if (!segments) continue
    const name = segments.pop()
    if (!name) continue
    levelOf(segments).push({
      name: name.replace(/\.txt$/i, ''),
      path: file.path,
      dir: false,
      children: [],
      entry: file,
    })
  }

  sortLevel(top)
  return top
}

function sortLevel(nodes: TreeNode[]): void {
  nodes.sort((a, b) => {
    if (a.dir !== b.dir) return a.dir ? -1 : 1
    return a.name.localeCompare(b.name, 'zh-CN', { numeric: true, sensitivity: 'base' })
  })
  for (const node of nodes) {
    if (node.dir) sortLevel(node.children)
  }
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
  for (const file of files) {
    if (!file.name.toLowerCase().includes(needle)) continue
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
