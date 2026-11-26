<script setup lang="ts">
/**
 * 几何页：上面两个下拉选图形与方法，左边是「已知 / 结果」两段列表，右边是只画已知条件的示意图。
 * 输入即算，不点按钮；输入没填全时只提示，非法值才显示错误。
 */
import { computed, ref, watch } from 'vue'

import { useSplitWidth } from '../composables/drag'
import { useWorkspace, type DocState } from '../stores/workspace'
import {
  defaultGeometryDraft,
  figureNotes,
  findMethod,
  findShape,
  inputsFilled,
  SHAPES,
  solveGeometry,
} from '../tools/geometry'
import GeometryFigure from './GeometryFigure.vue'

const props = defineProps<{ doc: DocState }>()

const workspace = useWorkspace()
const { width: colWidth, onDown } = useSplitWidth('frost.geoColWidth', 320)

const draft = computed(() => props.doc.geometry)
const shape = computed(() => findShape(draft.value?.shape ?? 'triangle'))
const method = computed(() => findMethod(shape.value, draft.value?.method ?? ''))
const solution = computed(() => solveGeometry(draft.value ?? defaultGeometryDraft()))
const notes = computed(() => figureNotes(draft.value ?? defaultGeometryDraft()))
const complete = computed(() => (draft.value ? inputsFilled(draft.value) : false))
const touched = computed(() => Object.values(draft.value?.inputs ?? {}).some(text => text.trim() !== ''))

/** 输入非法时保留上一次成功的尺寸，图形淡出但仍可辨认，不会突然缩成默认比例。 */
const lastMetrics = ref<Record<string, number>>({})
watch(
  solution,
  value => {
    if (value.ok) lastMetrics.value = value.metrics
  },
  { immediate: true },
)

const figureMetrics = computed(() => (solution.value.ok ? solution.value.metrics : lastMetrics.value))

/** 换图形或换方法时丢掉上一题的尺寸，空图按各自的常规比例画，不带上一题的影子。 */
watch([() => shape.value.key, () => method.value.key], () => {
  lastMetrics.value = {}
})

function setShape(event: Event): void {
  if (!draft.value) return
  const next = findShape((event.target as HTMLSelectElement).value)
  const first = next.methods[0]
  draft.value.shape = next.key
  draft.value.method = first.key
  draft.value.inputs = {}
}

function setMethod(event: Event): void {
  if (!draft.value) return
  const next = findMethod(shape.value, (event.target as HTMLSelectElement).value)
  draft.value.method = next.key
  draft.value.inputs = {}
}

function reset(): void {
  if (!draft.value) return
  draft.value.inputs = {}
}

/** 把结果连同已知量复制到剪贴板，方便贴进文档。 */
async function copyResult(): Promise<void> {
  if (!solution.value.ok) return
  const known = method.value.fields
    .map(field => `${field.label} ${draft.value?.inputs[field.key] ?? ''}`)
    .join('，')
  const lines = [
    `图形：${shape.value.label}（${method.value.label}）`,
    `已知：${known}`,
    ...solution.value.rows.map(row => `${row.label}：${row.value}`),
  ]
  if (solution.value.note) lines.push(solution.value.note.replace('*', ''))
  await workspace.copyText(lines.join('\n'))
}
</script>

<template>
  <div v-if="draft" class="sheet">
    <div class="head">
      <label class="field">
        <span>图形</span>
        <select class="fr-select" :value="shape.key" @change="setShape">
          <option v-for="item in SHAPES" :key="item.key" :value="item.key">{{ item.label }}</option>
        </select>
      </label>
      <label class="field">
        <span>方法</span>
        <select class="fr-select" :value="method.key" @change="setMethod">
          <option v-for="item in shape.methods" :key="item.key" :value="item.key">{{ item.label }}</option>
        </select>
      </label>
    </div>

    <div class="body">
      <div class="col" :style="{ width: `${colWidth}px` }">
        <section class="block">
          <div class="block-head">
            <h3>已知</h3>
            <button class="fr-btn small" type="button" @click="reset">清空</button>
          </div>
          <div class="rows">
            <label v-for="field in method.fields" :key="field.key" class="row">
              <span class="key">{{ field.label }}</span>
              <input v-model="draft.inputs[field.key]" class="cell" type="text" inputmode="decimal" />
            </label>
          </div>
        </section>

        <!-- 没填齐时整段结果都不出现，留在左栏的只有已知量。 -->
        <section v-if="complete" class="block">
          <!-- 没有结果时连标题和复制一起收起来，只留错误。 -->
          <div v-if="solution.ok" class="block-head">
            <h3>结果</h3>
            <button class="fr-btn small" type="button" @click="copyResult">复制</button>
          </div>
          <p v-if="!solution.ok" class="error">{{ solution.error }}</p>
          <div v-else class="rows">
            <div v-for="row in solution.rows" :key="row.label" class="row static">
              <span class="key">{{ row.label }}</span>
              <span class="val">{{ row.value }}</span>
            </div>
          </div>
        </section>

        <p v-if="solution.ok && solution.note" class="note">{{ solution.note.replace('*', '') }}</p>
      </div>

      <div class="split" role="separator" aria-orientation="vertical" @mousedown="onDown" />

      <div class="figure-box">
        <GeometryFigure
          :family="shape.family"
          :method="method.key"
          :metrics="figureMetrics"
          :notes="notes"
          :stale="touched && !solution.ok"
        />
      </div>
    </div>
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
  min-width: 148px;
}

.small {
  height: 26px;
  padding: 0 11px;
  font-size: 12px;
}

.body {
  display: flex;
  flex: 1;
  min-height: 0;
  gap: 0;
  padding: 10px 12px 14px 16px;
}

.col {
  display: flex;
  flex-direction: column;
  gap: 14px;
  flex: 0 0 auto;
  min-width: 0;
  overflow: auto;
}

.block h3 {
  margin: 0 0 4px;
  color: var(--fr-muted);
  font-size: 11.5px;
  font-weight: 600;
  letter-spacing: .02em;
}

/* 标题与操作按钮同一行，按钮右缘与列表右缘齐平 */
.block-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  min-height: 26px;
  margin-bottom: 4px;
}

.block-head h3 {
  margin: 0;
}

.rows {
  border-top: 1px solid var(--fr-border);
}

/* 与订单表格同一套行高与分隔线，列表感一致；第一列定宽，列宽拖拽时不跟着变形 */
.row {
  display: grid;
  grid-template-columns: 112px minmax(0, 1fr);
  align-items: center;
  gap: 8px;
  min-height: 30px;
  padding: 0 6px;
  border-bottom: 1px solid var(--fr-border);
}

.row:hover {
  background: var(--fr-surface-alt);
}

.key {
  color: var(--fr-muted);
  font-size: 12.5px;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.val {
  color: var(--fr-text);
  font-size: 12.5px;
  font-variant-numeric: tabular-nums;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.cell {
  height: 26px;
  padding: 0 8px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--fr-text);
  font-size: 12.5px;
  font-family: inherit;
  font-variant-numeric: tabular-nums;
}

.cell:hover {
  border-color: var(--fr-border);
  background: var(--fr-surface);
}

.cell:focus {
  border-color: var(--fr-primary);
  outline: none;
  background: var(--fr-surface);
  box-shadow: 0 0 0 3px var(--fr-primary-ring);
}

.error {
  margin: 0;
  padding: 8px 10px;
  border: 1px solid var(--fr-danger-border);
  border-radius: var(--fr-radius-sm);
  background: var(--fr-danger-soft);
  color: var(--fr-danger);
  font-size: 12px;
}

.note {
  margin: 0 2px;
  color: var(--fr-primary-dark);
  font-size: 12px;
  font-weight: 600;
}

/* 左右两栏的拖拽接缝：整条透明，hover 才显色 */
.split {
  flex: 0 0 9px;
  margin: 0 4px;
  border-radius: 5px;
  cursor: col-resize;
  transition: background .12s;
}

.split:hover {
  background: var(--fr-primary-ring);
}

.figure-box {
  flex: 1;
  min-width: 0;
  min-height: 220px;
  display: grid;
  place-items: center;
  padding: 8px;
  border: 1px solid var(--fr-border);
  border-radius: var(--fr-radius);
  background: var(--fr-surface-alt);
  overflow: hidden;
}
</style>
