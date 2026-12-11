<script setup lang="ts">
import { computed } from 'vue'
import type { TreeNode } from '../types/api'
import {
  activePrefs,
  activeTab,
  openFile,
  toggleExpandFolder,
  toggleHideFolder,
  togglePinFolder,
} from '../stores/appStore'

const props = defineProps<{
  node: TreeNode
  depth?: number
  topLevel?: boolean
  showHidden?: boolean
  query?: string
}>()

const currentDepth = computed(() => props.depth ?? 0)
const isExpanded = computed(() => {
  if (props.query && props.query.trim().length > 0) return true
  return activePrefs.value.expandedFolders.includes(props.node.id)
})
const isPinned = computed(() => activePrefs.value.pinnedFolders.includes(props.node.id))
const isHidden = computed(() => activePrefs.value.hiddenFolders.includes(props.node.id))
const isActive = computed(() => !props.node.dir && activeTab.value?.activeFile?.path === props.node.id)

function fileIcon(node: TreeNode): string {
  if (node.dir) return isExpanded.value ? '📂' : '📁'
  const lower = node.label.toLowerCase()
  if (lower.endsWith('.md')) return '📝'
  if (lower.endsWith('.json') || lower.endsWith('.yaml') || lower.endsWith('.yml')) return '⚙️'
  if (lower.endsWith('.csv') || lower.endsWith('.tsv')) return '📊'
  if (/\.(png|jpg|jpeg|gif|webp|svg)$/.test(lower)) return '🖼️'
  if (lower.endsWith('.pdf')) return '📕'
  if (/\.(py|ts|js|go|rs|vue|html|css|sh)$/.test(lower)) return '💻'
  return '📄'
}

function handleClick() {
  if (props.node.dir) {
    toggleExpandFolder(props.node.id)
  } else {
    void openFile(props.node.id)
  }
}
</script>

<template>
  <div v-if="!isHidden || showHidden" class="tree-item-wrap">
    <div
      class="tree-row"
      :class="{ active: isActive, hidden: isHidden }"
      :style="{ paddingLeft: `${8 + currentDepth * 14}px` }"
      @click="handleClick"
    >
      <span class="tree-caret" v-if="node.dir">{{ isExpanded ? '▾' : '▸' }}</span>
      <span class="tree-caret" v-else></span>
      <span class="tree-icon">{{ fileIcon(node) }}</span>
      <span class="tree-label" :title="node.id">{{ node.label }}</span>
      <span v-if="node.readOnly && topLevel" class="ro-tag" title="Read-only">RO</span>
      <span v-if="isPinned && topLevel" class="pin-badge" title="Pinned">📌</span>

      <div v-if="topLevel && node.dir" class="row-actions" @click.stop>
        <button
          class="mini-action"
          :title="isPinned ? 'Unpin folder' : 'Pin folder to top'"
          @click="togglePinFolder(node.id)"
        >
          {{ isPinned ? '✕' : '📌' }}
        </button>
        <button
          class="mini-action"
          :title="isHidden ? 'Unhide folder' : 'Hide folder'"
          @click="toggleHideFolder(node.id)"
        >
          {{ isHidden ? '👁' : '🙈' }}
        </button>
      </div>
    </div>

    <div v-if="node.dir && isExpanded && node.children?.length" class="tree-children">
      <FileTreeNode
        v-for="child in node.children"
        :key="child.id"
        :node="child"
        :depth="currentDepth + 1"
        :show-hidden="showHidden"
        :query="query"
      />
    </div>
  </div>
</template>

<style scoped>
.tree-row {
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 5px 8px;
  border-radius: 6px;
  font-size: 13px;
  cursor: pointer;
  user-select: none;
  position: relative;
}

.tree-row:hover {
  background: var(--bg-hover);
}

.tree-row.active {
  background: var(--bg-active);
  color: var(--accent-hover);
  font-weight: 600;
}

.tree-row.hidden {
  opacity: 0.45;
}

.tree-caret {
  width: 12px;
  font-size: 10px;
  color: var(--text-muted);
  flex-shrink: 0;
  text-align: center;
}

.tree-icon {
  font-size: 13px;
  flex-shrink: 0;
}

.tree-label {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ro-tag {
  font-size: 9px;
  padding: 1px 4px;
  border-radius: 4px;
  border: 1px solid var(--border);
  color: var(--text-muted);
}

.pin-badge {
  font-size: 11px;
}

.row-actions {
  display: none;
  gap: 2px;
  flex-shrink: 0;
}

.tree-row:hover .row-actions {
  display: flex;
}

.mini-action {
  border: none;
  background: transparent;
  padding: 1px 4px;
  border-radius: 4px;
  font-size: 11px;
}

.mini-action:hover {
  background: var(--bg-panel);
}
</style>
