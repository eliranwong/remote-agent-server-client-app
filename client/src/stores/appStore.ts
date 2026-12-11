import { computed, reactive, watch } from 'vue'
import type {
  AgentCatalog,
  ChatMessage,
  ServerProfile,
  ServerRuntimeState,
  TreeResponse,
  WorkspacePreferences,
  WorkspaceSummary,
  WorkspaceTab,
} from '../types/api'
import {
  FileConflictError,
  cancelWorkspaceChat,
  checkHealth,
  clearWorkspaceSession,
  deleteWorkspaceFile,
  getCatalog,
  getServerInfo,
  listWorkspaceFiles,
  readWorkspaceFile,
  renameWorkspaceFile,
  saveWorkspaceFile,
  streamWorkspaceChat,
} from '../services/remoteClient'
import {
  applyDesktopAppUpdate,
  checkDesktopAppUpdate,
  isDesktopApp,
} from '../services/desktopBridge'

const STORAGE_SERVERS = 'ras_servers_v1'
const STORAGE_PREFS = 'ras_ws_prefs_v1'
const STORAGE_TABS = 'ras_tabs_v2'
const STORAGE_THEME = 'ras_theme_v1'
const STORAGE_LAYOUT = 'ras_layout_v1'
const STORAGE_APP_PREFS = 'ras_app_prefs_v1'

function loadJSON<T>(key: string, fallback: T): T {
  try {
    const raw = localStorage.getItem(key)
    if (!raw) return fallback
    return JSON.parse(raw) as T
  } catch {
    return fallback
  }
}

function saveJSON(key: string, value: unknown): void {
  try {
    localStorage.setItem(key, JSON.stringify(value))
  } catch {
    // ignore quota errors
  }
}

export function workspaceKey(serverId: string, workspaceId: string): string {
  return `${serverId}::${workspaceId}`
}

function defaultPrefs(): WorkspacePreferences {
  return {
    backend: '',
    persona: 'Auto',
    skill: 'Auto',
    pinnedFolders: [],
    hiddenFolders: [],
    expandedFolders: [],
  }
}

function makeTab(serverId = '', workspaceId = '', title = 'New Tab'): WorkspaceTab {
  return reactive<WorkspaceTab>({
    id: `tab-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
    title,
    customTitle: false,
    serverId,
    workspaceId,
    backend: '',
    persona: 'Auto',
    skill: 'Auto',
    messages: [],
    streaming: false,
    hasUnread: false,
    activeFile: null,
    fileLoading: false,
    fileError: '',
    dirtyEditor: false,
    readerMaximized: false,
    mobileTab: 'chat',
  })
}

interface PersistedTabs {
  activeTabId: string
  tabs: Array<{
    id: string
    title: string
    customTitle?: boolean
    serverId: string
    workspaceId: string
    backend: string
    persona: string
    skill: string
    messages: ChatMessage[]
  }>
}

const savedTabs = loadJSON<PersistedTabs>(STORAGE_TABS, { activeTabId: '', tabs: [] })
const restoredTabs: WorkspaceTab[] = savedTabs.tabs.map((t) =>
  reactive<WorkspaceTab>({
    id: t.id,
    title: t.title || 'Tab',
    customTitle: t.customTitle,
    serverId: t.serverId || '',
    workspaceId: t.workspaceId || '',
    backend: t.backend || '',
    persona: t.persona || 'Auto',
    skill: t.skill || 'Auto',
    messages: (t.messages || []).map((m) => ({ ...m, streaming: false })),
    streaming: false,
    hasUnread: false,
    activeFile: null,
    fileLoading: false,
    fileError: '',
    dirtyEditor: false,
    readerMaximized: false,
    mobileTab: 'chat',
  })
)

const savedLayout = loadJSON<{ drawerCollapsed: boolean; splitRatio: number }>(STORAGE_LAYOUT, {
  drawerCollapsed: false,
  splitRatio: 50,
})

const savedAppPrefs = loadJSON<{ checkAppUpdateOnLaunch: boolean }>(STORAGE_APP_PREFS, {
  checkAppUpdateOnLaunch: true,
})

// Active AbortControllers per tabId so Stop aborts the HTTP stream immediately.
const tabAbortControllers = new Map<string, AbortController>()

export const state = reactive({
  theme: (localStorage.getItem(STORAGE_THEME) as 'dark' | 'light') || 'dark',
  servers: loadJSON<ServerProfile[]>(STORAGE_SERVERS, []),
  runtime: {} as Record<string, ServerRuntimeState>,
  prefsByKey: loadJSON<Record<string, WorkspacePreferences>>(STORAGE_PREFS, {}),
  tabs: restoredTabs as WorkspaceTab[],
  activeTabId: savedTabs.activeTabId || (restoredTabs[0]?.id ?? ''),
  catalogCache: {} as Record<string, AgentCatalog>,
  treeCache: {} as Record<string, TreeResponse>,
  treeLoading: false,
  treeError: '',
  drawerOpen: false, // mobile slide-over
  drawerCollapsed: Boolean(savedLayout.drawerCollapsed), // desktop collapsible sidebar
  splitRatio: typeof savedLayout.splitRatio === 'number' ? savedLayout.splitRatio : 50,
  checkAppUpdateOnLaunch: savedAppPrefs.checkAppUpdateOnLaunch !== false,
  updateChecking: false,
  updateInstalling: false,
  updatePromptOpen: false,
  updateMessage: '',
  settingsOpen: false,
  toast: '' as string,
})

// Persist settings & tabs
watch(
  () => state.servers,
  (val) => saveJSON(STORAGE_SERVERS, val),
  { deep: true }
)

watch(
  () => state.prefsByKey,
  (val) => saveJSON(STORAGE_PREFS, val),
  { deep: true }
)

watch(
  () => ({
    activeTabId: state.activeTabId,
    tabs: state.tabs.map((t) => ({
      id: t.id,
      title: t.title,
      customTitle: t.customTitle,
      serverId: t.serverId,
      workspaceId: t.workspaceId,
      backend: t.backend,
      persona: t.persona,
      skill: t.skill,
      messages: t.messages.slice(-50).map((m) => ({
        ...m,
        logs: m.logs ? m.logs.slice(-8192) : undefined,
        toolOutputs: m.toolOutputs ? m.toolOutputs.slice(-10).map((o) => o.slice(-4096)) : undefined,
        streaming: false,
      })),
    })),
  }),
  (val) => saveJSON(STORAGE_TABS, val),
  { deep: true }
)

watch(
  () => ({ drawerCollapsed: state.drawerCollapsed, splitRatio: state.splitRatio }),
  (val) => saveJSON(STORAGE_LAYOUT, val),
  { deep: true }
)

watch(
  () => ({ checkAppUpdateOnLaunch: state.checkAppUpdateOnLaunch }),
  (val) => saveJSON(STORAGE_APP_PREFS, val),
  { deep: true }
)

watch(
  () => state.theme,
  (theme) => {
    localStorage.setItem(STORAGE_THEME, theme)
    document.documentElement.setAttribute('data-theme', theme)
  },
  { immediate: true }
)

let toastTimer: number | undefined
export function showToast(msg: string) {
  state.toast = msg
  if (toastTimer) window.clearTimeout(toastTimer)
  toastTimer = window.setTimeout(() => {
    state.toast = ''
  }, 3200)
}

export const activeTab = computed<WorkspaceTab | null>(() => {
  return state.tabs.find((t) => t.id === state.activeTabId) || state.tabs[0] || null
})

export const activeServerId = computed(() => activeTab.value?.serverId || '')
export const activeWorkspaceId = computed(() => activeTab.value?.workspaceId || '')

export const activeServer = computed<ServerProfile | null>(() => {
  const sid = activeServerId.value
  return state.servers.find((s) => s.id === sid) || null
})

export const activeServerRuntime = computed<ServerRuntimeState | null>(() => {
  const sid = activeServerId.value
  if (!sid) return null
  return state.runtime[sid] || null
})

export const activeWorkspace = computed<WorkspaceSummary | null>(() => {
  const rt = activeServerRuntime.value
  const wid = activeWorkspaceId.value
  if (!rt?.info || !wid) return null
  return rt.info.workspaces.find((w) => w.id === wid) || null
})

export function getWorkspacePrefs(serverId: string, workspaceId: string): WorkspacePreferences {
  const k = workspaceKey(serverId, workspaceId)
  if (!state.prefsByKey[k]) {
    state.prefsByKey[k] = defaultPrefs()
  }
  return state.prefsByKey[k]
}

export const activePrefs = computed<WorkspacePreferences>(() => {
  if (!activeServerId.value || !activeWorkspaceId.value) return defaultPrefs()
  return getWorkspacePrefs(activeServerId.value, activeWorkspaceId.value)
})

export const activeTree = computed<TreeResponse | null>(() => {
  if (!activeServerId.value || !activeWorkspaceId.value) return null
  return state.treeCache[workspaceKey(activeServerId.value, activeWorkspaceId.value)] || null
})

export const activeCatalog = computed<AgentCatalog | null>(() => {
  const tab = activeTab.value
  if (!tab || !tab.serverId || !tab.workspaceId) return null
  const k = `${workspaceKey(tab.serverId, tab.workspaceId)}::${tab.backend || 'default'}`
  return state.catalogCache[k] || null
})

export function getWorkspaceForTab(tab: WorkspaceTab): WorkspaceSummary | null {
  const rt = state.runtime[tab.serverId]
  if (!rt?.info) return null
  return rt.info.workspaces.find((w) => w.id === tab.workspaceId) || null
}

export function getServerForTab(tab: WorkspaceTab): ServerProfile | null {
  return state.servers.find((s) => s.id === tab.serverId) || null
}

function defaultBackendFor(serverId: string, workspaceId: string): string {
  const rt = state.runtime[serverId]
  const ws = rt?.info?.workspaces.find((w) => w.id === workspaceId)
  const backends = rt?.info?.backends || []
  const prefs = getWorkspacePrefs(serverId, workspaceId)
  if (prefs.backend && backends.some((b) => b.id === prefs.backend && b.available)) {
    return prefs.backend
  }
  if (ws?.defaultBackend && backends.some((b) => b.id === ws.defaultBackend && b.available)) {
    return ws.defaultBackend
  }
  return backends.find((b) => b.available)?.id || ws?.defaultBackend || 'claude'
}

export async function openNewTab(serverId?: string, workspaceId?: string): Promise<WorkspaceTab> {
  const sid = serverId ?? activeTab.value?.serverId ?? state.servers[0]?.id ?? ''
  let wid = workspaceId ?? activeTab.value?.workspaceId ?? ''
  if (sid && !wid) {
    wid = state.runtime[sid]?.info?.workspaces[0]?.id || ''
  }
  const ws = state.runtime[sid]?.info?.workspaces.find((w) => w.id === wid)
  const tab = makeTab(sid, wid, ws?.name || 'New Tab')
  if (sid && wid) {
    tab.backend = defaultBackendFor(sid, wid)
  }
  state.tabs.push(tab)
  state.activeTabId = tab.id
  state.drawerOpen = false
  if (sid && wid) {
    await loadTabWorkspaceData(tab)
  }
  return tab
}

export async function selectTab(tabId: string): Promise<void> {
  const tab = state.tabs.find((t) => t.id === tabId)
  if (!tab) return
  state.activeTabId = tab.id
  tab.hasUnread = false
  if (tab.serverId && tab.workspaceId) {
    await loadTabWorkspaceData(tab)
  }
}

export function closeTab(tabId: string): void {
  const idx = state.tabs.findIndex((t) => t.id === tabId)
  if (idx < 0) return
  const tab = state.tabs[idx]
  if (tab.dirtyEditor && !window.confirm(`Tab "${tab.title}" has unsaved file edits. Close anyway?`)) {
    return
  }
  if (tab.streaming) {
    void stopTabStreaming(tab.id)
  }
  state.tabs.splice(idx, 1)
  if (state.tabs.length === 0) {
    const fresh = makeTab(tab.serverId, tab.workspaceId, getWorkspaceForTab(tab)?.name || 'New Tab')
    if (fresh.serverId && fresh.workspaceId) {
      fresh.backend = defaultBackendFor(fresh.serverId, fresh.workspaceId)
    }
    state.tabs.push(fresh)
    state.activeTabId = fresh.id
    return
  }
  if (state.activeTabId === tabId) {
    const next = state.tabs[Math.min(idx, state.tabs.length - 1)]
    state.activeTabId = next.id
    next.hasUnread = false
    void loadTabWorkspaceData(next)
  }
}

export function closeOtherTabs(keepTabId: string): void {
  const keep = state.tabs.find((t) => t.id === keepTabId)
  if (!keep) return
  const others = state.tabs.filter((t) => t.id !== keepTabId)
  const dirty = others.some((t) => t.dirtyEditor)
  if (dirty && !window.confirm('Some other tabs have unsaved file edits. Close them anyway?')) {
    return
  }
  for (const t of others) {
    if (t.streaming) void stopTabStreaming(t.id)
  }
  state.tabs = [keep]
  state.activeTabId = keep.id
  keep.hasUnread = false
}

export function closeAllTabs(): void {
  const dirty = state.tabs.some((t) => t.dirtyEditor)
  if (dirty && !window.confirm('Some tabs have unsaved file edits. Close all tabs?')) {
    return
  }
  const cur = activeTab.value
  for (const t of state.tabs) {
    if (t.streaming) void stopTabStreaming(t.id)
  }
  const sid = cur?.serverId || state.servers[0]?.id || ''
  const wid = cur?.workspaceId || state.runtime[sid]?.info?.workspaces[0]?.id || ''
  const ws = state.runtime[sid]?.info?.workspaces.find((w) => w.id === wid)
  const fresh = makeTab(sid, wid, ws?.name || 'New Tab')
  if (sid && wid) {
    fresh.backend = defaultBackendFor(sid, wid)
  }
  state.tabs = [fresh]
  state.activeTabId = fresh.id
}

/**
 * Selects a workspace from the Left Drawer: switches the active tab if it has no messages yet,
 * or switches it to that workspace while preserving tab workflow. Hold Cmd/Ctrl or click "+"
 * in the drawer to open directly in a brand-new tab.
 */
export async function selectWorkspace(serverId: string, workspaceId: string, forceNewTab = false): Promise<void> {
  if (forceNewTab || !activeTab.value) {
    await openNewTab(serverId, workspaceId)
    return
  }
  const tab = activeTab.value
  if (tab.serverId === serverId && tab.workspaceId === workspaceId) {
    state.drawerOpen = false
    return
  }
  if (tab.streaming || tab.messages.length > 0) {
    // If current tab already has a conversation, open a new tab so we don't clobber it!
    await openNewTab(serverId, workspaceId)
    return
  }
  const ws = state.runtime[serverId]?.info?.workspaces.find((w) => w.id === workspaceId)
  tab.serverId = serverId
  tab.workspaceId = workspaceId
  tab.title = ws?.name || workspaceId
  tab.backend = defaultBackendFor(serverId, workspaceId)
  tab.activeFile = null
  tab.fileError = ''
  state.drawerOpen = false
  await loadTabWorkspaceData(tab)
}

export async function refreshServer(serverId: string): Promise<void> {
  const srv = state.servers.find((s) => s.id === serverId)
  if (!srv) return
  state.runtime[serverId] = {
    ...(state.runtime[serverId] || {}),
    status: 'connecting',
    error: '',
  }
  try {
    const info = await getServerInfo(srv)
    state.runtime[serverId] = {
      status: 'online',
      info,
      lastChecked: Date.now(),
    }
    if (state.tabs.length === 0 && info.workspaces.length > 0) {
      await openNewTab(serverId, info.workspaces[0].id)
    } else if (activeTab.value && !activeTab.value.serverId && info.workspaces.length > 0) {
      await selectWorkspace(serverId, info.workspaces[0].id)
    }
  } catch (err: any) {
    state.runtime[serverId] = {
      status: 'error',
      error: err?.message || 'Connection failed',
      lastChecked: Date.now(),
    }
  }
}

export async function refreshAllServers(): Promise<void> {
  await Promise.all(state.servers.map((s) => refreshServer(s.id)))
}

export async function bootstrapApp(): Promise<void> {
  if (state.servers.length === 0 && window.location.protocol.startsWith('http')) {
    const origin = window.location.origin
    try {
      const probe: ServerProfile = { id: 'local-origin', name: 'This Server', url: origin, token: '' }
      const h = await checkHealth(probe)
      if (h?.ok && !h.authRequired) {
        probe.name = h.name || 'This Server'
        state.servers.push(probe)
      }
    } catch {
      // Not served by an agent server
    }
  }

  if (state.servers.length === 0) {
    state.settingsOpen = true
    return
  }

  await refreshAllServers()

  if (activeTab.value && activeTab.value.serverId && activeTab.value.workspaceId) {
    const rt = state.runtime[activeTab.value.serverId]
    if (rt?.status === 'online') {
      await loadTabWorkspaceData(activeTab.value)
      return
    }
  }

  for (const s of state.servers) {
    const rt = state.runtime[s.id]
    if (rt?.status === 'online' && rt.info && rt.info.workspaces.length > 0) {
      if (state.tabs.length === 0) {
        await openNewTab(s.id, rt.info.workspaces[0].id)
      } else {
        await selectWorkspace(s.id, rt.info.workspaces[0].id)
      }
      return
    }
  }
}

export function addServer(profile: Omit<ServerProfile, 'id'>): ServerProfile {
  const created: ServerProfile = {
    id: `srv-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
    name: profile.name.trim() || 'Remote Server',
    url: profile.url.trim().replace(/\/+$/, ''),
    token: profile.token.trim(),
  }
  state.servers.push(created)
  void refreshServer(created.id)
  return created
}

export function updateServer(id: string, patch: Partial<Omit<ServerProfile, 'id'>>): void {
  const srv = state.servers.find((s) => s.id === id)
  if (!srv) return
  if (patch.name !== undefined) srv.name = patch.name.trim()
  if (patch.url !== undefined) srv.url = patch.url.trim().replace(/\/+$/, '')
  if (patch.token !== undefined) srv.token = patch.token.trim()
  void refreshServer(id)
}

export function removeServer(id: string): void {
  state.servers = state.servers.filter((s) => s.id !== id)
  delete state.runtime[id]
  for (const t of state.tabs) {
    if (t.serverId === id) {
      if (t.streaming) void stopTabStreaming(t.id)
      t.serverId = ''
      t.workspaceId = ''
      t.activeFile = null
    }
  }
}

export async function loadTabWorkspaceData(tab: WorkspaceTab): Promise<void> {
  const srv = getServerForTab(tab)
  if (!srv || !tab.workspaceId) return
  if (!tab.backend) {
    tab.backend = defaultBackendFor(tab.serverId, tab.workspaceId)
  }
  await Promise.all([loadFileTree(tab.serverId, tab.workspaceId), loadCatalogForTab(tab)])
}

export async function loadFileTree(serverId?: string, workspaceId?: string): Promise<void> {
  const sid = serverId || activeServerId.value
  const wid = workspaceId || activeWorkspaceId.value
  const srv = state.servers.find((s) => s.id === sid)
  if (!srv || !wid) return
  state.treeLoading = true
  state.treeError = ''
  try {
    state.treeCache[workspaceKey(sid, wid)] = await listWorkspaceFiles(srv, wid)
  } catch (err: any) {
    state.treeError = err?.message || 'Failed to load file tree'
  } finally {
    state.treeLoading = false
  }
}

export async function loadCatalogForTab(tab?: WorkspaceTab): Promise<void> {
  const target = tab || activeTab.value
  if (!target || !target.serverId || !target.workspaceId) return
  const srv = getServerForTab(target)
  if (!srv) return
  const key = `${workspaceKey(target.serverId, target.workspaceId)}::${target.backend || 'default'}`
  try {
    state.catalogCache[key] = await getCatalog(srv, target.workspaceId, target.backend)
  } catch {
    state.catalogCache[key] = {
      backend: target.backend,
      personas: [{ name: 'Auto', description: 'Choose the persona that fits the task.' }],
      skills: ['Auto'],
      commands: [],
    }
  }
}

export async function openFile(relPath: string, fallbackPath = ''): Promise<void> {
  const tab = activeTab.value
  const srv = activeServer.value
  if (!tab || !srv || !tab.workspaceId) return
  if (tab.dirtyEditor && !window.confirm('You have unsaved edits in the current file. Discard and open another file?')) {
    return
  }
  tab.fileLoading = true
  tab.fileError = ''
  tab.dirtyEditor = false
  tab.mobileTab = 'file'
  state.drawerOpen = false
  try {
    tab.activeFile = await readWorkspaceFile(srv, tab.workspaceId, relPath)
  } catch (err: any) {
    if (fallbackPath && fallbackPath !== relPath) {
      try {
        tab.activeFile = await readWorkspaceFile(srv, tab.workspaceId, fallbackPath)
        return
      } catch {
        // fall through to show original error
      }
    }
    tab.activeFile = null
    tab.fileError = `${err?.message || 'Failed to open file'} (${relPath})`
    showToast(tab.fileError)
  } finally {
    tab.fileLoading = false
  }
}

export async function reloadActiveFile(): Promise<void> {
  const tab = activeTab.value
  const srv = activeServer.value
  if (!tab || !srv || !tab.workspaceId || !tab.activeFile) return
  try {
    tab.activeFile = await readWorkspaceFile(srv, tab.workspaceId, tab.activeFile.path)
    tab.dirtyEditor = false
    showToast(`Reloaded ${tab.activeFile.name}`)
  } catch (err: any) {
    showToast(err?.message || 'Failed to reload file')
  }
}

export async function saveActiveFile(content: string, force = false): Promise<'saved' | 'conflict' | 'error'> {
  const tab = activeTab.value
  const srv = activeServer.value
  const doc = tab?.activeFile
  if (!tab || !srv || !tab.workspaceId || !doc) return 'error'
  try {
    const res = await saveWorkspaceFile(srv, tab.workspaceId, doc.path, content, force ? 0 : doc.modTime)
    doc.text = content
    doc.modTime = res.modTime || doc.modTime
    tab.dirtyEditor = false
    showToast(`Saved ${doc.name}`)
    void loadFileTree(tab.serverId, tab.workspaceId)
    return 'saved'
  } catch (err: any) {
    if (err instanceof FileConflictError) {
      return 'conflict'
    }
    showToast(err?.message || 'Failed to save file')
    return 'error'
  }
}

export async function createNewFile(relPath: string, initialContent = ''): Promise<boolean> {
  const tab = activeTab.value
  const srv = activeServer.value
  if (!tab || !srv || !tab.workspaceId) return false
  try {
    const res = await saveWorkspaceFile(srv, tab.workspaceId, relPath, initialContent, 0)
    await loadFileTree(tab.serverId, tab.workspaceId)
    await openFile(res.path)
    showToast(`Created ${res.path}`)
    return true
  } catch (err: any) {
    showToast(err?.message || 'Failed to create file')
    return false
  }
}

export async function renameActiveFile(newPath: string): Promise<boolean> {
  const tab = activeTab.value
  const srv = activeServer.value
  const doc = tab?.activeFile
  if (!tab || !srv || !tab.workspaceId || !doc) return false
  try {
    const res = await renameWorkspaceFile(srv, tab.workspaceId, doc.path, newPath)
    await loadFileTree(tab.serverId, tab.workspaceId)
    tab.dirtyEditor = false
    await openFile(res.path)
    showToast(`Renamed to ${res.path}`)
    return true
  } catch (err: any) {
    showToast(err?.message || 'Rename failed')
    return false
  }
}

export async function deleteActiveFile(): Promise<boolean> {
  const tab = activeTab.value
  const srv = activeServer.value
  const doc = tab?.activeFile
  if (!tab || !srv || !tab.workspaceId || !doc) return false
  try {
    await deleteWorkspaceFile(srv, tab.workspaceId, doc.path)
    tab.activeFile = null
    tab.dirtyEditor = false
    tab.readerMaximized = false
    tab.mobileTab = 'chat'
    await loadFileTree(tab.serverId, tab.workspaceId)
    showToast(`Deleted ${doc.name}`)
    return true
  } catch (err: any) {
    showToast(err?.message || 'Delete failed')
    return false
  }
}

export function togglePinFolder(folderId: string): void {
  const prefs = activePrefs.value
  const idx = prefs.pinnedFolders.indexOf(folderId)
  if (idx >= 0) {
    prefs.pinnedFolders.splice(idx, 1)
  } else {
    prefs.pinnedFolders.push(folderId)
    prefs.hiddenFolders = prefs.hiddenFolders.filter((f) => f !== folderId)
  }
}

export function toggleHideFolder(folderId: string): void {
  const prefs = activePrefs.value
  const idx = prefs.hiddenFolders.indexOf(folderId)
  if (idx >= 0) {
    prefs.hiddenFolders.splice(idx, 1)
  } else {
    prefs.hiddenFolders.push(folderId)
    prefs.pinnedFolders = prefs.pinnedFolders.filter((f) => f !== folderId)
  }
}

export function toggleExpandFolder(folderId: string): void {
  const prefs = activePrefs.value
  const idx = prefs.expandedFolders.indexOf(folderId)
  if (idx >= 0) {
    prefs.expandedFolders.splice(idx, 1)
  } else {
    prefs.expandedFolders.push(folderId)
  }
}

export async function sendPrompt(promptText: string): Promise<void> {
  const tab = activeTab.value
  if (!tab || !tab.serverId || !tab.workspaceId || !promptText.trim() || tab.streaming) return
  const srv = getServerForTab(tab)
  if (!srv) return

  const trimmed = promptText.trim()
  const streamId = `s-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`

  // Auto-name tab from first prompt so multiple tabs on the same workspace are easy to tell apart
  if (tab.messages.length === 0 && !tab.customTitle) {
    const cleanSnippet = trimmed.replace(/\s+/g, ' ').slice(0, 28)
    tab.title = cleanSnippet + (trimmed.length > 28 ? '…' : '')
  }

  tab.messages.push({
    id: `u-${Date.now()}`,
    role: 'user',
    content: trimmed,
    timestamp: Date.now(),
  })

  const assistantMsg: ChatMessage = reactive({
    id: streamId,
    role: 'assistant',
    content: '',
    thinking: '',
    toolStatus: '',
    tools: [],
    toolOutputs: [],
    logs: '',
    backend: tab.backend,
    persona: tab.persona,
    skill: tab.skill,
    timestamp: Date.now(),
    streaming: true,
  })
  tab.messages.push(assistantMsg)
  tab.streaming = true

  const controller = new AbortController()
  tabAbortControllers.set(tab.id, controller)

  try {
    await streamWorkspaceChat(
      srv,
      tab.workspaceId,
      {
        streamId,
        tabId: tab.id,
        backend: tab.backend,
        prompt: trimmed,
        persona: tab.persona,
        skill: tab.skill,
      },
      (ev) => {
        switch (ev.kind) {
          case 'text':
            assistantMsg.content += ev.content
            break
          case 'replace_text':
            assistantMsg.content = ev.content
            break
          case 'thinking':
            assistantMsg.thinking = (assistantMsg.thinking || '') + ev.content
            break
          case 'replace_thinking':
            assistantMsg.thinking = ev.content
            break
          case 'tool':
            assistantMsg.toolStatus = ev.content
            assistantMsg.tools = [...(assistantMsg.tools || []), ev.content]
            break
          case 'tool_output':
            assistantMsg.toolOutputs = [...(assistantMsg.toolOutputs || []), ev.content]
            break
          case 'log':
            assistantMsg.logs = (assistantMsg.logs || '') + ev.content
            break
          case 'error':
            assistantMsg.error = ev.content
            break
          case 'done':
            assistantMsg.streaming = false
            if (ev.content && !assistantMsg.error) {
              assistantMsg.error = ev.content
            }
            break
        }
      },
      controller.signal
    )
  } catch (err: any) {
    assistantMsg.error = err?.message || 'Stream failed'
  } finally {
    tabAbortControllers.delete(tab.id)
    assistantMsg.streaming = false
    tab.streaming = false
    if (state.activeTabId !== tab.id) {
      tab.hasUnread = true
    }
    void loadFileTree(tab.serverId, tab.workspaceId)
    // Auto-reload open file in this tab if the agent updated it on disk and user isn't editing it
    if (tab.activeFile && !tab.dirtyEditor) {
      try {
        const latest = await readWorkspaceFile(srv, tab.workspaceId, tab.activeFile.path)
        if (latest.modTime !== tab.activeFile.modTime) {
          tab.activeFile = latest
        }
      } catch {
        // ignore
      }
    }
  }
}

export async function stopTabStreaming(tabId?: string): Promise<void> {
  const targetId = tabId || activeTab.value?.id
  if (!targetId) return
  const tab = state.tabs.find((t) => t.id === targetId)
  if (!tab) return

  // 1. Abort client HTTP + WebSocket immediately
  const ctrl = tabAbortControllers.get(tab.id)
  if (ctrl) {
    ctrl.abort()
    tabAbortControllers.delete(tab.id)
  }
  tab.streaming = false
  const last = tab.messages[tab.messages.length - 1]
  if (last && last.streaming) {
    last.streaming = false
    if (!last.content) {
      last.content = '*(Stopped)*'
    }
  }

  // 2. Tell the server to kill the entire CLI process group for this tab so no tokens are wasted
  const srv = getServerForTab(tab)
  if (srv && tab.workspaceId) {
    try {
      await cancelWorkspaceChat(srv, tab.workspaceId, tab.id)
    } catch {
      // ignore
    }
  }
}

export async function clearChat(): Promise<void> {
  const tab = activeTab.value
  const srv = activeServer.value
  if (!tab || !srv || !tab.workspaceId) return
  tab.messages = []
  const ws = getWorkspaceForTab(tab)
  if (ws && !tab.customTitle) {
    tab.title = ws.name
  }
  try {
    await clearWorkspaceSession(srv, tab.workspaceId, tab.id, tab.backend)
  } catch {
    // ignore
  }
  showToast('Tab session cleared')
}

export async function reviewDesktopUpdate(manual: boolean): Promise<void> {
  if (!isDesktopApp()) return
  if (!manual && !state.checkAppUpdateOnLaunch) return
  if (state.updateChecking || state.updateInstalling) return

  state.updateChecking = true
  if (manual) state.updateMessage = 'Checking GitHub for a newer build…'
  try {
    const res = await checkDesktopAppUpdate()
    const st = res?.state || 'offline'
    if (st === 'available') {
      state.updateMessage = 'A newer Remote Agent Client build is available.'
      state.updatePromptOpen = true
      return
    }
    if (!manual) return
    const messages: Record<string, string> = {
      current: 'You are already running the latest published build.',
      recorded: 'Current build recorded. Future published builds will be offered automatically.',
      skipped: 'This copy is not the installed app bundle, so auto-update is skipped.',
      offline: 'Could not reach GitHub to check for updates.',
      unsupported: 'Desktop updater is only available in the installed desktop app.',
    }
    const msg = messages[st] || messages.offline
    state.updateMessage = msg
    showToast(msg)
  } finally {
    state.updateChecking = false
  }
}

export async function installDesktopUpdate(): Promise<void> {
  if (!isDesktopApp() || state.updateInstalling) return
  state.updateInstalling = true
  state.updateMessage = 'Downloading update… The app will restart automatically.'
  showToast('Downloading desktop update…')
  try {
    const err = await applyDesktopAppUpdate()
    if (err) {
      state.updateMessage = `Update failed: ${err}`
      showToast(`Update failed: ${err}`)
      state.updateInstalling = false
    }
  } catch (err: any) {
    const msg = err?.message || 'Update failed'
    state.updateMessage = `Update failed: ${msg}`
    showToast(`Update failed: ${msg}`)
    state.updateInstalling = false
  }
}
