<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  activeServer,
  activeTab,
  activeWorkspace,
  deleteActiveFile,
  openFile,
  reloadActiveFile,
  renameActiveFile,
  saveActiveFile,
} from '../stores/appStore'
import { buildRawFileURL } from '../services/remoteClient'
import { renderMarkdown } from '../utils/markdown'
import { parseCSV } from '../utils/csv'

const editing = ref(false)
const draft = ref('')
const renaming = ref(false)
const renameTarget = ref('')
const conflictBanner = ref(false)

const doc = computed(() => activeTab.value?.activeFile || null)
const isMaximized = computed(() => Boolean(activeTab.value?.readerMaximized))

const isTextEditable = computed(() => {
  if (!doc.value || doc.value.readOnly) return false
  return ['markdown', 'json', 'csv', 'code', 'text'].includes(doc.value.kind)
})

const formattedJSON = computed(() => {
  if (!doc.value || doc.value.kind !== 'json') return ''
  try {
    return JSON.stringify(JSON.parse(doc.value.text || ''), null, 2)
  } catch {
    return doc.value.text || ''
  }
})

const csvRows = computed(() => {
  if (!doc.value || doc.value.kind !== 'csv') return []
  return parseCSV(doc.value.text || '').slice(0, 500)
})

const rawDownloadURL = computed(() => {
  if (!activeServer.value || !activeWorkspace.value || !doc.value) return ''
  return buildRawFileURL(activeServer.value, activeWorkspace.value.id, doc.value.path, true)
})

const rawInlineURL = computed(() => {
  if (!activeServer.value || !activeWorkspace.value || !doc.value) return ''
  return buildRawFileURL(activeServer.value, activeWorkspace.value.id, doc.value.path, false)
})

watch(
  () => `${activeTab.value?.id || ''}:${doc.value?.path || ''}:${doc.value?.modTime || 0}`,
  () => {
    if (!editing.value) {
      draft.value = doc.value?.text || ''
    }
    renaming.value = false
    conflictBanner.value = false
  },
  { immediate: true }
)

watch(draft, (val) => {
  if (activeTab.value && editing.value) {
    activeTab.value.dirtyEditor = val !== (doc.value?.text || '')
  }
})

function startEdit() {
  if (!doc.value) return
  draft.value = doc.value.text || ''
  editing.value = true
  conflictBanner.value = false
}

function cancelEdit() {
  editing.value = false
  conflictBanner.value = false
  if (activeTab.value) activeTab.value.dirtyEditor = false
}

async function handleSave(force = false) {
  const result = await saveActiveFile(draft.value, force)
  if (result === 'saved') {
    editing.value = false
    conflictBanner.value = false
  } else if (result === 'conflict') {
    conflictBanner.value = true
  }
}

async function reloadFromServer() {
  editing.value = false
  conflictBanner.value = false
  await reloadActiveFile()
  draft.value = doc.value?.text || ''
}

function startRename() {
  if (!doc.value) return
  renameTarget.value = doc.value.path
  renaming.value = true
}

async function submitRename() {
  if (!renameTarget.value.trim()) return
  const ok = await renameActiveFile(renameTarget.value.trim())
  if (ok) {
    renaming.value = false
  }
}

async function confirmDelete() {
  if (!doc.value) return
  if (window.confirm(`Delete "${doc.value.path}"?`)) {
    await deleteActiveFile()
  }
}

function handleMarkdownClick(e: MouseEvent) {
  const target = e.target as HTMLElement | null
  const link = target?.closest('a[data-workspace-file]') as HTMLAnchorElement | null
  if (!link) return
  e.preventDefault()
  const rel = link.getAttribute('data-workspace-file')
  const fallback = link.getAttribute('data-workspace-fallback') || ''
  if (rel) void openFile(rel, fallback)
}

function toggleMaximize() {
  if (!activeTab.value) return
  activeTab.value.readerMaximized = !activeTab.value.readerMaximized
}

function closeViewer() {
  if (!activeTab.value) return
  if (activeTab.value.dirtyEditor && !window.confirm('Discard unsaved edits and close reader?')) {
    return
  }
  activeTab.value.activeFile = null
  activeTab.value.fileError = ''
  activeTab.value.dirtyEditor = false
  activeTab.value.readerMaximized = false
  activeTab.value.mobileTab = 'chat'
}

function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}
</script>

<template>
  <div class="viewer-panel">
    <div v-if="activeTab?.fileLoading" class="viewer-empty">Loading file…</div>
    <div v-else-if="activeTab?.fileError" class="viewer-empty error">
      <p>{{ activeTab.fileError }}</p>
      <button class="icon-btn" @click="closeViewer">Close</button>
    </div>
    <div v-else-if="!doc" class="viewer-empty">
      Select a file from the left drawer or click a file link in chat.
    </div>

    <template v-else>
      <div class="viewer-header">
        <div class="file-info">
          <span class="file-path" :title="doc.path">
            {{ doc.path }}
            <span v-if="activeTab?.dirtyEditor" class="unsaved-tag">● unsaved</span>
          </span>
          <span class="file-meta">
            {{ doc.kind }} · {{ formatSize(doc.size) }}
            <template v-if="doc.readOnly"> · Read-only</template>
          </span>
        </div>

        <div class="viewer-actions">
          <template v-if="editing">
            <button class="primary-btn sm" @click="handleSave(false)">Save</button>
            <button class="icon-btn sm" @click="cancelEdit">Cancel</button>
          </template>
          <template v-else>
            <button
              class="icon-btn sm desktop-only"
              :title="isMaximized ? 'Restore split view (Esc)' : 'Maximize reader (full width)'"
              @click="toggleMaximize"
            >
              {{ isMaximized ? '⤡ Restore' : '⤢ Maximize' }}
            </button>
            <button class="icon-btn sm" title="Reload from server" @click="reloadFromServer">↻</button>
            <button v-if="isTextEditable" class="icon-btn sm" @click="startEdit">✏️ Edit</button>
            <button v-if="!doc.readOnly" class="icon-btn sm" title="Rename" @click="startRename">Rename</button>
            <a :href="rawDownloadURL" class="icon-btn sm dl-link" title="Download" target="_blank" rel="noopener">⬇</a>
            <button v-if="!doc.readOnly" class="danger-btn sm" title="Delete" @click="confirmDelete">🗑</button>
            <button class="icon-btn sm" title="Close reader" @click="closeViewer">✕</button>
          </template>
        </div>
      </div>

      <!-- Conflict warning banner -->
      <div v-if="conflictBanner" class="conflict-bar">
        <span>This file was modified on the server while you were editing it.</span>
        <div class="conflict-actions">
          <button class="icon-btn sm" @click="reloadFromServer">Reload Server Version</button>
          <button class="danger-btn sm" @click="handleSave(true)">Overwrite Server</button>
        </div>
      </div>

      <div v-if="renaming" class="rename-bar">
        <input
          v-model="renameTarget"
          class="input rename-input"
          @keydown.enter="submitRename"
          @keydown.esc="renaming = false"
        />
        <button class="primary-btn sm" @click="submitRename">Move / Rename</button>
        <button class="icon-btn sm" @click="renaming = false">Cancel</button>
      </div>

      <div class="viewer-body">
        <!-- Edit Mode (Cmd/Ctrl+S saves file without triggering chat send) -->
        <textarea
          v-if="editing"
          v-model="draft"
          class="editor-area"
          spellcheck="false"
          @keydown.meta.s.prevent.stop="handleSave(false)"
          @keydown.ctrl.s.prevent.stop="handleSave(false)"
        ></textarea>

        <!-- Markdown Preview -->
        <div
          v-else-if="doc.kind === 'markdown'"
          class="md-body doc-prose"
          :class="{ maximized: isMaximized }"
          v-html="renderMarkdown(doc.text || '')"
          @click="handleMarkdownClick"
        ></div>

        <!-- JSON Preview -->
        <pre v-else-if="doc.kind === 'json'" class="code-view">{{ formattedJSON }}</pre>

        <!-- CSV Table Preview -->
        <div v-else-if="doc.kind === 'csv'" class="csv-wrap">
          <table class="csv-table" v-if="csvRows.length > 0">
            <thead>
              <tr>
                <th v-for="(h, idx) in csvRows[0]" :key="idx">{{ h }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(row, rIdx) in csvRows.slice(1)" :key="rIdx">
                <td v-for="(cell, cIdx) in row" :key="cIdx">{{ cell }}</td>
              </tr>
            </tbody>
          </table>
          <div v-else class="viewer-empty">Empty CSV file</div>
        </div>

        <!-- Code / Plain Text -->
        <pre v-else-if="doc.kind === 'code' || doc.kind === 'text'" class="code-view">{{ doc.text }}</pre>

        <!-- Image -->
        <div v-else-if="doc.kind === 'image'" class="image-wrap">
          <img :src="doc.dataUrl || rawInlineURL" :alt="doc.name" />
        </div>

        <!-- PDF -->
        <iframe v-else-if="doc.kind === 'pdf'" :src="rawInlineURL" class="pdf-frame" title="PDF Preview"></iframe>

        <!-- Binary fallback -->
        <div v-else class="viewer-empty">
          <p>Binary file ({{ doc.mimeType || 'unknown type' }})</p>
          <a :href="rawDownloadURL" class="primary-btn dl-link" target="_blank" rel="noopener">Download File</a>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.viewer-panel {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-width: 0;
  background: var(--bg);
}

.viewer-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 7px 12px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elev);
  flex-wrap: wrap;
}

.file-info {
  display: flex;
  flex-direction: column;
  min-width: 0;
  flex: 1;
}

.file-path {
  font-size: 13px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.unsaved-tag {
  color: var(--warning);
  font-size: 11px;
  margin-left: 6px;
}

.file-meta {
  font-size: 11px;
  color: var(--text-muted);
}

.viewer-actions {
  display: flex;
  gap: 5px;
  align-items: center;
  flex-wrap: wrap;
}

.sm {
  padding: 4px 8px;
  font-size: 12px;
}

.dl-link {
  text-decoration: none;
}

.conflict-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 12px;
  background: rgba(245, 158, 11, 0.14);
  border-bottom: 1px solid rgba(245, 158, 11, 0.45);
  color: var(--warning);
  font-size: 12.5px;
  flex-wrap: wrap;
}

.conflict-actions {
  display: flex;
  gap: 6px;
}

.rename-bar {
  display: flex;
  gap: 6px;
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-panel);
}

.rename-input {
  flex: 1;
}

.viewer-body {
  flex: 1;
  overflow: auto;
  padding: 16px 20px;
}

.viewer-empty {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
  font-size: 13.5px;
  gap: 10px;
  text-align: center;
  padding: 20px;
}

.viewer-empty.error {
  color: var(--danger);
}

.doc-prose {
  max-width: 920px;
  margin: 0 auto;
}

.doc-prose.maximized {
  max-width: 1180px;
}

.editor-area {
  width: 100%;
  height: 100%;
  min-height: 360px;
  background: var(--code-bg);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 12px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 13px;
  line-height: 1.5;
  resize: none;
  outline: none;
}

.code-view {
  margin: 0;
  background: var(--code-bg);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 14px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12.5px;
  line-height: 1.55;
  overflow-x: auto;
  white-space: pre;
}

.csv-wrap {
  overflow: auto;
  -webkit-overflow-scrolling: touch;
  border: 1px solid var(--border);
  border-radius: 8px;
}

.csv-table {
  border-collapse: collapse;
  width: 100%;
  min-width: max-content;
  font-size: 12.5px;
}

.csv-table th,
.csv-table td {
  border-bottom: 1px solid var(--border);
  border-right: 1px solid var(--border);
  padding: 7px 11px;
  text-align: left;
  white-space: nowrap;
}

.csv-table th:first-child,
.csv-table td:first-child {
  font-weight: 600;
  min-width: 120px;
}

.csv-table th {
  background: var(--bg-panel);
  position: sticky;
  top: 0;
}

.csv-table tbody tr:nth-child(even) {
  background: var(--bg-stripe);
}

.image-wrap {
  display: flex;
  justify-content: center;
  align-items: flex-start;
}

.image-wrap img {
  max-width: 100%;
  border-radius: 8px;
  border: 1px solid var(--border);
}

.pdf-frame {
  width: 100%;
  height: 100%;
  min-height: 500px;
  border: none;
  border-radius: 8px;
}

@media (max-width: 860px) {
  .desktop-only {
    display: none;
  }

  .viewer-body {
    padding: 12px;
  }
}
</style>
