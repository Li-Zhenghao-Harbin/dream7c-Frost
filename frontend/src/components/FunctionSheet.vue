<script setup lang="ts">
/**
 * 函数页：选函数与形态，左边参数/求值/性质三组列表，右边图象随输入实时重画。
 * 参数变化不再需要点「绘图」，`computed` 直接把新参数喂给采样。
 */
import { computed } from 'vue'

import { useWorkspace, type DocState } from '../stores/workspace'
import { fmt } from '../tools/geometry'
import {
  ABS_MODES,
  defaultFunctionDraft,
  describeFunction,
  evalAt,
  findFunc,
  FUNCS,
  modelOf,
  validateFunction,
} from '../tools/function'
import FunctionPlot from './FunctionPlot.vue'

const props = defineProps<{ doc: DocState }>()

const workspace = useWorkspace()

const draft = computed(() => props.doc.curve)
const def = computed(() => findFunc(draft.value?.type ?? 'linear'))
const model = computed(() => modelOf(draft.value ?? defaultFunctionDraft()))
const error = computed(() => validateFunction(model.value))
const rows = computed(() => describeFunction(model.value))

const evaluated = computed(() => {
  const raw = (draft.value?.x ?? '').trim()
  if (!raw) return '—'
  const x = Number(raw)
  if (!Number.isFinite(x)) return '输入有误'
  const y = evalAt(model.value, x)
  if (!Number.isFinite(y)) return '无定义'
  return fmt(y, 4)
})

function setType(event: Event): void {
  if (!draft.value) return
  const next = findFunc((event.target as HTMLSelectElement).value)
  draft.value.type = next.key
  draft.value.params = { ...next.defaults }
  if (!next.abs) draft.value.abs = 0
}

function setAbs(event: Event): void {
  if (!draft.value) return
  draft.value.abs = Number((event.target as HTMLSelectElement).value) || 0
}

function reset(): void {
  if (!draft.value) return
  draft.value.params = { ...def.value.defaults }
  draft.value.abs = 0
}

async function copyResult(): Promise<void> {
  const lines = rows.value.map(row => `${row.label}：${row.value}`)
  if (draft.value?.x?.trim()) lines.push(`f(${draft.value.x}) = ${evaluated.value}`)
  if (error.value) lines.push(`提示：${error.value}`)
  await workspace.copyText(lines.join('\n'))
}
</script>

<template>
  <div v-if="draft" class="sheet">
    <div class="head">
      <label class="field">
        <span>函数</span>
        <select class="fr-select" :value="def.key" @change="setType">
          <option v-for="item in FUNCS" :key="item.key" :value="item.key">{{ item.label }}</option>
        </select>
      </label>
      <label v-if="def.abs" class="field">
        <span>形态</span>
        <select class="fr-select" :value="draft.abs" @change="setAbs">
          <option v-for="mode in ABS_MODES" :key="mode.value" :value="mode.value">{{ mode.label }}</option>
        </select>
      </label>
      <span class="spacer" />
      <button class="fr-btn small" type="button" @click="copyResult">复制结果</button>
      <button class="fr-btn small" type="button" @click="reset">重置</button>
    </div>

    <div class="body">
      <div class="col">
        <section class="block">
          <h3>参数</h3>
          <div class="rows">
            <label v-for="field in def.fields" :key="field.key" class="row">
              <span class="key">{{ field.label }}</span>
              <input v-model="draft.params[field.key]" class="cell" type="text" inputmode="decimal" />
            </label>
          </div>
        </section>

        <section class="block">
          <h3>求值</h3>
          <div class="rows">
            <label class="row">
              <span class="key">x</span>
              <input v-model="draft.x" class="cell" type="text" inputmode="decimal" />
            </label>
            <div class="row static">
              <span class="key">f(x)</span>
              <span class="val">{{ evaluated }}</span>
            </div>
          </div>
        </section>

        <section class="block">
          <h3>性质</h3>
          <p v-if="error" class="error">{{ error }}</p>
          <div v-else class="rows">
            <div v-for="row in rows" :key="row.label" class="row static tall">
              <span class="key">{{ row.label }}</span>
              <span class="val wrap">{{ row.value }}</span>
            </div>
          </div>
        </section>
      </div>

      <FunctionPlot :model="model" :error="error" />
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
  min-width: 138px;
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

.row {
  display: grid;
  grid-template-columns: 110px 1fr;
  align-items: center;
  gap: 8px;
  min-height: 30px;
  padding: 0 6px;
  border-bottom: 1px solid var(--fr-border);
}

.row.tall {
  align-items: start;
  padding-top: 6px;
  padding-bottom: 6px;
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
}

.val.wrap {
  white-space: normal;
  line-height: 1.55;
  word-break: break-word;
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
</style>
