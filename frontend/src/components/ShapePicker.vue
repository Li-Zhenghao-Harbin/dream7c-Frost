<script setup lang="ts">
/**
 * 图形下拉：按「平面图形 / 立体图形」分组，特殊情况缩进一级并带分支图标，
 * 一眼就能看出直角三角形属于三角形、立方体属于长方体。
 *
 * 原生 select 没法画图标，弹层用 fixed 定位挂在 body 上，不会被页签容器裁剪。
 */
import { computed, nextTick, onBeforeUnmount, ref } from 'vue'

import { shapeGroups, type GeoShape } from '../tools/geometry'

const props = defineProps<{ modelValue: string }>()
const emit = defineEmits<{ (e: 'update:modelValue', key: string): void }>()

const groups = shapeGroups()
const flat = groups.flatMap(group => group.entries.map(entry => entry.shape))
const current = computed(() => flat.find(shape => shape.key === props.modelValue) ?? flat[0])

const MENU_WIDTH = 220
const GAP = 6

const open = ref(false)
const trigger = ref<HTMLButtonElement | null>(null)
const menu = ref<HTMLElement | null>(null)
const box = ref({ left: 0, top: 0, maxHeight: 0 })

/** 优先让整份列表一次显示完；上下都放不下才改滚动，且朝空间更大的一侧弹。 */
function place(): void {
  const el = trigger.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  // scrollHeight 不含上下边框，加一点余量，列表能整份摊开时不出现滚动条
  const natural = (menu.value?.scrollHeight ?? 320) + 8
  const below = window.innerHeight - rect.bottom - GAP - 12
  const above = rect.top - GAP - 12
  let top = rect.bottom + GAP
  let maxHeight = Math.min(natural, below)
  if (natural > below && above > below) {
    maxHeight = Math.min(natural, above)
    top = Math.max(12, rect.top - GAP - maxHeight)
  }
  box.value = {
    left: Math.max(8, Math.min(rect.left, window.innerWidth - MENU_WIDTH - 8)),
    top,
    maxHeight: Math.max(140, Math.round(maxHeight)),
  }
}

function close(): void {
  if (!open.value) return
  open.value = false
  document.removeEventListener('pointerdown', onPointerDown, true)
  document.removeEventListener('keydown', onKeyDown, true)
  window.removeEventListener('resize', close)
}

function onPointerDown(event: PointerEvent): void {
  const target = event.target as Node | null
  if (!target) return
  if (trigger.value?.contains(target)) return
  if ((event.target as HTMLElement | null)?.closest?.('.shape-menu')) return
  close()
}

function onKeyDown(event: KeyboardEvent): void {
  if (event.key !== 'Escape') return
  event.stopPropagation()
  close()
}

async function toggle(): Promise<void> {
  if (open.value) {
    close()
    return
  }
  open.value = true
  await nextTick()
  place()
  document.addEventListener('pointerdown', onPointerDown, true)
  document.addEventListener('keydown', onKeyDown, true)
  window.addEventListener('resize', close)
}

function pick(shape: GeoShape): void {
  emit('update:modelValue', shape.key)
  close()
}

onBeforeUnmount(close)
</script>

<template>
  <div class="shape-picker">
    <button
      ref="trigger"
      class="trigger"
      type="button"
      :aria-expanded="open"
      aria-haspopup="listbox"
      @click="toggle"
    >
      <span class="value">{{ current.label }}</span>
      <svg class="caret" :class="{ up: open }" width="10" height="10" viewBox="0 0 10 10" aria-hidden="true">
        <path d="M2 4l3 3 3-3" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round" />
      </svg>
    </button>

    <Teleport to="body">
      <div
        v-if="open"
        ref="menu"
        class="shape-menu"
        role="listbox"
        :style="{ left: `${box.left}px`, top: `${box.top}px`, width: `${MENU_WIDTH}px`, maxHeight: `${box.maxHeight}px` }"
      >
        <template v-for="group in groups" :key="group.key">
          <p class="group">{{ group.label }}</p>
          <button
            v-for="entry in group.entries"
            :key="entry.shape.key"
            class="opt"
            :class="{ on: entry.shape.key === current.key, child: entry.depth > 0 }"
            type="button"
            role="option"
            :aria-selected="entry.shape.key === current.key"
            @click="pick(entry.shape)"
          >
            <span v-if="entry.depth" class="branch" aria-hidden="true">
              <svg width="12" height="12" viewBox="0 0 12 12">
                <path d="M3 .6V6.4H11" fill="none" stroke="currentColor" stroke-width="1.1" stroke-linecap="round" stroke-linejoin="round" />
              </svg>
            </span>
            <span class="txt">{{ entry.shape.label }}</span>
            <svg v-if="entry.shape.key === current.key" class="tick" width="12" height="12" viewBox="0 0 12 12" aria-hidden="true">
              <path d="M2.4 6.2 4.9 8.7 9.6 3.5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" />
            </svg>
          </button>
        </template>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
/* 触发器与 .fr-select 同高同边距，放在「图形」标签后面不显得突兀 */
.trigger {
  display: inline-flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  min-width: 148px;
  height: 32px;
  padding: 0 9px 0 10px;
  border: 1px solid var(--fr-border);
  border-radius: var(--fr-radius-sm);
  background: var(--fr-surface);
  color: var(--fr-text);
  font-family: inherit;
  font-size: 13px;
  text-align: left;
  cursor: pointer;
  transition: border-color .15s, box-shadow .15s;
}

.trigger:hover {
  border-color: var(--fr-border-strong);
}

.trigger:focus-visible {
  outline: none;
  border-color: var(--fr-primary);
  box-shadow: 0 0 0 3px var(--fr-primary-ring);
}

.value {
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.caret {
  flex: 0 0 auto;
  color: var(--fr-muted);
  transition: transform .15s;
}

.caret.up {
  transform: rotate(180deg);
}
</style>

<style>
/* 弹层被 Teleport 到 body，样式不能加 scoped */
.shape-menu {
  position: fixed;
  z-index: 60;
  overflow: auto;
  padding: 4px;
  border: 1px solid var(--fr-border);
  border-radius: var(--fr-radius);
  background: var(--fr-surface);
  box-shadow: var(--fr-shadow-lg);
}

.shape-menu .group {
  margin: 6px 6px 3px;
  color: var(--fr-muted);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: .02em;
}

.shape-menu .group:first-child {
  margin-top: 3px;
}

.shape-menu .opt {
  display: flex;
  align-items: center;
  gap: 2px;
  width: 100%;
  height: 28px;
  padding: 0 8px;
  border: none;
  border-radius: var(--fr-radius-sm);
  background: transparent;
  color: var(--fr-text);
  font-family: inherit;
  font-size: 12.5px;
  text-align: left;
  cursor: pointer;
}

.shape-menu .opt.child {
  padding-left: 26px;
}

.shape-menu .opt:hover {
  background: var(--fr-surface-alt);
}

.shape-menu .opt.on {
  background: var(--fr-primary-tint);
  color: var(--fr-primary-dark);
  font-weight: 600;
}

.shape-menu .branch {
  display: grid;
  place-items: center;
  flex: 0 0 auto;
  width: 12px;
  margin-left: -14px;
  margin-right: 6px;
  color: var(--fr-border-strong);
}

.shape-menu .txt {
  flex: 1;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.shape-menu .tick {
  flex: 0 0 auto;
  color: var(--fr-primary);
}
</style>
