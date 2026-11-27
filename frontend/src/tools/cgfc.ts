/**
 * CGFC 终端：原版「几何精灵」的命令行，运算直接复用本程序的几何 / 函数解算器。
 *
 * 形态与原版一致：`命令 参数1,参数2`，数字可以写 `.pi`、`.e` 或上一次的 `ans`。
 * `g.shape` / `g.method` 选图形与方法，`g.print` 输出结果；
 * `f.type` / `f.abs` 选函数与形态，`f.print` 设定参数并输出性质，`f.calc` 求值。
 */

import type { FunctionDraft, GeometryDraft } from '../types'
import {
  describeFunction,
  evalAt,
  findFunc,
  FUNCS,
  modelOf,
  validateFunction,
  type FuncKey,
} from './function'
import { findMethod, findShape, fmt, solveGeometry } from './geometry'

export type CgfcKind = 'in' | 'out' | 'err'

export interface CgfcLine {
  kind: CgfcKind
  text: string
}

export interface CgfcResult {
  lines: CgfcLine[]
  /** cls：清屏 */
  clear?: boolean
  /** exit：收起源自原版「退出终端」 */
  exit?: boolean
}

export interface CgfcState {
  /** 当前图形（SHAPES 里的 key）与方法。 */
  shape: string
  method: string
  /** 当前函数类型与形态。 */
  func: FuncKey
  abs: number
  /** f.print 记下的参数，f.calc 直接复用。 */
  params: Record<string, string>
  /** 上一次的数值结果：命令里写 ans 就是它。 */
  ans: number | null
}

/** CGFC 的图形表：原版用「大类,小类」两段编号，直接照说明书列出来最不容易错。 */
const G_SHAPES: Record<string, string> = {
  '0,0': 'triangle',
  '0,1': 'right',
  '0,2': 'equilateral',
  '1,0': 'rectangle',
  '1,1': 'rhombus',
  '1,2': 'square',
  '1,3': 'trapezoid',
  '2,0': 'circle',
  '2,1': 'sector',
}

export const VERSION_LINE = 'CGFC 2.5.4f'

export function defaultCgfcState(): CgfcState {
  return { shape: 'triangle', method: 'sss', func: 'linear', abs: 0, params: {}, ans: null }
}

function parseNumber(token: string, state: CgfcState): number | null {
  const text = token.trim().toLowerCase()
  if (!text) return null
  if (text === '.pi' || text === 'pi' || text === 'π') return Math.PI
  if (text === '.e' || text === 'e') return Math.E
  if (text === 'ans') return state.ans
  const value = Number(text)
  return Number.isFinite(value) ? value : null
}

function readNumbers(rest: string, state: CgfcState): { values: number[] } | { error: string } {
  if (!rest.trim()) return { error: '缺少参数，数字之间用逗号分隔' }
  const values: number[] = []
  for (const token of rest.split(',')) {
    const value = parseNumber(token, state)
    if (value === null) return { error: `参数无法识别：${token.trim() || '空'}` }
    values.push(value)
  }
  return { values }
}

function factorial(n: number): number {
  let out = 1
  for (let i = 2; i <= n; i += 1) out *= i
  return out
}

function gcd(a: number, b: number): number {
  let x = Math.abs(a)
  let y = Math.abs(b)
  while (y) [x, y] = [y, x % y]
  return x
}

/** 结果行：值里有换行（单调性两行）时，续行缩进两格再打。 */
function rowText(row: { label: string; value: string }): string {
  return `${row.label}：${row.value.replace(/\n/g, '\n  ')}`
}

function isInt(value: number): boolean {
  return Number.isInteger(value)
}

/** 执行一条命令；`state` 会被就地更新（ans / 当前图形 / 当前函数）。 */
export function runCgfc(raw: string, state: CgfcState): CgfcResult {
  const input = raw.trim()
  if (!input) return { lines: [] }
  const lines: CgfcLine[] = [{ kind: 'in', text: input }]
  const lower = input.toLowerCase()

  const fail = (message: string): CgfcResult => {
    lines.push({ kind: 'err', text: message })
    return { lines }
  }
  const emit = (value: number): CgfcResult => {
    if (!Number.isFinite(value)) return fail('结果不是有限数')
    state.ans = value
    lines.push({ kind: 'out', text: fmt(value, 6) })
    return { lines }
  }

  if (lower === 'cls') return { lines: [], clear: true }
  if (lower === 'exit') return { lines: [], exit: true }
  if (lower === 'ver') {
    lines.push({ kind: 'out', text: VERSION_LINE })
    return { lines }
  }
  if (lower === 'ans') {
    if (state.ans === null) return fail('还没有计算结果')
    lines.push({ kind: 'out', text: fmt(state.ans, 6) })
    return { lines }
  }
  if (lower === 'rnd') {
    const value = Math.floor(Math.random() * 100) + 1
    state.ans = value
    lines.push({ kind: 'out', text: String(value) })
    return { lines }
  }

  const space = input.search(/\s/)
  const cmd = (space < 0 ? input : input.slice(0, space)).toLowerCase()
  const rest = space < 0 ? '' : input.slice(space + 1).trim()

  // 只报当前状态，不计算
  if (cmd === 'g') {
    const shape = findShape(state.shape)
    const method = findMethod(shape, state.method)
    lines.push({ kind: 'out', text: `图形：${shape.label} · 方法：${method.label}` })
    lines.push({ kind: 'out', text: `g.print 需要 ${method.fields.length} 个数字：${method.fields.map(f => f.label).join('，')}` })
    return { lines }
  }
  if (cmd === 'f') {
    const def = findFunc(state.func)
    const absText = ['f(x)', '|f(x)|', 'f(|x|)'][state.abs] ?? 'f(x)'
    lines.push({ kind: 'out', text: `函数：${def.label} · 形态：${absText}` })
    const current = def.fields.map(field => `${field.label} = ${state.params[field.key] ?? '未设定'}`)
    lines.push({ kind: 'out', text: `参数：${current.length ? current.join('，') : '未设定'}` })
    return { lines }
  }

  switch (cmd) {
    case 'sum':
    case 'prod':
    case 'product':
    case 'max':
    case 'min': {
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      const values = read.values
      if (values.length < 1) return fail(`${cmd} 至少需要一个数字`)
      if (cmd === 'sum') return emit(values.reduce((a, b) => a + b, 0))
      if (cmd === 'max') return emit(Math.max(...values))
      if (cmd === 'min') return emit(Math.min(...values))
      return emit(values.reduce((a, b) => a * b, 1))
    }
    case 'pow': {
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (read.values.length !== 2) return fail('pow 需要两个数字：pow a,b 表示 a 的 b 次方')
      const [a, b] = read.values
      if (a === 0 && b < 0) return fail('0 不能取负数次幂')
      return emit(Math.pow(a, b))
    }
    case 'log': {
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (read.values.length !== 2) return fail('log 需要两个数字：log m,n 表示以 m 为底 n 的对数')
      const [base, n] = read.values
      if (base <= 0 || base === 1) return fail('底数必须大于 0 且不等于 1')
      if (n <= 0) return fail('真数必须大于 0')
      return emit(Math.log(n) / Math.log(base))
    }
    case 'perm':
    case 'comb': {
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (read.values.length !== 2) return fail(`${cmd} 需要两个整数：${cmd} a,b`)
      const [a, b] = read.values
      if (!isInt(a) || !isInt(b) || a < 0 || b < 0 || a < b) return fail('要求非负整数，且 a ≥ b')
      if (a > 170) return fail('数值太大，结果超出范围')
      const total = factorial(a)
      const tail = factorial(a - b)
      if (cmd === 'perm') return emit(total / tail)
      return emit(total / (factorial(b) * tail))
    }
    case 'sin':
    case 'cos':
    case 'tan': {
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (read.values.length !== 1) return fail(`${cmd} 需要一个数字（角度）`)
      const rad = (read.values[0] * Math.PI) / 180
      if (cmd === 'sin') return emit(Math.sin(rad))
      if (cmd === 'cos') return emit(Math.cos(rad))
      if (Math.abs(Math.cos(rad)) < 1e-12) return fail(`${fmt(read.values[0], 6)}° 处正切没有定义`)
      return emit(Math.tan(rad))
    }
    case 'fac': {
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (read.values.length !== 1) return fail('fac 需要一个非负整数')
      const n = read.values[0]
      if (!isInt(n) || n < 0) return fail('阶乘只接受非负整数')
      if (n > 170) return fail('数值太大，结果超出范围')
      return emit(factorial(n))
    }
    case 'abs':
    case 'sqrt':
    case 'int': {
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (read.values.length !== 1) return fail(`${cmd} 需要一个数字`)
      const value = read.values[0]
      if (cmd === 'abs') return emit(Math.abs(value))
      if (cmd === 'int') return emit(Math.trunc(value))
      if (value < 0) return fail('负数没有平方根')
      return emit(Math.sqrt(value))
    }
    case 'mod': {
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (read.values.length !== 2) return fail('mod 需要两个数字：mod a,b')
      const [a, b] = read.values
      if (b === 0) return fail('除数不能为 0')
      return emit(a % b)
    }
    case 'gcd':
    case 'lcm': {
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (!read.values.every(isInt)) return fail(`${cmd} 只接受整数`)
      if (read.values.some(value => value <= 0)) return fail(`${cmd} 只接受正整数`)
      const total = read.values.reduce((a, b) => (cmd === 'gcd' ? gcd(a, b) : (a / gcd(a, b)) * b))
      return emit(total)
    }
    case 'g.shape': {
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (read.values.length !== 2 || !read.values.every(isInt)) return fail('g.shape 需要两个整数：g.shape 0,1')
      const [i, j] = read.values
      const key = G_SHAPES[`${i},${j}`]
      if (key === undefined) return fail('图形编号超出范围：0,0 三角形 · 0,1 直角三角形 · 0,2 等边三角形 · 1,0 矩形 · 1,1 菱形 · 1,2 正方形 · 1,3 梯形 · 2,0 圆 · 2,1 扇形')
      const shape = findShape(key)
      state.shape = shape.key
      state.method = shape.methods[0].key
      lines.push({ kind: 'out', text: `图形：${shape.label}` })
      lines.push({
        kind: 'out',
        text: `方法：${shape.methods.map((method, index) => `${index} ${method.label}`).join(' / ')}`,
      })
      return { lines }
    }
    case 'g.method': {
      const shape = findShape(state.shape)
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (read.values.length !== 1 || !isInt(read.values[0])) return fail('g.method 需要一个整数')
      const method = shape.methods[read.values[0]]
      if (!method) return fail(`方法编号超出范围（0..${shape.methods.length - 1}）`)
      state.method = method.key
      lines.push({ kind: 'out', text: `方法：${method.label}` })
      lines.push({ kind: 'out', text: `g.print 需要 ${method.fields.length} 个数字：${method.fields.map(f => f.label).join('，')}` })
      return { lines }
    }
    case 'g.print': {
      const shape = findShape(state.shape)
      const method = findMethod(shape, state.method)
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (read.values.length !== method.fields.length) {
        return fail(`g.print 需要 ${method.fields.length} 个数字：${method.fields.map(f => f.label).join('，')}`)
      }
      const draft: GeometryDraft = { shape: shape.key, method: method.key, inputs: {} }
      method.fields.forEach((field, index) => {
        draft.inputs[field.key] = String(read.values[index])
      })
      const solution = solveGeometry(draft)
      if (!solution.ok) return fail(solution.error)
      for (const row of solution.rows) lines.push({ kind: 'out', text: rowText(row) })
      if (solution.note) lines.push({ kind: 'out', text: solution.note })
      return { lines }
    }
    case 'f.type': {
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (read.values.length !== 1 || !isInt(read.values[0])) return fail('f.type 需要一个整数（0..7）')
      const def = FUNCS[read.values[0]]
      if (!def) return fail('函数编号超出范围（0..7）')
      state.func = def.key
      // 三种形态对所有函数都成立，换函数时保留当前形态。
      state.params = {}
      lines.push({ kind: 'out', text: `函数：${def.label}` })
      lines.push({ kind: 'out', text: `f.print 需要 ${def.fields.length} 个数字：${def.fields.map(f => f.label).join('，')}` })
      return { lines }
    }
    case 'f.abs': {
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (read.values.length !== 1 || !isInt(read.values[0])) return fail('f.abs 需要一个整数（0 / 1 / 2）')
      const mode = read.values[0]
      if (mode < 0 || mode > 2) return fail('形态只能是 0（f(x)）、1（|f(x)|）、2（f(|x|)）')
      state.abs = mode
      lines.push({ kind: 'out', text: `形态：${['f(x)', '|f(x)|', 'f(|x|)'][mode]}` })
      return { lines }
    }
    case 'f.print': {
      const def = findFunc(state.func)
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (read.values.length !== def.fields.length) {
        return fail(`f.print 需要 ${def.fields.length} 个数字：${def.fields.map(f => f.label).join('，')}`)
      }
      const params: Record<string, string> = {}
      def.fields.forEach((field, index) => {
        params[field.key] = String(read.values[index])
      })
      const draft: FunctionDraft = { type: state.func, abs: state.abs, params, x: '' }
      const model = modelOf(draft)
      const error = validateFunction(model)
      if (error) return fail(error)
      state.params = params
      for (const row of describeFunction(model)) lines.push({ kind: 'out', text: rowText(row) })
      return { lines }
    }
    case 'f.calc': {
      if (!Object.keys(state.params).length) return fail('先执行 f.print 设定函数参数')
      const read = readNumbers(rest, state)
      if ('error' in read) return fail(read.error)
      if (read.values.length !== 1) return fail('f.calc 需要一个数字：f.calc 2')
      const model = modelOf({ type: state.func, abs: state.abs, params: state.params, x: '' })
      const error = validateFunction(model)
      if (error) return fail(error)
      const x = read.values[0]
      const y = evalAt(model, x)
      if (!Number.isFinite(y)) return fail(`x = ${fmt(x, 6)} 处没有定义`)
      state.ans = y
      lines.push({ kind: 'out', text: `f(${fmt(x, 6)}) = ${fmt(y, 6)}` })
      return { lines }
    }
    default:
      return fail(`未知命令：${cmd}`)
  }
}

// ---------------------------------------------------------------- 参数提示
//
// 终端里敲命令时在输入框上方给一份提示：命令名可以补全，带固定取值的命令
// （g.shape / g.method / f.type / f.abs）直接列出全部取值，↑↓ 切换、回车填入。
// 只在这些命令上弹提示；g.print / f.print / f.calc 这类数值参数的命令不提示。

export interface CgfcSuggestion {
  /** 回车后填进输入框的整条命令 */
  insert: string
  /** 左侧展示的命令文本 */
  label: string
  /** 右侧说明 */
  detail: string
  /** 过滤用的参数值 */
  value: string
}

interface CmdSpec {
  name: string
  /** 是否需要跟在命令后面的参数 */
  takesArgs: boolean
  desc: string
  aliases?: string[]
}

const COMMANDS: CmdSpec[] = [
  { name: 'sum', takesArgs: true, desc: '求和' },
  { name: 'prod', takesArgs: true, desc: '连乘', aliases: ['product'] },
  { name: 'pow', takesArgs: true, desc: 'a 的 b 次方' },
  { name: 'log', takesArgs: true, desc: '以 a 为底 b 的对数' },
  { name: 'perm', takesArgs: true, desc: '排列数 A(n,m)' },
  { name: 'comb', takesArgs: true, desc: '组合数 C(n,m)' },
  { name: 'sin', takesArgs: true, desc: '正弦（角度）' },
  { name: 'cos', takesArgs: true, desc: '余弦（角度）' },
  { name: 'tan', takesArgs: true, desc: '正切（角度）' },
  { name: 'fac', takesArgs: true, desc: '阶乘' },
  { name: 'abs', takesArgs: true, desc: '绝对值' },
  { name: 'sqrt', takesArgs: true, desc: '平方根' },
  { name: 'int', takesArgs: true, desc: '取整数部分' },
  { name: 'mod', takesArgs: true, desc: '取余' },
  { name: 'max', takesArgs: true, desc: '最大值' },
  { name: 'min', takesArgs: true, desc: '最小值' },
  { name: 'gcd', takesArgs: true, desc: '最大公约数' },
  { name: 'lcm', takesArgs: true, desc: '最小公倍数' },
  { name: 'g.shape', takesArgs: true, desc: '选择图形' },
  { name: 'g.method', takesArgs: true, desc: '选择解法' },
  { name: 'g.print', takesArgs: true, desc: '输出几何结果' },
  { name: 'f.type', takesArgs: true, desc: '选择函数' },
  { name: 'f.abs', takesArgs: true, desc: '选择形态' },
  { name: 'f.print', takesArgs: true, desc: '设定参数并输出性质' },
  { name: 'f.calc', takesArgs: true, desc: '求 f(x)' },
  { name: 'rnd', takesArgs: false, desc: '1 到 100 的随机整数' },
  { name: 'ans', takesArgs: false, desc: '上一次的数值结果' },
  { name: 'cls', takesArgs: false, desc: '清屏' },
  { name: 'ver', takesArgs: false, desc: '版本号' },
  { name: 'exit', takesArgs: false, desc: '收起终端' },
]

const ABS_LABELS = ['y = f(x)', 'y = |f(x)|', 'y = f(|x|)']

function matchesPrefix(spec: CmdSpec, typed: string): boolean {
  if (!typed) return true
  return spec.name.startsWith(typed) || (spec.aliases ?? []).some(alias => alias.startsWith(typed))
}

/** 带固定取值的命令：列出全部选项；其它命令没有可列的东西。 */
function choicesOf(name: string, state: CgfcState, args: string): CgfcSuggestion[] {
  const query = args.toLowerCase()
  const keep = (list: CgfcSuggestion[]): CgfcSuggestion[] =>
    query
      ? list.filter(item => item.value.toLowerCase().startsWith(query) || item.detail.toLowerCase().includes(query))
      : list

  if (name === 'g.shape') {
    return keep(
      Object.entries(G_SHAPES).map(([value, key]) => ({
        insert: `g.shape ${value}`,
        label: `g.shape ${value}`,
        detail: findShape(key).label,
        value,
      })),
    )
  }
  if (name === 'g.method') {
    const shape = findShape(state.shape)
    return keep(
      shape.methods.map((method, index) => ({
        insert: `g.method ${index}`,
        label: `g.method ${index}`,
        detail: method.label,
        value: String(index),
      })),
    )
  }
  if (name === 'f.type') {
    return keep(
      FUNCS.map((def, index) => ({
        insert: `f.type ${index}`,
        label: `f.type ${index}`,
        detail: def.label,
        value: String(index),
      })),
    )
  }
  if (name === 'f.abs') {
    return keep(
      ABS_LABELS.map((label, index) => ({
        insert: `f.abs ${index}`,
        label: `f.abs ${index}`,
        detail: label,
        value: String(index),
      })),
    )
  }
  return []
}

/**
 * 根据当前输入给提示；没有可提示的内容时返回空数组，输入框上方就什么都不显示。
 *
 * 命令名还没写完时：如果只匹配到一个带固定取值的命令，直接展开它的取值，
 * 这样 `g.shap` 和 `g.shape` 看到的是同一份列表。
 */
export function cgfcHint(input: string, state: CgfcState): CgfcSuggestion[] {
  const text = input.replace(/^\s+/, '')
  if (!text.trim()) return []

  const space = text.search(/\s/)
  const name = (space < 0 ? text : text.slice(0, space)).toLowerCase()
  const args = space < 0 ? '' : text.slice(space + 1).trim()

  if (space < 0) {
    const spec = COMMANDS.find(item => item.name === name || item.aliases?.includes(name))
    if (spec) return choicesOf(spec.name, state, '')

    const hits = COMMANDS.filter(item => matchesPrefix(item, name))
    const only = hits.length === 1 ? hits[0] : null
    const values = only ? choicesOf(only.name, state, '') : []
    if (values.length) return values
    return hits.slice(0, 7).map(item => ({
      insert: item.takesArgs ? `${item.name} ` : item.name,
      label: item.name,
      detail: item.desc,
      value: item.name,
    }))
  }

  const spec = COMMANDS.find(item => item.name === name || item.aliases?.includes(name))
  if (!spec) return []
  // 已经和某个取值完全一致时不再提示，回车直接执行。
  const full = text.trim()
  return choicesOf(spec.name, state, args).filter(item => item.insert !== full)
}
