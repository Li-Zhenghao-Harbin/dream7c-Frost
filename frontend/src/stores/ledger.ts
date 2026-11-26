import { defineStore } from 'pinia'
import { ref } from 'vue'

import { api } from '../api'
import { toast } from '../composables/toast'
import type { LedgerData, LedgerOrder, LedgerOrderDraft, LedgerSettlement, LedgerStats } from '../types'
import { useWorkspace, type DocState } from './workspace'

function describeError(error: unknown): string {
  return error instanceof Error ? error.message : String(error)
}

/** 分账面板状态：群组成员、结算结果、统计筛选；组件不直接调绑定。 */
export const useLedger = defineStore('ledger', () => {
  const members = ref<string[]>([])
  const years = ref<number[]>([])
  const entries = ref(0)
  const loaded = ref(false)
  const busy = ref(false)

  const groupOpen = ref(false)
  const settlementOpen = ref(false)
  const settlement = ref<LedgerSettlement | null>(null)
  const statsOpen = ref(false)
  const stats = ref<LedgerStats | null>(null)

  /** 结算弹窗里「保存到历史」要用同一份输入，避免保存时页面已被改过。 */
  let pending: LedgerOrder | null = null

  function workspace() {
    return useWorkspace()
  }

  function apply(data: LedgerData): void {
    members.value = data.members ?? []
    years.value = data.years ?? []
    entries.value = data.entries ?? 0
  }

  async function load(force = false): Promise<void> {
    if (loaded.value && !force) return
    try {
      apply(await api.getLedger())
      loaded.value = true
    } catch (error) {
      toast(describeError(error), 'error')
    }
  }

  /** 当前活动标签若是订单页就返回它，否则 null。 */
  function orderDoc(): DocState | null {
    const doc = workspace().activeDoc
    return doc.kind === 'order' && doc.order ? doc : null
  }

  function toOrder(draft: LedgerOrderDraft): LedgerOrder {
    return {
      payer: draft.payer,
      lines: draft.lines.map(line => ({
        name: line.name.trim(),
        price: line.price.trim(),
        count: line.count,
        shares: [...line.shares],
      })),
    }
  }

  function openOrder(): void {
    workspace().openOrderTab()
  }

  async function saveMembers(list: string[]): Promise<boolean> {
    busy.value = true
    try {
      apply(await api.saveLedgerMembers(list))
      loaded.value = true
      toast('群组已保存')
      return true
    } catch (error) {
      toast(describeError(error), 'error')
      return false
    } finally {
      busy.value = false
    }
  }

  async function settle(): Promise<void> {
    const doc = orderDoc()
    if (!doc || !doc.order) {
      toast('请先打开一个订单页', 'error')
      return
    }
    const order = toOrder(doc.order)
    busy.value = true
    try {
      settlement.value = await api.settleLedgerOrder(order)
      pending = order
      settlementOpen.value = true
    } catch (error) {
      toast(describeError(error), 'error')
    } finally {
      busy.value = false
    }
  }

  async function saveSettlement(): Promise<void> {
    if (!pending) return
    busy.value = true
    try {
      const saved = await api.saveLedgerSettlement(pending)
      settlement.value = saved
      apply(await api.getLedger())
      toast(saved.saved ? `已保存 ${saved.saved} 条记录` : '没有需要保存的记录')
    } catch (error) {
      toast(describeError(error), 'error')
    } finally {
      busy.value = false
    }
  }

  async function refreshStats(member: string, year: number): Promise<void> {
    try {
      stats.value = await api.ledgerStatistics(member, year)
    } catch (error) {
      toast(describeError(error), 'error')
    }
  }

  async function openStats(): Promise<void> {
    statsOpen.value = true
    if (!stats.value) await refreshStats('', 0)
  }

  function closeSettlement(): void {
    settlementOpen.value = false
    pending = null
  }

  return {
    members,
    years,
    entries,
    loaded,
    busy,
    groupOpen,
    settlementOpen,
    settlement,
    statsOpen,
    stats,
    load,
    orderDoc,
    openOrder,
    saveMembers,
    settle,
    saveSettlement,
    refreshStats,
    openStats,
    closeSettlement,
  }
})
