<script setup lang="ts">
import { computed, ref } from 'vue'

import { useLedger } from '../stores/ledger'
import { useWorkspace, type DocState } from '../stores/workspace'
import { toast } from '../composables/toast'
import ShareDialog from './ShareDialog.vue'

const props = defineProps<{ doc: DocState }>()

const ledger = useLedger()
const workspace = useWorkspace()

const order = computed(() => props.doc.order)
const memberCount = computed(() => ledger.members.length)

/** 正在编辑共享者的行下标；null 表示弹窗没开。 */
const shareAt = ref<number | null>(null)
const shareSelected = computed(() =>
  shareAt.value === null ? [] : order.value?.lines[shareAt.value]?.shares ?? [],
)

const total = computed(() => {
  const lines = order.value?.lines ?? []
  return lines.reduce((sum, line) => sum + (Number(line.price) || 0) * (line.count || 0), 0)
})

function money(value: number): string {
  return value.toFixed(2)
}

function sharesLabel(line: { shares: number[] }): string {
  const names = line.shares.map(index => ledger.members[index]).filter(Boolean)
  return names.length ? names.join('、') : '选择成员'
}

function addLine(): void {
  if (!order.value) return
  workspace.addOrderLine(order.value)
}

function removeLine(index: number): void {
  if (!order.value) return
  order.value.lines.splice(index, 1)
  if (!order.value.lines.length) workspace.addOrderLine(order.value)
}

function openShares(index: number): void {
  if (!memberCount.value) {
    toast('请先在「群组」里添加成员', 'error')
    return
  }
  shareAt.value = index
}

function confirmShares(picked: number[]): void {
  if (shareAt.value === null || !order.value) return
  const line = order.value.lines[shareAt.value]
  if (line) line.shares = picked
  shareAt.value = null
}

function setPayer(event: Event): void {
  if (!order.value) return
  order.value.payer = Number((event.target as HTMLSelectElement).value)
}
</script>

<template>
  <div class="sheet" :class="{ empty: memberCount === 0 }">
    <div class="head">
      <label class="payer">
        <span>支付者</span>
        <select class="fr-select" :value="order?.payer ?? -1" @change="setPayer">
          <option :value="-1">未选择支付者</option>
          <option v-for="(name, index) in ledger.members" :key="name" :value="index">{{ name }}</option>
        </select>
      </label>
      <span class="spacer" />
      <button class="fr-btn ghost small" type="button" @click="ledger.groupOpen = true">管理群组</button>
      <button class="fr-btn small" type="button" @click="addLine">添加行</button>
    </div>

    <p v-if="!memberCount" class="hint">先在「群组」里添加成员，再填写订单</p>

    <div v-else class="table-wrap">
      <div class="grid head-row">
        <span>商品名</span>
        <span>价格</span>
        <span>数目</span>
        <span>共享者</span>
        <span />
      </div>
      <div
        v-for="(line, index) in order?.lines ?? []"
        :key="line.id"
        class="grid row"
      >
        <input v-model="line.name" class="cell" type="text" placeholder="商品名" />
        <input v-model="line.price" class="cell num" type="text" inputmode="decimal" placeholder="0.00" />
        <input v-model.number="line.count" class="cell num" type="number" min="0" step="1" />
        <button class="share-btn" type="button" :title="sharesLabel(line)" @click="openShares(index)">
          {{ sharesLabel(line) }}
        </button>
        <button class="row-del" type="button" title="删除这一行" @click="removeLine(index)">
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M6 6l12 12M18 6L6 18" stroke-linecap="round" />
          </svg>
        </button>
      </div>
    </div>

    <div class="foot">
      <span>共 {{ order?.lines.length ?? 0 }} 项</span>
      <span class="sep" />
      <span>合计 ¥{{ money(total) }}</span>
    </div>

    <ShareDialog
      v-if="shareAt !== null"
      :members="ledger.members"
      :selected="shareSelected"
      @confirm="confirmShares"
      @close="shareAt = null"
    />
  </div>
</template>

<style scoped>
.sheet {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  background: var(--fr-surface);
}

.head {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--fr-border);
  flex: 0 0 auto;
}

.payer {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--fr-muted);
  font-size: 12.5px;
}

.payer span {
  white-space: nowrap;
}

.payer select {
  min-width: 150px;
}

.spacer {
  flex: 1;
}

.small {
  height: 26px;
  padding: 0 11px;
  font-size: 12px;
}

.hint {
  margin: 22px 0 0;
  color: var(--fr-faint);
  font-size: 12.5px;
  text-align: center;
}

.table-wrap {
  flex: 1;
  min-height: 0;
  padding: 8px 16px 12px;
  overflow: auto;
}

.grid {
  display: grid;
  grid-template-columns: minmax(140px, 1.4fr) 104px 76px minmax(180px, 1.8fr) 30px;
  align-items: center;
  gap: 8px;
  min-width: 560px;
}

.head-row span:nth-child(2),
.head-row span:nth-child(3) {
  text-align: right;
}

.head-row {
  position: sticky;
  top: 0;
  z-index: 1;
  height: 30px;
  padding: 0 6px;
  border-bottom: 1px solid var(--fr-border);
  background: var(--fr-surface-alt);
  color: var(--fr-muted);
  font-size: 11.5px;
  font-weight: 600;
}

.row {
  padding: 3px 6px;
  border-bottom: 1px solid var(--fr-border);
}

.row:hover {
  background: var(--fr-surface-alt);
}

.cell {
  height: 28px;
  padding: 0 8px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--fr-text);
  font-size: 12.5px;
  font-family: inherit;
}

.cell:hover {
  border-color: var(--fr-border);
}

.cell:focus {
  border-color: var(--fr-primary);
  outline: none;
  background: var(--fr-surface);
  box-shadow: 0 0 0 3px var(--fr-primary-ring);
}

.cell.num {
  text-align: right;
  font-variant-numeric: tabular-nums;
}

.share-btn {
  height: 28px;
  padding: 0 8px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--fr-text);
  font-size: 12.5px;
  text-align: left;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  cursor: pointer;
}

.share-btn:hover {
  border-color: var(--fr-border);
  background: var(--fr-surface);
  color: var(--fr-primary-dark);
}

.row-del {
  display: grid;
  place-items: center;
  width: 26px;
  height: 26px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--fr-muted);
  cursor: pointer;
}

.row-del:hover {
  background: var(--fr-danger-soft);
  color: var(--fr-danger);
}

.foot {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 34px;
  padding: 0 16px;
  border-top: 1px solid var(--fr-border);
  background: var(--fr-surface-alt);
  color: var(--fr-muted);
  font-size: 12px;
  flex: 0 0 auto;
}

.sep {
  width: 1px;
  height: 12px;
  background: var(--fr-border);
}
</style>
