<script setup lang="ts">
/**
 * 函数图象：网格、坐标轴、刻度、曲线、渐近线。
 *
 * 曲线由 `sampleCurve` 按极点切段后逐段描边，段与段之间不连线，
 * 因此正切、反比例在极点附近不会再出现一条竖直的「假线段」。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { fmt } from '../tools/geometry'
import { horizontalAsymptote, niceStep, polesOf, sampleCurve, type FuncModel } from '../tools/function'

const props = defineProps<{
  model: FuncModel
  error?: string
  /** 求值点：x 与 f(x) 都有效时在曲线上标一个红点。 */
  point?: { x: number; y: number } | null
}>()

const PADL = 46
const PADR = 18
const PADT = 18
const PADB = 32

const root = ref<HTMLElement | null>(null)
/** 画布就是面板的像素尺寸：viewBox 跟着容器走，坐标系才能铺满整块面板。 */
const W = ref(640)
const H = ref(440)
const plotW = computed(() => Math.max(120, W.value - PADL - PADR))
const plotH = computed(() => Math.max(100, H.value - PADT - PADB))

const DEFAULT = { xMin: -10, xMax: 10, yMin: -6, yMax: 6 }
const view = ref({ ...DEFAULT })

/** 换函数类型时回到通用视窗，避免上一类函数的缩放把新曲线挤出画面。 */
watch(
  () => props.model.key,
  () => {
    view.value = { ...DEFAULT }
  },
)

let observer: ResizeObserver | null = null

onMounted(() => {
  const el = root.value
  if (!el) return
  const sync = () => {
    W.value = Math.max(240, el.clientWidth)
    H.value = Math.max(180, el.clientHeight)
  }
  sync()
  observer = new ResizeObserver(sync)
  observer.observe(el)
})

onBeforeUnmount(() => observer?.disconnect())

function sx(x: number): number {
  return PADL + ((x - view.value.xMin) / (view.value.xMax - view.value.xMin)) * plotW.value
}

function sy(y: number): number {
  return PADT + ((view.value.yMax - y) / (view.value.yMax - view.value.yMin)) * plotH.value
}

function decimalsFor(step: number): number {
  if (step >= 1) return 0
  return Math.min(4, Math.max(0, Math.ceil(-Math.log10(step))))
}

const xStep = computed(() => niceStep(view.value.xMax - view.value.xMin, 10))
const yStep = computed(() => niceStep(view.value.yMax - view.value.yMin, 8))

const xTicks = computed(() => {
  const { xMin, xMax } = view.value
  const step = xStep.value
  const out: { x: number; label: string }[] = []
  const start = Math.ceil(xMin / step) * step
  for (let value = start; value <= xMax + step * 1e-6; value += step) {
    const clean = Math.abs(value) < step * 1e-6 ? 0 : value
    out.push({ x: sx(clean), label: fmt(clean, decimalsFor(step)) })
  }
  return out
})

const yTicks = computed(() => {
  const { yMin, yMax } = view.value
  const step = yStep.value
  const out: { y: number; label: string }[] = []
  const start = Math.ceil(yMin / step) * step
  for (let value = start; value <= yMax + step * 1e-6; value += step) {
    const clean = Math.abs(value) < step * 1e-6 ? 0 : value
    out.push({ y: sy(clean), label: fmt(clean, decimalsFor(step)) })
  }
  return out
})

const zeroX = computed(() => sx(0))
const zeroY = computed(() => sy(0))
const showZeroX = computed(() => view.value.xMin < 0 && view.value.xMax > 0)
const showZeroY = computed(() => view.value.yMin < 0 && view.value.yMax > 0)

/** 段与段之间不连线：每段各自一条 path。 */
const curve = computed(() => {
  if (props.error) return [] as string[]
  const segments = sampleCurve(props.model, view.value.xMin, view.value.xMax, view.value.yMin, view.value.yMax, 1400)
  return segments.map(segment =>
    segment.map((point, index) => `${index === 0 ? 'M' : 'L'}${sx(point.x).toFixed(2)} ${sy(point.y).toFixed(2)}`).join(' '),
  )
})

const verticalAsymptotes = computed(() => {
  if (props.error) return [] as number[]
  return polesOf(props.model)
    .filter(x => x > view.value.xMin && x < view.value.xMax)
    .map(sx)
})

const horizontal = computed(() => {
  if (props.error) return null
  const y = horizontalAsymptote(props.model)
  if (y === null || y < view.value.yMin || y > view.value.yMax) return null
  return sy(y)
})

const clipId = `frost-plot-${Math.random().toString(36).slice(2, 8)}`

/** 求值点落到画布上的位置；跑到视窗外的点不画，免得贴边误导。 */
const marker = computed(() => {
  const point = props.point
  if (!point) return null
  const { xMin, xMax, yMin, yMax } = view.value
  if (point.x < xMin || point.x > xMax || point.y < yMin || point.y > yMax) return null
  const cx = sx(point.x)
  const cy = sy(point.y)
  // 标注默认写右上；贴右边就改到左侧，贴顶就改到下方，尽量不压坐标轴也不出画布。
  const flipX = cx > PADL + plotW.value - 96
  const flipY = cy < PADT + 22
  return {
    cx,
    cy,
    text: `(${fmt(point.x, 4)}, ${fmt(point.y, 4)})`,
    tx: cx + (flipX ? -7 : 7),
    ty: cy + (flipY ? 15 : -9),
    anchor: flipX ? 'end' : 'start',
  }
})

function zoom(factor: number, anchor?: { x: number; y: number }): void {
  const current = view.value
  const cx = anchor ? anchor.x : (current.xMin + current.xMax) / 2
  const cy = anchor ? anchor.y : (current.yMin + current.yMax) / 2
  const nextX = { min: cx + (current.xMin - cx) * factor, max: cx + (current.xMax - cx) * factor }
  const nextY = { min: cy + (current.yMin - cy) * factor, max: cy + (current.yMax - cy) * factor }
  if (nextX.max - nextX.min < 0.4 || nextX.max - nextX.min > 400) return
  view.value = { xMin: nextX.min, xMax: nextX.max, yMin: nextY.min, yMax: nextY.max }
}

function reset(): void {
  view.value = { ...DEFAULT }
}

function onWheel(event: WheelEvent): void {
  event.preventDefault()
  const box = (event.currentTarget as HTMLElement).getBoundingClientRect()
  const px = ((event.clientX - box.left) / box.width) * W.value
  const py = ((event.clientY - box.top) / box.height) * H.value
  const anchor = {
    x: view.value.xMin + ((px - PADL) / plotW.value) * (view.value.xMax - view.value.xMin),
    y: view.value.yMax - ((py - PADT) / plotH.value) * (view.value.yMax - view.value.yMin),
  }
  zoom(event.deltaY > 0 ? 1.12 : 0.89, anchor)
}

let dragFrom: { x: number; y: number; view: typeof DEFAULT } | null = null

function onPointerDown(event: PointerEvent): void {
  if (event.button !== 0) return
  // 不拦默认行为的话，拖动会顺手把坐标轴与刻度文字刷成选中态。
  event.preventDefault()
  dragFrom = { x: event.clientX, y: event.clientY, view: { ...view.value } }
  ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
}

function onPointerMove(event: PointerEvent): void {
  if (!dragFrom) return
  const box = (event.currentTarget as HTMLElement).getBoundingClientRect()
  const unitX = ((event.clientX - dragFrom.x) / box.width) * (W.value / plotW.value)
  const unitY = ((event.clientY - dragFrom.y) / box.height) * (H.value / plotH.value)
  const dx = -unitX * (dragFrom.view.xMax - dragFrom.view.xMin)
  const dy = unitY * (dragFrom.view.yMax - dragFrom.view.yMin)
  view.value = {
    xMin: dragFrom.view.xMin + dx,
    xMax: dragFrom.view.xMax + dx,
    yMin: dragFrom.view.yMin + dy,
    yMax: dragFrom.view.yMax + dy,
  }
}

function endDrag(event: PointerEvent): void {
  if (!dragFrom) return
  dragFrom = null
  const target = event.currentTarget as HTMLElement
  if (target.hasPointerCapture(event.pointerId)) target.releasePointerCapture(event.pointerId)
}
</script>

<template>
  <div ref="root" class="plot">
    <svg
      :viewBox="`0 0 ${W} ${H}`"
      role="img"
      aria-label="函数图象"
      @wheel="onWheel"
      @pointerdown="onPointerDown"
      @pointermove="onPointerMove"
      @pointerup="endDrag"
      @pointercancel="endDrag"
    >
      <defs>
        <clipPath :id="clipId">
          <rect :x="PADL" :y="PADT" :width="plotW" :height="plotH" />
        </clipPath>
      </defs>

      <g class="grid">
        <line v-for="tick in xTicks" :key="`gx${tick.label}${tick.x}`" :x1="tick.x" :y1="PADT" :x2="tick.x" :y2="PADT + plotH" />
        <line v-for="tick in yTicks" :key="`gy${tick.label}${tick.y}`" :x1="PADL" :y1="tick.y" :x2="PADL + plotW" :y2="tick.y" />
      </g>

      <g class="axis">
        <line v-if="showZeroY" :x1="PADL" :y1="zeroY" :x2="PADL + plotW" :y2="zeroY" />
        <line v-if="showZeroX" :x1="zeroX" :y1="PADT" :x2="zeroX" :y2="PADT + plotH" />
      </g>

      <g class="asym">
        <line v-for="(x, i) in verticalAsymptotes" :key="`vx${i}`" :x1="x" :y1="PADT" :x2="x" :y2="PADT + plotH" />
        <line v-if="horizontal !== null" :x1="PADL" :y1="horizontal" :x2="PADL + plotW" :y2="horizontal" />
      </g>

      <g :clip-path="`url(#${clipId})`" class="curve">
        <path v-for="(d, i) in curve" :key="i" :d="d" />
      </g>

      <!-- 求值点：红点压在曲线上，旁边写出 (x, y)，外面一圈浅底描边保证在深色曲线里也看得出来 -->
      <g v-if="marker" class="point">
        <circle :cx="marker.cx" :cy="marker.cy" r="4.4" />
        <text :x="marker.tx" :y="marker.ty" :text-anchor="marker.anchor">{{ marker.text }}</text>
      </g>

      <g class="ticks">
        <text v-for="tick in xTicks" :key="`tx${tick.label}${tick.x}`" :x="tick.x" :y="H - 12" text-anchor="middle">
          {{ tick.label }}
        </text>
        <text v-for="tick in yTicks" :key="`ty${tick.label}${tick.y}`" :x="PADL - 8" :y="tick.y + 4" text-anchor="end">
          {{ tick.label }}
        </text>
      </g>
    </svg>

    <div class="tools">
      <button type="button" title="放大" @click="zoom(0.8)">+</button>
      <button type="button" title="缩小" @click="zoom(1.25)">−</button>
      <button type="button" class="wide" title="复位视窗" @click="reset">复位</button>
    </div>
  </div>
</template>

<style scoped>
.plot {
  position: relative;
  flex: 1;
  min-width: 0;
  min-height: 0;
  border: 1px solid var(--fr-border);
  border-radius: var(--fr-radius);
  background: var(--fr-surface-alt);
  overflow: hidden;
  /* 拖动、滚轮时都不允许选中图里的文字与线条 */
  user-select: none;
  -webkit-user-select: none;
}

svg {
  display: block;
  width: 100%;
  height: 100%;
  cursor: grab;
  touch-action: none;
}

svg:active {
  cursor: grabbing;
}

.grid line {
  stroke: var(--fr-border);
  stroke-width: 1;
}

.axis line {
  stroke: var(--fr-border-strong);
  stroke-width: 1.4;
}

.asym line {
  stroke: var(--fr-warn);
  stroke-width: 1.2;
  stroke-dasharray: 6 5;
  opacity: .85;
}

.curve path {
  fill: none;
  stroke: var(--fr-chart-1);
  stroke-width: 1.9;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.ticks text {
  fill: var(--fr-faint);
  font-size: 10.5px;
  font-variant-numeric: tabular-nums;
}

.point circle {
  fill: var(--fr-point);
  stroke: var(--fr-surface-alt);
  stroke-width: 1.8;
}

/* 坐标值：与红点同色，压一层底色描边，跨过网格与曲线都读得清 */
.point text {
  fill: var(--fr-point);
  font-size: 11px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  paint-order: stroke;
  stroke: var(--fr-surface-alt);
  stroke-width: 3px;
  stroke-linejoin: round;
}

.tools {
  position: absolute;
  top: 8px;
  right: 8px;
  display: flex;
  gap: 4px;
}

.tools button {
  height: 24px;
  min-width: 24px;
  padding: 0 7px;
  border: 1px solid var(--fr-border);
  border-radius: 6px;
  background: var(--fr-surface);
  color: var(--fr-muted);
  font-size: 12px;
  line-height: 1;
  cursor: pointer;
}

.tools button:hover {
  border-color: var(--fr-primary);
  color: var(--fr-primary);
}

.tools .wide {
  padding: 0 9px;
}
</style>
