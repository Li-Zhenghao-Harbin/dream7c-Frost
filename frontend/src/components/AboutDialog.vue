<script setup lang="ts">
import { computed } from 'vue'

import { api } from '../api'
import { useUi } from '../stores/ui'
import { useWorkspace } from '../stores/workspace'
import BaseModal from './BaseModal.vue'

const ui = useUi()
const workspace = useWorkspace()

const version = computed(() => workspace.version || '—')

function openSite(): void {
  void api.openExternal('https://www.dream7c.com')
}
</script>

<template>
  <BaseModal title="关于 柒幻 霜降" @close="ui.aboutOpen = false">
    <div class="about">
      <svg class="mark" width="44" height="44" viewBox="0 0 24 24" aria-hidden="true">
        <path d="M12 2v20M3.5 7l17 10M20.5 7l-17 10" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" />
        <circle cx="12" cy="12" r="3.1" fill="currentColor" opacity=".18" />
      </svg>
      <h3 class="name">柒幻 霜降</h3>
      <p class="version">v {{ version }}</p>
      <p class="line">纯文本数据处理与 Solstice 脚本</p>
      <p class="line">总设计师 李正浩</p>
      <p class="line">版权所有 © 2026 柒幻工作室</p>
      <button class="site" type="button" @click="openSite">www.dream7c.com</button>
    </div>
    <template #footer>
      <button class="fr-btn primary" type="button" @click="ui.aboutOpen = false">确认</button>
    </template>
  </BaseModal>
</template>

<style scoped>
.about {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 10px 0 4px;
  text-align: center;
}

.mark {
  color: var(--fr-primary);
}

.name {
  margin: 12px 0 2px;
  font-size: 17px;
  font-weight: 650;
}

.version {
  margin: 0 0 14px;
  color: var(--fr-faint);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

.line {
  margin: 0 0 5px;
  color: var(--fr-muted);
  font-size: 12.5px;
}

.site {
  margin-top: 10px;
  border: 0;
  background: transparent;
  color: var(--fr-primary);
  font-size: 12.5px;
  text-decoration: underline;
  text-underline-offset: 3px;
  cursor: pointer;
}

.site:hover {
  color: var(--fr-primary-dark);
}
</style>
