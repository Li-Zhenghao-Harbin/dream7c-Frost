<script setup lang="ts">
/**
 * 几何示意图：只画当前方法的已知条件，标注里给出具体数值。
 *
 * 图元先在「模型坐标」里拼好（y 轴向下，与 SVG 一致），再整体缩放到画布内，
 * 换方法或换数值时比例跟着变。灰色虚线（被遮挡的棱、辅助线）统一先画，压在实线下面。
 */
import { computed } from 'vue'

import type { FigureFamily } from '../tools/geometry'

const props = defineProps<{
  family: FigureFamily
  /** 方法名：内外接圆、对角线、直径等辅助线靠它区分。 */
  method: string
  metrics: Record<string, number>
  /** 已知量标注：键是图上符号，值是「符号 = 数值」；没有的键不画。 */
  notes: Record<string, string>
  stale?: boolean
}>()

const W = 420
const H = 320
const PAD = 64
const PI = Math.PI

type Point = [number, number]
type Anchor = 'start' | 'middle' | 'end'

interface Poly {
  kind: 'poly'
  pts: Point[]
  close: boolean
  fill: boolean
  dash: boolean
}
interface Ell {
  kind: 'ellipse'
  cx: number
  cy: number
  rx: number
  ry: number
  fill: boolean
  dash: boolean
  /** 只填色不描边：圆柱 / 圆台的上底面。 */
  bare?: boolean
}
type AreaOp =
  | { kind: 'line'; to: Point }
  | { kind: 'arc'; cx: number; cy: number; rx: number; ry: number; half: 'top' | 'bottom' }
interface Area {
  kind: 'area'
  start: Point
  ops: AreaOp[]
}
/** 直角标志：屏幕坐标里固定 10 px，不随图形缩放变大。 */
interface RightAngle {
  kind: 'right'
  at: Point
  p: Point
  q: Point
}
interface Arc {
  kind: 'arc'
  cx: number
  cy: number
  rx: number
  ry: number
  half: 'top' | 'bottom'
  dash: boolean
}
interface Label {
  kind: 'label'
  key: string
  x: number
  y: number
  dx: number
  dy: number
  anchor: Anchor
}
interface Angle {
  kind: 'angle'
  key: string
  at: Point
  p: Point
  q: Point
  /** 标注落在角的外侧：三角形内角太尖，放在里面一定会压到边。 */
  outward?: boolean
}
interface Dot {
  kind: 'dot'
  p: Point
}
type Prim = Poly | Ell | Arc | Area | Label | Angle | RightAngle | Dot

function metric(key: string, fallback: number): number {
  const value = props.metrics[key]
  return Number.isFinite(value) && value > 0 ? value : fallback
}

/** 多边形/折线的固定小数，避免 path 里出现一长串浮点。 */
function round(value: number): number {
  return Math.round(value * 100) / 100
}

function build(): Prim[] {
  const prims: Prim[] = []
  const has = (key: string) => props.notes[key] !== undefined
  const line = (pts: Point[], opts: { close?: boolean; dash?: boolean; fill?: boolean } = {}) =>
    prims.push({
      kind: 'poly',
      pts,
      close: Boolean(opts.close),
      fill: opts.dash ? false : (opts.fill ?? Boolean(opts.close)),
      dash: Boolean(opts.dash),
    })
  const ellipse = (
    cx: number,
    cy: number,
    rx: number,
    ry: number,
    opts: { fill?: boolean; dash?: boolean; bare?: boolean } = {},
  ) =>
    prims.push({
      kind: 'ellipse',
      cx,
      cy,
      rx,
      ry,
      fill: Boolean(opts.fill),
      dash: Boolean(opts.dash),
      bare: Boolean(opts.bare),
    })
  const area = (start: Point, ops: AreaOp[]) => prims.push({ kind: 'area', start, ops })
  const rightAngle = (at: Point, p: Point, q: Point) => prims.push({ kind: 'right', at, p, q })
  const half = (cx: number, cy: number, rx: number, ry: number, side: 'top' | 'bottom', dash = false) =>
    prims.push({ kind: 'arc', cx, cy, rx, ry, half: side, dash })
  const label = (key: string, x: number, y: number, dx = 0, dy = 0, anchor: Anchor = 'middle') =>
    prims.push({ kind: 'label', key, x, y, dx, dy, anchor })
  const angle = (key: string, at: Point, p: Point, q: Point, outward = false) =>
    prims.push({ kind: 'angle', key, at, p, q, outward })
  const dot = (p: Point) => prims.push({ kind: 'dot', p })
  const midpoint = (p: Point, q: Point): Point => [(p[0] + q[0]) / 2, (p[1] + q[1]) / 2]

  switch (props.family) {
    case 'triangle':
    case 'equilateral': {
      const a = metric('a', 4)
      const b = metric('b', a)
      const c = metric('c', a)
      const x = (b * b + c * c - a * a) / (2 * c)
      const height = Math.sqrt(Math.max(1e-6, b * b - x * x))
      const A: Point = [0, height]
      const B: Point = [c, height]
      const C: Point = [x, 0]
      line([A, B, C], { close: true })

      const cx = (A[0] + B[0] + C[0]) / 3
      const cy = (A[1] + B[1] + C[1]) / 3
      const push = (p: Point, q: Point, key: string) => {
        const m = midpoint(p, q)
        // 标注沿「边中点 → 重心」的反方向外推，再按外侧方向的水平分量挑对齐方式，
        // 文字整体落在边外，长一点的「b = 4」也不会压到边线。
        const vx = m[0] - cx
        const vy = m[1] - cy
        const len = Math.hypot(vx, vy) || 1
        const ux = vx / len
        const uy = vy / len
        const anchor: Anchor = ux > 0.45 ? 'start' : ux < -0.45 ? 'end' : 'middle'
        label(key, m[0], m[1], ux * 16, uy * 16 + 4, anchor)
      }
      push(B, C, 'a')
      push(C, A, 'b')
      push(A, B, 'c')
      angle('A', A, B, C, true)
      angle('B', B, C, A, true)
      angle('C', C, A, B, true)

      if (props.family === 'equilateral') {
        if (props.method === 'inradius') {
          const r = (Math.sqrt(3) / 6) * a
          ellipse(cx, cy, r, r, { dash: true })
          label('r', cx + r * 0.62, cy + r * 0.62, 10, -4, 'start')
        } else if (props.method === 'circumradius') {
          const R = (Math.sqrt(3) / 3) * a
          ellipse(cx, cy, R, R, { dash: true })
          label('R', cx + R * 0.66, cy - R * 0.66, 6, -6, 'start')
        }
      }
      break
    }
    case 'rightTriangle': {
      const a = metric('a', 3)
      const b = metric('b', 4)
      const top: Point = [0, 0]
      const corner: Point = [0, a]
      const right: Point = [b, a]
      line([top, corner, right], { close: true })
      rightAngle(corner, top, right)
      label('a', 0, a / 2, -12, 0, 'end')
      label('b', b / 2, a, 0, 18)
      label('c', b / 2, a / 2, 14, -10, 'start')
      break
    }
    case 'rectangle':
    case 'square': {
      const a = metric('a', 4)
      const b = props.family === 'square' ? a : metric('b', 3)
      line([[0, 0], [a, 0], [a, b], [0, b]], { close: true })
      label('a', a / 2, 0, 0, -12)
      // 正方形只有一个已知量，右边再标一次「a = …」就重复了。
      if (props.family !== 'square') label('b', a, b / 2, 12, 0, 'start')
      if (props.method === 'adiag' || props.method === 'diag') {
        line([[0, 0], [a, b]], { dash: true })
        label('d', a / 2, b / 2, 10, -8, 'start')
      } else if (props.method === 'inradius') {
        const r = b / 2
        ellipse(a / 2, b / 2, r, r, { dash: true })
        label('r', a / 2 + r * 0.7, b / 2 + r * 0.7, 8, 0, 'start')
      } else if (props.method === 'circumradius') {
        const R = Math.hypot(a, b) / 2
        ellipse(a / 2, b / 2, R, R, { dash: true })
        label('R', a / 2 + R * 0.7, b / 2 - R * 0.7, 4, -6, 'start')
      }
      break
    }
    case 'rhombus': {
      if (props.method === 'mn') {
        const m = metric('m', 6)
        const n = metric('n', 4)
        line([[0, n / 2], [m / 2, 0], [m, n / 2], [m / 2, n]], { close: true })
        line([[0, n / 2], [m, n / 2]], { dash: true })
        line([[m / 2, 0], [m / 2, n]], { dash: true })
        label('m', m / 2, n / 2, 0, -10)
        label('n', m / 2, n / 2, -12, 0, 'end')
      } else {
        const a = metric('a', 5)
        const m = metric('m', a * 1.6)
        const n = metric('n', a * 1.2)
        const h = Math.min(a, m * n / (2 * a))
        const shift = Math.sqrt(Math.max(0, a * a - h * h))
        line([[0, h], [a, h], [a + shift, 0], [shift, 0]], { close: true })
        line([[shift, 0], [shift, h]], { dash: true })
        label('a', a / 2, h, 0, 18)
        label('h', shift, h / 2, -10, 0, 'end')
      }
      break
    }
    case 'trapezoid': {
      const a = metric('a', 4)
      const b = metric('b', 7)
      const h = metric('h', 3)
      const off = (b - a) / 2
      line([[off, 0], [off + a, 0], [b, h], [0, h]], { close: true })
      line([[off, 0], [off, h]], { dash: true })
      label('a', off + a / 2, 0, 0, -12)
      label('b', b / 2, h, 0, 18)
      label('h', off, h / 2, -10, 0, 'end')
      break
    }
    case 'circle': {
      const r = metric('r', 4)
      ellipse(0, 0, r, r, { fill: true })
      dot([0, 0])
      if (has('d')) {
        line([[-r, 0], [r, 0]], { dash: true })
        label('d', 0, 0, 0, -10)
      } else {
        line([[0, 0], [r, 0]], { dash: true })
        label('r', r / 2, 0, 0, -10)
      }
      break
    }
    case 'sector': {
      const r = metric('r', 4)
      const theta = Math.min(360, Math.max(1, metric('theta', 90)))
      const sweep = (theta * PI) / 180
      const pts: Point[] = [[0, 0]]
      for (let i = 0; i <= 72; i += 1) {
        const t = (sweep * i) / 72
        pts.push([r * Math.cos(t), -r * Math.sin(t)])
      }
      line(pts, { close: true })
      label('r', r / 2, 0, 0, 14)
      angle('θ', [0, 0], [r, 0], [r * Math.cos(sweep), -r * Math.sin(sweep)])
      break
    }
    case 'polygon': {
      const n = Math.max(3, Math.round(metric('n', 6)))
      const a = metric('a', 4)
      const radius = a / (2 * Math.sin(PI / n))
      const pts: Point[] = []
      for (let i = 0; i < n; i += 1) {
        const t = -PI / 2 + (2 * PI * i) / n
        pts.push([radius * Math.cos(t), radius * Math.sin(t)])
      }
      line(pts, { close: true })
      const m = midpoint(pts[0], pts[1])
      const len = Math.hypot(m[0], m[1]) || 1
      // 边数写在图形正中，避开所有边和顶点
      label('n', 0, 0, 0, 4)
      label('a', m[0], m[1], (m[0] / len) * 16, (m[1] / len) * 16)
      break
    }
    case 'cuboid':
    case 'cube': {
      const a = metric('a', 5)
      const cube = props.family === 'cube'
      const h = cube ? a : metric('h', 4)
      const b = cube ? a : metric('b', 3)
      const dx = b * 0.5
      const dy = b * 0.36
      // 纵深朝右上：后上边、后右边与三条纵棱都在轮廓上，画实线；
      // 后下边、后左边和被前面挡住的左下纵棱画虚线。
      const P: Point[] = [[0, 0], [a, 0], [a, h], [0, h]]
      const Q: Point[] = [[dx, -dy], [a + dx, -dy], [a + dx, h - dy], [dx, h - dy]]
      // 前面、顶面、右面都是可见面，一起填色，盒子才不会看成一块立着的板。
      line(P, { close: true })
      line([P[0], Q[0], Q[1], P[1]], { close: true })
      line([P[1], Q[1], Q[2], P[2]], { close: true })
      line([Q[2], Q[3], Q[0]], { dash: true })
      line([P[3], Q[3]], { dash: true })
      label('a', a / 2, h, 0, 18)
      if (!cube) {
        label('b', a + dx / 2, -dy / 2, 12, 0, 'start')
        label('h', 0, h / 2, -10, 0, 'end')
      }
      break
    }
    case 'pyramid':
    case 'pyramidFrustum': {
      const a = metric('a', 4)
      const b = metric('b', 3)
      const h = metric('h', 5)
      const dx = b * 0.5
      const dy = b * 0.36
      // 底面平行四边形：P1 前左、P2 前右、P3 后右、P4 后左，O 是底面中心。
      // 视线从前上方偏右看，可见的是前面、右面（棱台还有上底面）；
      // 落在这两个面外轮廓上的棱是实线，P4 那两条（左上）被挡住，画虚线。
      const P1: Point = [0, 0]
      const P2: Point = [a, 0]
      const P3: Point = [a + dx, -dy]
      const P4: Point = [dx, -dy]
      const O: Point = [a / 2 + dx / 2, -dy / 2]
      if (props.family === 'pyramid') {
        const apex: Point = [O[0], O[1] - h]
        area(P1, [
          { kind: 'line', to: P2 },
          { kind: 'line', to: P3 },
          { kind: 'line', to: apex },
        ])
        line([P1, P2])
        line([P2, P3])
        line([P3, P4], { dash: true })
        line([P4, P1], { dash: true })
        line([apex, P1])
        line([apex, P2])
        line([apex, P3])
        line([apex, P4], { dash: true })
        line([O, apex], { dash: true })
        dot(apex)
        label('h', O[0], O[1] - h / 2, -12, 0, 'end')
      } else {
        const a2 = metric('a2', a * 0.55)
        const b2 = metric('b2', b * 0.55)
        const dx2 = b2 * 0.5
        const dy2 = b2 * 0.36
        // 上底与底面同形同向，中心正对在高 h 处。
        const T1: Point = [O[0] - a2 / 2 - dx2 / 2, O[1] - h + dy2 / 2]
        const T2: Point = [T1[0] + a2, T1[1]]
        const T3: Point = [T2[0] + dx2, T2[1] - dy2]
        const T4: Point = [T1[0] + dx2, T1[1] - dy2]
        // 前面 + 右面 + 上底面，并集正好是轮廓
        area(P1, [
          { kind: 'line', to: P2 },
          { kind: 'line', to: P3 },
          { kind: 'line', to: T3 },
          { kind: 'line', to: T4 },
          { kind: 'line', to: T1 },
        ])
        line([T1, T2, T3, T4], { close: true })
        line([P1, P2])
        line([P2, P3])
        line([P3, P4], { dash: true })
        line([P4, P1], { dash: true })
        line([T1, P1])
        line([T2, P2])
        line([T3, P3])
        line([T4, P4], { dash: true })
        line([[O[0], O[1] - h], O], { dash: true })
        label('a′', (T1[0] + T2[0]) / 2, T1[1], 0, -28)
        label('b′', (T2[0] + T3[0]) / 2, (T2[1] + T3[1]) / 2, 12, 0, 'start')
        label('h', O[0], O[1] - h / 2, -12, 0, 'end')
      }
      label('a', a / 2, 0, 0, 18)
      label('b', (P2[0] + P3[0]) / 2, (P2[1] + P3[1]) / 2, 12, 0, 'start')
      break
    }
    case 'cylinder':
    case 'cone':
    case 'coneFrustum': {
      const r = metric('r', 3)
      const h = metric('h', 6)
      const ry = Math.max(r * 0.28, 0.12)
      const bottom = h
      const apex: Point = [0, 0]

      if (props.family === 'cone') {
        // 侧面：顶点 + 两条母线 + 底面靠前的那条弧
        area(apex, [
          { kind: 'line', to: [-r, bottom] },
          { kind: 'arc', cx: 0, cy: bottom, rx: r, ry, half: 'bottom' },
        ])
        half(0, bottom, r, ry, 'bottom')
        half(0, bottom, r, ry, 'top', true)
        line([apex, [-r, bottom]])
        line([apex, [r, bottom]])
        dot(apex)
        if (has('l')) {
          const m = midpoint(apex, [r, bottom])
          label('l', m[0], m[1], 10, 0, 'start')
        }
      } else {
        const r2 = props.family === 'coneFrustum' ? metric('r2', r * 0.5) : r
        const ry2 = Math.max(r2 * 0.28, 0.12)
        // 侧面 + 上底面：可见面整块浅填充
        area([-r2, 0], [
          { kind: 'line', to: [-r, bottom] },
          { kind: 'arc', cx: 0, cy: bottom, rx: r, ry, half: 'bottom' },
          { kind: 'line', to: [r2, 0] },
        ])
        ellipse(0, 0, r2, ry2, { fill: true, bare: true })
        half(0, 0, r2, ry2, 'bottom')
        half(0, 0, r2, ry2, 'top')
        half(0, bottom, r, ry, 'bottom')
        half(0, bottom, r, ry, 'top', true)
        line([[-r2, 0], [-r, bottom]])
        line([[r2, 0], [r, bottom]])
        if (props.family === 'coneFrustum') {
          if (has('r′')) {
            line([[0, 0], [r2, 0]], { dash: true })
            label('r′', r2 / 2, 0, 0, -10)
          } else if (has('d′')) {
            line([[-r2, 0], [r2, 0]], { dash: true })
            label('d′', 0, 0, 0, -10)
          }
        }
      }

      // 高：中心竖线
      line([[0, 0], [0, bottom]], { dash: true })
      label('h', 0, bottom / 2, 12, 0, 'start')

      // 底面半径或直径
      if (has('d')) {
        line([[-r, bottom], [r, bottom]], { dash: true })
        label('d', 0, bottom, 0, ry + 16)
      } else if (has('r')) {
        line([[0, bottom], [r, bottom]], { dash: true })
        label('r', r / 2, bottom, 0, ry + 16)
      }
      dot([0, bottom])
      break
    }
    default: {
      const r = metric('r', 3)
      // 球的轮廓整条可见；赤道前半实线、后半被球体挡住用虚线。
      ellipse(0, 0, r, r, { fill: true })
      half(0, 0, r, r * 0.32, 'top', true)
      half(0, 0, r, r * 0.32, 'bottom')
      dot([0, 0])
      if (has('d')) {
        line([[-r, 0], [r, 0]], { dash: true })
        label('d', 0, 0, 0, -10)
      } else {
        line([[0, 0], [r * 0.72, -r * 0.72]], { dash: true })
        label('r', r * 0.36, -r * 0.36, 8, -6, 'start')
      }
      break
    }
  }
  return prims
}

interface ShapeItem {
  d: string
  fill: boolean
}

const scene = computed(() => {
  const prims = build()
  const xs: number[] = []
  const ys: number[] = []
  for (const prim of prims) {
    if (prim.kind === 'poly') {
      for (const [x, y] of prim.pts) {
        xs.push(x)
        ys.push(y)
      }
    } else if (prim.kind === 'ellipse') {
      xs.push(prim.cx - prim.rx, prim.cx + prim.rx)
      ys.push(prim.cy - prim.ry, prim.cy + prim.ry)
    } else if (prim.kind === 'arc') {
      xs.push(prim.cx - prim.rx, prim.cx + prim.rx)
      ys.push(prim.cy, prim.cy + (prim.half === 'bottom' ? prim.ry : -prim.ry))
    } else if (prim.kind === 'area') {
      xs.push(prim.start[0])
      ys.push(prim.start[1])
      for (const op of prim.ops) {
        if (op.kind === 'line') {
          xs.push(op.to[0])
          ys.push(op.to[1])
        } else {
          xs.push(op.cx - op.rx, op.cx + op.rx)
          ys.push(op.cy, op.cy + (op.half === 'bottom' ? op.ry : -op.ry))
        }
      }
    }
  }
  if (!xs.length) return { fills: [] as ShapeItem[], dash: [] as ShapeItem[], solid: [] as ShapeItem[], arcs: [] as string[], labels: [], dots: [] }

  const minX = Math.min(...xs)
  const maxX = Math.max(...xs)
  const minY = Math.min(...ys)
  const maxY = Math.max(...ys)
  const width = Math.max(0.5, maxX - minX)
  const height = Math.max(0.5, maxY - minY)
  const scale = Math.min((W - 2 * PAD) / width, (H - 2 * PAD) / height)
  const ox = (W - width * scale) / 2 - minX * scale
  const oy = (H - height * scale) / 2 - minY * scale

  const X = (x: number) => round(x * scale + ox)
  const Y = (y: number) => round(y * scale + oy)

  const fills: ShapeItem[] = []
  const dash: ShapeItem[] = []
  const solid: ShapeItem[] = []
  const arcs: string[] = []
  const labels: { x: number; y: number; text: string; anchor: Anchor }[] = []
  const dots: Point[] = []

  for (const prim of prims) {
    if (prim.kind === 'dot') {
      dots.push([X(prim.p[0]), Y(prim.p[1])])
      continue
    }
    if (prim.kind === 'poly') {
      const d = prim.pts.map(([x, y], i) => `${i === 0 ? 'M' : 'L'}${X(x)} ${Y(y)}`).join(' ')
      const item = { d: prim.close ? `${d} Z` : d, fill: prim.close && prim.fill }
      ;(prim.dash ? dash : solid).push(item)
    } else if (prim.kind === 'ellipse') {
      const cx = X(prim.cx)
      const cy = Y(prim.cy)
      const rx = round(prim.rx * scale)
      const ry = round(prim.ry * scale)
      const d = `M${cx - rx} ${cy} a${rx} ${ry} 0 1 0 ${rx * 2} 0 a${rx} ${ry} 0 1 0 ${-rx * 2} 0 Z`
      if (prim.bare) fills.push({ d, fill: true })
      else (prim.dash ? dash : solid).push({ d, fill: prim.fill && !prim.dash })
    } else if (prim.kind === 'area') {
      const head = `M${X(prim.start[0])} ${Y(prim.start[1])}`
      const parts = prim.ops.map(op => {
        if (op.kind === 'line') return `L${X(op.to[0])} ${Y(op.to[1])}`
        const rx = round(op.rx * scale)
        const ry = round(op.ry * scale)
        const sweep = op.half === 'bottom' ? 0 : 1
        return `A${rx} ${ry} 0 0 ${sweep} ${X(op.cx + op.rx)} ${Y(op.cy)}`
      })
      fills.push({ d: `${head} ${parts.join(' ')} Z`, fill: true })
    } else if (prim.kind === 'right') {
      const sx = X(prim.at[0])
      const sy = Y(prim.at[1])
      const unit = (p: Point): Point => {
        const dx = X(p[0]) - sx
        const dy = Y(p[1]) - sy
        const len = Math.hypot(dx, dy) || 1
        return [dx / len, dy / len]
      }
      const u1 = unit(prim.p)
      const u2 = unit(prim.q)
      const s = 10
      const d = `M${round(sx + u1[0] * s)} ${round(sy + u1[1] * s)} L${round(sx + (u1[0] + u2[0]) * s)} ${round(sy + (u1[1] + u2[1]) * s)} L${round(sx + u2[0] * s)} ${round(sy + u2[1] * s)}`
      solid.push({ d, fill: false })
    } else if (prim.kind === 'arc') {
      const cx = X(prim.cx)
      const cy = Y(prim.cy)
      const rx = round(prim.rx * scale)
      const ry = round(prim.ry * scale)
      const sweep = prim.half === 'bottom' ? 0 : 1
      const d = `M${cx - rx} ${cy} A${rx} ${ry} 0 0 ${sweep} ${cx + rx} ${cy}`
      ;(prim.dash ? dash : solid).push({ d, fill: false })
    } else if (prim.kind === 'label') {
      const text = props.notes[prim.key]
      if (text === undefined) continue
      labels.push({ x: X(prim.x) + prim.dx, y: Y(prim.y) + prim.dy, text, anchor: prim.anchor })
    } else {
      const text = props.notes[prim.key]
      if (text === undefined) continue
      const [ax, ay] = prim.at
      const v1: Point = [prim.p[0] - ax, prim.p[1] - ay]
      const v2: Point = [prim.q[0] - ax, prim.q[1] - ay]
      const l1 = Math.hypot(v1[0], v1[1])
      const l2 = Math.hypot(v2[0], v2[1])
      if (!(l1 > 0) || !(l2 > 0)) continue
      const u1: Point = [v1[0] / l1, v1[1] / l1]
      const u2: Point = [v2[0] / l2, v2[1] / l2]
      const radius = Math.min(30, Math.max(13, Math.min(l1, l2) * 0.22 * scale))
      const sx = X(ax)
      const sy = Y(ay)
      const cross = u1[0] * u2[1] - u1[1] * u2[0]
      const sweep = cross >= 0 ? 1 : 0
      arcs.push(
        `M${round(sx + u1[0] * radius)} ${round(sy + u1[1] * radius)} A${round(radius)} ${round(radius)} 0 0 ${sweep} ${round(sx + u2[0] * radius)} ${round(sy + u2[1] * radius)}`,
      )
      let bx = u1[0] + u2[0]
      let by = u1[1] + u2[1]
      const bl = Math.hypot(bx, by)
      if (bl < 1e-6) {
        bx = -u1[1]
        by = u1[0]
      } else {
        bx /= bl
        by /= bl
      }
      if (prim.outward) {
        bx = -bx
        by = -by
      }
      labels.push({
        x: round(sx + bx * (radius + 17)),
        y: round(sy + by * (radius + 17) + 4),
        text,
        anchor: 'middle',
      })
    }
  }

  return { fills, dash, solid, arcs, labels, dots }
})
</script>

<template>
  <svg class="figure" :class="{ stale }" :viewBox="`0 0 ${W} ${H}`" role="img" aria-label="几何示意图">
    <g class="faces">
      <path v-for="(item, i) in scene.fills" :key="`f${i}`" :d="item.d" />
    </g>
    <g class="shape">
      <path
        v-for="(item, i) in scene.dash"
        :key="`b${i}`"
        :d="item.d"
        class="dash"
      />
      <path
        v-for="(item, i) in scene.solid"
        :key="`s${i}`"
        :d="item.d"
        :class="{ flat: !item.fill }"
      />
      <path v-for="(d, i) in scene.arcs" :key="`a${i}`" :d="d" class="arc" />
      <circle v-for="([x, y], i) in scene.dots" :key="`d${i}`" :cx="x" :cy="y" r="2.4" />
    </g>
    <g class="labels">
      <text v-for="(label, i) in scene.labels" :key="`t${i}`" :x="label.x" :y="label.y" :text-anchor="label.anchor">
        {{ label.text }}
      </text>
    </g>
  </svg>
</template>

<style scoped>
.figure {
  display: block;
  width: 100%;
  height: 100%;
  max-height: 100%;
  transition: opacity .15s;
}

.figure.stale {
  opacity: .35;
}

.shape path {
  fill: color-mix(in srgb, var(--fr-primary) 8%, transparent);
  stroke: var(--fr-primary);
  stroke-width: 1.6;
  stroke-linejoin: round;
}

/* 曲面体的可见面：只填色不描边，边界交给实线 / 虚线画 */
.faces path {
  fill: color-mix(in srgb, var(--fr-primary) 8%, transparent);
  stroke: none;
}

.shape path.flat {
  fill: none;
}

/* 被遮挡的棱与辅助线：灰色虚线，DOM 在最前面，不会压住可见棱 */
.shape path.dash {
  fill: none;
  stroke: var(--fr-border-strong);
  stroke-dasharray: 5 4;
}

.shape path.arc {
  fill: none;
  stroke: var(--fr-primary);
  stroke-width: 1.3;
}

.shape circle {
  fill: var(--fr-primary);
}

.labels text {
  fill: var(--fr-text);
  font-size: 11.5px;
  font-weight: 600;
  /* 白描边垫底：标注压在棱或虚线上时也读得清 */
  paint-order: stroke;
  stroke: var(--fr-surface-alt);
  stroke-width: 3px;
  stroke-linejoin: round;
}
</style>
