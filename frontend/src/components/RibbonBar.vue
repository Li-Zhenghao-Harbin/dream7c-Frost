<script setup lang="ts">
import { computed } from 'vue'
import RibbonButton from './RibbonButton.vue'
import RibbonGroup from './RibbonGroup.vue'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'

const ui = useUi()
const workspace = useWorkspace()

const hasDoc = computed(() => Boolean(workspace.activeDoc.name))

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
    label: '取整',
    items: [
      { label: '绝对值', op: 'abs' },
      { label: '相反数', op: 'neg' },
      { label: '向上取整', op: 'ceil' },
      { label: '向下取整', op: 'floor' },
      { label: '四舍五入', op: 'round' },
    ],
  },
  {
    label: '整数与三角',
    items: [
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
</script>

<template>
  <div class="ribbon">
    <template v-if="ui.ribbon === 'file'">
      <RibbonGroup>
        <RibbonButton label="新建" @click="workspace.createNewFile()" />
        <RibbonButton label="打开" @click="workspace.openExternal()" />
        <RibbonButton label="保存" :disabled="!hasDoc" @click="workspace.save()" />
        <RibbonButton label="另存为" :disabled="!hasDoc" @click="workspace.saveAs()" />
      </RibbonGroup>
    </template>

    <template v-else-if="ui.ribbon === 'edit'">
      <RibbonGroup>
        <RibbonButton label="大写" :disabled="!hasDoc" @click="workspace.transformSelection(workspace.active, t => t.toUpperCase())" />
        <RibbonButton label="小写" :disabled="!hasDoc" @click="workspace.transformSelection(workspace.active, t => t.toLowerCase())" />
        <RibbonButton label="去行首空格" :disabled="!hasDoc" @click="workspace.transformSelection(workspace.active, t => t.replace(/^[ \t]+/gm, ''))" />
        <RibbonButton label="去行尾空格" :disabled="!hasDoc" @click="workspace.transformSelection(workspace.active, t => t.replace(/[ \t]+$/gm, ''))" />
        <RibbonButton label="去首尾空格" :disabled="!hasDoc" @click="workspace.transformSelection(workspace.active, t => t.trim())" />
        <RibbonButton label="空格转行" :disabled="!hasDoc" @click="workspace.transformSelection(workspace.active, t => t.replace(/[ \t]+/g, '\n'))" />
        <RibbonButton label="行转空格" :disabled="!hasDoc" @click="workspace.transformSelection(workspace.active, t => t.replace(/\r?\n/g, ' '))" />
      </RibbonGroup>
    </template>

    <template v-else-if="ui.ribbon === 'formula'">
      <RibbonGroup v-for="group in formulaGroups" :key="group.label" :label="group.label">
        <RibbonButton
          v-for="item in group.items"
          :key="item.op"
          :label="item.label"
          :disabled="!hasDoc"
          @click="workspace.runFormula(item.op)"
        />
      </RibbonGroup>
    </template>

    <template v-else>
      <RibbonGroup label="生成">
        <RibbonButton label="随机数" @click="ui.generateKind = 'number'" />
        <RibbonButton label="随机字符" @click="ui.generateKind = 'letter'" />
        <RibbonButton label="字符串" @click="ui.generateKind = 'string'" />
        <RibbonButton label="等差数列" @click="ui.generateKind = 'arithmetic'" />
        <RibbonButton label="等比数列" @click="ui.generateKind = 'geometric'" />
        <RibbonButton label="矩阵" @click="ui.generateKind = 'matrix'" />
        <RibbonButton label="单位矩阵" @click="ui.generateKind = 'identity'" />
      </RibbonGroup>
      <RibbonGroup label="抽样">
        <RibbonButton label="抽样" :disabled="!hasDoc" @click="ui.sampleOpen = true" />
      </RibbonGroup>
      <RibbonGroup label="排序与去重">
        <RibbonButton label="升序" :disabled="!hasDoc" @click="workspace.transform('sortasc')" />
        <RibbonButton label="降序" :disabled="!hasDoc" @click="workspace.transform('sortdesc')" />
        <RibbonButton label="逆序" :disabled="!hasDoc" @click="workspace.transform('reverse')" />
        <RibbonButton label="乱序" :disabled="!hasDoc" @click="workspace.transform('shuffle')" />
        <RibbonButton label="去重" :disabled="!hasDoc" @click="workspace.transform('distinct')" />
      </RibbonGroup>
    </template>
  </div>
</template>

<style scoped>
.ribbon {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  gap: 11px 0;
  padding: 6px 16px 8px;
  border-bottom: 1px solid var(--fr-border);
  background: var(--fr-bg);
  flex: 0 0 auto;
}
</style>
