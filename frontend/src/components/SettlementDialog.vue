<script setup lang="ts">
import { computed } from 'vue'

import { useLedger } from '../stores/ledger'
import BaseModal from './BaseModal.vue'

const ledger = useLedger()

const settlement = computed(() => ledger.settlement)
const saved = computed(() => (settlement.value?.saved ?? 0) > 0)
</script>

<template>
  <BaseModal v-if="settlement" title="结算" wide @close="ledger.closeSettlement()">
    <div class="summary">
      <div class="cell">
        <span class="label">群组</span>
        <span class="value">{{ settlement.group }}</span>
      </div>
      <div class="cell">
        <span class="label">支付者</span>
        <span class="value">{{ settlement.payer }}</span>
      </div>
      <div class="cell">
        <span class="label">总金额</span>
        <span class="value money">{{ settlement.total }}</span>
      </div>
      <div class="cell">
        <span class="label">结账日期</span>
        <input
          v-model="ledger.settleDate"
          class="fr-input date"
          type="date"
          :disabled="saved || ledger.busy"
        />
      </div>
    </div>

    <div class="table">
      <div class="grid head">
        <span>成员</span>
        <span>应付</span>
      </div>
      <div v-for="row in settlement.rows" :key="row.member" class="grid body-row">
        <span class="member">
          {{ row.member }}
          <span v-if="row.payer" class="tag">支付者</span>
        </span>
        <span class="amount money" :class="{ zero: row.amount === '0.00' }">
          {{ row.amount === '0.00' ? '无需支付' : row.amount }}
        </span>
      </div>
    </div>

    <template #footer>
      <button
        class="fr-btn primary"
        type="button"
        :disabled="saved || ledger.busy || !ledger.settleDate"
        @click="ledger.saveSettlement()"
      >
        {{ saved ? '已保存到历史' : '保存到历史' }}
      </button>
    </template>
  </BaseModal>
</template>

<style scoped>
.summary {
  display: flex;
  gap: 10px;
  margin-bottom: 12px;
}

.cell {
  flex: 1;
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
}

.money {
  font-variant-numeric: tabular-nums;
}

/* 日期框与旁边三格的数值同一视觉层级：去掉输入框的边框厚度，只留内容 */
.cell .date {
  height: 24px;
  padding: 0 6px;
  border-color: transparent;
  background: transparent;
  color: var(--fr-text);
  font-size: 13px;
  font-weight: 600;
}

.cell .date:hover,
.cell .date:focus {
  border-color: var(--fr-border);
  background: var(--fr-surface);
}

.cell .date:disabled {
  color: var(--fr-muted);
}

.table {
  border: 1px solid var(--fr-border);
  border-radius: 8px;
  overflow: hidden;
}

.grid {
  display: grid;
  grid-template-columns: 1fr 120px;
  align-items: center;
  gap: 8px;
  padding: 0 12px;
  min-height: 32px;
  font-size: 12.5px;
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

.member {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--fr-text);
}

.tag {
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--fr-primary-soft);
  color: var(--fr-primary-dark);
  font-size: 10.5px;
}

/* 应付列与列头一样左对齐，和统计明细表的口径一致 */
.amount {
  text-align: left;
}

.zero {
  color: var(--fr-faint);
}
</style>
