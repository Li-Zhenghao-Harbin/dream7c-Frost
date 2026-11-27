<script setup lang="ts">
import logo from '../assets/logo.png'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import BaseModal from './BaseModal.vue'

const ui = useUi()
const workspace = useWorkspace()

function close(): void {
  ui.aboutOpen = false
}
</script>

<template>
  <BaseModal title="关于" @close="close">
    <div class="hero">
      <img :src="logo" alt="" class="logo" />
      <h1>柒幻 霜降</h1>
      <p class="version">v {{ workspace.version || '4.2.0' }}</p>
    </div>

    <p class="copyright">总设计师 | 李正浩</p>
    <p class="copyright">版权所有 © 2019-2026 柒幻工作室</p>
    <p class="copyright">www.dream7c.com</p>
  </BaseModal>
</template>

<style scoped>
.hero {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 10px 0 26px;
  text-align: center;
}

.logo {
  width: 64px;
  height: 64px;
  object-fit: contain;
}

.hero h1 {
  margin: 2px 0 0;
  font-size: 19px;
  font-weight: 650;
}

.version {
  margin: 0;
  color: var(--fr-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

.copyright {
  margin: 0;
  color: var(--fr-faint);
  font-size: 11.5px;
  text-align: center;
}
</style>
