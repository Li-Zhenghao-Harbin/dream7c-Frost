<script setup lang="ts">
/**
 * 分账 · 订单详情（弹窗）。
 * 统计的「订单」视图点开一行就打开它：摘要 + 商品明细 + 每人应付，
 * 底栏可以删除这张订单，或者把订单还原到新标签页里改。
 */
import { computed } from 'vue'

import { askConfirm } from '../composables/confirm'
import { useLedger } from '../stores/ledger'
import BaseModal from './BaseModal.vue'

const ledger = useLedger()

const detail = computed(() => ledger.orderDetail)
const lines = computed(() => detail.value?.lines ?? [])
const rows = computed(() => detail.value?.rows ?? [])

/** 小计按分累加，和后端 decimal 的口径一致。 */
function lineCents(line: { price: string; count: number }): number {
  return Math.round((Number(line.price) || 0) * 100) * (line.count || 0)
}

function lineTotal(line: { price: string; count: number }): string {
  return (lineCents(line) / 100).toFixed(2)
}

/** 记进历史的条数：应付 > 0 的人才有记录，支付者为 0 时也不写。 */
const savedRows = computed(() => rows.value.filter(row => Number(row.amount) > 0).length)

async function remove(): Promise<void> {
  const value = detail.value
  if (!value) return
  const ok = await askConfirm({
    title: '删除订单？',
    message: `${value.date} 的这张订单会连同它的 ${savedRows.value} 条历史记录一起删除，无法撤销。`,
    confirmText: '删除',
    danger: true,
  })
  if (ok) await ledger.deleteOrderDetail()
}
</script>

<template>
  <BaseModal v-if="detail" title="订单详情" wide @close="ledger.closeOrderDetail()">
    <div class="summary">
      <div class="cell">
        <span class="label">群组</span>
        <span class="value">{{ detail.group || '—' }}</span>
      </div>
      <div class="cell">
        <span class="label">支付者</span>
        <span class="value">{{ detail.payer || '—' }}</span>
      </div>
      <div class="cell">
        <span class="label">总金额</span>
        <span class="value money">{{ detail.total }}</span>
      </div>
      <div class="cell">
        <span class="label">结账日期</span>
        <span class="value money">{{ detail.date }}</span>
      </div>
    </div>

    <div class="block">
      <h3>商品明细</h3>
      <div v-if="detail.legacy" class="legacy">
        这条记录来自旧版本，没有商品明细；只能删除，无法编辑。
      </div>
      <div v-else class="table items">
        <div class="grid items head">
          <span>商品名</span>
          <span>单价</span>
          <span>数目</span>
          <span>小计</span>
          <span>共享者</span>
        </div>
        <div v-for="(line, index) in lines" :key="index" class="grid items body-row">
          <span class="name">{{ line.name || '（未命名）' }}</span>
          <span class="num">{{ line.price }}</span>
          <span class="num">{{ line.count }}</span>
          <span class="num">{{ lineTotal(line) }}</span>
          <span class="shares">{{ line.shares.join('、') || '—' }}</span>
        </div>
      </div>
    </div>

    <div class="block">
      <h3>每人应付</h3>
      <div class="table">
        <div class="grid head pays">
          <span>成员</span>
          <span>应付</span>
        </div>
        <div v-for="row in rows" :key="row.member" class="grid body-row pays">
          <span class="member">
            {{ row.member }}
            <span v-if="row.payer" class="tag">支付者</span>
          </span>
          <span class="amount money" :class="{ zero: row.amount === '0.00' }">
            {{ row.amount === '0.00' ? '无需支付' : row.amount }}
          </span>
        </div>
      </div>
    </div>

    <template #footer>
      <button class="fr-btn danger" type="button" :disabled="ledger.busy" @click="remove">删除</button>
      <span class="spacer" />
      <button
        class="fr-btn primary"
        type="button"
        :disabled="detail.legacy"
        :title="detail.legacy ? '旧版本记录没有商品明细，无法编辑' : '在新标签页里修改这张订单'"
        @click="ledger.editOrderDetail()"
      >编辑</button>
    </template>
  </BaseModal>
</template>

<style scoped>
.summary {
  display: flex;
  gap: 10px;
  margin-bottom: 14px;
}

.cell {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px 12px;
  border: 1px solid var(--fr-border);
  border-radius: 8px;
  background: var(--fr-surface-alt);
}

.label {
  color: var(--fr-muted);
  font-size: 11.5px;
}

.value {
  color: var(--fr-text);
  font-size: 14px;
  font-weight: 600;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.money {
  font-variant-numeric: tabular-nums;
}

.block + .block {
  margin-top: 14px;
}

.block h3 {
  margin: 0 0 6px;
  color: var(--fr-muted);
  font-size: 11.5px;
  font-weight: 600;
}

.legacy {
  padding: 12px;
  border: 1px dashed var(--fr-border-strong);
  border-radius: 8px;
  color: var(--fr-faint);
  font-size: 12.5px;
}

.table {
  border: 1px solid var(--fr-border);
  border-radius: 8px;
  overflow: hidden;
}

.grid {
  display: grid;
  align-items: center;
  gap: 8px;
  padding: 0 12px;
  min-height: 32px;
  font-size: 12.5px;
}

.grid.pays {
  grid-template-columns: 1fr 120px;
}

/* 商品明细：商品名 / 单价 / 数目 / 小计 / 共享者 */
.grid.items {
  grid-template-columns: minmax(0, 1.4fr) 90px 64px 100px minmax(0, 2fr);
}

.head {
  background: var(--fr-surface-alt);
  text-align: left;
  color: var(--fr-muted);
  font-size: 11.5px;
  font-weight: 600;
  border-bottom: 1px solid var(--fr-border);
}

.body-row + .body-row {
  border-top: 1px solid var(--fr-border);
}

.name,
.member {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  color: var(--fr-text);
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.num {
  color: var(--fr-text);
  text-align: left;
  font-variant-numeric: tabular-nums;
}

.shares {
  color: var(--fr-muted);
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.tag {
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--fr-primary-soft);
  color: var(--fr-primary-dark);
  font-size: 10.5px;
  flex: 0 0 auto;
}

/* 应付列与列头都左对齐，和结算弹窗、统计明细一个口径 */
.amount {
  color: var(--fr-text);
  text-align: left;
  font-variant-numeric: tabular-nums;
}

.zero {
  color: var(--fr-faint);
}

.spacer {
  flex: 1;
}
</style>
