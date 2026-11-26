/**
 * 几何计算器：图形 / 方法 / 字段 / 解算。
 *
 * 只做纯计算，不碰 DOM 与持久化：输入是标签页里的草稿，输出是结果行 + 绘图用尺寸。
 * 结果数值统一保留最多 4 位小数并去掉尾随 0；非法输入返回中文提示，不留旧结果。
 */

import type { GeometryDraft } from '../types'

export interface GeoField {
  key: string
  /** 左侧「已知」列表里的名称。 */
  label: string
  /** 示意图上标注用的符号，也是 `figureNotes` 的键。 */
  symbol: string
  /** 角度量：标注时补「∠」与「°」。 */
  deg?: boolean
}

export interface GeoMethod {
  key: string
  label: string
  fields: GeoField[]
}

export type FigureFamily =
  | 'triangle'
  | 'rightTriangle'
  | 'equilateral'
  | 'rectangle'
  | 'rhombus'
  | 'square'
  | 'trapezoid'
  | 'circle'
  | 'sector'
  | 'polygon'
  | 'cuboid'
  | 'cube'
  | 'pyramid'
  | 'pyramidFrustum'
  | 'cylinder'
  | 'cone'
  | 'coneFrustum'
  | 'sphere'

export type FigureGroup = 'plane' | 'solid'

export interface GeoShape {
  key: string
  label: string
  family: FigureFamily
  /** 下拉里的分组：平面图形 / 立体图形。 */
  group: FigureGroup
  /** 所属的父图形：下拉里缩进到父项下面，表示这是它的特殊情况。 */
  parent?: string
  methods: GeoMethod[]
}

/** 图形下拉的一行：depth = 0 是父项，1 是缩进的特殊情形。 */
export interface ShapeEntry {
  shape: GeoShape
  depth: number
}

export interface ShapeGroup {
  key: FigureGroup
  label: string
  entries: ShapeEntry[]
}

/** 下拉里的分组与缩进层级：子项一律紧跟父项，不受 SHAPES 声明顺序影响。 */
export function shapeGroups(): ShapeGroup[] {
  const groups: ShapeGroup[] = [
    { key: 'plane', label: '平面图形', entries: [] },
    { key: 'solid', label: '立体图形', entries: [] },
  ]
  const placed = new Set<string>()
  const push = (shape: GeoShape, depth: number): void => {
    ;(shape.group === 'solid' ? groups[1] : groups[0]).entries.push({ shape, depth })
    placed.add(shape.key)
  }
  for (const shape of SHAPES) {
    if (shape.parent) continue
    push(shape, 0)
    for (const child of SHAPES) {
      if (child.parent === shape.key && !placed.has(child.key)) push(child, 1)
    }
  }
  for (const shape of SHAPES) {
    if (!placed.has(shape.key)) push(shape, 0)
  }
  return groups
}

export interface GeoRow {
  label: string
  value: string
}

export interface GeoSolution {
  ok: boolean
  /** ok 为 false 时的中文原因。 */
  error: string
  rows: GeoRow[]
  /** 额外提示，例如「*直角三角形」。 */
  note: string
  /** 示意图的输入尺寸：三角形的三条边、圆半径、棱柱长宽高…… */
  metrics: Record<string, number>
}

const PI = Math.PI

/** 最多 4 位小数，去掉尾随 0；非有限值显示「—」。 */
export function fmt(value: number, digits = 4): string {
  if (!Number.isFinite(value)) return '—'
  const fixed = Number(value.toFixed(digits))
  if (Object.is(fixed, -0)) return '0'
  return String(fixed)
}

function field(key: string, label: string, symbol: string, deg = false): GeoField {
  return { key, label, symbol, deg }
}

/** 每个方法只登记要用户填的已知量；不给默认值，图与结果都由输入决定。 */
export const SHAPES: GeoShape[] = [
  {
    key: 'triangle',
    label: '三角形',
    family: 'triangle',
    group: 'plane',
    methods: [
      {
        key: 'sss',
        label: '边-边-边',
        fields: [field('a', '边 a', 'a'), field('b', '边 b', 'b'), field('c', '边 c', 'c')],
      },
      {
        key: 'sas',
        label: '边-角-边',
        fields: [field('a', '边 a', 'a'), field('b', '角 B（°）', 'B', true), field('c', '边 c', 'c')],
      },
      {
        key: 'asa',
        label: '角-边-角',
        fields: [field('a', '角 A（°）', 'A', true), field('b', '边 b', 'b'), field('c', '角 C（°）', 'C', true)],
      },
    ],
  },
  {
    key: 'right',
    label: '直角三角形',
    family: 'rightTriangle',
    group: 'plane',
    parent: 'triangle',
    methods: [
      {
        key: 'legs',
        label: '直角边-直角边',
        fields: [field('a', '直角边 a', 'a'), field('b', '直角边 b', 'b')],
      },
      {
        key: 'legHyp',
        label: '直角边-斜边',
        fields: [field('a', '直角边 a', 'a'), field('b', '斜边 c', 'c')],
      },
    ],
  },
  {
    key: 'equilateral',
    label: '等边三角形',
    family: 'equilateral',
    group: 'plane',
    parent: 'triangle',
    methods: [
      {
        key: 'side',
        label: '边',
        fields: [field('a', '边 a', 'a')],
      },
      {
        key: 'inradius',
        label: '内切圆半径',
        fields: [field('a', '内切圆半径 r', 'r')],
      },
      {
        key: 'circumradius',
        label: '外接圆半径',
        fields: [field('a', '外接圆半径 R', 'R')],
      },
    ],
  },
  {
    key: 'rectangle',
    label: '矩形',
    family: 'rectangle',
    group: 'plane',
    methods: [
      {
        key: 'ab',
        label: '边-边',
        fields: [field('a', '边 a', 'a'), field('b', '边 b', 'b')],
      },
      {
        key: 'adiag',
        label: '边-对角线',
        fields: [field('a', '边 a', 'a'), field('b', '对角线 d', 'd')],
      },
    ],
  },
  {
    key: 'rhombus',
    label: '菱形',
    family: 'rhombus',
    group: 'plane',
    methods: [
      {
        key: 'ah',
        label: '边-高',
        fields: [field('a', '边 a', 'a'), field('b', '高 h', 'h')],
      },
      {
        key: 'mn',
        label: '对角线-对角线',
        fields: [field('a', '对角线 m', 'm'), field('b', '对角线 n', 'n')],
      },
    ],
  },
  {
    key: 'square',
    label: '正方形',
    family: 'square',
    group: 'plane',
    parent: 'rectangle',
    methods: [
      {
        key: 'side',
        label: '边',
        fields: [field('a', '边 a', 'a')],
      },
      {
        key: 'diag',
        label: '对角线',
        fields: [field('a', '对角线 d', 'd')],
      },
      {
        key: 'inradius',
        label: '内切圆半径',
        fields: [field('a', '内切圆半径 r', 'r')],
      },
      {
        key: 'circumradius',
        label: '外接圆半径',
        fields: [field('a', '外接圆半径 R', 'R')],
      },
    ],
  },
  {
    key: 'trapezoid',
    label: '梯形',
    family: 'trapezoid',
    group: 'plane',
    methods: [
      {
        key: 'abh',
        label: '上底-下底-高',
        fields: [field('a', '上底 a', 'a'), field('b', '下底 b', 'b'), field('c', '高 h', 'h')],
      },
    ],
  },
  {
    key: 'circle',
    label: '圆',
    family: 'circle',
    group: 'plane',
    methods: [
      {
        key: 'r',
        label: '半径',
        fields: [field('a', '半径 r', 'r')],
      },
      {
        key: 'd',
        label: '直径',
        fields: [field('a', '直径 d', 'd')],
      },
    ],
  },
  {
    key: 'sector',
    label: '扇形',
    family: 'sector',
    group: 'plane',
    methods: [
      {
        key: 'rt',
        label: '半径-圆心角',
        fields: [field('a', '半径 r', 'r'), field('b', '圆心角 θ（°）', 'θ', true)],
      },
    ],
  },
  {
    key: 'polygon',
    label: '正多边形',
    family: 'polygon',
    group: 'plane',
    methods: [
      {
        key: 'na',
        label: '边数-边长',
        fields: [field('a', '边数 n', 'n'), field('b', '边长 a', 'a')],
      },
    ],
  },
  {
    key: 'cuboid',
    label: '长方体',
    family: 'cuboid',
    group: 'solid',
    methods: [
      {
        key: 'abh',
        label: '长-宽-高',
        fields: [field('a', '长 a', 'a'), field('b', '宽 b', 'b'), field('c', '高 h', 'h')],
      },
    ],
  },
  {
    key: 'cube',
    label: '立方体',
    family: 'cube',
    group: 'solid',
    parent: 'cuboid',
    methods: [
      {
        key: 'a',
        label: '棱长',
        fields: [field('a', '棱长 a', 'a')],
      },
    ],
  },
  {
    key: 'pyramid',
    label: '棱锥',
    family: 'pyramid',
    group: 'solid',
    methods: [
      {
        key: 'abh',
        label: '底边-底边-高',
        fields: [field('a', '底边 a', 'a'), field('b', '底边 b', 'b'), field('c', '高 h', 'h')],
      },
    ],
  },
  {
    key: 'pyramidFrustum',
    label: '棱台',
    family: 'pyramidFrustum',
    group: 'solid',
    methods: [
      {
        key: 'abhab',
        label: '下底-下底-高-上底-上底',
        fields: [
          field('a', '下底 a', 'a'),
          field('b', '下底 b', 'b'),
          field('c', '高 h', 'h'),
          field('d', "上底 a'", 'a′'),
          field('e', "上底 b'", 'b′'),
        ],
      },
    ],
  },
  {
    key: 'cylinder',
    label: '圆柱',
    family: 'cylinder',
    group: 'solid',
    methods: [
      {
        key: 'rh',
        label: '半径-高',
        fields: [field('a', '半径 r', 'r'), field('b', '高 h', 'h')],
      },
      {
        key: 'dh',
        label: '直径-高',
        fields: [field('a', '直径 d', 'd'), field('b', '高 h', 'h')],
      },
    ],
  },
  {
    key: 'cone',
    label: '圆锥',
    family: 'cone',
    group: 'solid',
    methods: [
      {
        key: 'rh',
        label: '半径-高',
        fields: [field('a', '半径 r', 'r'), field('b', '高 h', 'h')],
      },
      {
        key: 'dh',
        label: '直径-高',
        fields: [field('a', '直径 d', 'd'), field('b', '高 h', 'h')],
      },
      {
        key: 'rl',
        label: '半径-母线',
        fields: [field('a', '半径 r', 'r'), field('b', '母线 l', 'l')],
      },
      {
        key: 'dl',
        label: '直径-母线',
        fields: [field('a', '直径 d', 'd'), field('b', '母线 l', 'l')],
      },
      {
        key: 'hl',
        label: '高-母线',
        fields: [field('a', '高 h', 'h'), field('b', '母线 l', 'l')],
      },
    ],
  },
  {
    key: 'coneFrustum',
    label: '圆台',
    family: 'coneFrustum',
    group: 'solid',
    methods: [
      {
        key: 'rhr',
        label: '半径-高-半径',
        fields: [
          field('a', '下底半径 r', 'r'),
          field('b', '高 h', 'h'),
          field('c', "上底半径 r'", 'r′'),
        ],
      },
      {
        key: 'dhd',
        label: '直径-高-直径',
        fields: [
          field('a', '下底直径 d', 'd'),
          field('b', '高 h', 'h'),
          field('c', "上底直径 d'", 'd′'),
        ],
      },
    ],
  },
  {
    key: 'sphere',
    label: '球',
    family: 'sphere',
    group: 'solid',
    methods: [
      {
        key: 'r',
        label: '半径',
        fields: [field('a', '半径 r', 'r')],
      },
      {
        key: 'd',
        label: '直径',
        fields: [field('a', '直径 d', 'd')],
      },
    ],
  },
]

export function findShape(key: string): GeoShape {
  return SHAPES.find(shape => shape.key === key) ?? SHAPES[0]
}

export function findMethod(shape: GeoShape, key: string): GeoMethod {
  return shape.methods.find(method => method.key === key) ?? shape.methods[0]
}

/** 新建几何页时的草稿：只定图形与方法，输入框全部留空由用户填写。 */
export function defaultGeometryDraft(): GeometryDraft {
  const shape = SHAPES[0]
  return { shape: shape.key, method: shape.methods[0].key, inputs: {} }
}

/** 当前方法的已知量是否都填了；没填全时只提示，不按出错处理。 */
export function inputsFilled(draft: GeometryDraft): boolean {
  const method = findMethod(findShape(draft.shape), draft.method)
  return method.fields.every(item => (draft.inputs?.[item.key] ?? '').trim() !== '')
}

/**
 * 示意图的标注：键是图上的符号，值是「符号 = 输入值」。
 * 只列当前方法的已知量，图上不再出现用户没填的尺寸；输入为空时只留符号。
 */
export function figureNotes(draft: GeometryDraft): Record<string, string> {
  const method = findMethod(findShape(draft.shape), draft.method)
  const notes: Record<string, string> = {}
  for (const item of method.fields) {
    const raw = (draft.inputs?.[item.key] ?? '').trim()
    if (!raw) {
      notes[item.symbol] = item.symbol
    } else if (item.deg) {
      notes[item.symbol] = `∠${item.symbol} = ${raw}°`
    } else {
      notes[item.symbol] = `${item.symbol} = ${raw}`
    }
  }
  return notes
}

// ---------------------------------------------------------------- 解算

interface Solution {
  rows: GeoRow[]
  note: string
  metrics: Record<string, number>
}

function value(map: Record<string, string>, key: string): number {
  const raw = (map[key] ?? '').trim()
  if (!raw) return NaN
  return Number(raw)
}

function bad(error: string): GeoSolution {
  return { ok: false, error, rows: [], note: '', metrics: {} }
}

function out(label: string, text: string): GeoRow {
  return { label, value: text }
}

function positive(...values: number[]): boolean {
  return values.every(item => Number.isFinite(item) && item > 0)
}

function solveTriangle(method: string, v: Record<string, string>): GeoSolution | Solution | string {
  if (method === 'sss') {
    const a = value(v, 'a')
    const b = value(v, 'b')
    const c = value(v, 'c')
    if (!positive(a, b, c)) return '三条边都必须大于 0'
    if (a + b <= c || a + c <= b || b + c <= a) return '任意两边之和必须大于第三边'
    const area = (() => {
      const p = (a + b + c) / 2
      return Math.sqrt(p * (p - a) * (p - b) * (p - c))
    })()
    const height = (2 * area) / c
    // 直角可能在任意一条边上，三个组合都验一遍，不能只验 c 是斜边。
    const right =
      Math.abs(a * a + b * b - c * c) < 1e-9 ||
      Math.abs(a * a + c * c - b * b) < 1e-9 ||
      Math.abs(b * b + c * c - a * a) < 1e-9
    const note = right
      ? '*直角三角形'
      : Math.abs(a - b) < 1e-9 && Math.abs(a - c) < 1e-9
        ? '*等边三角形'
        : Math.abs(a - b) < 1e-9 || Math.abs(b - c) < 1e-9 || Math.abs(a - c) < 1e-9
          ? '*等腰三角形'
          : ''
    return {
      rows: [
        out('面积', fmt(area)),
        out('周长', fmt(a + b + c)),
        out('高（以 c 为底）', fmt(height)),
        out('内切圆半径', fmt((2 * area) / (a + b + c))),
        out('外接圆半径', fmt((a * b * c) / (4 * area))),
      ],
      note,
      metrics: { a, b, c },
    }
  }
  if (method === 'sas') {
    const a = value(v, 'a')
    const angle = value(v, 'b')
    const c = value(v, 'c')
    if (!positive(a, c)) return '两条边都必须大于 0'
    if (!(angle > 0 && angle < 180)) return '夹角必须在 0° 与 180° 之间'
    const rad = (angle * PI) / 180
    const b = Math.sqrt(a * a + c * c - 2 * a * c * Math.cos(rad))
    const area = 0.5 * a * c * Math.sin(rad)
    return {
      rows: [
        out('面积', fmt(area)),
        out('周长', fmt(a + b + c)),
        out('第三边 b', fmt(b)),
        out('高（以 c 为底）', fmt((2 * area) / c)),
      ],
      note: Math.abs(angle - 90) < 1e-9 ? '*直角三角形' : '',
      metrics: { a, b, c },
    }
  }
  const angleA = value(v, 'a')
  const b = value(v, 'b')
  const angleC = value(v, 'c')
  if (!(angleA > 0 && angleA < 180) || !(angleC > 0 && angleC < 180)) return '两个角都必须在 0° 与 180° 之间'
  if (angleA + angleC >= 180) return '两个角之和必须小于 180°'
  if (!positive(b)) return '夹边 b 必须大于 0'
  const angleB = 180 - angleA - angleC
  const radA = (angleA * PI) / 180
  const radB = (angleB * PI) / 180
  const radC = (angleC * PI) / 180
  const a = (b * Math.sin(radA)) / Math.sin(radB)
  const c = (b * Math.sin(radC)) / Math.sin(radB)
  const area = 0.5 * a * b * Math.sin(radC)
  return {
    rows: [
      out('面积', fmt(area)),
      out('周长', fmt(a + b + c)),
      out('角 B', fmt(angleB) + '°'),
      out('边 a', fmt(a)),
      out('边 c', fmt(c)),
    ],
    note: Math.abs(angleB - 90) < 1e-9 ? '*直角三角形' : '',
    metrics: { a, b, c },
  }
}

function solveRight(method: string, v: Record<string, string>): GeoSolution | Solution | string {
  const a = value(v, 'a')
  const b = value(v, 'b')
  if (!positive(a, b)) return '直角边必须大于 0'
  let leg = a
  let hyp: number
  if (method === 'legs') {
    leg = b
    hyp = Math.sqrt(a * a + b * b)
  } else {
    if (b <= a) return '斜边必须大于直角边'
    hyp = b
    leg = Math.sqrt(b * b - a * a)
  }
  const area = 0.5 * a * leg
  return {
    rows: [
      out('面积', fmt(area)),
      out('周长', fmt(a + leg + hyp)),
      out(method === 'legs' ? '斜边 c' : '直角边 b', fmt(method === 'legs' ? hyp : leg)),
      out('斜边上的高', fmt((a * leg) / hyp)),
      out('较小锐角', fmt((Math.atan2(Math.min(a, leg), Math.max(a, leg)) * 180) / PI) + '°'),
      out('较大锐角', fmt(90 - (Math.atan2(Math.min(a, leg), Math.max(a, leg)) * 180) / PI) + '°'),
    ],
    note: Math.abs(a - leg) < 1e-9 ? '*等腰直角三角形' : '',
    metrics: { a, b: leg, c: hyp },
  }
}

function solveEquilateral(method: string, v: Record<string, string>): GeoSolution | Solution | string {
  const input = value(v, 'a')
  if (!positive(input)) return '输入值必须大于 0'
  let a = input
  if (method === 'inradius') a = 2 * Math.sqrt(3) * input
  if (method === 'circumradius') a = Math.sqrt(3) * input
  const area = (Math.sqrt(3) / 4) * a * a
  return {
    rows: [
      out('面积', fmt(area)),
      out('周长', fmt(3 * a)),
      out('边 a', fmt(a)),
      out('高', fmt((Math.sqrt(3) / 2) * a)),
      out('内切圆半径', fmt((Math.sqrt(3) / 6) * a)),
      out('外接圆半径', fmt((Math.sqrt(3) / 3) * a)),
    ],
    note: '',
    metrics: { a },
  }
}

function solveRectangle(method: string, v: Record<string, string>): GeoSolution | Solution | string {
  const a = value(v, 'a')
  const b = value(v, 'b')
  if (!positive(a, b)) return '边长必须大于 0'
  const side = method === 'ab' ? b : Math.sqrt(b * b - a * a)
  if (!(side > 0)) return '对角线必须大于边长'
  const diagonal = Math.sqrt(a * a + side * side)
  return {
    rows: [
      out('面积', fmt(a * side)),
      out('周长', fmt(2 * (a + side))),
      out('对角线', fmt(diagonal)),
      out('外接圆半径', fmt(diagonal / 2)),
    ],
    note: Math.abs(a - side) < 1e-9 ? '*正方形' : '',
    metrics: { a, b: side },
  }
}

function solveRhombus(method: string, v: Record<string, string>): GeoSolution | Solution | string {
  const a = value(v, 'a')
  const b = value(v, 'b')
  if (!positive(a, b)) return '输入值必须大于 0'
  if (method === 'ah') {
    if (b > a) return '高不能大于边长'
    // 面积 = a·h = m·n/2，且 m² + n² = 4a²，两式联立得对角线。
    const wide = Math.sqrt(a * a + a * b)
    const narrow = Math.sqrt(a * a - a * b)
    return {
      rows: [
        out('面积', fmt(a * b)),
        out('周长', fmt(4 * a)),
        out('对角线 m', fmt(wide + narrow)),
        out('对角线 n', fmt(wide - narrow)),
        out('内切圆半径', fmt(b / 2)),
      ],
      note: Math.abs(a - b) < 1e-9 ? '*正方形' : '',
      metrics: { a, m: wide + narrow, n: wide - narrow },
    }
  }
  const side = Math.sqrt(a * a + b * b) / 2
  return {
    rows: [
      out('面积', fmt((a * b) / 2)),
      out('周长', fmt(4 * side)),
      out('边长 a', fmt(side)),
      out('内切圆半径', fmt((a * b) / (2 * Math.sqrt(a * a + b * b)))),
    ],
    note: Math.abs(a - b) < 1e-9 ? '*正方形' : '',
    metrics: { a: side, m: a, n: b },
  }
}

function solveSquare(method: string, v: Record<string, string>): GeoSolution | Solution | string {
  const input = value(v, 'a')
  if (!positive(input)) return '输入值必须大于 0'
  let a = input
  if (method === 'diag') a = input / Math.SQRT2
  if (method === 'inradius') a = 2 * input
  if (method === 'circumradius') a = Math.SQRT2 * input
  return {
    rows: [
      out('面积', fmt(a * a)),
      out('周长', fmt(4 * a)),
      out('边 a', fmt(a)),
      out('对角线', fmt(Math.SQRT2 * a)),
      out('内切圆半径', fmt(a / 2)),
      out('外接圆半径', fmt((Math.SQRT2 * a) / 2)),
    ],
    note: '',
    metrics: { a },
  }
}

function solveTrapezoid(v: Record<string, string>): GeoSolution | Solution | string {
  const a = value(v, 'a')
  const b = value(v, 'b')
  const h = value(v, 'c')
  if (!positive(a, b, h)) return '上底、下底与高都必须大于 0'
  return {
    rows: [
      out('面积', fmt(((a + b) * h) / 2)),
      out('中位线', fmt((a + b) / 2)),
      out('高 h', fmt(h)),
    ],
    note: '',
    metrics: { a, b, h },
  }
}

function solveCircle(method: string, v: Record<string, string>): GeoSolution | Solution | string {
  const input = value(v, 'a')
  if (!positive(input)) return '输入值必须大于 0'
  const r = method === 'r' ? input : input / 2
  return {
    rows: [
      out('面积', fmt(PI * r * r)),
      out('周长', fmt(2 * PI * r)),
      out('半径 r', fmt(r)),
      out('直径 d', fmt(2 * r)),
    ],
    note: '',
    metrics: { r },
  }
}

function solveSector(v: Record<string, string>): GeoSolution | Solution | string {
  const r = value(v, 'a')
  const theta = value(v, 'b')
  if (!positive(r)) return '半径必须大于 0'
  if (!(theta > 0 && theta <= 360)) return '圆心角必须在 0° 与 360° 之间'
  const arc = (PI * theta * r) / 180
  return {
    rows: [
      out('面积', fmt((PI * theta * r * r) / 360)),
      out('弧长', fmt(arc)),
      out('周长', fmt(arc + 2 * r)),
      out('弦长', fmt(2 * r * Math.sin((theta * PI) / 360))),
    ],
    note: Math.abs(theta - 360) < 1e-9 ? '*整圆' : Math.abs(theta - 180) < 1e-9 ? '*半圆' : '',
    metrics: { r, theta },
  }
}

function solvePolygon(v: Record<string, string>): GeoSolution | Solution | string {
  const n = value(v, 'a')
  const a = value(v, 'b')
  if (!Number.isFinite(n) || n < 3 || Math.abs(n - Math.round(n)) > 1e-9) return '边数必须是不小于 3 的整数'
  if (!positive(a)) return '边长必须大于 0'
  const apothem = a / (2 * Math.tan(PI / n))
  return {
    rows: [
      out('内角和', fmt(180 * (n - 2)) + '°'),
      out('每个内角', fmt((180 * (n - 2)) / n) + '°'),
      out('中心角', fmt(360 / n) + '°'),
      out('周长', fmt(n * a)),
      out('面积', fmt((n * a * a) / (4 * Math.tan(PI / n)))),
      out('边心距', fmt(apothem)),
      out('外接圆半径', fmt(Math.sqrt(apothem * apothem + (a * a) / 4))),
    ],
    note: '',
    metrics: { n: Math.round(n), a },
  }
}

function solveCuboid(v: Record<string, string>): GeoSolution | Solution | string {
  const a = value(v, 'a')
  const b = value(v, 'b')
  const h = value(v, 'c')
  if (!positive(a, b, h)) return '长、宽、高都必须大于 0'
  return {
    rows: [
      out('体积', fmt(a * b * h)),
      out('底面积', fmt(a * b)),
      out('侧面积', fmt(2 * (a + b) * h)),
      out('表面积', fmt(2 * (a * b + a * h + b * h))),
      out('体对角线', fmt(Math.sqrt(a * a + b * b + h * h))),
    ],
    note: Math.abs(a - b) < 1e-9 && Math.abs(b - h) < 1e-9 ? '*立方体' : '',
    metrics: { a, b, h },
  }
}

function solveCube(v: Record<string, string>): GeoSolution | Solution | string {
  const a = value(v, 'a')
  if (!positive(a)) return '棱长必须大于 0'
  return {
    rows: [
      out('体积', fmt(a * a * a)),
      out('底面积', fmt(a * a)),
      out('侧面积', fmt(4 * a * a)),
      out('表面积', fmt(6 * a * a)),
      out('体对角线', fmt(Math.sqrt(3) * a)),
      out('内切球半径', fmt(a / 2)),
    ],
    note: '',
    metrics: { a },
  }
}

function solvePyramid(v: Record<string, string>): GeoSolution | Solution | string {
  const a = value(v, 'a')
  const b = value(v, 'b')
  const h = value(v, 'c')
  if (!positive(a, b, h)) return '底边与高都必须大于 0'
  // 底面 a×b 的正棱锥：两组侧面各自以 a / b 为底，斜高由高与另一半底边算出。
  const slantA = Math.sqrt(h * h + (b / 2) * (b / 2))
  const slantB = Math.sqrt(h * h + (a / 2) * (a / 2))
  const lateral = a * slantA + b * slantB
  return {
    rows: [
      out('体积', fmt((a * b * h) / 3)),
      out('底面积', fmt(a * b)),
      out('侧面积', fmt(lateral)),
      out('表面积', fmt(a * b + lateral)),
      out('斜高（a 边）', fmt(slantA)),
      out('斜高（b 边）', fmt(slantB)),
    ],
    note: '',
    metrics: { a, b, h },
  }
}

function solvePyramidFrustum(v: Record<string, string>): GeoSolution | Solution | string {
  const a = value(v, 'a')
  const b = value(v, 'b')
  const h = value(v, 'c')
  const a2 = value(v, 'd')
  const b2 = value(v, 'e')
  if (!positive(a, b, h, a2, b2)) return '五个输入都必须大于 0'
  const areaTop = a2 * b2
  const areaBottom = a * b
  // 正棱台：侧面是等腰梯形，斜高由高与上下底在垂直方向的偏移合成。
  const slantA = Math.sqrt(h * h + ((b - b2) / 2) * ((b - b2) / 2))
  const slantB = Math.sqrt(h * h + ((a - a2) / 2) * ((a - a2) / 2))
  const lateral = (a + a2) * slantA + (b + b2) * slantB
  return {
    rows: [
      out('体积', fmt((h / 3) * (areaBottom + areaTop + Math.sqrt(areaBottom * areaTop)))),
      out('下底面积', fmt(areaBottom)),
      out('上底面积', fmt(areaTop)),
      out('侧面积', fmt(lateral)),
      out('表面积', fmt(areaBottom + areaTop + lateral)),
      out('斜高（a 边）', fmt(slantA)),
      out('斜高（b 边）', fmt(slantB)),
    ],
    note: '',
    metrics: { a, b, h, a2, b2 },
  }
}

function solveCylinder(method: string, v: Record<string, string>): GeoSolution | Solution | string {
  const a = value(v, 'a')
  const h = value(v, 'b')
  if (!positive(a, h)) return '半径与高都必须大于 0'
  const r = method === 'rh' ? a : a / 2
  const base = PI * r * r
  const side = 2 * PI * r * h
  return {
    rows: [
      out('体积', fmt(base * h)),
      out('底面积', fmt(base)),
      out('侧面积', fmt(side)),
      out('表面积', fmt(2 * base + side)),
      out('半径 r', fmt(r)),
      out('直径 d', fmt(2 * r)),
    ],
    note: '',
    metrics: { r, h },
  }
}

function solveCone(method: string, v: Record<string, string>): GeoSolution | Solution | string {
  const a = value(v, 'a')
  const b = value(v, 'b')
  if (!positive(a, b)) return '输入值必须大于 0'
  let r: number
  let h: number
  let l: number
  if (method === 'rh') {
    r = a
    h = b
    l = Math.sqrt(r * r + h * h)
  } else if (method === 'dh') {
    r = a / 2
    h = b
    l = Math.sqrt(r * r + h * h)
  } else if (method === 'rl') {
    r = a
    l = b
    if (l <= r) return '母线必须大于半径'
    h = Math.sqrt(l * l - r * r)
  } else if (method === 'dl') {
    r = a / 2
    l = b
    if (l <= r) return '母线必须大于底面半径'
    h = Math.sqrt(l * l - r * r)
  } else {
    h = a
    l = b
    if (l <= h) return '母线必须大于高'
    r = Math.sqrt(l * l - h * h)
  }
  const base = PI * r * r
  const side = PI * r * l
  return {
    rows: [
      out('体积', fmt((base * h) / 3)),
      out('底面积', fmt(base)),
      out('侧面积', fmt(side)),
      out('表面积', fmt(base + side)),
      out('半径 r', fmt(r)),
      out('高 h', fmt(h)),
      out('母线 l', fmt(l)),
    ],
    note: '',
    metrics: { r, h, l },
  }
}

function solveConeFrustum(method: string, v: Record<string, string>): GeoSolution | Solution | string {
  const a = value(v, 'a')
  const h = value(v, 'b')
  const c = value(v, 'c')
  if (!positive(a, h, c)) return '两个半径与高都必须大于 0'
  const r = method === 'rhr' ? a : a / 2
  const r2 = method === 'rhr' ? c : c / 2
  const l = Math.sqrt(h * h + (r - r2) * (r - r2))
  return {
    rows: [
      out('体积', fmt(((PI * h) / 3) * (r * r + r * r2 + r2 * r2))),
      out('下底面积', fmt(PI * r * r)),
      out('上底面积', fmt(PI * r2 * r2)),
      out('侧面积', fmt(PI * (r + r2) * l)),
      out('表面积', fmt(PI * (r * r + r2 * r2 + (r + r2) * l))),
      out('母线 l', fmt(l)),
    ],
    note: '',
    metrics: { r, h, r2 },
  }
}

function solveSphere(method: string, v: Record<string, string>): GeoSolution | Solution | string {
  const input = value(v, 'a')
  if (!positive(input)) return '输入值必须大于 0'
  const r = method === 'r' ? input : input / 2
  return {
    rows: [
      out('体积', fmt((4 / 3) * PI * r * r * r)),
      out('表面积', fmt(4 * PI * r * r)),
      out('半径 r', fmt(r)),
      out('直径 d', fmt(2 * r)),
      out('大圆面积', fmt(PI * r * r)),
    ],
    note: '',
    metrics: { r },
  }
}

/** 解一道几何题：非法输入回 ok=false + 中文提示。 */
export function solveGeometry(draft: GeometryDraft): GeoSolution {
  const shape = findShape(draft.shape)
  const method = findMethod(shape, draft.method)
  const v = draft.inputs ?? {}
  let result: GeoSolution | Solution | string
  switch (shape.key) {
    case 'triangle':
      result = solveTriangle(method.key, v)
      break
    case 'right':
      result = solveRight(method.key, v)
      break
    case 'equilateral':
      result = solveEquilateral(method.key, v)
      break
    case 'rectangle':
      result = solveRectangle(method.key, v)
      break
    case 'rhombus':
      result = solveRhombus(method.key, v)
      break
    case 'square':
      result = solveSquare(method.key, v)
      break
    case 'trapezoid':
      result = solveTrapezoid(v)
      break
    case 'circle':
      result = solveCircle(method.key, v)
      break
    case 'sector':
      result = solveSector(v)
      break
    case 'polygon':
      result = solvePolygon(v)
      break
    case 'cuboid':
      result = solveCuboid(v)
      break
    case 'cube':
      result = solveCube(v)
      break
    case 'pyramid':
      result = solvePyramid(v)
      break
    case 'pyramidFrustum':
      result = solvePyramidFrustum(v)
      break
    case 'cylinder':
      result = solveCylinder(method.key, v)
      break
    case 'cone':
      result = solveCone(method.key, v)
      break
    case 'coneFrustum':
      result = solveConeFrustum(method.key, v)
      break
    default:
      result = solveSphere(method.key, v)
      break
  }
  if (typeof result === 'string') return bad(result)
  return { ok: true, error: '', rows: result.rows, note: result.note, metrics: result.metrics }
}
