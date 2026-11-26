<script setup lang="ts">
import { computed, ref } from 'vue'
import RibbonButton from './RibbonButton.vue'
import { useUi } from '../stores/ui'
import { useLedger } from '../stores/ledger'
import { useWorkspace } from '../stores/workspace'

const ui = useUi()
const workspace = useWorkspace()
const ledger = useLedger()

/** 文本文档：公式 / 编辑 / 保存只对真正带内容的文档开放。 */
const hasDoc = computed(() => workspace.activeDoc.kind === 'text' && Boolean(workspace.activeDoc.name))
const hasOrder = computed(() => workspace.activeDoc.kind === 'order')

const formulaGroups: { label: string; items: { label: string; op: string }[] }[] = [
  {
    label: '统计',
    items: [
      { label: '求和', op: 'sum' },
      { label: '最大值', op: 'max' },
      { label: '最小值', op: 'min' },
      { label: '极差', op: 'range' },
      { label: '平均值', op: 'mean' },
      { label: '中位值', op: 'median' },
      { label: '众数', op: 'mode' },
      { label: '几何平均', op: 'geomean' },
      { label: '调和平均', op: 'harmean' },
      { label: '总体方差', op: 'pvariance' },
      { label: '样本方差', op: 'svariance' },
      { label: '总体标准差', op: 'pstddev' },
      { label: '样本标准差', op: 'sstddev' },
      { label: '离散系数', op: 'cv' },
    ],
  },
  {
    label: '数学',
    items: [
      { label: '绝对值', op: 'abs' },
      { label: '相反数', op: 'neg' },
      { label: '向上取整', op: 'ceil' },
      { label: '向下取整', op: 'floor' },
      { label: '四舍五入', op: 'round' },
      { label: '最大公约数', op: 'gcd' },
      { label: '最小公倍数', op: 'lcm' },
      { label: '正弦', op: 'sin' },
      { label: '余弦', op: 'cos' },
      { label: '正切', op: 'tan' },
    ],
  },
  {
    label: '矩阵',
    items: [
      { label: '矩阵加法', op: 'madd' },
      { label: '矩阵乘法', op: 'mmul' },
      { label: '数乘', op: 'mscalar' },
      { label: '转置', op: 'mtranspose' },
      { label: '平方', op: 'msquare' },
      { label: '迹', op: 'mtrace' },
      { label: '秩', op: 'mrank' },
      { label: '逆矩阵', op: 'minverse' },
      { label: '行列式', op: 'mdet' },
    ],
  },
]

/** 公式分组：标签在最左侧做成分段控件，一次只铺开一组的命令。 */
const formulaGroup = ref(formulaGroups[0].label)
const activeFormula = computed(
  () => formulaGroups.find(group => group.label === formulaGroup.value) ?? formulaGroups[0],
)

const dataGroups = ['生成', '抽样', '排序与去重'] as const
type DataGroup = (typeof dataGroups)[number]
const dataGroup = ref<DataGroup>('生成')
</script>

<template>
  <div class="ribbon">
    <template v-if="ui.ribbon === 'file'">
      <div class="items">
        <RibbonButton label="新建" @click="workspace.createNewFile()" />
        <RibbonButton label="打开" @click="workspace.openExternal()" />
        <RibbonButton label="保存" :disabled="!hasDoc" @click="workspace.save()" />
        <RibbonButton label="另存为" :disabled="!hasDoc" @click="workspace.saveAs()" />
      </div>
    </template>

    <template v-else-if="ui.ribbon === 'edit'">
      <div class="items">
        <RibbonButton label="大写" :disabled="!hasDoc" @click="workspace.transformSelection(workspace.active, t => t.toUpperCase())" />
        <RibbonButton label="小写" :disabled="!hasDoc" @click="workspace.transformSelection(workspace.active, t => t.toLowerCase())" />
        <RibbonButton label="去行首空格" :disabled="!hasDoc" @click="workspace.transformSelection(workspace.active, t => t.replace(/^[ \t]+/gm, ''))" />
        <RibbonButton label="去行尾空格" :disabled="!hasDoc" @click="workspace.transformSelection(workspace.active, t => t.replace(/[ \t]+$/gm, ''))" />
        <RibbonButton label="去首尾空格" :disabled="!hasDoc" @click="workspace.transformSelection(workspace.active, t => t.trim())" />
        <RibbonButton label="空格转行" :disabled="!hasDoc" @click="workspace.transformSelection(workspace.active, t => t.replace(/[ \t]+/g, '\n'))" />
        <RibbonButton label="行转空格" :disabled="!hasDoc" @click="workspace.transformSelection(workspace.active, t => t.replace(/\r?\n/g, ' '))" />
      </div>
    </template>

    <template v-else-if="ui.ribbon === 'formula'">
      <div class="seg" role="group" aria-label="公式分组">
        <button
          v-for="group in formulaGroups"
          :key="group.label"
          class="seg-btn"
          :class="{ on: formulaGroup === group.label }"
          type="button"
          @click="formulaGroup = group.label"
        >
          {{ group.label }}
        </button>
      </div>
      <div class="items">
        <RibbonButton
          v-for="item in activeFormula.items"
          :key="item.op"
          :label="item.label"
          :disabled="!hasDoc"
          @click="workspace.runFormula(item.op)"
        />
      </div>
    </template>

    <template v-else-if="ui.ribbon === 'geometry'">
      <div class="items">
        <RibbonButton label="几何" @click="workspace.openGeometryTab()" />
        <RibbonButton label="函数" @click="workspace.openFunctionTab()" />
      </div>
    </template>

    <template v-else-if="ui.ribbon === 'ledger'">
      <div class="items">
        <RibbonButton label="群组" @click="ledger.groupOpen = true" />
        <RibbonButton label="新建订单" @click="ledger.openOrder()" />
        <RibbonButton label="结算" :disabled="!hasOrder" @click="ledger.settle()" />
        <RibbonButton label="统计" @click="ledger.openStats()" />
      </div>
    </template>

    <template v-else>
      <div class="seg" role="group" aria-label="数据分组">
        <button
          v-for="group in dataGroups"
          :key="group"
          class="seg-btn"
          :class="{ on: dataGroup === group }"
          type="button"
          @click="dataGroup = group"
        >
          {{ group }}
        </button>
      </div>
      <div class="items">
        <template v-if="dataGroup === '生成'">
          <RibbonButton label="随机数" @click="ui.generateKind = 'number'" />
          <RibbonButton label="随机字符" @click="ui.generateKind = 'letter'" />
          <RibbonButton label="字符串" @click="ui.generateKind = 'string'" />
          <RibbonButton label="等差数列" @click="ui.generateKind = 'arithmetic'" />
          <RibbonButton label="等比数列" @click="ui.generateKind = 'geometric'" />
          <RibbonButton label="矩阵" @click="ui.generateKind = 'matrix'" />
          <RibbonButton label="单位矩阵" @click="ui.generateKind = 'identity'" />
        </template>
        <template v-else-if="dataGroup === '抽样'">
          <RibbonButton label="抽样" :disabled="!hasDoc" @click="ui.sampleOpen = true" />
        </template>
        <template v-else>
          <RibbonButton label="升序" :disabled="!hasDoc" @click="workspace.transform('sortasc')" />
          <RibbonButton label="降序" :disabled="!hasDoc" @click="workspace.transform('sortdesc')" />
          <RibbonButton label="逆序" :disabled="!hasDoc" @click="workspace.transform('reverse')" />
          <RibbonButton label="乱序" :disabled="!hasDoc" @click="workspace.transform('shuffle')" />
          <RibbonButton label="去重" :disabled="!hasDoc" @click="workspace.transform('distinct')" />
        </template>
      </div>
    </template>
  </div>
</template>

<style scoped>
.ribbon {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 58px;
  padding: 6px 16px 8px;
  border-bottom: 1px solid var(--fr-border);
  background: var(--fr-bg);
  flex: 0 0 auto;
}

/* 分组标签：一组左侧分段控件，视觉与状态栏右下角的分栏切换一致 */
.seg {
  display: inline-flex;
  align-items: center;
  gap: 1px;
  height: 28px;
  padding: 1px;
  border: 1px solid var(--fr-border);
  border-radius: 8px;
  background: var(--fr-surface-alt);
  flex: 0 0 auto;
}

.seg-btn {
  height: 24px;
  padding: 0 11px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--fr-muted);
  font-size: 12.5px;
  white-space: nowrap;
  cursor: pointer;
  transition: background .13s, color .13s, box-shadow .13s;
}

.seg-btn:hover {
  color: var(--fr-primary);
}

.seg-btn.on {
  background: var(--fr-surface);
  color: var(--fr-primary-dark);
  font-weight: 600;
  box-shadow: var(--fr-shadow);
}

.seg-btn:focus-visible {
  outline: none;
  box-shadow: 0 0 0 3px var(--fr-primary-ring);
}

.items {
  display: flex;
  flex: 1 1 auto;
  flex-wrap: wrap;
  align-content: center;
  align-items: center;
  gap: 4px 5px;
  min-width: 0;
}
</style>
