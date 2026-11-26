import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import { api } from '../api'
import { toast } from '../composables/toast'
import type {
  LedgerData,
  LedgerGroup,
  LedgerOrder,
  LedgerOrderDraft,
  LedgerSettlement,
  LedgerStats,
} from '../types'
import { useWorkspace } from './workspace'

function describeError(error: unknown): string {
  return error instanceof Error ? error.message : String(error)
}

/** 分账面板状态：群组、结算结果、统计筛选；组件不直接调绑定。 */
export const useLedger = defineStore('ledger', () => {
  const groups = ref<LedgerGroup[]>([])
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

  const groupNames = computed(() => groups.value.map(group => group.name))

  function workspace() {
    return useWorkspace()
  }

  function apply(data: LedgerData): void {
    groups.value = data.groups ?? []
    years.value = data.years ?? []
    entries.value = data.entries ?? 0
  }

  /** 某个群组的成员名单；群组不存在时返回空数组。 */
  function membersOf(name: string): string[] {
    return groups.value.find(group => group.name === name)?.members ?? []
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
  function orderDoc() {
    const doc = workspace().activeDoc
    return doc.kind === 'order' && doc.order ? doc : null
  }

  function toOrder(draft: LedgerOrderDraft): LedgerOrder {
    return {
      group: draft.group,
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

  /** quiet 为真时静默保存（群组弹窗改一下就存，不弹提示）。 */
  async function saveGroups(list: LedgerGroup[], quiet = false): Promise<boolean> {
    busy.value = true
    try {
      apply(await api.saveLedgerGroups(list))
      loaded.value = true
      if (!quiet) toast('群组已保存')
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

  async function refreshStats(member: string, group: string, year: number, month: number): Promise<void> {
    try {
      stats.value = await api.ledgerStatistics(member, group, year, month)
    } catch (error) {
      toast(describeError(error), 'error')
    }
  }

  /** 每次打开都重拉：结算后历史会变，缓存容易过期；筛选条件沿用上次，首次取最新年份。 */
  async function openStats(): Promise<void> {
    statsOpen.value = true
    const current = stats.value
    await refreshStats(
      current?.member ?? '',
      current?.group ?? '',
      current ? current.year : years.value[0] ?? 0,
      current?.month ?? 0,
    )
  }

  function closeSettlement(): void {
    settlementOpen.value = false
    pending = null
  }

  return {
    groups,
    groupNames,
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
    membersOf,
    orderDoc,
    openOrder,
    saveGroups,
    settle,
    saveSettlement,
    refreshStats,
    openStats,
    closeSettlement,
  }
})
