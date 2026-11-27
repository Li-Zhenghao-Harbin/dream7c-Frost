<script setup lang="ts">
/**
 * 分账 · 群组页（编辑区里的标签页，不是弹窗）。
 * 左栏群组列表，右栏当前群组的名称与成员；改动即时保存，没有确定 / 取消。
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'

import { askConfirm } from '../composables/confirm'
import { toast } from '../composables/toast'
import { useLedger } from '../stores/ledger'
import type { DocState } from '../stores/workspace'
import type { LedgerGroup } from '../types'

defineProps<{ doc: DocState }>()

const ledger = useLedger()

/** 本地编辑副本，改一下就落盘；页面没有「确定 / 取消」的取舍。 */
const draft = ref<LedgerGroup[]>(
  ledger.groups.map(group => ({ name: group.name, members: [...group.members] })),
)
const active = ref(0)
const name = ref('')
/** 群组名空或重名时不落盘，输入框标红提示。 */
const invalid = ref(false)

const current = computed<LedgerGroup | null>(() => draft.value[active.value] ?? null)

let timer: ReturnType<typeof setTimeout> | undefined

/** 首次进入时 store 可能还在读盘，读完把空列表补上（用户已经动过就不覆盖）。 */
const synced = ref(ledger.groups.length > 0)
watch(
  () => ledger.groups.length,
  () => {
    if (synced.value) return
    synced.value = true
    if (draft.value.length) return
    draft.value = ledger.groups.map(group => ({ name: group.name, members: [...group.members] }))
  },
)

function nextGroupName(): string {
  const used = new Set(draft.value.map(group => group.name))
  let n = draft.value.length + 1
  while (used.has(`群组 ${n}`)) n += 1
  return `群组 ${n}`
}

/** 名称合法才写盘：空名、重名都只标红，等用户改好再自动保存。 */
async function persist(): Promise<void> {
  window.clearTimeout(timer)
  const names = draft.value.map(group => group.name.trim())
  if (names.some(value => !value) || new Set(names).size !== names.length) {
    invalid.value = true
    return
  }
  invalid.value = false
  await ledger.saveGroups(draft.value, true)
}

/** 改名走防抖，避免每敲一个字都写文件。 */
function rename(): void {
  window.clearTimeout(timer)
  timer = setTimeout(() => void persist(), 320)
}

function addGroup(): void {
  draft.value.push({ name: nextGroupName(), members: [] })
  active.value = draft.value.length - 1
  name.value = ''
  void persist()
}

async function removeGroup(): Promise<void> {
  const group = current.value
  if (!group) return
  const ok = await askConfirm({
    title: '删除群组',
    message: `确定删除群组「${group.name}」吗？它的成员名单会一起删掉，订单页里选中这个群组的地方会失效。`,
    confirmText: '删除',
    danger: true,
    hideCancel: true,
  })
  if (!ok) return
  draft.value.splice(active.value, 1)
  if (active.value >= draft.value.length) active.value = draft.value.length - 1
  if (active.value < 0) active.value = 0
  await persist()
}

function addMember(): void {
  const group = current.value
  if (!group) return
  const value = name.value.trim()
  if (!value) return
  if (group.members.includes(value)) {
    toast('成员已存在', 'error')
    return
  }
  group.members.push(value)
  name.value = ''
  void persist()
}

function removeMember(index: number): void {
  const group = current.value
  if (!group) return
  group.members.splice(index, 1)
  void persist()
}

/** 关标签前把还在防抖里的改名补存一次，避免最后一秒的输入丢掉。 */
onBeforeUnmount(() => {
  window.clearTimeout(timer)
  const names = draft.value.map(group => group.name.trim())
  if (names.some(value => !value) || new Set(names).size !== names.length) return
  void ledger.saveGroups(draft.value, true)
})
</script>

<template>
  <div class="sheet">
    <aside class="side">
      <ul v-if="draft.length" class="group-list">
        <li
          v-for="(group, index) in draft"
          :key="index"
          :class="{ on: index === active }"
          @click="active = index; invalid = false"
        >
          <span class="gname">{{ group.name }}</span>
          <span class="count">{{ group.members.length }}</span>
        </li>
      </ul>
      <p v-else class="side-empty">还没有群组</p>
      <button class="fr-btn ghost small new" type="button" @click="addGroup">
        <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M12 5v14M5 12h14" stroke-linecap="round" />
        </svg>
        新建群组
      </button>
    </aside>

    <section v-if="current" class="detail">
      <div class="title">
        <input
          v-model="current.name"
          class="fr-input grow"
          :class="{ bad: invalid }"
          type="text"
          placeholder="群组名称"
          @input="rename"
        />
        <button class="fr-icon-btn tiny" type="button" title="删除群组" @click="removeGroup">
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M4 7h16M9 7V5h6v2M6 7l1 13h10l1-13" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
        </button>
      </div>

      <p class="tip">共 {{ current.members.length }} 人</p>
      <ul v-if="current.members.length" class="members">
        <li v-for="(member, index) in current.members" :key="member">
          <span class="name">{{ member }}</span>
          <button class="fr-icon-btn tiny" type="button" title="移除" @click="removeMember(index)">
            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M6 6l12 12M18 6L6 18" stroke-linecap="round" />
            </svg>
          </button>
        </li>
      </ul>
      <p v-else class="empty">还没有成员</p>

      <div class="add">
        <input
          v-model="name"
          class="fr-input"
          type="text"
          placeholder="成员姓名"
          @keydown.enter.prevent="addMember"
        />
        <button class="fr-btn" type="button" @click="addMember">添加</button>
      </div>
    </section>

    <section v-else class="detail blank">点左侧「新建群组」开始</section>
  </div>
</template>

<style scoped>
.sheet {
  display: grid;
  grid-template-columns: 200px minmax(0, 1fr);
  gap: 16px;
  flex: 1;
  min-height: 0;
  padding: 14px 16px 16px;
  background: var(--fr-surface);
}

.side {
  display: flex;
  flex-direction: column;
  min-height: 0;
  padding-right: 14px;
  border-right: 1px solid var(--fr-border);
}

.group-list {
  flex: 1;
  min-height: 0;
  margin: 0 0 8px;
  padding: 0;
  overflow: auto;
  list-style: none;
}

.group-list li {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 32px;
  padding: 0 8px 0 10px;
  border-radius: 7px;
  color: var(--fr-text);
  font-size: 12.5px;
  cursor: pointer;
}

.group-list li:hover {
  background: var(--fr-surface-alt);
}

.group-list li.on {
  background: var(--fr-primary-tint);
  color: var(--fr-primary-dark);
  font-weight: 600;
}

.gname {
  flex: 1;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.count {
  color: var(--fr-muted);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}

.group-list li.on .count {
  color: var(--fr-primary-dark);
}

.new {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  width: 100%;
  height: 28px;
  flex: 0 0 auto;
}

.detail {
  display: flex;
  flex-direction: column;
  min-height: 0;
  padding: 2px 0 0;
}

.title {
  display: flex;
  align-items: center;
  gap: 6px;
}

.grow {
  flex: 1;
}

.bad {
  border-color: var(--fr-danger);
}

.tip {
  margin: 8px 0 6px;
  color: var(--fr-muted);
  font-size: 11.5px;
}

.members {
  flex: 1;
  min-height: 0;
  margin: 0 0 10px;
  padding: 0;
  overflow: auto;
  list-style: none;
  border: 1px solid var(--fr-border);
  border-radius: 8px;
}

.members li {
  display: flex;
  align-items: center;
  height: 32px;
  padding: 0 6px 0 12px;
  color: var(--fr-text);
  font-size: 12.5px;
}

.members li + li {
  border-top: 1px solid var(--fr-border);
}

.members li:hover {
  background: var(--fr-surface-alt);
}

.members .name {
  flex: 1;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.tiny {
  width: 26px;
  height: 26px;
}

.empty,
.side-empty {
  margin: 0 0 10px;
  padding: 16px 0;
  color: var(--fr-faint);
  font-size: 12.5px;
  text-align: center;
}

.side-empty {
  margin: 0 0 8px;
  padding: 10px 0;
  border: 1px dashed var(--fr-border);
  border-radius: 8px;
}

.detail.blank {
  display: grid;
  place-items: center;
  color: var(--fr-faint);
  font-size: 12.5px;
}

.add {
  display: flex;
  gap: 8px;
  flex: 0 0 auto;
}
</style>
