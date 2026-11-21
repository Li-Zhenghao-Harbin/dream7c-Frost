<script setup lang="ts">
import { useUi } from '../stores/ui'
import BaseModal from './BaseModal.vue'

const ui = useUi()

const groups = [
  { label: '求和与统计', ops: 'sum · prod · max · min · mean · median · mode · range' },
  { label: '离散程度', ops: 'var · vars · sd · sds · cv' },
  { label: '取整与符号', ops: 'abs · neg · ceil · floor · round' },
  { label: '数学与三角函数', ops: 'sqrt · exp · fac · sin · cos · tan' },
  { label: '整数运算', ops: 'pow · mod · perm · comb · gcd · lcm' },
  { label: '随机与排列', ops: 'rnd · sort · select · count · split' },
]
</script>

<template>
  <BaseModal title="Solstice 语法" wide @close="ui.helpOpen = false">
    <p class="lead">
      一条命令由「操作 + 数据 + 去向」组成，用反斜杠 <code>\</code> 分隔多条命令。数据可以写字面量，也可以
      <code>from f1</code> 读取文档组。
    </p>

    <section class="block">
      <h3>数据源</h3>
      <ul class="plain">
        <li><code>1 2 3</code> 字面量，支持 <code>pi</code> <code>ee</code> <code>ans</code></li>
        <li><code>from f1</code> / <code>from f2</code> 第一组、第二组文档</li>
        <li><code>from f</code> 当前活动文档，<code>from output</code> 输出窗口</li>
      </ul>
    </section>

    <section class="block">
      <h3>命令</h3>
      <dl class="ops">
        <template v-for="group in groups" :key="group.label">
          <dt>{{ group.label }}</dt>
          <dd><code>{{ group.ops }}</code></dd>
        </template>
      </dl>
    </section>

    <section class="block">
      <h3>修饰与去向</h3>
      <ul class="plain">
        <li><code>to f1</code> / <code>to f2</code> / <code>to f</code> 写回文档</li>
        <li><code>to output</code> 输出窗口，<code>to clipboard</code> 剪贴板</li>
        <li><code>sort from f1 reverse</code> 降序，<code>distinct</code> 去重</li>
        <li><code>select from f1 &gt;10 &lt;=20</code> 按条件筛选</li>
        <li><code>split from f1 by 5</code> 每 5 项一行，<code>into 4</code> 固定 4 行</li>
      </ul>
    </section>

    <section class="block">
      <h3>示例</h3>
      <pre class="sample">sum 1 2 3 4 5 to f1
mean from f1 to output
sort from f1 reverse to f1
split from f1 by 3 to f2</pre>
      <p class="muted">把示例粘进 Solstice 面板即可运行。</p>
    </section>

    <template #footer>
      <button class="fr-btn" type="button" @click="ui.helpOpen = false">关闭</button>
    </template>
  </BaseModal>
</template>

<style scoped>
.lead {
  margin: 0 0 16px;
  color: var(--fr-muted);
  font-size: 13px;
  line-height: 1.8;
}

.block {
  margin-bottom: 18px;
}

.block:last-of-type {
  margin-bottom: 0;
}

h3 {
  margin: 0 0 8px;
  font-size: 12.5px;
  font-weight: 650;
}

code {
  padding: 1px 5px;
  border-radius: 5px;
  background: var(--fr-surface-alt);
  color: var(--fr-primary-dark);
  font-family: Consolas, "Courier New", monospace;
  font-size: 12px;
}

ul.plain {
  margin: 0;
  padding-left: 18px;
  color: var(--fr-muted);
  font-size: 12.5px;
  line-height: 2;
}

ul.plain code {
  color: var(--fr-text);
}

.ops {
  display: grid;
  grid-template-columns: 128px minmax(0, 1fr);
  gap: 7px 12px;
  margin: 0;
  align-items: baseline;
}

.ops dt {
  color: var(--fr-muted);
  font-size: 12.5px;
}

.ops dd {
  margin: 0;
}

.sample {
  margin: 0 0 8px;
  padding: 12px 14px;
  border: 1px solid var(--fr-border);
  border-radius: var(--fr-radius-sm);
  background: var(--fr-surface-alt);
  color: var(--fr-text);
  font-family: Consolas, "Courier New", monospace;
  font-size: 12px;
  line-height: 1.9;
  white-space: pre-wrap;
}

.muted {
  margin: 0;
  color: var(--fr-faint);
  font-size: 12px;
}
</style>
