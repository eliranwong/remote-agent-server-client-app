<script setup lang="ts">
import { ref, watch } from 'vue'
import type { ServerProfile } from '../types/api'
import {
  activePrefs,
  activeWorkspace,
  addServer,
  refreshServer,
  removeServer,
  reviewDesktopUpdate,
  showToast,
  state,
  updateServer,
} from '../stores/appStore'
import { getServerInfo, parsePairingURI } from '../services/remoteClient'
import { isDesktopApp, openExternalURL } from '../services/desktopBridge'

const REPO_URL = 'https://github.com/eliranwong/remote-agent-server-client-app'
const DOCS_URL = 'https://github.com/eliranwong/remote-agent-server-client-app/tree/main/docs'

const desktopMode = ref(isDesktopApp())
const showShortcuts = ref(false)

watch(
  () => state.settingsOpen,
  (open) => {
    if (open) {
      desktopMode.value = isDesktopApp()
    }
  }
)

const editingId = ref<string | null>(null)
const formName = ref('')
const formURL = ref('')
const formToken = ref('')
const pairingInput = ref('')
const testing = ref(false)
const testResult = ref('')
const testError = ref('')

function resetForm() {
  editingId.value = null
  formName.value = ''
  formURL.value = ''
  formToken.value = ''
  testResult.value = ''
  testError.value = ''
}

function startEdit(srv: ServerProfile) {
  editingId.value = srv.id
  formName.value = srv.name
  formURL.value = srv.url
  formToken.value = srv.token
  testResult.value = ''
  testError.value = ''
}

function importPairing() {
  const parsed = parsePairingURI(pairingInput.value)
  if (!parsed) {
    showToast('Invalid pairing URI (expected agentapp://connect?url=...&token=...)')
    return
  }
  formName.value = parsed.name
  formURL.value = parsed.url
  formToken.value = parsed.token
  pairingInput.value = ''
  showToast('Pairing details imported — click Save Server')
}

async function testConnection() {
  if (!formURL.value.trim()) {
    testError.value = 'Enter a server URL first.'
    return
  }
  testing.value = true
  testResult.value = ''
  testError.value = ''
  try {
    const info = await getServerInfo({
      id: 'probe',
      name: formName.value || 'Probe',
      url: formURL.value,
      token: formToken.value,
    })
    const availCLIs = info.backends.filter((b) => b.available).map((b) => b.label)
    testResult.value = `Connected to ${info.name} (v${info.version}) · ${info.workspaces.length} workspace(s) · CLIs: ${availCLIs.join(', ') || 'none'}`
    if (!formName.value.trim() && info.name) {
      formName.value = info.name
    }
  } catch (err: any) {
    testError.value = err?.message || 'Connection failed'
  } finally {
    testing.value = false
  }
}

function saveServer() {
  if (!formURL.value.trim()) {
    testError.value = 'Server URL is required.'
    return
  }
  if (editingId.value) {
    updateServer(editingId.value, {
      name: formName.value || 'Remote Server',
      url: formURL.value,
      token: formToken.value,
    })
    showToast('Server updated')
  } else {
    addServer({
      name: formName.value || 'Remote Server',
      url: formURL.value,
      token: formToken.value,
    })
    showToast('Server added')
  }
  resetForm()
}

function resetFolderVisibility() {
  activePrefs.value.hiddenFolders = []
  activePrefs.value.pinnedFolders = []
  showToast('Reset folder pins & hidden folders for this workspace')
}
</script>

<template>
  <div v-if="state.settingsOpen" class="modal-backdrop" @click.self="state.settingsOpen = false">
    <div class="modal-card">
      <div class="modal-header">
        <h2>Settings &amp; Remote Servers</h2>
        <button class="icon-btn" @click="state.settingsOpen = false">✕</button>
      </div>

      <div class="modal-body">
        <!-- Configured Servers List -->
        <section class="settings-section">
          <h3>Configured Servers ({{ state.servers.length }})</h3>
          <div v-if="state.servers.length === 0" class="muted-note">
            No servers configured yet. Add your first Remote Agent Server below.
          </div>
          <div v-else class="configured-list">
            <div v-for="srv in state.servers" :key="srv.id" class="configured-row">
              <div class="srv-meta">
                <div class="srv-title">
                  <span
                    class="dot"
                    :class="state.runtime[srv.id]?.status === 'online' ? 'ok' : 'err'"
                  ></span>
                  <strong>{{ srv.name }}</strong>
                  <span v-if="state.runtime[srv.id]?.info" class="ws-count">
                    {{ state.runtime[srv.id]?.info?.workspaces.length }} workspaces
                  </span>
                </div>
                <div class="srv-url">{{ srv.url }}</div>
                <div v-if="state.runtime[srv.id]?.error" class="srv-err">
                  {{ state.runtime[srv.id]?.error }}
                </div>
              </div>
              <div class="srv-btns">
                <button class="icon-btn sm" @click="refreshServer(srv.id)">↻</button>
                <button class="icon-btn sm" @click="startEdit(srv)">Edit</button>
                <button class="danger-btn sm" @click="removeServer(srv.id)">Remove</button>
              </div>
            </div>
          </div>
        </section>

        <!-- Add / Edit Server Form -->
        <section class="settings-section">
          <h3>{{ editingId ? 'Edit Server' : 'Add Server' }}</h3>

          <div class="pairing-row">
            <input
              v-model="pairingInput"
              class="input"
              placeholder="Paste Pairing URI (agentapp://connect?url=...&token=...)"
            />
            <button class="icon-btn" @click="importPairing">Import</button>
          </div>

          <div class="form-grid">
            <label>
              <span>Server Name</span>
              <input v-model="formName" class="input" placeholder="e.g. Home Mac Studio" />
            </label>
            <label>
              <span>Server URL (including port)</span>
              <input v-model="formURL" class="input" placeholder="http://192.168.1.50:9420" />
            </label>
            <label>
              <span>Auth Token (optional if disabled on server)</span>
              <input v-model="formToken" class="input" type="password" placeholder="Bearer token" />
            </label>
          </div>

          <div v-if="testResult" class="test-ok">{{ testResult }}</div>
          <div v-if="testError" class="test-err">{{ testError }}</div>

          <div class="form-actions">
            <button class="icon-btn" :disabled="testing" @click="testConnection">
              {{ testing ? 'Testing…' : 'Test Connection' }}
            </button>
            <button class="primary-btn" @click="saveServer">
              {{ editingId ? 'Update Server' : 'Save Server' }}
            </button>
            <button v-if="editingId" class="icon-btn" @click="resetForm">Cancel</button>
          </div>
        </section>

        <!-- Desktop App Updates (visible in Wails desktop client) -->
        <section v-if="desktopMode" class="settings-section">
          <h3>Desktop App Updates</h3>
          <label class="toggle-row">
            <input type="checkbox" v-model="state.checkAppUpdateOnLaunch" />
            <span>Check for app updates on launch</span>
          </label>
          <p class="muted-note">
            Compares your installed desktop app against the published build on GitHub and offers one-click restart &amp; update when a newer build is available.
          </p>
          <div class="update-actions">
            <button
              class="icon-btn"
              :disabled="state.updateChecking || state.updateInstalling"
              @click="reviewDesktopUpdate(true)"
            >
              {{ state.updateChecking ? 'Checking…' : state.updateInstalling ? 'Updating…' : '↻ Check for Update Now' }}
            </button>
            <span v-if="state.updateMessage" class="update-status">{{ state.updateMessage }}</span>
          </div>
        </section>

        <!-- Active Workspace File Tree Preferences -->
        <section v-if="activeWorkspace" class="settings-section">
          <h3>Active Workspace Folders ({{ activeWorkspace.name }})</h3>
          <p class="muted-note">
            The server controls which folders are exposed ({{ activeWorkspace.wildcardRoots ? 'auto-discovered root folders' : `explicit roots: ${activeWorkspace.roots.join(', ')}` }}).
            You can also pin or hide individual folders locally by hovering them in the left drawer.
          </p>
          <div class="folder-pref-summary">
            <span>Pinned: {{ activePrefs.pinnedFolders.length }} · Hidden: {{ activePrefs.hiddenFolders.length }}</span>
            <button
              class="icon-btn sm"
              :disabled="activePrefs.pinnedFolders.length === 0 && activePrefs.hiddenFolders.length === 0"
              @click="resetFolderVisibility"
            >
              Reset Local Folder Filters
            </button>
          </div>
        </section>

        <!-- Information & Copyright -->
        <section class="settings-section info-section">
          <h3>Information</h3>
          <div class="info-list">
            <button class="info-row" @click="openExternalURL(REPO_URL)">
              <span class="info-icon">&lt;/&gt;</span>
              <span>Source code</span>
            </button>
            <button class="info-row" @click="openExternalURL(DOCS_URL)">
              <span class="info-icon">📖</span>
              <span>Documentation</span>
            </button>
            <button class="info-row" @click="showShortcuts = !showShortcuts">
              <span class="info-icon">⌨️</span>
              <span>Keyboard Shortcuts</span>
            </button>
          </div>

          <div v-if="showShortcuts" class="shortcuts-box">
            <div class="shortcut-row"><span>Send prompt</span><kbd>⌘S</kbd> / <kbd>Ctrl+S</kbd> or <kbd>⌘↵</kbd></div>
            <div class="shortcut-row"><span>New line in composer</span><kbd>Enter</kbd></div>
            <div class="shortcut-row"><span>Slash commands &amp; skills</span><kbd>/</kbd></div>
            <div class="shortcut-row"><span>Toggle left drawer</span><kbd>⌘B</kbd> / <kbd>Ctrl+B</kbd></div>
            <div class="shortcut-row"><span>Save open file in editor</span><kbd>⌘S</kbd> / <kbd>Ctrl+S</kbd></div>
            <div class="shortcut-row"><span>Restore maximized reader</span><kbd>Esc</kbd></div>
          </div>

          <div class="about-footer">
            <div class="about-title">Remote Agent Client</div>
            <div class="about-copy">© 2026 Eliran Wong</div>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.6);
  z-index: 100;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}

.modal-card {
  width: 100%;
  max-width: 640px;
  max-height: 88vh;
  background: var(--bg-elev);
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: var(--shadow);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 18px;
  border-bottom: 1px solid var(--border);
}

.modal-header h2 {
  margin: 0;
  font-size: 16px;
}

.modal-body {
  overflow-y: auto;
  padding: 16px 18px;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.settings-section h3 {
  margin: 0 0 10px;
  font-size: 13.5px;
  color: var(--text-muted);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.muted-note {
  font-size: 13px;
  color: var(--text-muted);
  margin: 0 0 10px;
}

.configured-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.configured-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  flex-wrap: wrap;
}

.srv-meta {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.srv-title {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 13.5px;
}

.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}
.dot.ok {
  background: var(--success);
}
.dot.err {
  background: var(--danger);
}

.ws-count {
  font-size: 11px;
  color: var(--text-muted);
  background: var(--bg-elev);
  padding: 1px 7px;
  border-radius: 10px;
}

.srv-url {
  font-size: 12px;
  color: var(--text-muted);
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}

.srv-err {
  font-size: 11.5px;
  color: var(--danger);
}

.srv-btns {
  display: flex;
  gap: 5px;
}

.sm {
  padding: 4px 8px;
  font-size: 12px;
}

.pairing-row {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}

.pairing-row .input {
  flex: 1;
}

.form-grid {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.form-grid label {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 12.5px;
  color: var(--text-muted);
}

.form-actions {
  display: flex;
  gap: 8px;
  margin-top: 12px;
  flex-wrap: wrap;
}

.test-ok {
  margin-top: 10px;
  padding: 8px 10px;
  border-radius: 8px;
  background: rgba(16, 185, 129, 0.14);
  color: var(--success);
  font-size: 12.5px;
}

.test-err {
  margin-top: 10px;
  padding: 8px 10px;
  border-radius: 8px;
  background: rgba(239, 68, 68, 0.14);
  color: var(--danger);
  font-size: 12.5px;
}

.folder-pref-summary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  font-size: 13px;
}

.toggle-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13.5px;
  margin-bottom: 8px;
  cursor: pointer;
}

.update-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.update-status {
  font-size: 12.5px;
  color: var(--text-muted);
}

.info-section {
  border-top: 1px solid var(--border);
  padding-top: 16px;
}

.info-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.info-row {
  display: flex;
  align-items: center;
  gap: 14px;
  width: 100%;
  border: none;
  background: transparent;
  padding: 9px 10px;
  border-radius: 8px;
  font-size: 14px;
  color: var(--text);
  text-align: left;
}

.info-row:hover {
  background: var(--bg-hover);
}

.info-icon {
  width: 24px;
  text-align: center;
  font-size: 14px;
  font-weight: 700;
  color: var(--text-muted);
}

.shortcuts-box {
  margin-top: 8px;
  padding: 10px 12px;
  border-radius: 8px;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12.5px;
}

.shortcut-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.shortcuts-box kbd {
  background: var(--bg-elev);
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 1px 6px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 11.5px;
}

.about-footer {
  margin-top: 14px;
  padding-top: 14px;
  border-top: 1px solid var(--border);
  text-align: center;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.about-title {
  font-size: 14px;
  font-weight: 700;
  color: var(--text-muted);
}

.about-copy {
  font-size: 13px;
  color: var(--text-muted);
}
</style>
