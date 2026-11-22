<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import type { GeneratePayload } from '../types'
import BaseModal from './BaseModal.vue'

const ui = useUi()
const workspace = useWorkspace()

const kind = ui.generateKind ?? 'number'

const titles: Record<string, string> = {
  number: '随机数',
  letter: '随机字符',
  string: '字符串',
  arithmetic: '等差数列',
  geometric: '等比数列',
  matrix: '矩阵',
  identity: '单位矩阵',
}

const form = ref<GeneratePayload>({
  kind,
  min: kind === 'number' ? '0' : 'a',
  max: kind === 'number' ? '100' : 'z',
  count: kind === 'matrix' || kind === 'identity' ? 3 : 10,
  text: '',
  init: '1',
  step: kind === 'geometric' ? '2' : '1',
  value: '0',
  rows: 3,
  cols: 3,
  square: kind === 'identity',
})

// 方阵开启后列数恒等于行数，改行数时跟着走；关掉时保留最后一次的列数。
watch(
  () => [form.value.square, form.value.rows] as const,
  ([square, rows]) => {
    const n = Number(rows)
    if (square && Number.isFinite(n) && n > 0) form.value.cols = n
  },
)

const title = computed(() => titles[kind] ?? '生成数据')
const isMatrix = computed(() => kind === 'matrix' || kind === 'identity')
const isSeries = computed(() => kind === 'arithmetic' || kind === 'geometric')

async function submit(): Promise<void> {
  await workspace.generate({ ...form.value })
}
</script>

<template>
  <BaseModal :title="title" @close="ui.generateKind = null">
    <div v-if="kind === 'number'" class="fr-row">
      <div class="fr-field">
        <label class="fr-label">最小值</label>
        <input v-model="form.min" class="fr-input" spellcheck="false" />
      </div>
      <div class="fr-field">
        <label class="fr-label">最大值</label>
        <input v-model="form.max" class="fr-input" spellcheck="false" />
      </div>
      <div class="fr-field">
        <label class="fr-label">个数</label>
        <input v-model.number="form.count" class="fr-input" type="number" min="1" step="1" />
      </div>
    </div>

    <div v-else-if="kind === 'letter'" class="fr-row">
      <div class="fr-field">
        <label class="fr-label">起始字符</label>
        <input v-model="form.min" class="fr-input" maxlength="1" spellcheck="false" />
      </div>
      <div class="fr-field">
        <label class="fr-label">终止字符</label>
        <input v-model="form.max" class="fr-input" maxlength="1" spellcheck="false" />
      </div>
      <div class="fr-field">
        <label class="fr-label">个数</label>
        <input v-model.number="form.count" class="fr-input" type="number" min="1" step="1" />
      </div>
    </div>

    <div v-else-if="kind === 'string'" class="fr-row">
      <div class="fr-field">
        <label class="fr-label">内容</label>
        <input v-model="form.text" class="fr-input" spellcheck="false" />
      </div>
      <div class="fr-field">
        <label class="fr-label">重复次数</label>
        <input v-model.number="form.count" class="fr-input" type="number" min="1" step="1" />
      </div>
    </div>

    <div v-else-if="isSeries" class="fr-row">
      <div class="fr-field">
        <label class="fr-label">初值</label>
        <input v-model="form.init" class="fr-input" spellcheck="false" />
      </div>
      <div class="fr-field">
        <label class="fr-label">{{ kind === 'geometric' ? '公比' : '步长' }}</label>
        <input v-model="form.step" class="fr-input" spellcheck="false" />
      </div>
      <div class="fr-field">
        <label class="fr-label">项数</label>
        <input v-model.number="form.count" class="fr-input" type="number" min="1" step="1" />
      </div>
    </div>

    <template v-else-if="isMatrix">
      <div class="fr-row">
        <div class="fr-field">
          <label class="fr-label">行数</label>
          <input v-model.number="form.rows" class="fr-input" type="number" min="1" max="200" step="1" />
        </div>
        <div v-if="kind === 'matrix'" class="fr-field">
          <label class="fr-label">列数</label>
          <input v-model.number="form.cols" class="fr-input" type="number" min="1" max="200" step="1" :disabled="form.square" />
        </div>
      </div>
      <label v-if="kind === 'matrix'" class="fr-switch line">
        <input v-model="form.square" type="checkbox" />
        <span class="track" />
        方阵
      </label>
      <div v-if="kind === 'matrix'" class="fr-field">
        <label class="fr-label">填充值</label>
        <input v-model="form.value" class="fr-input" spellcheck="false" />
      </div>
    </template>

    <template #footer>
      <button class="fr-btn" type="button" @click="ui.generateKind = null">取消</button>
      <button class="fr-btn primary" type="button" @click="submit">确认</button>
    </template>
  </BaseModal>
</template>

<style scoped>
.line {
  display: flex;
  margin-bottom: 12px;
}
</style>
