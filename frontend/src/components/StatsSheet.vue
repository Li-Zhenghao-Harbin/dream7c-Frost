<script setup lang="ts">
/**
 * 分账 · 统计页（编辑区里的标签页，不是弹窗）。
 * 三种展示方式共用一套筛选：群组 / 年份，订单与柱状图再加成员。
 * 明细、柱状图、饼图都只算当前群组，换群组成员下拉也跟着换成它的人。
 *
 * 柱状图分两档：年份选「全部」时每年一根柱（一屏最多 12 根，多了横向滚动），
 * 选定某一年时显示该年 12 个月。
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { useLedger } from '../stores/ledger'
import type { DocState } from '../stores/workspace'

defineProps<{ doc: DocState }>()

const ledger = useLedger()

type View = 'order' | 'bar' | 'pie'

const views: { id: View; label: string }[] = [
  { id: 'order', label: '订单' },
  { id: 'bar', label: '柱状图' },
  { id: 'pie', label: '饼状图' },
]

const view = ref<View>('bar')

/** 每次切回这个标签都按上次的筛选重拉：结算会写历史，缓存的数字会过期。 */
onMounted(() => void ledger.reloadStats())

const stats = computed(() => ledger.stats)
const records = computed(() => stats.value?.records ?? [])

interface Slice {
  label: string
  value: number
  amount: string
}

/** 柱状图的格子：全部年份 → 每年一格；选定年份 → 该年 12 个月。 */
const buckets = computed<Slice[]>(() => {
  const data = stats.value
  if (!data) return []
  if (data.year === 0) {
    return (data.yearly ?? []).map(item => ({
      label: String(item.year),
      value: Number(item.amount) || 0,
      amount: item.amount,
    }))
  }
  return (data.months ?? []).map((amount, index) => ({
    label: `${index + 1}月`,
    value: Number(amount) || 0,
    amount,
  }))
})

/** 饼图：当前群组各成员在同一筛选范围内的支出。 */
const slices = computed<Slice[]>(() => {
  const data = stats.value
  if (!data) return []
  return (data.slices ?? []).map(item => ({
    label: item.member,
    value: Number(item.amount) || 0,
    amount: item.amount,
  }))
})

const sliceTotal = computed(() => slices.value.reduce((sum, item) => sum + item.value, 0))
const nonZero = computed(() => slices.value.filter(item => item.value > 0))

const empty = computed(() => {
  if (!stats.value) return true
  return view.value === 'pie' ? sliceTotal.value <= 0 : stats.value.empty
})

const total = computed(() => {
  if (!stats.value) return '0.00'
  return view.value === 'pie' ? stats.value.sliceTotal : stats.value.total
})

function percent(value: number): string {
  if (!sliceTotal.value) return '0%'
  const rate = (value / sliceTotal.value) * 100
  return `${rate >= 10 ? Math.round(rate) : rate.toFixed(1)}%`
}

// ------------------------------------------------------------ 柱状图
//
// 纵轴刻度单独占一列、不参与横向滚动（滚到最新年份时刻度不会被滚出视野）。
// 一屏固定放 12 格：格子不多于 12 个就铺满容器，多于 12 个就横向滚动。

const AXIS_W = 54
const PAD = { top: 32, bottom: 30 }
const VISIBLE_SLOTS = 12
/** 每格硬下限：容器被压窄时宁可滚动，也不把柱子挤成细线。 */
const MIN_SLOT = 52
const FALLBACK_W = 640

const bodyEl = ref<HTMLElement | null>(null)
const chartScroll = ref<HTMLElement | null>(null)
const bodyW = ref(FALLBACK_W)
const bodyH = ref(320)
let resizeObs: ResizeObserver | null = null

/** 正文宽度决定一屏 12 格的格宽；面板拉伸、分栏变化都要跟着重算。 */
function observeBody(el: HTMLElement | null): void {
  if (!el) return
  resizeObs?.disconnect()
  resizeObs = new ResizeObserver(entries => {
    const box = entries[0]?.contentRect
    if (!box) return
    if (box.width > 0) bodyW.value = box.width
    if (box.height > 0) bodyH.value = box.height
  })
  resizeObs.observe(el)
}

watch(bodyEl, observeBody, { flush: 'post' })
onBeforeUnmount(() => resizeObs?.disconnect())

/** 画布高度跟着面板走：太矮时不挤扁，很高时也不无限拉长。 */
const H = computed(() => Math.min(520, Math.max(240, bodyH.value - 4)))
const plotH = computed(() => H.value - PAD.top - PAD.bottom)

/** 绘图区可用宽度：正文宽度减去固定纵轴。 */
const plotAvail = computed(() => Math.max(280, bodyW.value - AXIS_W))
/** 一屏 12 格的格宽；年份少时格子跟着变宽，整体仍铺满。 */
const slot = computed(() => Math.max(MIN_SLOT, plotAvail.value / VISIBLE_SLOTS))
const plotW = computed(() => {
  const count = buckets.value.length
  if (count <= VISIBLE_SLOTS) return plotAvail.value
  return Math.ceil(slot.value * count)
})
const chartW = computed(() => plotW.value)

const baseY = computed(() => PAD.top + plotH.value)

/** 纵轴取整到 1 / 2 / 2.5 / 5 × 10ⁿ，刻度是整数或 .5，不会出现 3、8 这种四舍五入的假刻度。 */
const axis = computed(() => {
  const top = Math.max(1, ...buckets.value.map(item => item.value))
  const rawStep = top / 4
  const magnitude = 10 ** Math.floor(Math.log10(rawStep))
  const norm = rawStep / magnitude
  const factor = norm <= 1 ? 1 : norm <= 2 ? 2 : norm <= 2.5 ? 2.5 : norm <= 5 ? 5 : 10
  const step = factor * magnitude
  const ceiling = Math.ceil(top / step - 1e-9) * step
  const count = Math.max(1, Math.round(ceiling / step))
  return {
    top: ceiling,
    values: Array.from({ length: count + 1 }, (_, index) => Number((index * step).toFixed(6))),
  }
})

const barWidth = computed(() => Math.min(30, slot.value * 0.46))

function barX(index: number): number {
  return slot.value * (index + 0.5) - barWidth.value / 2
}

function barHeight(value: number): number {
  if (value <= 0) return 2
  return Math.max(3, (value / axis.value.top) * plotH.value)
}

function barY(value: number): number {
  return baseY.value - barHeight(value)
}

const ticks = computed(() =>
  axis.value.values.map(value => ({
    y: baseY.value - (plotH.value * value) / axis.value.top,
    label: short(value),
  })),
)

/** 年超出 12 个时默认停在最新的一段，不用每次手动拖。 */
function scrollToEnd(): void {
  const el = chartScroll.value
  if (!el) return
  const count = buckets.value.length
  if (count <= VISIBLE_SLOTS) {
    el.scrollLeft = 0
    return
  }
  const latest = (count - VISIBLE_SLOTS) * slot.value
  el.scrollLeft = Math.max(0, Math.min(latest, el.scrollWidth - el.clientWidth))
}

watch(
  () => buckets.value.map(item => item.label).join('|'),
  () => void nextTick(scrollToEnd),
)

// 切到柱状图时滚动容器才出现，出现后同样停到最新一段。
watch(
  chartScroll,
  el => {
    if (el) void nextTick(scrollToEnd)
  },
  { flush: 'post' },
)

function short(value: number): string {
  if (value >= 100000000) return `${(value / 100000000).toFixed(1)}亿`
  if (value >= 10000) return `${(value / 10000).toFixed(value >= 100000 ? 0 : 1)}万`
  const rounded = Math.round(value * 10) / 10
  return Number.isInteger(rounded)
    ? rounded.toLocaleString('zh-CN')
    : rounded.toLocaleString('zh-CN', { minimumFractionDigits: 1, maximumFractionDigits: 1 })
}

// ------------------------------------------------------------ 饼状图

const CX = 104
const CY = 104
const RADIUS = 84

interface Wedge {
  path: string
  color: string
  label: string
  amount: string
  share: string
}

const wedges = computed<Wedge[]>(() => {
  const list = nonZero.value
  const sum = sliceTotal.value
  if (!sum) return []
  const out: Wedge[] = []
  let cursor = 0
  list.forEach((item, index) => {
    const sweep = (item.value / sum) * 360
    const path =
      sweep >= 359.99
        ? `M ${CX} ${CY - RADIUS} A ${RADIUS} ${RADIUS} 0 1 1 ${CX - 0.01} ${CY - RADIUS} Z`
        : arc(cursor, cursor + sweep)
    const color = `var(--fr-chart-${(index % 8) + 1})`
    out.push({ path, color, label: item.label, amount: item.amount, share: percent(item.value) })
    cursor += sweep
  })
  return out
})

function point(angle: number): [number, number] {
  const rad = ((angle - 90) * Math.PI) / 180
  return [CX + RADIUS * Math.cos(rad), CY + RADIUS * Math.sin(rad)]
}

function arc(from: number, to: number): string {
  const [x1, y1] = point(from)
  const [x2, y2] = point(to)
  const large = to - from > 180 ? 1 : 0
  return `M ${CX} ${CY} L ${x1} ${y1} A ${RADIUS} ${RADIUS} 0 ${large} 1 ${x2} ${y2} Z`
}

// ------------------------------------------------------------ 筛选

const currentGroup = computed(() => stats.value?.group ?? '')

function pickMember(event: Event): void {
  void ledger.refreshStats((event.target as HTMLSelectElement).value, currentGroup.value, stats.value?.year ?? 0, 0)
}

/** 换群组：明细、柱状图、饼图一起换成这个群组，成员不属于它时后端回落到它的首位成员。 */
function pickGroup(event: Event): void {
  void ledger.refreshStats(
    stats.value?.member ?? '',
    (event.target as HTMLSelectElement).value,
    stats.value?.year ?? 0,
    0,
  )
}

function pickYear(event: Event): void {
  const year = Number((event.target as HTMLSelectElement).value)
  void ledger.refreshStats(stats.value?.member ?? '', currentGroup.value, year, 0)
}
</script>

<template>
  <div class="sheet">
    <div class="topbar">
      <div class="seg" role="group" aria-label="展示方式">
        <button
          v-for="item in views"
          :key="item.id"
          type="button"
          :class="{ on: view === item.id }"
          @click="view = item.id"
        >{{ item.label }}</button>
      </div>
      <span class="spacer" />
      <span class="total">合计 {{ total }}</span>
    </div>

    <template v-if="stats">
      <div class="filters">
        <label class="field">
          <span>群组</span>
          <select class="fr-select" :value="currentGroup" :disabled="!stats.groups.length" @change="pickGroup">
            <option v-if="!stats.groups.length" value="">—</option>
            <option v-for="name in stats.groups" :key="name" :value="name">{{ name }}</option>
          </select>
        </label>
        <label v-if="view !== 'pie'" class="field">
          <span>成员</span>
          <select class="fr-select" :value="stats.member" @change="pickMember">
            <option v-for="name in stats.members" :key="name" :value="name">{{ name }}</option>
          </select>
        </label>
        <label class="field">
          <span>年份</span>
          <select class="fr-select" :value="stats.year" :disabled="!stats.years.length" @change="pickYear">
            <option v-if="!stats.years.length" :value="0">—</option>
            <option v-else :value="0">全部</option>
            <option v-for="year in stats.years" :key="year" :value="year">{{ year }}</option>
          </select>
        </label>
      </div>

      <div ref="bodyEl" class="body">
        <template v-if="view === 'order'">
          <p v-if="empty" class="empty">暂无记录</p>
          <div v-else class="table">
            <div class="tr head">
              <span>日期</span>
              <span>金额</span>
            </div>
            <!-- 点一行看这张订单的详情：商品明细、每人应付，可以改或删 -->
            <div
              v-for="(row, index) in records"
              :key="`${row.date}-${index}`"
              class="tr clickable"
              role="button"
              tabindex="0"
              title="查看下单详情"
              @click="ledger.openOrderDetail(row.order)"
              @keydown.enter="ledger.openOrderDetail(row.order)"
            >
              <span class="date">{{ row.date }}</span>
              <span class="amount">{{ row.amount }}</span>
            </div>
          </div>
        </template>

        <template v-else-if="view === 'bar'">
          <p v-if="empty" class="empty">暂无记录</p>
          <div v-else class="chart-body">
            <!-- 纵轴固定一列，横向滚动时不会被滚走 -->
            <svg class="y-axis" :width="AXIS_W" :height="H" aria-hidden="true">
              <text v-for="tick in ticks" :key="`y-${tick.y}`" :x="AXIS_W - 10" :y="tick.y + 4">{{ tick.label }}</text>
            </svg>

            <div ref="chartScroll" class="chart-scroll">
              <svg
                class="chart"
                :viewBox="`0 0 ${chartW} ${H}`"
                :width="chartW"
                :height="H"
                role="img"
                aria-label="支出柱状图"
              >
                <line
                  v-for="tick in ticks"
                  :key="`g-${tick.y}`"
                  class="grid-line"
                  x1="0"
                  :x2="plotW"
                  :y1="tick.y"
                  :y2="tick.y"
                />
                <line class="base" x1="0" :x2="plotW" :y1="baseY" :y2="baseY" />

                <g v-for="(item, index) in buckets" :key="item.label">
                  <rect
                    :x="barX(index)"
                    :y="barY(item.value)"
                    :width="barWidth"
                    :height="barHeight(item.value)"
                    rx="3"
                    :fill="item.value > 0 ? 'var(--fr-primary)' : 'var(--fr-border)'"
                  >
                    <title>{{ item.label }}：{{ item.amount }}</title>
                  </rect>
                  <text
                    v-if="item.value > 0"
                    :x="barX(index) + barWidth / 2"
                    :y="barY(item.value) - 6"
                    class="value"
                    text-anchor="middle"
                  >{{ short(item.value) }}</text>
                  <text
                    :x="barX(index) + barWidth / 2"
                    :y="H - 9"
                    class="axis"
                    text-anchor="middle"
                  >{{ item.label }}</text>
                </g>
              </svg>
            </div>
          </div>
        </template>

        <template v-else>
          <p v-if="empty" class="empty">暂无记录</p>
          <div v-else class="pie-wrap">
            <svg class="pie" viewBox="0 0 208 208" role="img" aria-label="支出占比">
              <path v-for="wedge in wedges" :key="wedge.label" :d="wedge.path" :fill="wedge.color">
                <title>{{ wedge.label }}：{{ wedge.amount }}（{{ wedge.share }}）</title>
              </path>
            </svg>
            <ul class="legend">
              <li v-for="wedge in wedges" :key="wedge.label">
                <span class="dot" :style="{ background: wedge.color }" />
                <span class="label">{{ wedge.label }}</span>
                <span class="amount">{{ wedge.amount }}</span>
                <span class="share">{{ wedge.share }}</span>
              </li>
            </ul>
          </div>
        </template>
      </div>
    </template>
  </div>
</template>

<style scoped>
.sheet {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  padding: 12px 16px 14px;
  background: var(--fr-surface);
}

.topbar {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: 0 0 auto;
  margin-bottom: 12px;
}

.seg {
  display: inline-flex;
  align-items: center;
  height: 28px;
  padding: 2px;
  border: 1px solid var(--fr-border);
  border-radius: 8px;
  background: var(--fr-surface-alt);
}

.seg button {
  height: 22px;
  padding: 0 12px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--fr-muted);
  font-size: 12px;
  font-family: inherit;
  cursor: pointer;
}

.seg button:hover {
  color: var(--fr-text);
}

.seg button.on {
  background: var(--fr-surface);
  color: var(--fr-primary-dark);
  font-weight: 600;
  box-shadow: var(--fr-shadow);
}

.spacer {
  flex: 1;
}

.total {
  color: var(--fr-text);
  font-size: 13px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.filters {
  display: flex;
  align-items: center;
  gap: 14px;
  flex: 0 0 auto;
  margin-bottom: 12px;
}

.field {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--fr-muted);
  font-size: 12.5px;
}

.field span {
  white-space: nowrap;
}

.field select {
  min-width: 104px;
}

.body {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  overflow: auto;
}

/* 图表：纵轴固定一列 + 绘图区横向滚动 */
.chart-body {
  display: flex;
  align-items: flex-start;
  flex: 0 0 auto;
}

.y-axis {
  flex: 0 0 auto;
  display: block;
}

.y-axis text {
  fill: var(--fr-muted);
  font-size: 10px;
  text-anchor: end;
  font-variant-numeric: tabular-nums;
}

.chart-scroll {
  flex: 1;
  min-width: 0;
  overflow-x: auto;
  overflow-y: hidden;
  padding-bottom: 2px;
}

.chart-scroll::-webkit-scrollbar {
  height: 8px;
}

.chart-scroll::-webkit-scrollbar-thumb {
  border-radius: 999px;
  background: var(--fr-border-strong);
}

.chart-scroll::-webkit-scrollbar-track {
  background: transparent;
}

.chart {
  display: block;
  /* 格子少、容器被撑宽时整张图居中，不贴着左边 */
  margin-inline: auto;
}

.grid-line {
  stroke: var(--fr-border);
  stroke-dasharray: 3 4;
}

.base {
  stroke: var(--fr-border-strong);
}

.value {
  fill: var(--fr-muted);
  font-size: 9px;
}

.axis {
  fill: var(--fr-muted);
  font-size: 10px;
}

.table {
  border: 1px solid var(--fr-border);
  border-radius: 8px;
  overflow: hidden;
  flex: 0 0 auto;
}

.tr {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 120px;
  align-items: center;
  gap: 8px;
  min-height: 32px;
  padding: 0 12px;
  font-size: 12.5px;
}

.tr + .tr {
  border-top: 1px solid var(--fr-border);
}

/* 可点的明细行：鼠标悬停与键盘聚焦都给出反馈，以免看起来只是纯文本 */
.clickable {
  cursor: pointer;
}

.clickable:hover,
.clickable:focus-visible {
  background: var(--fr-primary-soft);
  outline: none;
}

/* 只作用于表头那一行：工具栏已改叫 .topbar，不会再给它带外边距 */
.tr.head {
  background: var(--fr-surface-alt);
  border-bottom: 1px solid var(--fr-border);
  color: var(--fr-muted);
  font-size: 11.5px;
  font-weight: 600;
  text-align: left;
}

.date {
  color: var(--fr-text);
  font-variant-numeric: tabular-nums;
}

.amount {
  color: var(--fr-text);
  text-align: left;
  font-variant-numeric: tabular-nums;
}

.pie-wrap {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 32px;
  flex: 1;
  min-height: 0;
  padding: 4px 0;
}

/* 饼按可用高度撑满，最宽 440 px；图例自己滚动，不挤压饼 */
.pie {
  flex: 0 0 auto;
  height: 100%;
  max-height: 440px;
  width: auto;
  aspect-ratio: 1 / 1;
}

.legend {
  flex: 0 1 400px;
  min-width: 0;
  max-height: 100%;
  margin: 0;
  padding: 0;
  overflow: auto;
  list-style: none;
}

.legend li {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 27px;
  padding: 0 2px;
  border-bottom: 1px solid var(--fr-border);
  color: var(--fr-text);
  font-size: 12.5px;
}

.legend li:last-child {
  border-bottom: 0;
}

.dot {
  width: 9px;
  height: 9px;
  border-radius: 3px;
  flex: 0 0 auto;
}

.legend .label {
  flex: 1;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.legend .amount {
  text-align: right;
  font-variant-numeric: tabular-nums;
}

.legend .share {
  width: 48px;
  color: var(--fr-muted);
  text-align: right;
  font-variant-numeric: tabular-nums;
}

.empty {
  margin: 0;
  padding: 78px 0;
  color: var(--fr-faint);
  font-size: 12.5px;
  text-align: center;
}
</style>
