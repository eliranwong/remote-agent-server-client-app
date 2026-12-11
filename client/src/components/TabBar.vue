<script setup lang="ts">
import { ref } from 'vue'
import {
  activeTab,
  closeAllTabs,
  closeOtherTabs,
  closeTab,
  getServerForTab,
  getWorkspaceForTab,
  openNewTab,
  selectTab,
  state,
} from '../stores/appStore'
import type { WorkspaceTab } from '../types/api'

const menuOpen = ref(false)
const contextTabId = ref<string | null>(null)

function tabIcon(tab: WorkspaceTab): string {
  return getWorkspaceForTab(tab)?.icon || '💬'
}

function tabTooltip(tab: WorkspaceTab): string {
  const srv = getServerForTab(tab)?.name || 'No server'
  const ws = getWorkspaceForTab(tab)?.name || tab.workspaceId || 'No workspace'
  return `${tab.title} — ${ws} (${srv})`
}

function openMenuFor(tabId?: string) {
  contextTabId.value = tabId || activeTab.value?.id || null
  menuOpen.value = !menuOpen.value
}

function handleContextMenu(e: MouseEvent, tabId: string) {
  e.preventDefault()
  contextTabId.value = tabId
  menuOpen.value = true
}

function runAction(action: 'new' | 'close' | 'others' | 'all') {
  const target = contextTabId.value || activeTab.value?.id || ''
  menuOpen.value = false
  if (action === 'new') {
    void openNewTab()
  } else if (action === 'close' && target) {
    closeTab(target)
  } else if (action === 'others' && target) {
    closeOtherTabs(target)
  } else if (action === 'all') {
    closeAllTabs()
  }
}
</script>

<template>
  <div class="tab-bar" v-if="state.tabs.length > 0">
    <div class="tab-strip" role="tablist">
      <div
        v-for="tab in state.tabs"
        :key="tab.id"
        role="tab"
        class="tab-pill"
        :class="{ active: state.activeTabId === tab.id }"
        :title="tabTooltip(tab)"
        @click="selectTab(tab.id)"
        @contextmenu="handleContextMenu($event, tab.id)"
      >
        <span v-if="tab.streaming" class="tab-dot streaming" title="Agent running"></span>
        <span v-else-if="tab.hasUnread" class="tab-dot unread" title="Reply finished"></span>
        <span class="tab-icon">{{ tabIcon(tab) }}</span>
        <span class="tab-title">{{ tab.title }}</span>
        <span v-if="tab.dirtyEditor" class="dirty-dot" title="Unsaved file edits">●</span>
        <button
          class="tab-close"
          title="Close tab"
          @click.stop="closeTab(tab.id)"
        >
          ×
        </button>
      </div>

      <button
        class="tab-add"
        title="New tab (parallel conversation)"
        @click="openNewTab()"
      >
        +
      </button>
    </div>

    <div class="tab-menu-wrap">
      <button
        class="tab-menu-btn"
        title="Tab actions (Close, Close Others, Close All)"
        @click="openMenuFor()"
      >
        <span class="tab-count">{{ state.tabs.length }}</span> ▾
      </button>

      <div v-if="menuOpen" class="tab-menu-backdrop" @click="menuOpen = false"></div>
      <div v-if="menuOpen" class="tab-menu-popover">
        <button class="menu-item" @click="runAction('new')">＋ New Tab</button>
        <button class="menu-item" @click="runAction('close')">✕ Close Tab</button>
        <button
          class="menu-item"
          :disabled="state.tabs.length <= 1"
          @click="runAction('others')"
        >
          ⊘ Close Other Tabs
        </button>
        <button class="menu-item danger" @click="runAction('all')">🗑 Close All Tabs</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tab-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 4px 8px;
  background: var(--bg-panel);
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
  min-height: 36px;
}

.tab-strip {
  display: flex;
  align-items: center;
  gap: 4px;
  overflow-x: auto;
  -webkit-overflow-scrolling: touch;
  scrollbar-width: none;
  flex: 1;
  min-width: 0;
}

.tab-strip::-webkit-scrollbar {
  display: none;
}

.tab-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 210px;
  min-width: 96px;
  padding: 4px 8px;
  border-radius: 7px;
  font-size: 12.5px;
  background: transparent;
  border: 1px solid transparent;
  color: var(--text-muted);
  cursor: pointer;
  flex-shrink: 0;
  user-select: none;
  transition: background 0.12s, color 0.12s, border-color 0.12s;
}

.tab-pill:hover {
  background: var(--bg-hover);
  color: var(--text);
}

.tab-pill.active {
  background: var(--bg-elev);
  border-color: var(--border);
  color: var(--text);
  font-weight: 600;
}

.tab-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}

.tab-dot.streaming {
  background: var(--warning);
  animation: tabPulse 1.1s infinite ease-in-out;
}

.tab-dot.unread {
  background: var(--success);
}

@keyframes tabPulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.3; }
}

.tab-icon {
  font-size: 13px;
  flex-shrink: 0;
}

.tab-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dirty-dot {
  color: var(--warning);
  font-size: 10px;
}

.tab-close {
  border: none;
  background: transparent;
  color: var(--text-muted);
  font-size: 14px;
  line-height: 1;
  padding: 0 3px;
  border-radius: 4px;
  flex-shrink: 0;
}

.tab-close:hover {
  background: var(--bg-hover);
  color: var(--text);
}

.tab-add {
  border: 1px dashed var(--border);
  background: transparent;
  color: var(--text-muted);
  border-radius: 7px;
  width: 26px;
  height: 26px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 15px;
  flex-shrink: 0;
}

.tab-add:hover {
  border-color: var(--accent);
  color: var(--text);
  background: var(--bg-hover);
}

.tab-menu-wrap {
  position: relative;
  flex-shrink: 0;
}

.tab-menu-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 1px solid var(--border);
  background: var(--bg-elev);
  color: var(--text-muted);
  border-radius: 7px;
  padding: 3px 8px;
  font-size: 12px;
}

.tab-menu-btn:hover {
  border-color: var(--accent);
  color: var(--text);
}

.tab-count {
  font-weight: 700;
  color: var(--text);
}

.tab-menu-backdrop {
  position: fixed;
  inset: 0;
  z-index: 60;
}

.tab-menu-popover {
  position: absolute;
  top: calc(100% + 4px);
  right: 0;
  z-index: 70;
  min-width: 170px;
  background: var(--bg-elev);
  border: 1px solid var(--border);
  border-radius: 10px;
  box-shadow: var(--shadow);
  padding: 4px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.menu-item {
  border: none;
  background: transparent;
  text-align: left;
  padding: 7px 10px;
  border-radius: 6px;
  font-size: 12.5px;
  color: var(--text);
}

.menu-item:hover:not(:disabled) {
  background: var(--bg-hover);
}

.menu-item:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.menu-item.danger {
  color: var(--danger);
}
</style>
