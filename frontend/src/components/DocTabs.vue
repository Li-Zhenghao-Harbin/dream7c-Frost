<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { docFileName, useWorkspace } from '../stores/workspace'

const props = defineProps<{ pane: number }>()

const workspace = useWorkspace()
const scroller = ref<HTMLElement | null>(null)
/** 落点：插到第几个标签之前，等于长度表示追加到末尾。 */
const dropAt = ref<number | null>(null)
/** 右键菜单：位置用于把菜单限制在窗口内，index/position 指向被点的标签。 */
const menu = ref<{ index: number; position: number; x: number; y: number } | null>(null)

const list = computed(() =>
  workspace.paneTabs[props.pane].flatMap((index, position) => {
    const doc = workspace.docs[index]
    return doc ? [{ index, position, doc }] : []
  }),
)

function isOn(index: number): boolean {
  return workspace.paneIndex[props.pane] === index
}

/** 分栏时活动组的那条标签用蓝色实心样式，和编辑区的蓝边一起标示数据来源。 */
const paneActive = computed(() => workspace.layout !== 'single' && workspace.active === props.pane)

function pick(index: number): void {
  workspace.activateDoc(index, props.pane)
}

function close(index: number, event: MouseEvent): void {
  event.preventDefault()
  event.stopPropagation()
  void workspace.closeDoc(index, props.pane)
}

// ------------------------------------------------------------ 右键菜单

function openMenu(event: MouseEvent, item: { index: number; position: number }): void {
  event.preventDefault()
  event.stopPropagation()
  menu.value = {
    index: item.index,
    position: item.position,
    x: Math.min(event.clientX, window.innerWidth - 182),
    y: Math.min(event.clientY, window.innerHeight - 200),
  }
}

function closeMenu(): void {
  menu.value = null
}

/** 菜单命令对应的标签池下标；空数组表示这条命令没有可关的标签（按钮置灰）。 */
function targets(kind: 'current' | 'left' | 'right' | 'others' | 'all'): number[] {
  const at = menu.value
  if (!at) return []
  switch (kind) {
    case 'current':
      return [at.index]
    case 'left':
      return list.value.filter(item => item.position < at.position).map(item => item.index)
    case 'right':
      return list.value.filter(item => item.position > at.position).map(item => item.index)
    case 'others':
      return list.value.filter(item => item.index !== at.index).map(item => item.index)
    case 'all':
      return list.value.map(item => item.index)
  }
}

function runClose(kind: 'current' | 'left' | 'right' | 'others' | 'all'): void {
  const picked = targets(kind)
  closeMenu()
  if (!picked.length) return
  void workspace.closeDocs(picked, props.pane)
}

function wheel(event: WheelEvent): void {
  const el = scroller.value
  if (!el) return
  if (el.scrollWidth <= el.clientWidth) return
  event.preventDefault()
  el.scrollLeft += event.deltaY + event.deltaX
}

// ------------------------------------------------------------ 标签拖拽

/** 标签既能在标签栏内换位/跨组，也能当文件拖进编辑面按落点分栏。 */
function onDragStart(event: DragEvent, index: number): void {
  workspace.draggingTab = index
  const doc = workspace.docs[index]
  if (event.dataTransfer) {
    // 编辑面按 copy 接收，标签栏按 move 收；两种都允许才不会让落点被浏览器拒绝。
    event.dataTransfer.effectAllowed = 'copyMove'
    event.dataTransfer.setData('application/x-frost-tab', String(index))
    event.dataTransfer.setData('application/x-frost-doc', String(doc?.id ?? 0))
    event.dataTransfer.setData('text/plain', doc?.path || doc?.name || '')
  }
}

function onDragOver(event: DragEvent): void {
  if (workspace.draggingTab < 0) return
  event.preventDefault()
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'move'
  const tabs = scroller.value?.querySelectorAll<HTMLElement>('.tab') ?? []
  let at = tabs.length
  for (let i = 0; i < tabs.length; i += 1) {
    const box = tabs[i].getBoundingClientRect()
    if (event.clientX < box.left + box.width / 2) {
      at = i
      break
    }
  }
  dropAt.value = at
}

function onDragLeave(event: DragEvent): void {
  const next = event.relatedTarget as Node | null
  if (next && (event.currentTarget as HTMLElement).contains(next)) return
  dropAt.value = null
}

function onDrop(event: DragEvent): void {
  const index = workspace.draggingTab
  if (index < 0) return
  event.preventDefault()
  const at = dropAt.value
  workspace.draggingTab = -1
  dropAt.value = null
  workspace.moveTab(index, props.pane, at)
}

function onDragEnd(): void {
  workspace.draggingTab = -1
  dropAt.value = null
}

// 切换标签或新增标签后把它滚进可视区，标签多到溢出时不会「消失」。
watch(
  () => [workspace.paneIndex[props.pane], workspace.paneTabs[props.pane].length] as const,
  async () => {
    await nextTick()
    const el = scroller.value
    if (!el) return
    el.querySelector<HTMLElement>('.tab.on')?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
  },
)

function onGlobalKey(event: KeyboardEvent): void {
  if (event.key === 'Escape') closeMenu()
}

onMounted(() => {
  document.addEventListener('mousedown', closeMenu)
  document.addEventListener('keydown', onGlobalKey)
})
onBeforeUnmount(() => {
  document.removeEventListener('mousedown', closeMenu)
  document.removeEventListener('keydown', onGlobalKey)
})
</script>

<template>
  <div v-if="list.length" class="tabbar" @dragover="onDragOver" @dragleave="onDragLeave" @drop="onDrop">
    <div ref="scroller" class="scroller" @wheel="wheel">
      <button
        v-for="item in list"
        :key="item.doc.id"
        class="tab"
        :class="{
          on: isOn(item.index),
          live: paneActive && isOn(item.index),
          'drop-before': workspace.draggingTab >= 0 && dropAt === item.position,
          'drop-end': workspace.draggingTab >= 0 && dropAt === list.length && item.position === list.length - 1,
        }"
        type="button"
        draggable="true"
        :title="item.doc.path || docFileName(item.doc)"
        @click="pick(item.index)"
        @mousedown.middle.prevent="close(item.index, $event)"
        @auxclick.middle.prevent="close(item.index, $event)"
        @contextmenu="openMenu($event, item)"
        @dragstart="onDragStart($event, item.index)"
        @dragend="onDragEnd"
      >
        <span class="name">{{ item.doc.name }}</span>
        <span v-if="item.doc.dirty" class="dot" />
        <span class="close" role="button" aria-label="关闭" @click="close(item.index, $event)">
          <svg width="9" height="9" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3">
            <path d="M18 6L6 18M6 6l12 12" stroke-linecap="round" />
          </svg>
        </span>
      </button>
    </div>

    <Teleport to="body">
      <div v-if="menu" class="ctx" :style="{ left: `${menu.x}px`, top: `${menu.y}px` }" @mousedown.stop @contextmenu.prevent>
        <button type="button" @click="runClose('current')">关闭</button>
        <span class="ctx-sep" />
        <button type="button" :disabled="!targets('left').length" @click="runClose('left')">关闭左侧全部</button>
        <button type="button" :disabled="!targets('right').length" @click="runClose('right')">关闭右侧全部</button>
        <button type="button" :disabled="!targets('others').length" @click="runClose('others')">关闭其他</button>
        <span class="ctx-sep" />
        <button type="button" @click="runClose('all')">关闭所有</button>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.tabbar {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 36px;
  padding: 0 8px 0 10px;
  border-bottom: 1px solid var(--fr-border);
  background: var(--fr-bg);
  flex: 0 0 auto;
}

.scroller {
  display: flex;
  align-items: center;
  gap: 3px;
  flex: 1 1 auto;
  min-width: 0;
  overflow-x: auto;
  overflow-y: hidden;
  scrollbar-width: none;
}

.scroller::-webkit-scrollbar {
  height: 0;
}

.tab {
  display: flex;
  align-items: center;
  gap: 6px;
  max-width: 200px;
  height: 26px;
  padding: 0 7px 0 10px;
  border: 1px solid transparent;
  border-radius: 7px;
  background: transparent;
  color: var(--fr-muted);
  font-size: 12.5px;
  cursor: pointer;
  flex: 0 0 auto;
  transition: background .12s, color .12s, border-color .12s;
}

.tab:hover {
  background: var(--fr-surface);
  color: var(--fr-text);
}

.tab.on {
  border-color: var(--fr-accent-border);
  background: var(--fr-surface);
  color: var(--fr-primary-dark);
  font-weight: 600;
  box-shadow: var(--fr-shadow);
}

.tab.on.live {
  border-color: var(--fr-primary);
  background: var(--fr-primary-tint);
  color: var(--fr-primary-dark);
}

.tab.drop-before {
  box-shadow: inset 2px 0 0 var(--fr-primary);
}

.tab.drop-end {
  box-shadow: inset -2px 0 0 var(--fr-primary);
}

.name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dot {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--fr-warn);
  flex: 0 0 auto;
}

.close {
  display: grid;
  place-items: center;
  width: 16px;
  height: 16px;
  border-radius: 4px;
  color: var(--fr-faint);
  opacity: 0;
  flex: 0 0 auto;
  transition: opacity .12s, background .12s, color .12s;
}

.tab:hover .close,
.tab.on .close {
  opacity: 1;
}

.close:hover {
  background: var(--fr-primary-soft);
  color: var(--fr-primary-dark);
}

.ctx {
  position: fixed;
  z-index: 60;
  width: 174px;
  padding: 5px;
  border: 1px solid var(--fr-border);
  border-radius: 10px;
  background: var(--fr-surface);
  box-shadow: var(--fr-shadow-lg);
}

.ctx button {
  display: block;
  width: 100%;
  padding: 7px 9px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--fr-text);
  font: inherit;
  font-size: 12.5px;
  text-align: left;
  cursor: pointer;
}

.ctx button:hover:not(:disabled) {
  background: var(--fr-primary-soft);
  color: var(--fr-primary-dark);
}

.ctx button:disabled {
  color: var(--fr-faint);
  cursor: default;
}

.ctx-sep {
  display: block;
  height: 1px;
  margin: 4px 6px;
  background: var(--fr-border);
}
</style>
