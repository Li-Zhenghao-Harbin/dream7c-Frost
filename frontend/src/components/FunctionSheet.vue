<script setup lang="ts">
/**
 * 函数页：选函数与形态，左边参数/求值/性质三组列表，右边图象随输入实时重画。
 * 参数全部留空由用户填写，没填齐时不画曲线、也不给性质，只提示还缺什么。
 */
import { computed } from 'vue'

import { useSplitWidth } from '../composables/drag'
import { useWorkspace, type DocState } from '../stores/workspace'
import { fmt } from '../tools/geometry'
import {
  ABS_MODES,
  defaultFunctionDraft,
  describeFunction,
  evalAt,
  findFunc,
  FUNCS,
  missingFields,
  modelOf,
  referenceForm,
  validateFunction,
} from '../tools/function'
import FunctionPlot from './FunctionPlot.vue'

const props = defineProps<{ doc: DocState }>()

const workspace = useWorkspace()
const { width: colWidth, onDown } = useSplitWidth('frost.funcColWidth', 320)

const draft = computed(() => props.doc.curve)
const def = computed(() => findFunc(draft.value?.type ?? 'linear'))
const model = computed(() => modelOf(draft.value ?? defaultFunctionDraft()))
const missing = computed(() => (draft.value ? missingFields(draft.value) : []))
const ready = computed(() => missing.value.length === 0)
const error = computed(() => (ready.value ? validateFunction(model.value) : ''))
const rows = computed(() => (ready.value && !error.value ? describeFunction(model.value) : []))
/** 参数列表下方的参考形式，固定写字母（不带具体数值），作为填参的参照。 */
const reference = computed(() => referenceForm(def.value.key))

/** 求值结果写在 x 下方，和「参考形式」同一档样式；x 没填时整行不出现。 */
const evaluated = computed(() => {
  const raw = (draft.value?.x ?? '').trim()
  if (!raw) return ''
  // 函数参数还没填齐（或填错）时没有解析式可代，直接说清楚而不是留一个破折号。
  if (!ready.value || error.value) return '暂无解析式'
  const x = Number(raw)
  if (!Number.isFinite(x)) return '—'
  const y = evalAt(model.value, x)
  if (!Number.isFinite(y)) return '无定义'
  return fmt(y, 4)
})

/** 求值点在坐标图上的坐标；参数没填齐或 x 无效时不给点。 */
const evalPoint = computed(() => {
  const raw = (draft.value?.x ?? '').trim()
  if (!raw || !ready.value || error.value) return null
  const x = Number(raw)
  if (!Number.isFinite(x)) return null
  const y = evalAt(model.value, x)
  return Number.isFinite(y) ? { x, y } : null
})

/** 注脚文案：有解析式才写成 `f(x) = 7`，参数没填齐就直接说「暂无解析式」。 */
const evalText = computed(() => {
  if (!evaluated.value) return ''
  return evaluated.value === '暂无解析式' ? evaluated.value : `f(x) = ${evaluated.value}`
})

function setType(event: Event): void {
  if (!draft.value) return
  const next = findFunc((event.target as HTMLSelectElement).value)
  draft.value.type = next.key
  draft.value.params = {}
  if (!next.abs) draft.value.abs = 0
}

function setAbs(event: Event): void {
  if (!draft.value) return
  draft.value.abs = Number((event.target as HTMLSelectElement).value) || 0
}

function reset(): void {
  if (!draft.value) return
  draft.value.params = {}
  draft.value.x = ''
}

async function copyResult(): Promise<void> {
  if (!rows.value.length) return
  const lines = rows.value.map(row => `${row.label}：${row.value}`)
  if (draft.value?.x?.trim() && evaluated.value && evaluated.value !== '—' && evaluated.value !== '暂无解析式') {
    lines.push(`f(${draft.value.x}) = ${evaluated.value}`)
  }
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
    </div>

    <div class="body">
      <div class="col" :style="{ width: `${colWidth}px` }">
        <section class="block">
          <div class="block-head">
            <h3>参数</h3>
            <button class="fr-btn small" type="button" @click="reset">清空</button>
          </div>
          <div class="rows">
            <label v-for="field in def.fields" :key="field.key" class="row">
              <span class="key">{{ field.label }}</span>
              <input v-model="draft.params[field.key]" class="cell" type="text" inputmode="decimal" />
            </label>
          </div>
          <!-- 参考形式写在列表下方，像一句注解，不占列表行 -->
          <p class="reference">参考形式：{{ reference }}</p>
        </section>

        <section class="block">
          <h3>求值</h3>
          <div class="rows">
            <label class="row">
              <span class="key">x</span>
              <input v-model="draft.x" class="cell" type="text" inputmode="decimal" />
            </label>
          </div>
          <!-- 结果不占列表行：写在列表下方，与参考形式同一档样式 -->
          <p v-if="evalText" class="reference">{{ evalText }}</p>
        </section>

        <!-- 必要项没填时整段性质都不出现，只留参数与求值。 -->
        <section v-if="rows.length || error" class="block">
          <!-- 没有性质时连标题和复制一起收起来，只留错误。 -->
          <div v-if="rows.length" class="block-head">
            <h3>性质</h3>
            <button class="fr-btn small" type="button" @click="copyResult">复制</button>
          </div>
          <p v-if="error" class="error">{{ error }}</p>
          <div v-else class="rows">
            <div v-for="row in rows" :key="row.label" class="row static tall">
              <span class="key">{{ row.label }}</span>
              <span class="val wrap">{{ row.value }}</span>
            </div>
          </div>
        </section>
      </div>

      <div class="split" role="separator" aria-orientation="vertical" @mousedown="onDown" />

      <FunctionPlot :model="model" :error="error || (ready ? '' : 'missing')" :point="evalPoint" />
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

/* 与订单表格同一套行高与分隔线；第一列定宽，列宽拖拽时标签不会跟着挤 */
.row {
  display: grid;
  grid-template-columns: 96px minmax(0, 1fr);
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
  white-space: pre-line;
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

/* 参考形式与提示语同一档字号，压在参数列表下方 */
.reference {
  margin: 6px 2px 0;
  color: var(--fr-muted);
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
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
</style>
