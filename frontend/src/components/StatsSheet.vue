<script setup lang="ts">
/**
 * 分账 · 统计页（编辑区里的标签页，不是弹窗）。
 * 三种展示方式共用一套筛选：成员 / 年份 / 月份，饼图换成按群组看。
 */
import { computed, onMounted, ref } from 'vue'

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
const month = computed(() => stats.value?.month ?? 0)

/** 全年看 12 个月，选了月份就看这个月的每一天；年份选「全部」时跨年汇总。 */
const dayCount = computed(() => {
  const data = stats.value
  if (!data || data.month === 0) return 12
  return new Date(data.year, data.month, 0).getDate()
})

interface Slice {
  label: string
  value: number
  amount: string
}

/** 柱状图：全年 12 个月，选了月份就是当月每一天。 */
const series = computed<Slice[]>(() => {
  const data = stats.value
  if (!data) return []
  const source = data.month === 0 ? data.months : (data.days ?? []).slice(0, dayCount.value)
  return source.map((amount, index) => ({
    label: String(index + 1),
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

const LEFT = 30
const RIGHT = 590
const BASE = 170
const PLOT_H = 128

const maxValue = computed(() => Math.max(1, ...series.value.map(item => item.value)))
const slot = computed(() => (RIGHT - LEFT) / Math.max(1, series.value.length))
const barWidth = computed(() => Math.min(26, slot.value * 0.56))

function barHeight(value: number): number {
  if (value <= 0) return 1
  return Math.max(3, (value / maxValue.value) * PLOT_H)
}

function barX(index: number): number {
  return LEFT + index * slot.value + (slot.value - barWidth.value) / 2
}

function barY(value: number): number {
  return BASE - barHeight(value)
}

function short(value: number): string {
  return Number(value.toFixed(0)).toLocaleString('zh-CN')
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
  void ledger.refreshStats(
    (event.target as HTMLSelectElement).value,
    currentGroup.value,
    stats.value?.year ?? 0,
    month.value,
  )
}

/** 饼图按群组看：换群组只影响切片，不影响成员明细。 */
function pickGroup(event: Event): void {
  void ledger.refreshStats(
    stats.value?.member ?? '',
    (event.target as HTMLSelectElement).value,
    stats.value?.year ?? 0,
    month.value,
  )
}

function pickYear(event: Event): void {
  const year = Number((event.target as HTMLSelectElement).value)
  void ledger.refreshStats(stats.value?.member ?? '', currentGroup.value, year, month.value)
}

function pickMonth(event: Event): void {
  const value = Number((event.target as HTMLSelectElement).value)
  void ledger.refreshStats(stats.value?.member ?? '', currentGroup.value, stats.value?.year ?? 0, value)
}
</script>

<template>
  <div class="sheet">
    <div class="head">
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
        <label v-if="view === 'pie'" class="field">
          <span>群组</span>
          <select class="fr-select" :value="currentGroup" :disabled="!stats.groups.length" @change="pickGroup">
            <option v-if="!stats.groups.length" value="">—</option>
            <option v-for="name in stats.groups" :key="name" :value="name">{{ name }}</option>
          </select>
        </label>
        <label v-else class="field">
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
        <label class="field">
          <span>月份</span>
          <select class="fr-select" :value="stats.month" @change="pickMonth">
            <option :value="0">全年</option>
            <option v-for="m in 12" :key="m" :value="m">{{ m }}</option>
          </select>
        </label>
      </div>

      <div class="body">
        <template v-if="view === 'order'">
          <p v-if="empty" class="empty">暂无记录</p>
          <div v-else class="table">
            <div class="tr head">
              <span>日期</span>
              <span>金额</span>
            </div>
            <div v-for="(row, index) in records" :key="`${row.date}-${index}`" class="tr">
              <span class="date">{{ row.date }}</span>
              <span class="amount">{{ row.amount }}</span>
            </div>
          </div>
        </template>

        <template v-else-if="view === 'bar'">
          <p v-if="empty" class="empty">暂无记录</p>
          <svg v-else class="chart" viewBox="0 0 600 200" role="img" aria-label="支出柱状图">
            <line :x1="LEFT" :y1="BASE" :x2="RIGHT" :y2="BASE" stroke="var(--fr-border)" />
            <line
              :x1="LEFT"
              :y1="BASE - PLOT_H / 2"
              :x2="RIGHT"
              :y2="BASE - PLOT_H / 2"
              stroke="var(--fr-border)"
              stroke-dasharray="3 4"
            />
            <line
              :x1="LEFT"
              :y1="BASE - PLOT_H"
              :x2="RIGHT"
              :y2="BASE - PLOT_H"
              stroke="var(--fr-border)"
              stroke-dasharray="3 4"
            />
            <g v-for="(item, index) in series" :key="item.label">
              <rect
                :x="barX(index)"
                :y="barY(item.value)"
                :width="barWidth"
                :height="barHeight(item.value)"
                rx="3"
                :fill="item.value > 0 ? 'var(--fr-primary)' : 'var(--fr-border)'"
              >
                <title>{{ stats.month === 0 ? `${item.label} 月` : `${item.label} 日` }}：{{ item.amount }}</title>
              </rect>
              <text
                v-if="item.value > 0 && series.length <= 12"
                :x="barX(index) + barWidth / 2"
                :y="barY(item.value) - 5"
                class="value"
                text-anchor="middle"
              >{{ short(item.value) }}</text>
              <text
                :x="barX(index) + barWidth / 2"
                :y="BASE + 15"
                class="axis"
                :class="{ tight: series.length > 12 }"
                text-anchor="middle"
              >{{ item.label }}</text>
            </g>
          </svg>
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

.head {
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

.chart {
  display: block;
  width: 100%;
  flex: 1;
  min-height: 240px;
}

.value {
  fill: var(--fr-muted);
  font-size: 9px;
}

.axis {
  fill: var(--fr-muted);
  font-size: 10px;
}

.axis.tight {
  font-size: 8px;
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
  text-align: right;
  font-variant-numeric: tabular-nums;
}

.pie-wrap {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 28px;
  flex: 1;
  min-height: 0;
  padding: 4px 0;
}

.pie {
  width: 240px;
  height: 240px;
  flex: 0 0 auto;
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
