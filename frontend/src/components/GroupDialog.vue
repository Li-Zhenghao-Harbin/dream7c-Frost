<script setup lang="ts">
import { ref } from 'vue'

import { toast } from '../composables/toast'
import { useLedger } from '../stores/ledger'
import BaseModal from './BaseModal.vue'

const ledger = useLedger()

const draft = ref<string[]>([...ledger.members])
const name = ref('')

function add(): void {
  const value = name.value.trim()
  if (!value) return
  if (draft.value.includes(value)) {
    toast('成员已存在', 'error')
    return
  }
  draft.value.push(value)
  name.value = ''
}

function remove(index: number): void {
  draft.value.splice(index, 1)
}

async function submit(): Promise<void> {
  if (await ledger.saveMembers(draft.value)) ledger.groupOpen = false
}
</script>

<template>
  <BaseModal title="群组" @close="ledger.groupOpen = false">
    <ul v-if="draft.length" class="members">
      <li v-for="(member, index) in draft" :key="member">
        <span class="name">{{ member }}</span>
        <button class="fr-icon-btn tiny" type="button" title="移除" @click="remove(index)">
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M6 6l12 12M18 6L6 18" stroke-linecap="round" />
          </svg>
        </button>
      </li>
    </ul>
    <p v-else class="empty">还没有成员</p>

    <div class="add">
      <input v-model="name" class="fr-input" type="text" placeholder="成员姓名" @keydown.enter.prevent="add" />
      <button class="fr-btn" type="button" @click="add">添加</button>
    </div>

    <template #footer>
      <button class="fr-btn" type="button" @click="ledger.groupOpen = false">取消</button>
      <button class="fr-btn primary" type="button" :disabled="ledger.busy" @click="submit">确定</button>
    </template>
  </BaseModal>
</template>

<style scoped>
.members {
  margin: 0 0 10px;
  padding: 0;
  max-height: 260px;
  overflow: auto;
  list-style: none;
  border: 1px solid var(--fr-border);
  border-radius: 8px;
}

.members li {
  display: flex;
  align-items: center;
  height: 34px;
  padding: 0 8px 0 12px;
  color: var(--fr-text);
  font-size: 12.5px;
}

.members li + li {
  border-top: 1px solid var(--fr-border);
}

.members li:hover {
  background: var(--fr-surface-alt);
}

.name {
  flex: 1;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.tiny {
  width: 26px;
  height: 26px;
}

.empty {
  margin: 0 0 10px;
  padding: 18px 0;
  border: 1px dashed var(--fr-border);
  border-radius: 8px;
  color: var(--fr-faint);
  font-size: 12.5px;
  text-align: center;
}

.add {
  display: flex;
  gap: 8px;
}
</style>
