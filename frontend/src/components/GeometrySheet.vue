<script setup lang="ts">
/**
 * 几何页：上面两个下拉选图形与方法，左边是「已知 / 结果」两段列表，右边是按真实尺寸重画的示意图。
 * 输入即算，不点按钮；非法输入只给提示，不保留旧结果。
 */
import { computed, ref, watch } from 'vue'

import { useWorkspace, type DocState } from '../stores/workspace'
import { defaultGeometryDraft, findMethod, findShape, SHAPES, solveGeometry } from '../tools/geometry'
import GeometryFigure from './GeometryFigure.vue'

const props = defineProps<{ doc: DocState }>()

const workspace = useWorkspace()

const draft = computed(() => props.doc.geometry)
const shape = computed(() => findShape(draft.value?.shape ?? 'triangle'))
const method = computed(() => findMethod(shape.value, draft.value?.method ?? ''))
const solution = computed(() => solveGeometry(draft.value ?? defaultGeometryDraft()))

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

function setShape(event: Event): void {
  if (!draft.value) return
  const next = findShape((event.target as HTMLSelectElement).value)
  const first = next.methods[0]
  draft.value.shape = next.key
  draft.value.method = first.key
  draft.value.inputs = { ...first.defaults }
}

function setMethod(event: Event): void {
  if (!draft.value) return
  const next = findMethod(shape.value, (event.target as HTMLSelectElement).value)
  draft.value.method = next.key
  draft.value.inputs = { ...next.defaults }
}

function reset(): void {
  if (!draft.value) return
  draft.value.inputs = { ...method.value.defaults }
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
      <span class="spacer" />
      <button class="fr-btn small" type="button" @click="copyResult">复制结果</button>
      <button class="fr-btn small" type="button" @click="reset">重置</button>
    </div>

    <div class="body">
      <div class="col">
        <section class="block">
          <h3>已知</h3>
          <div class="rows">
            <label v-for="field in method.fields" :key="field.key" class="row">
              <span class="key">{{ field.label }}</span>
              <input v-model="draft.inputs[field.key]" class="cell" type="text" inputmode="decimal" />
            </label>
          </div>
        </section>

        <section class="block">
          <h3>结果</h3>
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

      <div class="figure-box">
        <GeometryFigure :family="shape.family" :metrics="figureMetrics" :stale="!solution.ok" />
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

.spacer {
  flex: 1;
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
  gap: 16px;
  padding: 10px 16px 14px;
}

.col {
  display: flex;
  flex-direction: column;
  gap: 14px;
  width: 320px;
  flex: 0 0 auto;
  overflow: auto;
}

.block h3 {
  margin: 0 0 4px;
  color: var(--fr-muted);
  font-size: 11.5px;
  font-weight: 600;
  letter-spacing: .02em;
}

.rows {
  border-top: 1px solid var(--fr-border);
}

/* 与订单表格同一套行高与分隔线，列表感一致 */
.row {
  display: grid;
  grid-template-columns: 1fr 128px;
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
  margin: 8px 0 0;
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
