<script setup lang="ts">
/**
 * 几何示意图：按解算出的真实尺寸重画，不用位图。
 *
 * 所有图形先在「模型坐标」里拼好（y 轴向下，与 SVG 一致），再整体缩放到画布内，
 * 这样换方法、换数值时比例会跟着变，而标注始终贴在图形外侧。
 */
import { computed } from 'vue'

import type { FigureFamily } from '../tools/geometry'

const props = defineProps<{ family: FigureFamily; metrics: Record<string, number>; stale?: boolean }>()

const W = 400
const H = 300
const PAD = 46

interface Path {
  d: string
  dash?: boolean
  /** 只有闭合多边形填淡色；折线、椭圆投影不填，免得出现半块色斑。 */
  fill: boolean
}

interface Label {
  x: number
  y: number
  text: string
  anchor: 'start' | 'middle' | 'end'
}

type Point = [number, number]

interface Raw {
  paths: { pts: Point[]; close?: boolean; dash?: boolean }[]
  ellipses: { cx: number; cy: number; rx: number; ry: number; dash?: boolean; fill?: boolean }[]
  dots: Point[]
  labels: { x: number; y: number; dx: number; dy: number; text: string; anchor: Label['anchor'] }[]
}

function metric(key: string, fallback: number): number {
  const value = props.metrics[key]
  return Number.isFinite(value) && value > 0 ? value : fallback
}

/** 多边形/折线的固定小数，避免 path 里出现一长串浮点。 */
function round(value: number): number {
  return Math.round(value * 100) / 100
}

function build(family: FigureFamily): Raw {
  const raw: Raw = { paths: [], ellipses: [], dots: [], labels: [] }
  const line = (pts: Point[], dash = false, close = false) => raw.paths.push({ pts, dash, close })

  switch (family) {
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
      line([A, B, C], false, true)
      const mid = (p: Point, q: Point): Point => [(p[0] + q[0]) / 2, (p[1] + q[1]) / 2]
      const cx = (A[0] + B[0] + C[0]) / 3
      const cy = (A[1] + B[1] + C[1]) / 3
      const push = (p: Point, q: Point, text: string) => {
        const m = mid(p, q)
        // 标注沿「边中点 → 重心」的反方向推开固定 16 px，斜边附近也不会压线。
        const vx = m[0] - cx
        const vy = m[1] - cy
        const len = Math.hypot(vx, vy) || 1
        raw.labels.push({
          x: m[0],
          y: m[1],
          dx: (vx / len) * 16,
          dy: (vy / len) * 16 + 4,
          text,
          anchor: 'middle',
        })
      }
      push(B, C, 'a')
      push(C, A, 'b')
      push(A, B, 'c')
      break
    }
    case 'rightTriangle': {
      const a = metric('a', 3)
      const b = metric('b', 4)
      const top: Point = [0, 0]
      const corner: Point = [0, a]
      const right: Point = [b, a]
      line([top, corner, right], false, true)
      const size = Math.min(a, b) * 0.2
      line([[size, a], [size, a - size], [0, a - size]], true)
      raw.labels.push({ x: 0, y: a / 2, dx: -12, dy: 0, text: 'a', anchor: 'end' })
      raw.labels.push({ x: b / 2, y: a, dx: 0, dy: 18, text: 'b', anchor: 'middle' })
      raw.labels.push({ x: b / 2, y: a / 2, dx: 14, dy: -10, text: 'c', anchor: 'start' })
      break
    }
    case 'rectangle':
    case 'square': {
      const a = metric('a', 4)
      const b = family === 'square' ? a : metric('b', 3)
      line([[0, 0], [a, 0], [a, b], [0, b]], false, true)
      raw.labels.push({ x: a / 2, y: 0, dx: 0, dy: -12, text: 'a', anchor: 'middle' })
      raw.labels.push({ x: a, y: b / 2, dx: 12, dy: 0, text: family === 'square' ? 'a' : 'b', anchor: 'start' })
      break
    }
    case 'rhombus': {
      const a = metric('a', 5)
      const m = metric('m', a * 1.6)
      const n = metric('n', a * 1.2)
      line([[m / 2, 0], [m, n / 2], [m / 2, n], [0, n / 2]], false, true)
      raw.labels.push({ x: m / 2, y: 0, dx: 0, dy: -12, text: 'm', anchor: 'middle' })
      raw.labels.push({ x: m / 2, y: n / 2, dx: -14, dy: 0, text: 'n', anchor: 'end' })
      raw.labels.push({ x: (m * 3) / 4, y: n / 4, dx: 10, dy: -8, text: 'a', anchor: 'start' })
      break
    }
    case 'trapezoid': {
      const a = metric('a', 4)
      const b = metric('b', 7)
      const h = metric('h', 3)
      const off = (b - a) / 2
      line([[off, 0], [off + a, 0], [b, h], [0, h]], false, true)
      line([[off, 0], [off, h]], true)
      raw.labels.push({ x: off + a / 2, y: 0, dx: 0, dy: -12, text: 'a', anchor: 'middle' })
      raw.labels.push({ x: b / 2, y: h, dx: 0, dy: 18, text: 'b', anchor: 'middle' })
      raw.labels.push({ x: off, y: h / 2, dx: -10, dy: 0, text: 'h', anchor: 'end' })
      break
    }
    case 'circle': {
      const r = metric('r', 4)
      raw.ellipses.push({ cx: 0, cy: 0, rx: r, ry: r, fill: true })
      raw.dots.push([0, 0])
      line([[0, 0], [r, 0]], true)
      raw.labels.push({ x: r / 2, y: 0, dx: 0, dy: -10, text: 'r', anchor: 'middle' })
      break
    }
    case 'sector': {
      const r = metric('r', 4)
      const theta = Math.min(360, Math.max(1, metric('theta', 90)))
      const steps = 72
      const pts: Point[] = [[0, 0]]
      const sweep = (theta * Math.PI) / 180
      for (let i = 0; i <= steps; i += 1) {
        const angle = -Math.PI / 2 + (sweep * i) / steps
        pts.push([r * Math.cos(angle), r * Math.sin(angle)])
      }
      line(pts, false, true)
      raw.dots.push([0, 0])
      // r 标在水平半径上，θ 贴在圆心右侧，两个量都不会飘在扇形正中。
      raw.labels.push({ x: r / 2, y: 0, dx: 0, dy: -10, text: 'r', anchor: 'middle' })
      raw.labels.push({ x: 0, y: 0, dx: 16, dy: 14, text: 'θ', anchor: 'start' })
      break
    }
    case 'polygon': {
      const n = Math.max(3, Math.round(metric('n', 6)))
      const a = metric('a', 4)
      const radius = a / (2 * Math.sin(Math.PI / n))
      const pts: Point[] = []
      for (let i = 0; i < n; i += 1) {
        const angle = -Math.PI / 2 + (2 * Math.PI * i) / n
        pts.push([radius * Math.cos(angle), radius * Math.sin(angle)])
      }
      line(pts, false, true)
      raw.dots.push([0, 0])
      const mid: Point = [(pts[0][0] + pts[1][0]) / 2, (pts[0][1] + pts[1][1]) / 2]
      const len = Math.hypot(mid[0], mid[1]) || 1
      raw.labels.push({ x: pts[0][0], y: pts[0][1], dx: 0, dy: -12, text: `n = ${n}`, anchor: 'middle' })
      raw.labels.push({ x: mid[0], y: mid[1], dx: (mid[0] / len) * 16, dy: (mid[1] / len) * 16, text: 'a', anchor: 'middle' })
      break
    }
    case 'cuboid':
    case 'cube': {
      const a = metric('a', 5)
      const h = family === 'cube' ? a : metric('h', 4)
      const b = family === 'cube' ? a : metric('b', 3)
      const dx = b * 0.5
      const dy = b * 0.36
      // 前面 + 可见的三条纵深棱用实线，被挡住的后面用虚线。
      line([[0, 0], [a, 0], [a, h], [0, h]], false, true)
      line([[0, 0], [dx, -dy]], false)
      line([[a, 0], [a + dx, -dy]], false)
      line([[a, h], [a + dx, h - dy]], false)
      line([[dx, -dy], [a + dx, -dy], [a + dx, h - dy], [dx, h - dy]], true, true)
      raw.labels.push({ x: a / 2, y: h, dx: 0, dy: 18, text: 'a', anchor: 'middle' })
      raw.labels.push({ x: 0, y: h / 2, dx: -10, dy: 0, text: 'h', anchor: 'end' })
      raw.labels.push({ x: a + dx, y: -dy / 2, dx: 12, dy: 0, text: family === 'cube' ? 'a' : 'b', anchor: 'start' })
      break
    }
    case 'pyramid':
    case 'pyramidFrustum': {
      const a = metric('a', 4)
      const b = metric('b', 3)
      const h = metric('h', 5)
      const dx = b * 0.5
      const dy = b * 0.36
      // 底面平行四边形：前面一条边贴底，后面的边抬高；后面两条棱被挡住，用虚线。
      line([[0, 0], [a, 0], [a + dx, -dy]], false)
      line([[0, 0], [dx, -dy]], true)
      line([[a + dx, -dy], [dx, -dy]], true)
      const centerX = a / 2 + dx / 2
      if (family === 'pyramid') {
        const apex: Point = [centerX, -h]
        line([apex, [0, 0]], false)
        line([apex, [a, 0]], false)
        line([apex, [a + dx, -dy]], false)
        line([apex, [dx, -dy]], true)
        line([[centerX, -dy / 2], apex], true)
        raw.dots.push(apex)
      } else {
        const a2 = metric('a2', a * 0.55)
        const b2 = metric('b2', b * 0.55)
        const dx2 = b2 * 0.5
        const dy2 = b2 * 0.36
        // 上底与下底同轴：按中心对齐后整体上移 h。
        const topBaseY = -dy / 2 - h
        const t0: Point = [centerX - (a2 + dx2) / 2, topBaseY + dy2 / 2]
        const t1: Point = [t0[0] + a2, t0[1]]
        const t2: Point = [t1[0] + dx2, t1[1] - dy2]
        const t3: Point = [t0[0] + dx2, t0[1] - dy2]
        line([t0, t1, t2, t3], false, true)
        line([t0, [0, 0]], false)
        line([t1, [a, 0]], false)
        line([t2, [a + dx, -dy]], false)
        line([t3, [dx, -dy]], true)
        raw.labels.push({ x: (t2[0] + t3[0]) / 2, y: t3[1], dx: 0, dy: -12, text: "a'", anchor: 'middle' })
        line([[centerX, -dy / 2], [centerX, topBaseY]], true)
      }
      raw.labels.push({ x: a / 2, y: 0, dx: 0, dy: 18, text: 'a', anchor: 'middle' })
      raw.labels.push({ x: a + dx / 2, y: -dy / 2, dx: 12, dy: 0, text: 'b', anchor: 'start' })
      raw.labels.push({ x: centerX, y: -dy / 2 - h / 2, dx: -12, dy: 0, text: 'h', anchor: 'end' })
      break
    }
    case 'cylinder':
    case 'cone':
    case 'coneFrustum': {
      const r = metric('r', 3)
      const h = metric('h', 6)
      const ry = Math.max(r * 0.28, 0.12)
      const bottom = h
      if (family === 'cone') {
        const apex: Point = [0, 0]
        raw.ellipses.push({ cx: 0, cy: bottom, rx: r, ry })
        line([apex, [-r, bottom]], false)
        line([apex, [r, bottom]], false)
        raw.dots.push(apex)
        raw.labels.push({ x: r / 2, y: bottom / 2, dx: 8, dy: -2, text: 'l', anchor: 'start' })
        raw.labels.push({ x: r, y: bottom / 2, dx: 12, dy: 0, text: 'h', anchor: 'start' })
      } else {
        const topR = family === 'coneFrustum' ? metric('r2', r * 0.5) : r
        raw.ellipses.push({ cx: 0, cy: 0, rx: topR, ry })
        raw.ellipses.push({ cx: 0, cy: bottom, rx: r, ry })
        line([[-topR, 0], [-r, bottom]], false)
        line([[topR, 0], [r, bottom]], false)
        raw.labels.push({ x: r, y: bottom / 2, dx: 12, dy: 0, text: 'h', anchor: 'start' })
        if (family === 'coneFrustum') {
          raw.labels.push({ x: topR, y: 0, dx: 12, dy: 0, text: "r'", anchor: 'start' })
        }
      }
      raw.dots.push([0, bottom])
      line([[0, bottom], [r, bottom]], true)
      raw.labels.push({ x: r / 2, y: bottom, dx: 0, dy: ry + 16, text: 'r', anchor: 'middle' })
      break
    }
    default: {
      const r = metric('r', 3)
      raw.ellipses.push({ cx: 0, cy: 0, rx: r, ry: r, fill: true })
      raw.ellipses.push({ cx: 0, cy: 0, rx: r, ry: r * 0.32, dash: true })
      raw.dots.push([0, 0])
      line([[0, 0], [r * 0.72, -r * 0.72]], true)
      raw.labels.push({ x: r * 0.4, y: -r * 0.4, dx: 8, dy: -8, text: 'r', anchor: 'start' })
      break
    }
  }
  return raw
}

const scene = computed(() => {
  const raw = build(props.family)
  const xs: number[] = []
  const ys: number[] = []
  for (const path of raw.paths) {
    for (const [x, y] of path.pts) {
      xs.push(x)
      ys.push(y)
    }
  }
  for (const ellipse of raw.ellipses) {
    xs.push(ellipse.cx - ellipse.rx, ellipse.cx + ellipse.rx)
    ys.push(ellipse.cy - ellipse.ry, ellipse.cy + ellipse.ry)
  }
  for (const [x, y] of raw.dots) {
    xs.push(x)
    ys.push(y)
  }
  if (!xs.length) return { paths: [] as Path[], labels: [] as Label[], dots: [] as Point[] }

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

  const paths: Path[] = raw.paths.map(path => {
    const d = path.pts.map(([x, y], i) => `${i === 0 ? 'M' : 'L'}${X(x)} ${Y(y)}`).join(' ')
    return { d: path.close ? `${d} Z` : d, dash: path.dash, fill: Boolean(path.close) }
  })

  for (const ellipse of raw.ellipses) {
    const cx = X(ellipse.cx)
    const cy = Y(ellipse.cy)
    const rx = round(ellipse.rx * scale)
    const ry = round(ellipse.ry * scale)
    paths.push({
      d: `M${cx - rx} ${cy} a${rx} ${ry} 0 1 0 ${rx * 2} 0 a${rx} ${ry} 0 1 0 ${-rx * 2} 0 Z`,
      dash: ellipse.dash,
      fill: Boolean(ellipse.fill),
    })
  }

  const labels: Label[] = raw.labels.map(label => ({
    x: X(label.x) + label.dx,
    y: Y(label.y) + label.dy,
    text: label.text,
    anchor: label.anchor,
  }))

  return { paths, labels, dots: raw.dots.map(([x, y]) => [X(x), Y(y)] as Point) }
})
</script>

<template>
  <svg class="figure" :class="{ stale }" :viewBox="`0 0 ${W} ${H}`" role="img" aria-label="几何示意图">
    <g class="shape">
      <path v-for="(path, i) in scene.paths" :key="i" :d="path.d" :class="{ dash: path.dash, flat: !path.fill }" />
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

.shape path.dash {
  fill: none;
  stroke: var(--fr-border-strong);
  stroke-dasharray: 5 4;
}

.shape path.flat {
  fill: none;
}

.shape circle {
  fill: var(--fr-primary);
}

.labels text {
  fill: var(--fr-muted);
  font-size: 12px;
  font-weight: 600;
}
</style>
