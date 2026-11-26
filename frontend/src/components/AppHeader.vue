<script setup lang="ts">
import { useUi, type RibbonTab } from '../stores/ui'
import FindPanel from './FindPanel.vue'

const ui = useUi()

const tabs: { key: RibbonTab; label: string }[] = [
  { key: 'file', label: '文件' },
  { key: 'edit', label: '编辑' },
  { key: 'formula', label: '公式' },
  { key: 'data', label: '数据' },
  { key: 'geometry', label: '几何' },
  { key: 'ledger', label: '分账' },
]

function selectTab(key: RibbonTab): void {
  ui.ribbon = key
}

function toggleFind(): void {
  if (ui.findOpen) {
    ui.findOpen = false
  } else {
    ui.openFind('find')
  }
}
</script>

<template>
  <header class="app-header">
    <nav class="tabs" aria-label="功能区">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        class="tab"
        :class="{ on: ui.ribbon === tab.key }"
        type="button"
        @click="selectTab(tab.key)"
      >
        {{ tab.label }}
      </button>
    </nav>

    <div class="actions">
      <div class="views" role="group" aria-label="面板开关">
        <button
          class="fr-icon-btn view-btn"
          :class="{ on: ui.sidebar }"
          type="button"
          title="文件夹面板"
          :aria-pressed="ui.sidebar"
          @click="ui.sidebar = !ui.sidebar"
        >
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
            <path class="band" d="M6.2 4.4h2.9v15.2H6.2a2.9 2.9 0 0 1-2.9-2.9V7.3a2.9 2.9 0 0 1 2.9-2.9z" fill="currentColor" stroke="none" />
            <rect x="3.3" y="4.4" width="17.4" height="15.2" rx="2.9" />
            <path d="M9.1 4.4v15.2" />
          </svg>
        </button>
        <button
          class="fr-icon-btn view-btn"
          :class="{ on: ui.outputOpen }"
          type="button"
          title="输出面板"
          :aria-pressed="ui.outputOpen"
          @click="ui.outputOpen = !ui.outputOpen"
        >
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
            <path class="band" d="M3.3 15.6h17.4v1.1a2.9 2.9 0 0 1-2.9 2.9H6.2a2.9 2.9 0 0 1-2.9-2.9z" fill="currentColor" stroke="none" />
            <rect x="3.3" y="4.4" width="17.4" height="15.2" rx="2.9" />
            <path d="M3.3 15.6h17.4" />
          </svg>
        </button>
        <button
          class="fr-icon-btn view-btn"
          :class="{ on: ui.solsticeOpen }"
          type="button"
          title="Solstice 面板"
          :aria-pressed="ui.solsticeOpen"
          @click="ui.solsticeOpen = !ui.solsticeOpen"
        >
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
            <path class="band" d="M15.1 4.4h2.9a2.9 2.9 0 0 1 2.9 2.9v9.4a2.9 2.9 0 0 1-2.9 2.9h-2.9z" fill="currentColor" stroke="none" />
            <rect x="3.3" y="4.4" width="17.4" height="15.2" rx="2.9" />
            <path d="M15.1 4.4v15.2" />
          </svg>
        </button>
      </div>

      <div class="find-wrap">
        <button class="fr-icon-btn" :class="{ on: ui.findOpen }" type="button" title="查找与替换 (Ctrl+F)" @click="toggleFind">
          <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9">
            <circle cx="11" cy="11" r="6.4" />
            <path d="M16 16l4.6 4.6" stroke-linecap="round" />
          </svg>
        </button>
        <FindPanel v-if="ui.findOpen" />
      </div>
      <button class="fr-icon-btn" type="button" title="设置" @click="ui.settingsOpen = true">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
          <circle cx="12" cy="12" r="3" />
          <path d="M19.4 15a1.7 1.7 0 0 0 .34 1.87l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.7 1.7 0 0 0-1.87-.34 1.7 1.7 0 0 0-1 1.55V21a2 2 0 1 1-4 0v-.09a1.7 1.7 0 0 0-1.1-1.55 1.7 1.7 0 0 0-1.87.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.7 1.7 0 0 0 4.6 15a1.7 1.7 0 0 0-1.55-1H3a2 2 0 1 1 0-4h.09a1.7 1.7 0 0 0 1.55-1.1 1.7 1.7 0 0 0-.34-1.87l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.7 1.7 0 0 0 9 4.6a1.7 1.7 0 0 0 1-1.55V3a2 2 0 1 1 4 0v.09a1.7 1.7 0 0 0 1 1.55 1.7 1.7 0 0 0 1.87-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.7 1.7 0 0 0-.34 1.87V9a1.7 1.7 0 0 0 1.55 1H21a2 2 0 1 1 0 4h-.09a1.7 1.7 0 0 0-1.51 1z" />
        </svg>
      </button>
      <button class="fr-icon-btn" type="button" title="关于" @click="ui.aboutOpen = true">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <circle cx="12" cy="12" r="9" />
          <path d="M12 11v6M12 7.5v.5" stroke-linecap="round" />
        </svg>
      </button>
    </div>
  </header>
</template>

<style scoped>
.app-header {
  display: flex;
  align-items: center;
  gap: 18px;
  height: var(--fr-header-h);
  padding: 0 14px;
  border-bottom: 1px solid var(--fr-border);
  background: var(--fr-bg);
  flex: 0 0 auto;
}

.tabs {
  display: flex;
  align-items: center;
  gap: 2px;
  height: 100%;
}

.tab {
  position: relative;
  height: 32px;
  padding: 0 13px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--fr-muted);
  font-size: 13.5px;
  cursor: pointer;
  transition: background .13s, color .13s;
}

.tab:hover {
  background: var(--fr-surface-alt);
  color: var(--fr-text);
}

.tab.on {
  background: var(--fr-primary-soft);
  color: var(--fr-primary-dark);
  font-weight: 600;
}

.tab:focus-visible {
  outline: none;
  box-shadow: 0 0 0 3px var(--fr-primary-ring);
}

.actions {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-left: auto;
}

/* 三个面板开关：关是空框，开是填色块 */
.views {
  display: flex;
  align-items: center;
  gap: 2px;
  margin-right: 4px;
  padding-right: 8px;
  border-right: 1px solid var(--fr-border);
}

.band {
  opacity: 0;
  transition: opacity .13s;
}

.view-btn.on .band {
  opacity: 1;
}

/* 查找面板挂在图标下方，锚点跟着图标走 */
.find-wrap {
  position: relative;
  display: inline-flex;
}

.fr-icon-btn.on {
  background: var(--fr-primary-soft);
  color: var(--fr-primary);
}
</style>
