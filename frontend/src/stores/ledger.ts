import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import { api } from '../api'
import { toast } from '../composables/toast'
import type {
  LedgerData,
  LedgerGroup,
  LedgerOrder,
  LedgerOrderDetail,
  LedgerOrderDraft,
  LedgerSettlement,
  LedgerStats,
} from '../types'
import { useWorkspace } from './workspace'

function describeError(error: unknown): string {
  return error instanceof Error ? error.message : String(error)
}

/** 今天的本地日期（YYYY-MM-DD），结算日期默认用它。 */
export function todayISO(): string {
  const now = new Date()
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`
}

/** 分账面板状态：群组、结算结果、统计筛选；组件不直接调绑定。 */
export const useLedger = defineStore('ledger', () => {
  const groups = ref<LedgerGroup[]>([])
  const years = ref<number[]>([])
  const entries = ref(0)
  const loaded = ref(false)
  const busy = ref(false)

  const settlementOpen = ref(false)
  const settlement = ref<LedgerSettlement | null>(null)
  /** 结账日期：每次打开结算弹窗都重置成今天，用户可改。 */
  const settleDate = ref(todayISO())
  const stats = ref<LedgerStats | null>(null)
  /** 统计里点开一行后的订单详情；弹窗由 App 挂载。 */
  const orderDetail = ref<LedgerOrderDetail | null>(null)
  const orderDetailOpen = ref(false)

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
      id: draft.id,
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

  /** 群组 / 统计都是编辑区里的标签页，不是弹窗；再点一次只是切回去。 */
  function openGroups(): void {
    void load()
    workspace().openGroupsTab()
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
      // 改已有订单时默认沿用它的结账日期，新订单默认今天。
      settleDate.value = doc.order.date || todayISO()
      settlementOpen.value = true
    } catch (error) {
      toast(describeError(error), 'error')
    } finally {
      busy.value = false
    }
  }

  async function saveSettlement(): Promise<void> {
    if (!pending) return
    const editing = pending.id
    busy.value = true
    try {
      const saved = await api.saveLedgerSettlement(pending, settleDate.value)
      settlement.value = saved
      apply(await api.getLedger())
      const verb = editing ? '已更新' : '已保存'
      toast(saved.saved ? `${verb} ${saved.saved} 条记录（${settleDate.value}）` : '没有需要保存的记录')
      // 保存成功就收窗：用户不必再点右上角 ×；失败时留在弹窗里改日期重试。
      closeSettlement()
      // 改的是已有订单：收起那个编辑标签页，统计页在开就顺手刷新。
      if (editing) {
        workspace().closeOrderTab(editing)
        if (workspace().docs.some(doc => doc.kind === 'stats')) await reloadStats()
      }
    } catch (error) {
      toast(describeError(error), 'error')
    } finally {
      busy.value = false
    }
  }

  /** 统计里点开一行：拉这张订单的详情，弹窗展示。 */
  async function openOrderDetail(id: string): Promise<void> {
    if (!id) {
      toast('这条记录没有订单详情', 'error')
      return
    }
    try {
      orderDetail.value = await api.getLedgerOrder(id)
      orderDetailOpen.value = true
    } catch (error) {
      toast(describeError(error), 'error')
    }
  }

  function closeOrderDetail(): void {
    orderDetailOpen.value = false
    orderDetail.value = null
  }

  /**
   * 编辑订单详情：把订单还原成订单页草稿，在新标签页里打开。
   * 共享者 / 支付者存的是名字，按当前群组名单换回下标；人已不在群里就留空重选。
   */
  function editOrderDetail(): void {
    const detail = orderDetail.value
    if (!detail) return
    if (detail.legacy) {
      toast('这条记录来自旧版本，没有商品明细，无法编辑', 'error')
      return
    }
    const members = membersOf(detail.group)
    if (!members.length) {
      toast(`群组「${detail.group}」已不存在或没有成员，无法编辑`, 'error')
      return
    }
    const draft: LedgerOrderDraft = {
      id: detail.id,
      date: detail.date,
      group: detail.group,
      payer: members.indexOf(detail.payer),
      lines: detail.lines.map(line => ({
        id: 0,
        name: line.name,
        price: line.price,
        count: line.count,
        shares: line.shares.map(name => members.indexOf(name)).filter(index => index >= 0),
      })),
    }
    closeOrderDetail()
    workspace().openOrderTab(draft)
  }

  /** 删除当前详情对应的订单（确认框由组件负责），成功后刷新统计。 */
  async function deleteOrderDetail(): Promise<boolean> {
    const detail = orderDetail.value
    if (!detail) return false
    busy.value = true
    try {
      apply(await api.deleteLedgerOrder(detail.id))
      loaded.value = true
      closeOrderDetail()
      await reloadStats()
      toast('已删除这条订单')
      return true
    } catch (error) {
      toast(describeError(error), 'error')
      return false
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

  /**
   * 切回统计页 / 重新打开时按上次的筛选条件再拉一次：结算会改历史，缓存容易过期。
   * 指定的年份被删空了就回落到「全部」，免得下拉框停在已经不存在的年份上。
   */
  async function reloadStats(): Promise<void> {
    const current = stats.value
    let year = current ? current.year : years.value[0] ?? 0
    if (year > 0 && !years.value.includes(year)) year = 0
    await refreshStats(current?.member ?? '', current?.group ?? '', year, current?.month ?? 0)
  }

  /** 统计是编辑区里的标签页，不是弹窗；打开后立刻按上次的筛选条件拉数据。 */
  async function openStats(): Promise<void> {
    workspace().openStatsTab()
    await reloadStats()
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
    settlementOpen,
    settlement,
    settleDate,
    stats,
    orderDetail,
    orderDetailOpen,
    load,
    membersOf,
    orderDoc,
    openOrder,
    openGroups,
    saveGroups,
    settle,
    saveSettlement,
    openOrderDetail,
    closeOrderDetail,
    editOrderDetail,
    deleteOrderDetail,
    refreshStats,
    reloadStats,
    openStats,
    closeSettlement,
  }
})
