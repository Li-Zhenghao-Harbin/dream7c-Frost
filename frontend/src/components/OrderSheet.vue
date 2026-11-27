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
/** 群组被删掉后订单里留的名字就不合法了，这里统一回落成空，逼用户重新选。 */
const groupName = computed(() => {
  const name = order.value?.group ?? ''
  return ledger.groupNames.includes(name) ? name : ''
})
const members = computed(() => ledger.membersOf(groupName.value))
const memberCount = computed(() => members.value.length)

/** 四列宽度可以拖，按 px 存 localStorage，下次打开沿用。 */
const COLS = ['name', 'price', 'count', 'shares'] as const
type ColKey = (typeof COLS)[number]

const COL_LABEL: Record<ColKey, string> = {
  name: '商品名',
  price: '价格',
  count: '数目',
  shares: '共享者',
}

const COL_DEFAULT: Record<ColKey, number> = { name: 220, price: 96, count: 76, shares: 260 }
const COL_MIN: Record<ColKey, number> = { name: 120, price: 64, count: 56, shares: 110 }
const COL_MAX = 640
const COL_KEY = 'frost.orderColumns'

function readWidths(): Record<ColKey, number> {
  const out = { ...COL_DEFAULT }
  try {
    const raw = localStorage.getItem(COL_KEY)
    if (!raw) return out
    const saved = JSON.parse(raw) as Partial<Record<ColKey, number>>
    COLS.forEach(key => {
      const value = Number(saved[key])
      if (Number.isFinite(value) && value >= COL_MIN[key] && value <= COL_MAX) out[key] = Math.round(value)
    })
  } catch {
    // 本地存储不可用 / 内容坏了就用默认宽度
  }
  return out
}

const widths = ref(readWidths())
const gridStyle = computed(() => ({
  gridTemplateColumns: `${widths.value.name}px ${widths.value.price}px ${widths.value.count}px ${widths.value.shares}px 30px`,
}))

function startResize(event: MouseEvent, key: ColKey): void {
  event.preventDefault()
  const startX = event.clientX
  const startWidth = widths.value[key]
  const move = (moveEvent: MouseEvent) => {
    const next = Math.min(COL_MAX, Math.max(COL_MIN[key], startWidth + moveEvent.clientX - startX))
    widths.value = { ...widths.value, [key]: next }
  }
  const stop = () => {
    document.removeEventListener('mousemove', move)
    document.removeEventListener('mouseup', stop)
    try {
      localStorage.setItem(COL_KEY, JSON.stringify(widths.value))
    } catch {
      // 存不了就算了，不影响本次拖动
    }
  }
  document.addEventListener('mousemove', move)
  document.addEventListener('mouseup', stop)
}

/** 正在编辑共享者的行下标；null 表示弹窗没开。 */
const shareAt = ref<number | null>(null)
const shareSelected = computed(() =>
  shareAt.value === null ? [] : order.value?.lines[shareAt.value]?.shares ?? [],
)

/** 合计按分累加，避免 0.1 × 3 这类浮点误差；最终金额仍以后端 decimal 为准。 */
const total = computed(() => {
  const lines = order.value?.lines ?? []
  const cents = lines.reduce(
    (sum, line) => sum + Math.round((Number(line.price) || 0) * 100) * (line.count || 0),
    0,
  )
  return cents / 100
})

function money(value: number): string {
  return value.toFixed(2)
}

function sharesLabel(line: { shares: number[] }): string {
  const names = line.shares.map(index => members.value[index]).filter(Boolean)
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

/** 换群组等于换一份名单：支付者与共享者下标全部失效，必须重选。 */
function setGroup(event: Event): void {
  if (!order.value) return
  const name = (event.target as HTMLSelectElement).value
  order.value.group = name
  order.value.payer = -1
  order.value.lines.forEach(line => {
    line.shares = []
  })
}

function openShares(index: number): void {
  if (!memberCount.value) {
    toast('这个群组还没有成员，请先在「群组」里添加', 'error')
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
  <div class="sheet">
    <div class="head">
      <label class="field">
        <span>群组</span>
        <select class="fr-select" :value="groupName" @change="setGroup">
          <option value="">未选择群组</option>
          <option v-for="name in ledger.groupNames" :key="name" :value="name">{{ name }}</option>
        </select>
      </label>
      <label class="field">
        <span>支付者</span>
        <select
          class="fr-select"
          :value="order?.payer ?? -1"
          :disabled="!memberCount"
          @change="setPayer"
        >
          <option :value="-1">未选择支付者</option>
          <option v-for="(name, index) in members" :key="name" :value="index">{{ name }}</option>
        </select>
      </label>
      <span class="spacer" />
      <button class="fr-btn primary small" type="button" @click="ledger.settle()">结算</button>
      <button class="fr-btn small" type="button" :disabled="!memberCount" @click="addLine">添加行</button>
    </div>

    <p v-if="!ledger.groups.length" class="hint">先在「群组」里新建一个群组，再填写订单</p>
    <p v-else-if="!groupName" class="hint">先选择群组，再填写订单</p>
    <p v-else-if="!memberCount" class="hint">群组「{{ groupName }}」还没有成员，先到「群组」里添加</p>

    <div v-else class="table-wrap">
      <div class="grid head-row" :style="gridStyle">
        <span v-for="key in COLS" :key="key">
          {{ COL_LABEL[key] }}
          <i class="rz" role="separator" :title="`拖动调整${COL_LABEL[key]}列宽`" @mousedown="startResize($event, key)" />
        </span>
        <span />
      </div>
      <div
        v-for="(line, index) in order?.lines ?? []"
        :key="line.id"
        class="grid row"
        :style="gridStyle"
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

    <div v-if="memberCount" class="foot">
      <span>共 {{ order?.lines.length ?? 0 }} 项</span>
      <span class="sep" />
      <span>合计 {{ money(total) }}</span>
    </div>

    <ShareDialog
      v-if="shareAt !== null"
      :members="members"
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
  gap: 14px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--fr-border);
  flex: 0 0 auto;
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
  min-width: 132px;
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
  align-items: center;
  gap: 8px;
  width: fit-content;
  min-width: 100%;
}

/* 列头统一左对齐，数字列只在单元格里右对齐。 */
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
  text-align: left;
}

/* 列头文字本身不撑高，右侧留出拖拽条的位置；左侧 8px 与单元格内边距对齐。 */
.head-row > span {
  position: relative;
  display: flex;
  align-items: center;
  height: 100%;
  padding: 0 10px 0 8px;
  overflow: hidden;
  white-space: nowrap;
}

.rz {
  position: absolute;
  top: -6px;
  right: -5px;
  width: 11px;
  height: 42px;
  cursor: col-resize;
}

.rz::after {
  content: '';
  display: block;
  width: 1px;
  height: 18px;
  margin: 12px auto 0;
  background: transparent;
}

.rz:hover::after {
  background: var(--fr-primary);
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
  text-align: left;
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
