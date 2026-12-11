<script setup lang="ts">
import { computed, ref } from 'vue'
import type { TreeNode } from '../types/api'
import {
  activePrefs,
  activeServer,
  activeServerId,
  activeTree,
  activeWorkspace,
  activeWorkspaceId,
  createNewFile,
  loadFileTree,
  refreshAllServers,
  refreshServer,
  selectWorkspace,
  state,
} from '../stores/appStore'
import FileTreeNode from './FileTreeNode.vue'

const filterQuery = ref('')
const showHiddenFolders = ref(false)
const creatingFile = ref(false)
const newFilePath = ref('')

function filterNodes(nodes: TreeNode[], q: string): TreeNode[] {
  const lower = q.trim().toLowerCase()
  if (!lower) return nodes
  const out: TreeNode[] = []
  for (const n of nodes) {
    if (n.dir) {
      const matchedChildren = filterNodes(n.children || [], lower)
      if (n.label.toLowerCase().includes(lower) || matchedChildren.length > 0) {
        out.push({ ...n, children: matchedChildren })
      }
    } else if (n.label.toLowerCase().includes(lower) || n.id.toLowerCase().includes(lower)) {
      out.push(n)
    }
  }
  return out
}

const orderedTreeNodes = computed<TreeNode[]>(() => {
  const nodes = activeTree.value?.nodes || []
  const filtered = filterNodes(nodes, filterQuery.value)
  const pinned = new Set(activePrefs.value.pinnedFolders)
  const pinnedNodes: TreeNode[] = []
  const regularNodes: TreeNode[] = []
  for (const n of filtered) {
    if (pinned.has(n.id)) {
      pinnedNodes.push(n)
    } else {
      regularNodes.push(n)
    }
  }
  return [...pinnedNodes, ...regularNodes]
})

const hiddenCount = computed(() => activePrefs.value.hiddenFolders.length)

function statusDotClass(serverId: string): string {
  const st = state.runtime[serverId]?.status
  if (st === 'online') return 'dot-online'
  if (st === 'connecting') return 'dot-connecting'
  if (st === 'error') return 'dot-error'
  return 'dot-idle'
}

async function submitNewFile() {
  const p = newFilePath.value.trim()
  if (!p) return
  const ok = await createNewFile(p, '')
  if (ok) {
    newFilePath.value = ''
    creatingFile.value = false
  }
}

function toggleTheme() {
  state.theme = state.theme === 'dark' ? 'light' : 'dark'
}

function collapseDrawer() {
  state.drawerCollapsed = true
  state.drawerOpen = false
}
</script>

<template>
  <aside
    class="drawer"
    :class="{ open: state.drawerOpen, collapsed: state.drawerCollapsed }"
  >
    <!-- Header -->
    <div class="drawer-header">
      <div class="brand">
        <img src="/icon-192.png" alt="Remote Agent" class="brand-img" />
        <span class="brand-title">Remote Agent</span>
      </div>
      <div class="header-actions">
        <button class="tiny-btn" title="Refresh all servers" @click="refreshAllServers()">↻</button>
        <button class="tiny-btn" title="Collapse left drawer (⌘B / Ctrl+B)" @click="collapseDrawer">«</button>
      </div>
    </div>

    <!-- Servers & Workspaces Switcher -->
    <section class="drawer-section workspaces-section">
      <div class="section-title">
        <span>SERVERS &amp; WORKSPACES</span>
        <button class="link-btn" @click="state.settingsOpen = true">+ Manage</button>
      </div>

      <div v-if="state.servers.length === 0" class="empty-hint">
        No servers added yet.
        <button class="primary-btn full-btn" @click="state.settingsOpen = true">Add Server</button>
      </div>

      <div v-else class="server-list">
        <div v-for="srv in state.servers" :key="srv.id" class="server-group">
          <div class="server-row" @click="refreshServer(srv.id)" :title="`${srv.url} (click to refresh)`">
            <span class="status-dot" :class="statusDotClass(srv.id)"></span>
            <span class="server-name">{{ state.runtime[srv.id]?.info?.name || srv.name }}</span>
            <span class="server-count" v-if="state.runtime[srv.id]?.info">
              {{ state.runtime[srv.id]?.info?.workspaces.length }}
            </span>
          </div>

          <div v-if="state.runtime[srv.id]?.status === 'error'" class="server-error">
            {{ state.runtime[srv.id]?.error || 'Offline' }}
          </div>

          <div v-if="state.runtime[srv.id]?.info?.workspaces?.length" class="ws-list">
            <div
              v-for="ws in state.runtime[srv.id]?.info?.workspaces"
              :key="ws.id"
              class="ws-item"
              :class="{
                active: activeServerId === srv.id && activeWorkspaceId === ws.id,
              }"
              @click="selectWorkspace(srv.id, ws.id, $event.metaKey || $event.ctrlKey)"
            >
              <span class="ws-color" :style="{ background: ws.color }"></span>
              <span class="ws-icon">{{ ws.icon }}</span>
              <span class="ws-name">{{ ws.name }}</span>
              <span v-if="ws.readOnly" class="ws-ro">RO</span>
              <button
                class="ws-new-tab"
                title="Open in new tab"
                @click.stop="selectWorkspace(srv.id, ws.id, true)"
              >
                +
              </button>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Active Workspace File Tree -->
    <section class="drawer-section files-section" v-if="activeWorkspace && activeServer">
      <div class="section-title">
        <span>FILES · {{ activeWorkspace.name }}</span>
        <div class="file-title-actions">
          <button
            v-if="!activeWorkspace.readOnly"
            class="tiny-btn"
            title="New file"
            @click="creatingFile = !creatingFile"
          >
            +
          </button>
          <button
            class="tiny-btn"
            :class="{ active: showHiddenFolders }"
            :title="hiddenCount ? `Toggle hidden folders (${hiddenCount})` : 'Hover a folder to pin or hide it'"
            @click="showHiddenFolders = !showHiddenFolders"
          >
            👁{{ hiddenCount > 0 ? hiddenCount : '' }}
          </button>
          <button class="tiny-btn" title="Refresh file tree" @click="loadFileTree()">↻</button>
        </div>
      </div>

      <div v-if="creatingFile" class="new-file-box">
        <input
          v-model="newFilePath"
          class="input new-file-input"
          placeholder="e.g. notes/idea.md"
          @keydown.enter="submitNewFile"
          @keydown.esc="creatingFile = false"
        />
        <button class="primary-btn sm-btn" @click="submitNewFile">Create</button>
      </div>

      <div class="tree-search">
        <input
          v-model="filterQuery"
          class="input search-input"
          placeholder="Filter files..."
        />
      </div>

      <div class="tree-scroll">
        <div v-if="state.treeLoading" class="empty-hint">Loading files…</div>
        <div v-else-if="state.treeError" class="server-error">{{ state.treeError }}</div>
        <div v-else-if="orderedTreeNodes.length === 0" class="empty-hint">No matching files</div>
        <template v-else>
          <FileTreeNode
            v-for="node in orderedTreeNodes"
            :key="node.id"
            :node="node"
            :top-level="true"
            :show-hidden="showHiddenFolders"
            :query="filterQuery"
          />
        </template>
      </div>
    </section>

    <!-- Footer -->
    <div class="drawer-footer">
      <button class="icon-btn footer-btn" @click="state.settingsOpen = true">
        ⚙️ Settings &amp; Servers
      </button>
      <button class="icon-btn" :title="`Switch to ${state.theme === 'dark' ? 'light' : 'dark'} theme`" @click="toggleTheme">
        {{ state.theme === 'dark' ? '☀️' : '🌙' }}
      </button>
    </div>
  </aside>
</template>

<style scoped>
.drawer {
  width: 286px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background: var(--bg-elev);
  border-right: 1px solid var(--border);
  height: 100%;
  overflow: hidden;
  padding-top: env(safe-area-inset-top);
  padding-bottom: env(safe-area-inset-bottom);
  transition: width 0.18s ease, border-color 0.18s ease;
}

.drawer.collapsed {
  width: 0;
  border-right-color: transparent;
}

.drawer-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 11px 12px;
  border-bottom: 1px solid var(--border);
  min-width: 286px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 700;
  font-size: 14.5px;
}

.brand-img {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  object-fit: cover;
}

.header-actions {
  display: flex;
  gap: 4px;
}

.drawer-section {
  display: flex;
  flex-direction: column;
  padding: 10px 10px 6px;
  min-width: 286px;
}

.workspaces-section {
  max-height: 38%;
  overflow-y: auto;
  border-bottom: 1px solid var(--border);
}

.files-section {
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.05em;
  color: var(--text-muted);
  padding: 0 4px 6px;
}

.file-title-actions {
  display: flex;
  gap: 3px;
}

.link-btn {
  border: none;
  background: transparent;
  color: var(--accent-hover);
  font-size: 11px;
  font-weight: 600;
  padding: 2px 4px;
}

.tiny-btn {
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-muted);
  border-radius: 6px;
  padding: 2px 6px;
  font-size: 13px;
}

.tiny-btn:hover,
.tiny-btn.active {
  background: var(--bg-hover);
  color: var(--text);
}

.server-group {
  margin-bottom: 8px;
}

.server-row {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 5px 6px;
  border-radius: 6px;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--text-muted);
  cursor: pointer;
}

.server-row:hover {
  background: var(--bg-hover);
  color: var(--text);
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.dot-online { background: var(--success); }
.dot-connecting { background: var(--warning); }
.dot-error { background: var(--danger); }
.dot-idle { background: var(--text-muted); }

.server-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.server-count {
  font-size: 11px;
  background: var(--bg-panel);
  padding: 1px 6px;
  border-radius: 10px;
}

.server-error {
  font-size: 11.5px;
  color: var(--danger);
  padding: 2px 8px 4px 20px;
}

.ws-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding-left: 8px;
}

.ws-item {
  display: flex;
  align-items: center;
  gap: 7px;
  width: 100%;
  padding: 6px 8px;
  border-radius: 7px;
  font-size: 13px;
  color: var(--text);
  cursor: pointer;
  transition: background 0.12s;
}

.ws-item:hover {
  background: var(--bg-hover);
}

.ws-item.active {
  background: var(--bg-active);
  color: var(--accent-hover);
  font-weight: 600;
}

.ws-color {
  width: 4px;
  height: 16px;
  border-radius: 2px;
  flex-shrink: 0;
}

.ws-icon {
  font-size: 14px;
}

.ws-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ws-ro {
  font-size: 9px;
  padding: 1px 4px;
  border-radius: 4px;
  border: 1px solid var(--border);
  color: var(--text-muted);
}

.ws-new-tab {
  opacity: 0;
  border: none;
  background: transparent;
  color: var(--text-muted);
  font-size: 14px;
  padding: 0 5px;
  border-radius: 4px;
}

.ws-item:hover .ws-new-tab {
  opacity: 1;
}

.ws-new-tab:hover {
  background: var(--bg-panel);
  color: var(--text);
}

.new-file-box {
  display: flex;
  gap: 6px;
  margin-bottom: 6px;
}

.new-file-input {
  flex: 1;
  min-width: 0;
  padding: 5px 8px;
  font-size: 12px;
}

.sm-btn {
  padding: 5px 10px;
  font-size: 12px;
}

.tree-search {
  margin-bottom: 6px;
}

.search-input {
  width: 100%;
  padding: 6px 9px;
  font-size: 12.5px;
}

.tree-scroll {
  flex: 1;
  overflow-y: auto;
  padding-bottom: 8px;
}

.empty-hint {
  font-size: 12.5px;
  color: var(--text-muted);
  padding: 10px 6px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.full-btn {
  width: 100%;
}

.drawer-footer {
  display: flex;
  gap: 6px;
  padding: 10px;
  border-top: 1px solid var(--border);
  min-width: 286px;
}

.footer-btn {
  flex: 1;
}

@media (max-width: 860px) {
  .drawer,
  .drawer.collapsed {
    position: fixed;
    top: 0;
    left: 0;
    bottom: 0;
    z-index: 50;
    width: 84vw;
    max-width: 320px;
    border-right: 1px solid var(--border);
    transform: translateX(-100%);
    transition: transform 0.2s ease;
    box-shadow: var(--shadow);
  }

  .drawer.open {
    transform: translateX(0);
  }

  .drawer-header,
  .drawer-section,
  .drawer-footer {
    min-width: 0;
  }

  .ws-new-tab {
    opacity: 0.7;
  }
}
</style>
