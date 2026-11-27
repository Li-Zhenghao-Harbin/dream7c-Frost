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
  },
  {
    key: 'quadratic',
    label: '二次函数',
    fields: [
      { key: 'a', label: 'a', required: true },
      { key: 'b', label: 'b' },
      { key: 'c', label: 'c' },
    ],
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
  },
  {
    key: 'exp',
    label: '指数函数',
    fields: [
      { key: 'a', label: 'a', required: true },
      { key: 'm', label: 'M' },
    ],
  },
  {
    key: 'log',
    label: '对数函数',
    fields: [
      { key: 'a', label: '底数 a', required: true },
      { key: 'm', label: 'M' },
    ],
  },
  {
    key: 'inverse',
    label: '反比例函数',
    fields: [
      { key: 'k', label: 'k', required: true },
      { key: 'a', label: 'a' },
      { key: 'm', label: 'M' },
    ],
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
  return { key: def.key, params: paramsOf(draft), abs: Number(draft.abs) || 0 }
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
      // |x|² 就是 x²，二次项的括号可以省掉。
      return joinTerms([term(p.a, 'x²'), term(p.b, xs), term(p.c, '')])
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

/** 不带形态的 f(x)：形态（|f(x)| / f(|x|)）在 `evalAt` 里再套一层。 */
function valueAt(key: FuncKey, p: Record<string, number>, x: number): number {
  switch (key) {
    case 'linear':
      return p.k * x + p.b
    case 'quadratic':
      return p.a * x * x + p.b * x + p.c
    case 'sin':
      return p.A * Math.sin(p.w * x + p.p) + p.m
    case 'cos':
      return p.A * Math.cos(p.w * x + p.p) + p.m
    case 'tan':
      return p.A * Math.tan(p.w * x + p.p) + p.m
    case 'exp':
      return Math.pow(p.a, x) + p.m
    case 'log':
      return (x > 0 ? Math.log(x) / Math.log(p.a) : NaN) + p.m
    default:
      return p.k / (x + p.a) + p.m
  }
}

/** f'(x)（不带形态）；|f(x)| / f(|x|) 的导数在 `slopeAt` 里按链式法则补。 */
function slopeBase(key: FuncKey, p: Record<string, number>, x: number): number {
  switch (key) {
    case 'linear':
      return p.k
    case 'quadratic':
      return 2 * p.a * x + p.b
    case 'sin':
      return p.A * p.w * Math.cos(p.w * x + p.p)
    case 'cos':
      return -p.A * p.w * Math.sin(p.w * x + p.p)
    case 'tan': {
      const c = Math.cos(p.w * x + p.p)
      return (p.A * p.w) / (c * c)
    }
    case 'exp':
      return Math.log(p.a) * Math.pow(p.a, x)
    case 'log':
      return x > 0 ? 1 / (x * Math.log(p.a)) : NaN
    default:
      return -p.k / ((x + p.a) * (x + p.a))
  }
}

export function evalAt(model: FuncModel, x: number): number {
  const p = normalized(model.key, model.params)
  const at = model.abs === 2 ? Math.abs(x) : x
  const y = valueAt(model.key, p, at)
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
    if (model.abs === 2) {
      // f(|x|) 只在 |x| + a = 0 时断开：a > 0 永远不成立，a = 0 断在 0，a < 0 断在 ±(-a)。
      if (p.a < 0) return [p.a, -p.a]
      return p.a === 0 ? [0] : []
    }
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

/** 水平渐近线：反比例两支、指数远端各有一条；|f(x)| 把高度折成正的。 */
export function horizontalAsymptote(model: FuncModel): number | null {
  const p = normalized(model.key, model.params)
  if (model.key === 'inverse') return model.abs === 1 ? Math.abs(p.m) : p.m
  if (model.key === 'exp') {
    if (model.abs === 1) return Math.abs(p.m)
    // f(|x|)：底数大于 1 时随 |x| 增大趋于 +∞，没有水平渐近线。
    if (model.abs === 2) return p.a < 1 ? p.m : null
    return p.m
  }
  return null
}

// ---------------------------------------------------------------- 性质

function isTrigKey(key: FuncKey): boolean {
  return key === 'sin' || key === 'cos' || key === 'tan'
}

function tanDomain(p: Record<string, number>): string {
  if (!(p.w > 0)) return 'R'
  return `x ≠ ${fmt((Math.PI / 2 - p.p) / p.w)} + ${fmt(Math.PI / p.w)}k（k ∈ Z）`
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

interface MonoPiece {
  a: number
  b: number
  openA: boolean
  openB: boolean
  dir: number
}

/** 一个区间写成 `[a, b]` / `(-∞, b]` 等。 */
function intervalText(piece: MonoPiece): string {
  if (piece.a === -Infinity && piece.b === Infinity) return 'R'
  const a = piece.a === -Infinity ? '-∞' : fmt(piece.a)
  const b = piece.b === Infinity ? '+∞' : fmt(piece.b)
  return `${piece.openA ? '(' : '['}${a}, ${b}${piece.openB ? ')' : ']'}`
}

/** 同向且相接（接点不是极点）的区间并成一段。 */
function mergePieces(pieces: MonoPiece[], poles: number[]): MonoPiece[] {
  const out: MonoPiece[] = []
  for (const piece of pieces) {
    const last = out[out.length - 1]
    const joint =
      last &&
      last.dir === piece.dir &&
      Math.abs(last.b - piece.a) < 1e-9 &&
      !poles.some(pole => Math.abs(pole - piece.a) < 1e-9)
    if (joint) {
      last.b = piece.b
      last.openB = piece.openB
      continue
    }
    out.push({ ...piece })
  }
  return out
}

function piecesText(pieces: MonoPiece[]): string {
  const grow = pieces.filter(piece => piece.dir > 0).map(intervalText).join('，')
  const shrink = pieces.filter(piece => piece.dir < 0).map(intervalText).join('，')
  return monotonic(grow, shrink)
}

/** f 自身的方向变化点：零点、极值点、极点。 */
function baseBreaks(model: FuncModel): number[] {
  const p = normalized(model.key, model.params)
  switch (model.key) {
    case 'linear':
      return p.k === 0 ? [] : [-p.b / p.k]
    case 'quadratic': {
      const out = [-p.b / (2 * p.a)]
      const delta = p.b * p.b - 4 * p.a * p.c
      if (delta > 1e-9) {
        const root = Math.sqrt(delta)
        out.push((-p.b - root) / (2 * p.a), (-p.b + root) / (2 * p.a))
      }
      return out
    }
    case 'exp':
      return p.m < 0 ? [Math.log(-p.m) / Math.log(p.a)] : []
    case 'log':
      return [0, Math.pow(p.a, -p.m)]
    default:
      // 反比例：极点 -a，零点 -a - k/M（M = 0 时没有零点）。
      return p.m === 0 ? [-p.a] : [-p.a, -p.a - p.k / p.m]
  }
}

/** 形态下的方向变化点：f(|x|) 要镜像一份，并在 0 处折一次。 */
function absBreaks(model: FuncModel): number[] {
  const base = baseBreaks(model)
  const raw = new Set<number>()
  if (model.abs === 2) {
    raw.add(0)
    for (const x of base) {
      if (Math.abs(x) > 1e-12) {
        raw.add(Math.abs(x))
        raw.add(-Math.abs(x))
      }
    }
  } else {
    for (const x of base) raw.add(x)
  }
  const out: number[] = []
  for (const x of [...raw].sort((a, b) => a - b)) {
    if (!out.length || Math.abs(x - out[out.length - 1]) > 1e-9) out.push(x)
  }
  return out
}

/** 带形态的导数：|f(x)| 把符号折过来，f(|x|) 按链式法则乘 sign(x)。 */
function slopeAt(model: FuncModel, x: number): number {
  const p = normalized(model.key, model.params)
  if (model.abs === 2) {
    return slopeBase(model.key, p, Math.abs(x)) * (x < 0 ? -1 : 1)
  }
  const base = slopeBase(model.key, p, x)
  return model.abs === 1 ? Math.sign(valueAt(model.key, p, x)) * base : base
}

/** 非周期函数在 |f(x)| / f(|x|) 形态下的单调区间。 */
function piecewiseMono(model: FuncModel): string {
  const breaks = absBreaks(model).filter(Number.isFinite)
  const poles = polesOf(model)
  const bounds = [-Infinity, ...breaks, Infinity]
  const pieces: MonoPiece[] = []
  for (let i = 0; i + 1 < bounds.length; i += 1) {
    const a = bounds[i]
    const b = bounds[i + 1]
    if (b - a < 1e-9) continue
    const mid = a === -Infinity ? b - 1 : b === Infinity ? a + 1 : (a + b) / 2
    const dir = Math.sign(slopeAt(model, mid))
    if (!dir) continue
    pieces.push({
      a,
      b,
      openA: a === -Infinity || poles.some(pole => Math.abs(pole - a) < 1e-9),
      openB: b === Infinity || poles.some(pole => Math.abs(pole - b) < 1e-9),
      dir,
    })
  }
  return piecesText(mergePieces(pieces, poles))
}

/**
 * 单调性用的周期：|f(x)| 在 sin / cos 且 M = 0 时减半；
 * f(|x|) 整体不周期，但 x ≥ 0 那半边仍是 f 的周期。
 */
function absPeriodOf(model: FuncModel): number | null {
  if (!isTrigKey(model.key)) return null
  const p = normalized(model.key, model.params)
  if (!(p.w > 0)) return null
  if (model.key === 'tan') return Math.PI / p.w
  if (model.abs === 1 && p.m === 0) return Math.PI / p.w
  return (2 * Math.PI) / p.w
}

function mod(value: number, base: number): number {
  const rest = value % base
  return rest < 0 ? rest + base : rest
}

/** 一个周期内的方向变化点（x 坐标，落在 [0, period)）。 */
function trigMarks(model: FuncModel, period: number): number[] {
  const p = normalized(model.key, model.params)
  const base = model.key === 'tan' ? Math.PI : 2 * Math.PI
  const us: number[] = []
  if (model.key === 'tan') {
    us.push(Math.atan(-p.m / p.A), Math.PI / 2)
  } else {
    const target = -p.m / p.A
    if (model.key === 'cos') {
      // cos 的极值点在 kπ，零点在 ±arccos(-M/A)。
      for (let k = 0; k < 4; k += 1) us.push(k * Math.PI)
      if (Math.abs(target) <= 1) {
        const angle = Math.acos(target)
        us.push(angle, 2 * Math.PI - angle)
      }
    } else {
      // sin 的极值点在 π/2 + kπ，零点在 asin(-M/A) 与 π - asin(-M/A)。
      for (let k = 0; k < 4; k += 1) us.push(Math.PI / 2 + k * Math.PI)
      if (Math.abs(target) <= 1) {
        const angle = Math.asin(target)
        us.push(angle, Math.PI - angle)
      }
    }
  }
  const xs = us.map(u => mod(mod(u - p.p, base) / p.w, period)).sort((a, b) => a - b)
  const out: number[] = []
  for (const x of xs) {
    if (!out.length || Math.abs(x - out[out.length - 1]) > 1e-9) out.push(x)
  }
  return out
}

function trigPolesInPeriod(model: FuncModel, period: number): number[] {
  const p = normalized(model.key, model.params)
  if (model.key !== 'tan' || !(p.w > 0)) return []
  return [mod(mod(Math.PI / 2 - p.p, Math.PI) / p.w, period)]
}

function trigPieces(model: FuncModel, period: number): MonoPiece[] {
  const poles = trigPolesInPeriod(model, period)
  const bounds: number[] = []
  for (const x of [0, ...trigMarks(model, period), period]) {
    if (!bounds.length || Math.abs(x - bounds[bounds.length - 1]) > 1e-9) bounds.push(x)
  }
  const pieces: MonoPiece[] = []
  for (let i = 0; i + 1 < bounds.length; i += 1) {
    const a = bounds[i]
    const b = bounds[i + 1]
    if (b - a < 1e-9) continue
    const dir = Math.sign(slopeAt(model, (a + b) / 2))
    if (!dir) continue
    pieces.push({
      a,
      b,
      openA: poles.some(pole => Math.abs(pole - a) < 1e-9),
      openB: poles.some(pole => Math.abs(pole - b) < 1e-9),
      dir,
    })
  }
  return mergePieces(pieces, poles)
}

/** |f(x)| 在整个实轴上的单调区间，写成「区间 + 周期 k」。 */
function trigMonoWhole(model: FuncModel): string {
  const period = absPeriodOf(model)
  if (!period) return ''
  const pieces = trigPieces(model, period)
  const suffix = ` + ${fmt(period)}k`
  const grow = pieces.filter(piece => piece.dir > 0).map(piece => `${intervalText(piece)}${suffix}`).join('，')
  const shrink = pieces.filter(piece => piece.dir < 0).map(piece => `${intervalText(piece)}${suffix}`).join('，')
  return monotonic(grow, shrink)
}

/** f(|x|)：只给 x ≥ 0 的区间，x ≤ 0 由偶函数对称得到。 */
function trigMonoHalf(model: FuncModel): string {
  const period = absPeriodOf(model)
  if (!period) return ''
  const pieces = trigPieces(model, period)
  const suffix = ` + ${fmt(period)}k`
  const grow = pieces.filter(piece => piece.dir > 0).map(piece => `${intervalText(piece)}${suffix}`).join('，')
  const shrink = pieces.filter(piece => piece.dir < 0).map(piece => `${intervalText(piece)}${suffix}`).join('，')
  return monotonic(grow ? `x ≥ 0：${grow}` : '', shrink ? `x ≥ 0：${shrink}` : '')
}

export function describeFunction(model: FuncModel): FuncRow[] {
  const p = normalized(model.key, model.params)
  const rows: FuncRow[] = [{ label: '解析式', value: formulaText(model.key, model.params, model.abs) }]

  if (model.abs !== 0) {
    rows.push({ label: '定义域', value: domainText(model) })
    rows.push({ label: '值域', value: rangeOf(model) })
    if (model.abs === 2) rows.push({ label: '奇偶性', value: '偶函数' })
    const mono =
      model.abs === 2 && isTrigKey(model.key)
        ? trigMonoHalf(model)
        : model.abs === 1 && isTrigKey(model.key)
          ? trigMonoWhole(model)
          : piecewiseMono(model)
    if (mono) rows.push({ label: '单调性', value: mono })
    const period = absPeriodOf(model)
    if (period && model.abs === 1) rows.push({ label: '最小正周期', value: `T = ${fmt(period)}` })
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
        value: model.key === 'tan' ? tanDomain(p) : 'R',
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
      rows.push({ label: '值域', value: `(-∞, ${fmt(p.m)}) ∪ (${fmt(p.m)}, +∞)` })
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
  // tan 的断点与形态无关：f(|x|) 只是把两支对称过来。
  if (model.key === 'tan') return tanDomain(p)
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
      case 'sin':
      case 'cos': {
        const low = p.m - Math.abs(p.A)
        const high = p.m + Math.abs(p.A)
        if (low >= -1e-9) return `[${fmt(Math.max(low, 0))}, ${fmt(high)}]`
        if (high <= 1e-9) return `[${fmt(-high)}, ${fmt(-low)}]`
        return `[0, ${fmt(Math.max(-low, high))}]`
      }
      case 'tan':
        // tan 取遍整个实数轴，折成正的之后就是 [0, +∞)。
        return '[0, +∞)'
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
  if (model.key === 'sin' || model.key === 'cos') {
    // t = ω|x| + φ 仍然跑遍整个周期，值域与 f 相同。
    return `[${fmt(p.m - Math.abs(p.A))}, ${fmt(p.m + Math.abs(p.A))}]`
  }
  if (model.key === 'tan') return 'R'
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
