/**
 * 函数计算器：8 类函数的参数、解析式、求值、性质与采样。
 *
 * 三角函数的 x 一律按弧度计算（原版绘图按角度、求值按弧度，这里统一）。
 * 采样按极点切段，`FunctionPlot` 只负责坐标映射，断点不会连成竖线。
 */

import type { FunctionDraft } from '../types'
import { fmt } from './geometry'

export type FuncKey = 'linear' | 'quadratic' | 'sin' | 'cos' | 'tan' | 'exp' | 'log' | 'inverse'

export interface FuncField {
  key: string
  label: string
  /** 必要项：不填就没法成函数（如一次函数的 k）；必要项之外的缺省按 0 处理。 */
  required?: boolean
}

export interface FuncDef {
  key: FuncKey
  label: string
  fields: FuncField[]
  /** 是否提供 |f(x)| / f(|x|) 两种形态（与原版一致：只有一次、二次、指数、对数、反比例有）。 */
  abs: boolean
}

export interface FuncRow {
  label: string
  value: string
}

export interface FuncModel {
  key: FuncKey
  params: Record<string, number>
  /** 0 = y = f(x)，1 = y = |f(x)|，2 = y = f(|x|)。 */
  abs: number
}

export const FUNCS: FuncDef[] = [
  {
    key: 'linear',
    label: '一次函数',
    fields: [
      { key: 'k', label: 'k', required: true },
      { key: 'b', label: 'b' },
    ],
    abs: true,
  },
  {
    key: 'quadratic',
    label: '二次函数',
    fields: [
      { key: 'a', label: 'a', required: true },
      { key: 'b', label: 'b' },
      { key: 'c', label: 'c' },
    ],
    abs: true,
  },
  {
    key: 'sin',
    label: '正弦函数',
    fields: [
      { key: 'A', label: 'A', required: true },
      { key: 'w', label: 'ω', required: true },
      { key: 'p', label: 'Φ' },
      { key: 'm', label: 'M' },
    ],
    abs: false,
  },
  {
    key: 'cos',
    label: '余弦函数',
    fields: [
      { key: 'A', label: 'A', required: true },
      { key: 'w', label: 'ω', required: true },
      { key: 'p', label: 'Φ' },
      { key: 'm', label: 'M' },
    ],
    abs: false,
  },
  {
    key: 'tan',
    label: '正切函数',
    fields: [
      { key: 'A', label: 'A', required: true },
      { key: 'w', label: 'ω', required: true },
      { key: 'p', label: 'Φ' },
      { key: 'm', label: 'M' },
    ],
    abs: false,
  },
  {
    key: 'exp',
    label: '指数函数',
    fields: [
      { key: 'a', label: 'a', required: true },
      { key: 'm', label: 'M' },
    ],
    abs: true,
  },
  {
    key: 'log',
    label: '对数函数',
    fields: [
      { key: 'a', label: '底数 a', required: true },
      { key: 'm', label: 'M' },
    ],
    abs: true,
  },
  {
    key: 'inverse',
    label: '反比例函数',
    fields: [
      { key: 'k', label: 'k', required: true },
      { key: 'a', label: 'a' },
      { key: 'm', label: 'M' },
    ],
    abs: true,
  },
]

export const ABS_MODES = [
  { value: 0, label: 'y = f(x)' },
  { value: 1, label: 'y = |f(x)|' },
  { value: 2, label: 'y = f(|x|)' },
]

/** 各类函数的参考形式，写在参数列表下方，只含字母不含具体数值。 */
export const REFERENCE_FORMS: Record<FuncKey, string> = {
  linear: 'y = kx + b',
  quadratic: 'y = ax² + bx + c',
  sin: 'y = A sin(ωx + Φ) + M',
  cos: 'y = A cos(ωx + Φ) + M',
  tan: 'y = A tan(ωx + Φ) + M',
  exp: 'y = aˣ + M',
  log: 'y = logₐx + M',
  inverse: 'y = k / (x + a) + M',
}

export function referenceForm(key: FuncKey): string {
  return REFERENCE_FORMS[key]
}

export function findFunc(key: string): FuncDef {
  return FUNCS.find(item => item.key === key) ?? FUNCS[0]
}

/** 新建函数页时的草稿：只定函数类型，参数与求值点全部留空由用户填写。 */
export function defaultFunctionDraft(): FunctionDraft {
  return { type: FUNCS[0].key, abs: 0, params: {}, x: '' }
}

/**
 * 把草稿里的字符串参数读成数字。
 * 必要项没填留 NaN（此时不计算、不绘图），其余参数缺省按 0 处理，
 * 所以一次函数只填 k 就能直接算出 y = kx 并画出来。
 */
export function paramsOf(draft: FunctionDraft): Record<string, number> {
  const def = findFunc(draft.type)
  const out: Record<string, number> = {}
  for (const field of def.fields) {
    const raw = (draft.params?.[field.key] ?? '').trim()
    if (raw) {
      out[field.key] = Number(raw)
      continue
    }
    out[field.key] = field.required ? NaN : 0
  }
  return out
}

/** 还没填的必要项标签；返回空数组表示可以计算了。 */
export function missingFields(draft: FunctionDraft): string[] {
  const def = findFunc(draft.type)
  return def.fields
    .filter(field => field.required && !(draft.params?.[field.key] ?? '').trim())
    .map(field => field.label)
}

export function modelOf(draft: FunctionDraft): FuncModel {
  const def = findFunc(draft.type)
  return { key: def.key, params: paramsOf(draft), abs: def.abs ? Number(draft.abs) || 0 : 0 }
}

// ---------------------------------------------------------------- 解析式

function term(value: number, suffix: string): string {
  if (value === 0) return ''
  const sign = value < 0 ? '-' : ''
  const abs = Math.abs(value)
  const body = abs === 1 && suffix ? '' : fmt(abs)
  return `${sign}${body}${suffix}`
}

function joinTerms(terms: string[]): string {
  let out = ''
  for (const item of terms) {
    if (!item) continue
    if (!out) {
      out = item
      continue
    }
    out += item.startsWith('-') ? ` - ${item.slice(1)}` : ` + ${item}`
  }
  return out || '0'
}

function shifted(a: number, xs = 'x'): string {
  if (a === 0) return xs
  return a > 0 ? `${xs} + ${fmt(a)}` : `${xs} - ${fmt(-a)}`
}

const SUB = ['₀', '₁', '₂', '₃', '₄', '₅', '₆', '₇', '₈', '₉']

function baseText(a: number): string {
  const digits = String(a)
  if (/^\d+$/.test(digits) && digits.length <= 3) {
    return digits
      .split('')
      .map(char => SUB[Number(char)])
      .join('')
  }
  return fmt(a)
}

/** 形如 b + ck 的表达式：b = 0 时只写 ck。 */
function plusK(base: number, step: number): string {
  if (base === 0) return `${fmt(step)}k`
  return `${fmt(base)} + ${fmt(step)}k`
}

/** 括号里的 ωx + Φ：ω = 1 时不写系数，Φ = 0 时不写尾项。 */
function phaseText(w: number, xs: string, phi: number): string {
  const head = w === 1 ? xs : w === -1 ? `-${xs}` : `${fmt(w)}${xs}`
  if (phi === 0) return head
  return `${head} ${phi > 0 ? '+' : '-'} ${fmt(Math.abs(phi))}`
}

function innerText(key: FuncKey, p: Record<string, number>, xs: string): string {
  switch (key) {
    case 'linear':
      return joinTerms([term(p.k, xs), term(p.b, '')])
    case 'quadratic':
      return joinTerms([term(p.a, `${xs}²`), term(p.b, xs), term(p.c, '')])
    case 'sin':
      return joinTerms([term(p.A, `sin(${phaseText(p.w, xs, p.p)})`), term(p.m, '')])
    case 'cos':
      return joinTerms([term(p.A, `cos(${phaseText(p.w, xs, p.p)})`), term(p.m, '')])
    case 'tan':
      return joinTerms([term(p.A, `tan(${phaseText(p.w, xs, p.p)})`), term(p.m, '')])
    case 'exp':
      return joinTerms([term(1, `${fmt(p.a)}^${xs}`), term(p.m, '')])
    case 'log':
      return joinTerms([`log${baseText(p.a)}(${xs})`, term(p.m, '')])
    default:
      return joinTerms([term(p.k, p.a === 0 ? `/${xs}` : `/(${shifted(p.a, xs)})`), term(p.m, '')])
  }
}

export function formulaText(key: FuncKey, p: Record<string, number>, abs: number): string {
  const xs = abs === 2 ? '|x|' : 'x'
  const inner = innerText(key, p, xs)
  return abs === 1 ? `y = |${inner}|` : `y = ${inner}`
}

// ---------------------------------------------------------------- 求值

/** 三角函数把 ω 的符号折进 A 与 Φ，性质与作图都按 ω > 0 处理。 */
function normalized(key: FuncKey, p: Record<string, number>): Record<string, number> {
  if (key !== 'sin' && key !== 'cos' && key !== 'tan') return p
  const w = p.w
  if (w >= 0) return p
  return { ...p, A: -p.A, w: -w, p: -p.p }
}

export function evalAt(model: FuncModel, x: number): number {
  const p = normalized(model.key, model.params)
  const at = model.abs === 2 ? Math.abs(x) : x
  let y: number
  switch (model.key) {
    case 'linear':
      y = p.k * at + p.b
      break
    case 'quadratic':
      y = p.a * at * at + p.b * at + p.c
      break
    case 'sin':
      y = p.A * Math.sin(p.w * at + p.p) + p.m
      break
    case 'cos':
      y = p.A * Math.cos(p.w * at + p.p) + p.m
      break
    case 'tan':
      y = p.A * Math.tan(p.w * at + p.p) + p.m
      break
    case 'exp':
      y = Math.pow(p.a, at) + p.m
      break
    case 'log':
      y = (at > 0 ? Math.log(at) / Math.log(p.a) : NaN) + p.m
      break
    default:
      y = p.k / (at + p.a) + p.m
      break
  }
  return model.abs === 1 ? Math.abs(y) : y
}

/** 极点：函数在这些 x 上没有定义，作图必须断开。 */
export function polesOf(model: FuncModel): number[] {
  const p = normalized(model.key, model.params)
  const poles: number[] = []
  if (model.key === 'tan') {
    if (p.w === 0) return poles
    for (let k = -400; k <= 400; k += 1) {
      poles.push((Math.PI / 2 + k * Math.PI - p.p) / p.w)
    }
  } else if (model.key === 'log') {
    poles.push(0)
  } else if (model.key === 'inverse') {
    poles.push(-p.a)
  }
  if (model.abs === 2 && poles.length) {
    const mirrored: number[] = []
    for (const pole of poles) {
      if (pole !== 0) mirrored.push(-pole)
    }
    return [...poles, ...mirrored]
  }
  return poles
}

/** 水平渐近线：只有指数与反比例有，其余返回 null。 */
export function horizontalAsymptote(model: FuncModel): number | null {
  if (model.abs !== 0) return null
  const p = normalized(model.key, model.params)
  if (model.key === 'exp' || model.key === 'inverse') return p.m
  return null
}

// ---------------------------------------------------------------- 性质

function rangeInterval(low: number, high: number, closedLow: boolean, closedHigh: boolean): string {
  return `${closedLow ? '[' : '('}${fmt(low)}, ${fmt(high)}${closedHigh ? ']' : ')'}`
}

/**
 * 单调性统一成「递增：…」「递减：…」两行，缺一个方向就只留一行。
 * 三角函数这么写最好读（区间带周期），其余函数也照这个格式对齐。
 */
function monotonic(grow: string, shrink: string): string {
  const lines: string[] = []
  if (grow) lines.push(`递增：${grow}`)
  if (shrink) lines.push(`递减：${shrink}`)
  return lines.length ? lines.join('\n') : '无'
}

export function describeFunction(model: FuncModel): FuncRow[] {
  const p = normalized(model.key, model.params)
  const rows: FuncRow[] = [{ label: '解析式', value: formulaText(model.key, model.params, model.abs) }]

  if (model.abs !== 0) {
    rows.push({ label: '定义域', value: domainText(model) })
    rows.push({ label: '值域', value: rangeOf(model) })
    return rows
  }

  switch (model.key) {
    case 'linear': {
      rows.push({ label: '定义域', value: 'R' })
      rows.push({ label: '值域', value: 'R' })
      rows.push({ label: '单调性', value: monotonic(p.k > 0 ? 'R' : '', p.k < 0 ? 'R' : '') })
      if (p.k !== 0) rows.push({ label: '零点', value: `x = ${fmt(-p.b / p.k)}` })
      rows.push({ label: '与 y 轴交点', value: `(0, ${fmt(p.b)})` })
      break
    }
    case 'quadratic': {
      const vertexX = -p.b / (2 * p.a)
      const vertexY = p.a * vertexX * vertexX + p.b * vertexX + p.c
      rows.push({ label: '定义域', value: 'R' })
      rows.push({
        label: '值域',
        value: p.a > 0 ? `[${fmt(vertexY)}, +∞)` : `(-∞, ${fmt(vertexY)}]`,
      })
      rows.push({ label: '对称轴', value: `x = ${fmt(vertexX)}` })
      rows.push({ label: '顶点', value: `(${fmt(vertexX)}, ${fmt(vertexY)})` })
      rows.push({
        label: '单调性',
        value:
          p.a > 0
            ? monotonic(`[${fmt(vertexX)}, +∞)`, `(-∞, ${fmt(vertexX)}]`)
            : monotonic(`(-∞, ${fmt(vertexX)}]`, `[${fmt(vertexX)}, +∞)`),
      })
      const delta = p.b * p.b - 4 * p.a * p.c
      rows.push({ label: '判别式', value: `Δ = ${fmt(delta)}` })
      if (delta > 1e-9) {
        const root = Math.sqrt(delta)
        rows.push({ label: '零点', value: `x₁ = ${fmt((-p.b - root) / (2 * p.a))}，x₂ = ${fmt((-p.b + root) / (2 * p.a))}` })
      } else if (Math.abs(delta) <= 1e-9) {
        rows.push({ label: '零点', value: `x = ${fmt(vertexX)}（重根）` })
      } else {
        rows.push({ label: '零点', value: '无实数零点' })
      }
      break
    }
    case 'sin':
    case 'cos':
    case 'tan': {
      const amp = Math.abs(p.A)
      const period = model.key === 'tan' ? Math.PI / Math.abs(p.w) : (2 * Math.PI) / Math.abs(p.w)
      const name = model.key === 'sin' ? 'sin' : model.key === 'cos' ? 'cos' : 'tan'
      rows.push({
        label: '定义域',
        value: model.key === 'tan' ? `x ≠ ${fmt((Math.PI / 2 - p.p) / p.w)} + ${fmt(Math.PI / Math.abs(p.w))}k（k ∈ Z）` : 'R',
      })
      rows.push({ label: '值域', value: model.key === 'tan' ? 'R' : `[${fmt(p.m - amp)}, ${fmt(p.m + amp)}]` })
      rows.push({ label: '最小正周期', value: `T = ${fmt(period)}` })
      if (model.key === 'tan') {
        const centerStep = Math.PI / (2 * Math.abs(p.w))
        rows.push({ label: '对称中心', value: `(${plusK(-p.p / p.w, centerStep)}, ${fmt(p.m)})` })
        rows.push({ label: '渐近线', value: `x = ${fmt((Math.PI / 2 - p.p) / p.w)} + ${fmt(Math.PI / Math.abs(p.w))}k` })
      } else if (model.key === 'sin') {
        rows.push({ label: '对称轴', value: `x = ${plusK((Math.PI / 2 - p.p) / p.w, Math.PI / Math.abs(p.w))}` })
        rows.push({ label: '对称中心', value: `(${plusK(-p.p / p.w, Math.PI / Math.abs(p.w))}, ${fmt(p.m)})` })
      } else {
        rows.push({ label: '对称轴', value: `x = ${plusK(-p.p / p.w, Math.PI / Math.abs(p.w))}` })
        rows.push({ label: '对称中心', value: `(${plusK((Math.PI / 2 - p.p) / p.w, Math.PI / Math.abs(p.w))}, ${fmt(p.m)})` })
      }
      if (p.w !== 0) {
        const base = model.key === 'sin' ? -Math.PI / 2 : model.key === 'cos' ? Math.PI : -Math.PI / 2
        const low = (base - p.p) / p.w
        const high = (base + Math.PI - p.p) / p.w
        // 单调区间长度 π/ω，但同类区间每 2π/ω 重复一次。
        const repeat = (model.key === 'tan' ? Math.PI : 2 * Math.PI) / Math.abs(p.w)
        // tan 在两端没有定义，区间只能开；sin / cos 的端点有意义，用闭区间。
        const open = model.key === 'tan'
        const seg = (from: number, to: number) =>
          `${open ? '(' : '['}${fmt(Math.min(from, to))}, ${fmt(Math.max(from, to))}${open ? ')' : ']'} + ${fmt(repeat)}k`
        const a0 = Math.min(low, high)
        const a1 = Math.max(low, high)
        // 上面那个窗口在 A·ω > 0 时是递增区间；平移半个周期就是另一半（递减）。
        const half = Math.PI / Math.abs(p.w)
        const rising = p.A * p.w > 0
        const grow = rising ? seg(a0, a1) : seg(a0 + half, a1 + half)
        const shrink = rising ? seg(a0 + half, a1 + half) : seg(a0, a1)
        // tan 在每个分支上只有一个方向，sin / cos 增、减都有，换行分列
        rows.push({
          label: '单调性',
          value: model.key === 'tan' ? monotonic(rising ? grow : '', rising ? '' : grow) : monotonic(grow, shrink),
        })
      }
      break
    }
    case 'exp': {
      rows.push({ label: '定义域', value: 'R' })
      rows.push({ label: '值域', value: `(${fmt(p.m)}, +∞)` })
      rows.push({ label: '单调性', value: p.a > 1 ? monotonic('R', '') : monotonic('', 'R') })
      rows.push({ label: '渐近线', value: `y = ${fmt(p.m)}` })
      rows.push({ label: '过定点', value: `(0, ${fmt(1 + p.m)})` })
      break
    }
    case 'log': {
      rows.push({ label: '定义域', value: '(0, +∞)' })
      rows.push({ label: '值域', value: 'R' })
      rows.push({ label: '单调性', value: p.a > 1 ? monotonic('(0, +∞)', '') : monotonic('', '(0, +∞)') })
      rows.push({ label: '渐近线', value: 'x = 0' })
      rows.push({ label: '过定点', value: `(1, ${fmt(p.m)})` })
      if (p.a > 0 && p.a !== 1) rows.push({ label: '零点', value: `x = ${fmt(Math.pow(p.a, -p.m))}` })
      break
    }
    default: {
      rows.push({ label: '定义域', value: `x ≠ ${fmt(-p.a)}` })
      rows.push({ label: '值域', value: `y ≠ ${fmt(p.m)}` })
      rows.push({ label: '渐近线', value: `x = ${fmt(-p.a)}，y = ${fmt(p.m)}` })
      rows.push({ label: '对称中心', value: `(${fmt(-p.a)}, ${fmt(p.m)})` })
      const pole = fmt(-p.a)
      const branches = `(-∞, ${pole})，(${pole}, +∞)`
      rows.push({ label: '单调性', value: p.k > 0 ? monotonic('', branches) : monotonic(branches, '') })
      break
    }
  }
  return rows
}

/** 定义域：只用集合或不等式表达，不带说明文字。 */
function domainText(model: FuncModel): string {
  const p = normalized(model.key, model.params)
  if (model.abs === 2) {
    if (model.key === 'log') return 'x ≠ 0'
    if (model.key === 'inverse') {
      if (p.a < 0) return `|x| ≠ ${fmt(-p.a)}`
      // a = 0 时 f(|x|) = k/|x|，x = 0 仍然没有定义。
      if (p.a === 0) return 'x ≠ 0'
    }
    return 'R'
  }
  if (model.key === 'log') return 'x > 0'
  if (model.key === 'inverse') return `x ≠ ${fmt(-p.a)}`
  return 'R'
}

function vertexOf(p: Record<string, number>): { x: number; y: number } {
  const x = -p.b / (2 * p.a)
  return { x, y: p.a * x * x + p.b * x + p.c }
}

/** 值域：一律写成区间或集合，不带说明性文字。 */
function rangeOf(model: FuncModel): string {
  const p = normalized(model.key, model.params)

  // y = |f(x)|：把原值域落在 x 轴下方的部分翻上来。
  if (model.abs === 1) {
    switch (model.key) {
      case 'quadratic': {
        const vy = vertexOf(p).y
        if (p.a > 0) return vy <= 0 ? '[0, +∞)' : `[${fmt(vy)}, +∞)`
        return vy >= 0 ? `[0, ${fmt(vy)}]` : `[${fmt(-vy)}, +∞)`
      }
      case 'exp':
        return p.m >= 0 ? `(${fmt(p.m)}, +∞)` : '[0, +∞)'
      case 'inverse':
        // M ≠ 0 时总有一支跨过 y = 0，取绝对值后覆盖整个 [0, +∞)；
        // M = 0 时 f 永远取不到 0，|f| 的值域是 (0, +∞)。
        return p.m === 0 ? '(0, +∞)' : '[0, +∞)'
      default:
        return '[0, +∞)'
    }
  }

  // y = f(|x|)：只保留 x ≥ 0 的那一半，再关于 y 轴对称。
  if (model.key === 'linear') return p.k > 0 ? `[${fmt(p.b)}, +∞)` : `(-∞, ${fmt(p.b)}]`
  if (model.key === 'quadratic') {
    const v = vertexOf(p)
    const low = v.x >= 0 ? v.y : p.c
    return p.a > 0 ? `[${fmt(low)}, +∞)` : `(-∞, ${fmt(low)}]`
  }
  if (model.key === 'exp') {
    return p.a > 1 ? `[${fmt(1 + p.m)}, +∞)` : `(${fmt(p.m)}, ${fmt(1 + p.m)}]`
  }
  if (model.key === 'inverse') {
    // 只保留 x ≥ 0 的一半：t = |x| + a 的取值是 [a, +∞)，再按 k 的符号求值域。
    const mid = p.m
    if (p.a > 0) {
      const edge = mid + p.k / p.a
      return p.k > 0 ? `(${fmt(mid)}, ${fmt(edge)}]` : `[${fmt(edge)}, ${fmt(mid)})`
    }
    if (p.a === 0) {
      return p.k > 0 ? `(${fmt(mid)}, +∞)` : `(-∞, ${fmt(mid)})`
    }
    const edge = mid + p.k / p.a
    return p.k > 0
      ? `(-∞, ${fmt(edge)}] ∪ (${fmt(mid)}, +∞)`
      : `[${fmt(edge)}, +∞) ∪ (-∞, ${fmt(mid)})`
  }
  return 'R'
}

/** 参数是否落在可画的定义域内；不合法时给出提示，图上不画曲线。 */
export function validateFunction(model: FuncModel): string {
  const p = normalized(model.key, model.params)
  if (model.key === 'quadratic' && p.a === 0) return 'a 不能为 0，否则不是二次函数'
  if (model.key === 'linear' && p.k === 0) return 'k 不能为 0，否则不是一次函数'
  if (model.key === 'exp' || model.key === 'log') {
    if (!(p.a > 0)) return '底数必须大于 0'
    if (p.a === 1) return '底数不能等于 1'
  }
  if (model.key === 'inverse' && p.k === 0) return 'k 不能为 0'
  if ((model.key === 'sin' || model.key === 'cos' || model.key === 'tan') && p.w === 0) return 'ω 不能为 0'
  return ''
}

// ---------------------------------------------------------------- 采样

export interface Segment {
  x: number
  y: number
}

/**
 * 在 [xMin, xMax] 上采样，返回多段折线。
 * 遇到极点、非有限值或远超视窗的值就断开，避免把渐近线连成竖直长线。
 */
export function sampleCurve(
  model: FuncModel,
  xMin: number,
  xMax: number,
  yMin: number,
  yMax: number,
  count = 1200,
): Segment[][] {
  const span = xMax - xMin
  if (!(span > 0)) return []
  const step = span / count
  const limit = Math.max(1, (yMax - yMin) * 4)
  const poles = polesOf(model).filter(x => x > xMin - step && x < xMax + step)
  const xs: number[] = []
  for (let i = 0; i <= count; i += 1) xs.push(xMin + step * i)
  // f(|x|) 的拐点、极点两侧各补一点，图上看得到真实的折角与陡边。
  const extra = [0, ...poles.flatMap(pole => [pole - step * 0.02, pole + step * 0.02])]
  xs.push(...extra.filter(x => x > xMin && x < xMax))
  xs.sort((a, b) => a - b)

  const segments: Segment[][] = []
  let current: Segment[] = []
  const flush = () => {
    if (current.length > 1) segments.push(current)
    current = []
  }
  for (const x of xs) {
    const nearPole = poles.some(pole => Math.abs(x - pole) < step * 0.51)
    const y = evalAt(model, x)
    if (nearPole || !Number.isFinite(y) || y > yMax + limit || y < yMin - limit) {
      flush()
      continue
    }
    current.push({ x, y })
  }
  flush()
  return segments
}

/** 刻度步长：让每格落在 1 / 2 / 5 × 10ⁿ 上。 */
export function niceStep(span: number, target = 8): number {
  if (!(span > 0)) return 1
  const rough = span / target
  const power = Math.pow(10, Math.floor(Math.log10(rough)))
  const norm = rough / power
  const pick = norm <= 1 ? 1 : norm <= 2 ? 2 : norm <= 5 ? 5 : 10
  return pick * power
}
