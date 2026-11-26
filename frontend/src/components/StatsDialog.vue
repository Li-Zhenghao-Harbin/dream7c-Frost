<script setup lang="ts">
import { computed } from 'vue'

import { useLedger } from '../stores/ledger'
import BaseModal from './BaseModal.vue'

const ledger = useLedger()

const stats = computed(() => ledger.stats)
const months = computed(() => stats.value?.months ?? Array.from({ length: 12 }, () => '0.00'))
const values = computed(() => months.value.map(value => Number(value) || 0))
const max = computed(() => Math.max(1, ...values.value))
const total = computed(() => stats.value?.total ?? '0.00')
const empty = computed(() => stats.value?.empty ?? true)

const SLOT = 46
const BAR = 24
const BASE = 170
const PLOT = 140

/** 每月柱子的高度；0 也留 1 px 细线，看得出「这个月没有」。 */
function barHeight(value: number): number {
  if (value <= 0) return 1
  return Math.max(3, (value / max.value) * PLOT)
}

function barX(index: number): number {
  return 30 + index * SLOT + (SLOT - BAR) / 2
}

function barY(value: number): number {
  return BASE - barHeight(value)
}

function label(value: number): string {
  return Number(value.toFixed(0)).toLocaleString('zh-CN')
}

function pickMember(event: Event): void {
  const member = (event.target as HTMLSelectElement).value
  void ledger.refreshStats(member, stats.value?.year ?? 0)
}

function pickYear(event: Event): void {
  const year = Number((event.target as HTMLSelectElement).value)
  void ledger.refreshStats(stats.value?.member ?? '', year)
}
</script>

<template>
  <BaseModal v-if="stats" title="统计" wide @close="ledger.statsOpen = false">
    <div class="top">
      <label class="field">
        <span>成员</span>
        <select class="fr-select" :value="stats.member" @change="pickMember">
          <option v-for="name in stats.members" :key="name" :value="name">{{ name }}</option>
        </select>
      </label>
      <label class="field">
        <span>年份</span>
        <select class="fr-select" :value="stats.year" :disabled="!stats.years.length" @change="pickYear">
          <option v-if="!stats.years.length" :value="0">—</option>
          <option v-for="year in stats.years" :key="year" :value="year">{{ year }}</option>
        </select>
      </label>
      <span class="spacer" />
      <span class="total">合计 ¥{{ total }}</span>
    </div>

    <p v-if="empty" class="empty">暂无历史数据</p>
    <svg v-else class="chart" viewBox="0 0 600 205" role="img" aria-label="月度支出">
      <line x1="30" :y1="BASE" x2="590" :y2="BASE" stroke="var(--fr-border)" />
      <line x1="30" :y1="BASE - PLOT / 2" x2="590" :y2="BASE - PLOT / 2" stroke="var(--fr-border)" stroke-dasharray="3 4" />
      <line x1="30" y1="30" x2="590" y2="30" stroke="var(--fr-border)" stroke-dasharray="3 4" />
      <g v-for="(value, index) in values" :key="index">
        <rect
          :x="barX(index)"
          :y="barY(value)"
          :width="BAR"
          :height="barHeight(value)"
          rx="3"
          :fill="value > 0 ? 'var(--fr-primary)' : 'var(--fr-border)'"
        >
          <title>{{ index + 1 }} 月：¥{{ months[index] }}</title>
        </rect>
        <text
          v-if="value > 0"
          :x="barX(index) + BAR / 2"
          :y="barY(value) - 5"
          class="value"
          text-anchor="middle"
        >{{ label(value) }}</text>
        <text :x="barX(index) + BAR / 2" :y="BASE + 16" class="month" text-anchor="middle">{{ index + 1 }}</text>
      </g>
    </svg>

    <template #footer>
      <button class="fr-btn" type="button" @click="ledger.statsOpen = false">关闭</button>
    </template>
  </BaseModal>
</template>

<style scoped>
.top {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 10px;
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
  min-width: 120px;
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

.chart {
  display: block;
  width: 100%;
  height: 220px;
}

.value {
  fill: var(--fr-muted);
  font-size: 9px;
}

.month {
  fill: var(--fr-muted);
  font-size: 10px;
}

.empty {
  margin: 0;
  padding: 54px 0;
  color: var(--fr-faint);
  font-size: 12.5px;
  text-align: center;
}
</style>
