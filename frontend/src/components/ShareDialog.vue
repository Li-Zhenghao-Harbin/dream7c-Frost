<script setup lang="ts">
import { ref } from 'vue'

import BaseModal from './BaseModal.vue'

const props = defineProps<{ members: string[]; selected: number[] }>()
const emit = defineEmits<{ (e: 'confirm', value: number[]): void; (e: 'close'): void }>()

const checked = ref<number[]>([...props.selected])

function has(index: number): boolean {
  return checked.value.includes(index)
}

function toggle(index: number): void {
  checked.value = has(index)
    ? checked.value.filter(item => item !== index)
    : [...checked.value, index].sort((a, b) => a - b)
}

function all(): void {
  checked.value = props.members.map((_, index) => index)
}

function invert(): void {
  checked.value = props.members.map((_, index) => index).filter(index => !has(index))
}

function confirm(): void {
  emit('confirm', [...checked.value])
}
</script>

<template>
  <BaseModal title="共享者" @close="emit('close')">
    <div class="tools">
      <span class="count">已选 {{ checked.length }} / {{ members.length }} 人</span>
      <span class="spacer" />
      <button class="fr-btn ghost small" type="button" @click="all">全选</button>
      <button class="fr-btn ghost small" type="button" @click="invert">反选</button>
    </div>

    <ul class="members">
      <li v-for="(name, index) in members" :key="name">
        <label class="pick">
          <input :checked="has(index)" type="checkbox" @change="toggle(index)" />
          <span>{{ name }}</span>
        </label>
      </li>
    </ul>

    <template #footer>
      <button class="fr-btn" type="button" @click="emit('close')">取消</button>
      <button class="fr-btn primary" type="button" @click="confirm">确定</button>
    </template>
  </BaseModal>
</template>

<style scoped>
.tools {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 8px;
}

.count {
  color: var(--fr-muted);
  font-size: 12px;
}

.spacer {
  flex: 1;
}

.small {
  height: 24px;
  padding: 0 9px;
  font-size: 12px;
}

.members {
  margin: 0;
  padding: 0;
  max-height: 300px;
  overflow: auto;
  list-style: none;
  border: 1px solid var(--fr-border);
  border-radius: 8px;
}

.members li + li {
  border-top: 1px solid var(--fr-border);
}

.pick {
  display: flex;
  align-items: center;
  gap: 9px;
  height: 32px;
  padding: 0 12px;
  color: var(--fr-text);
  font-size: 12.5px;
  cursor: pointer;
}

.pick:hover {
  background: var(--fr-surface-alt);
}

.pick input {
  accent-color: var(--fr-primary);
}
</style>
