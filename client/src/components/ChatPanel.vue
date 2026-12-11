<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import {
  activeCatalog,
  activeServerRuntime,
  activeTab,
  activeWorkspace,
  clearChat,
  loadCatalogForTab,
  openFile,
  sendPrompt,
  state,
  stopTabStreaming,
} from '../stores/appStore'
import { renderMarkdown } from '../utils/markdown'

const promptInput = ref('')
const textareaEl = ref<HTMLTextAreaElement | null>(null)
const slashListEl = ref<HTMLElement | null>(null)
const chatScrollEl = ref<HTMLElement | null>(null)
const showCommandsBar = ref(false)
const selectedSuggestionIdx = ref(0)
const dismissSlashPopup = ref(false)

const backends = computed(() => activeServerRuntime.value?.info?.backends || [])
const personas = computed(() => activeCatalog.value?.personas || [{ name: 'Auto', description: '' }])
const skills = computed(() => activeCatalog.value?.skills || ['Auto'])
const commands = computed(() => activeCatalog.value?.commands || [])
const messages = computed(() => activeTab.value?.messages || [])
const isStreaming = computed(() => Boolean(activeTab.value?.streaming))

interface SlashEntry {
  name: string
  kind: 'command' | 'skill'
}

// Combine workspace slash commands AND skills (excluding "Auto"), deduplicated.
const allSlashItems = computed<SlashEntry[]>(() => {
  const seen = new Set<string>()
  const out: SlashEntry[] = []
  for (const cmd of commands.value) {
    const clean = cmd.replace(/^\/+/, '').trim()
    if (!clean) continue
    const key = clean.toLowerCase()
    if (seen.has(key)) continue
    seen.add(key)
    out.push({ name: clean, kind: 'command' })
  }
  for (const sk of skills.value) {
    const clean = sk.replace(/^\/+/, '').trim()
    if (!clean || clean.toLowerCase() === 'auto') continue
    const key = clean.toLowerCase()
    if (seen.has(key)) continue
    seen.add(key)
    out.push({ name: clean, kind: 'skill' })
  }
  return out
})

// Live `/` auto-suggestions for both commands & skills (like BibleMate)
const slashMatch = computed(() => {
  const val = promptInput.value
  const m = val.match(/^\/([^\s]*)$/)
  return m ? m[1].toLowerCase() : null
})

const slashSuggestions = computed<SlashEntry[]>(() => {
  if (slashMatch.value === null || dismissSlashPopup.value) return []
  const q = slashMatch.value
  const list = allSlashItems.value
  if (!q) return list
  const prefix: SlashEntry[] = []
  const contains: SlashEntry[] = []
  for (const item of list) {
    const lower = item.name.toLowerCase()
    if (lower.startsWith(q)) {
      prefix.push(item)
    } else if (lower.includes(q)) {
      contains.push(item)
    }
  }
  return [...prefix, ...contains]
})

watch(slashSuggestions, () => {
  selectedSuggestionIdx.value = 0
})

watch(selectedSuggestionIdx, () => {
  nextTick(() => {
    const el = slashListEl.value?.querySelector('.slash-item.selected') as HTMLElement | null
    el?.scrollIntoView({ block: 'nearest' })
  })
})

watch(promptInput, () => {
  dismissSlashPopup.value = false
})

function onBackendChange() {
  if (activeTab.value) {
    void loadCatalogForTab(activeTab.value)
  }
}

function acceptSlashCommand(cmd: string) {
  promptInput.value = `/${cmd} `
  dismissSlashPopup.value = true
  showCommandsBar.value = false
  nextTick(() => {
    textareaEl.value?.focus()
  })
}

async function handleSend() {
  const text = promptInput.value.trim()
  if (!text || isStreaming.value) return
  promptInput.value = ''
  showCommandsBar.value = false
  dismissSlashPopup.value = false
  await sendPrompt(text)
}

function handleKeydown(e: KeyboardEvent) {
  // Cmd+S / Ctrl+S (or Cmd/Ctrl+Enter) sends the request (matching BibleMate projects)
  if ((e.metaKey || e.ctrlKey) && (e.key.toLowerCase() === 's' || e.key === 'Enter')) {
    e.preventDefault()
    e.stopPropagation()
    void handleSend()
    return
  }

  // Navigate slash auto-suggestions when popup is visible
  if (slashSuggestions.value.length > 0) {
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      selectedSuggestionIdx.value = (selectedSuggestionIdx.value + 1) % slashSuggestions.value.length
      return
    }
    if (e.key === 'ArrowUp') {
      e.preventDefault()
      selectedSuggestionIdx.value =
        (selectedSuggestionIdx.value - 1 + slashSuggestions.value.length) % slashSuggestions.value.length
      return
    }
    if (e.key === 'Tab' || e.key === 'Enter') {
      e.preventDefault()
      const chosen = slashSuggestions.value[selectedSuggestionIdx.value]
      if (chosen) acceptSlashCommand(chosen.name)
      return
    }
    if (e.key === 'Escape') {
      e.preventDefault()
      dismissSlashPopup.value = true
      return
    }
  }

  // Enter naturally starts a new line (does NOT send the request)
}

function handleMarkdownClick(e: MouseEvent) {
  const target = e.target as HTMLElement | null
  const link = target?.closest('a[data-workspace-file]') as HTMLAnchorElement | null
  if (!link) return
  e.preventDefault()
  const rel = link.getAttribute('data-workspace-file')
  const fallback = link.getAttribute('data-workspace-fallback') || ''
  if (rel) {
    void openFile(rel, fallback)
  }
}

function exportChatMarkdown() {
  if (!activeWorkspace.value || messages.value.length === 0) return
  const lines: string[] = [`# ${activeTab.value?.title || activeWorkspace.value.name} — Chat Export`, '']
  for (const m of messages.value) {
    lines.push(`## ${m.role === 'user' ? 'User' : `Agent (${m.backend || 'auto'})`}`)
    lines.push('')
    lines.push(m.content || '')
    lines.push('')
  }
  const blob = new Blob([lines.join('\n')], { type: 'text/markdown;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${activeWorkspace.value.id}-chat.md`
  a.click()
  URL.revokeObjectURL(url)
}

watch(
  () => messages.value.map((m) => m.content.length + (m.thinking?.length || 0)).join(','),
  async () => {
    await nextTick()
    if (chatScrollEl.value) {
      chatScrollEl.value.scrollTop = chatScrollEl.value.scrollHeight
    }
  }
)
</script>

<template>
  <div class="chat-panel">
    <!-- Agent Controls Toolbar -->
    <div class="chat-toolbar" v-if="activeTab && activeWorkspace">
      <div class="toolbar-selects">
        <select
          v-model="activeTab.backend"
          class="select compact-select"
          title="Agent CLI Backend"
          @change="onBackendChange"
        >
          <option
            v-for="b in backends"
            :key="b.id"
            :value="b.id"
            :disabled="!b.available"
          >
            {{ b.label }}{{ b.available ? '' : ' (not installed)' }}
          </option>
        </select>

        <select
          v-if="personas.length > 1"
          v-model="activeTab.persona"
          class="select compact-select"
          title="Agent Persona"
        >
          <option v-for="p in personas" :key="p.name" :value="p.name">
            Persona: {{ p.name }}
          </option>
        </select>

        <select
          v-if="skills.length > 1"
          v-model="activeTab.skill"
          class="select compact-select"
          title="Workspace Skill"
        >
          <option v-for="sk in skills" :key="sk" :value="sk">
            Skill: {{ sk }}
          </option>
        </select>
      </div>

      <div class="toolbar-actions">
        <button
          v-if="allSlashItems.length > 0"
          class="icon-btn sm-icon"
          title="Slash commands & skills"
          @click="showCommandsBar = !showCommandsBar"
        >
          /
        </button>
        <button
          class="icon-btn sm-icon"
          title="Export chat as Markdown"
          :disabled="messages.length === 0"
          @click="exportChatMarkdown"
        >
          ⬇
        </button>
        <button
          class="icon-btn sm-icon"
          title="Clear this tab's session & chat"
          :disabled="isStreaming"
          @click="clearChat()"
        >
          🗑
        </button>
      </div>
    </div>

    <!-- Slash command & skill quick bar -->
    <div v-if="showCommandsBar && allSlashItems.length > 0" class="commands-bar">
      <button
        v-for="item in allSlashItems"
        :key="item.name"
        class="cmd-chip"
        @click="acceptSlashCommand(item.name)"
      >
        /{{ item.name }}
      </button>
    </div>

    <!-- Messages -->
    <div ref="chatScrollEl" class="messages-scroll" @click="handleMarkdownClick">
      <div v-if="!activeWorkspace" class="welcome-empty">
        <img src="/icon-192.png" alt="Remote Agent" class="welcome-img" />
        <h3>Connect to a Remote Agent Server</h3>
        <p>Add one or more servers in Settings, then pick any workspace from the left drawer.</p>
        <button class="primary-btn" @click="state.settingsOpen = true">Open Server Settings</button>
      </div>

      <div v-else-if="messages.length === 0" class="welcome-empty">
        <div class="welcome-icon">{{ activeWorkspace.icon }}</div>
        <h3>{{ activeWorkspace.name }}</h3>
        <p v-if="activeWorkspace.description">{{ activeWorkspace.description }}</p>
        <p class="muted">
          Type <code>/</code> for workspace slash commands. Press <code>Enter</code> for a new line and <code>⌘S</code> / <code>Ctrl+S</code> to send.
        </p>
      </div>

      <div v-else class="messages-list">
        <div
          v-for="msg in messages"
          :key="msg.id"
          class="msg-row"
          :class="msg.role"
        >
          <div class="msg-bubble">
            <div class="msg-meta" v-if="msg.role === 'assistant'">
              <span class="badge">{{ msg.backend || 'agent' }}</span>
              <span v-if="msg.persona && msg.persona !== 'Auto'" class="badge subtle">{{ msg.persona }}</span>
              <span v-if="msg.skill && msg.skill !== 'Auto'" class="badge subtle">{{ msg.skill }}</span>
              <span v-if="msg.streaming" class="pulse-dot">● streaming</span>
            </div>

            <!-- 1. Agent Thinking Monologue -->
            <details v-if="msg.thinking" class="thinking-box" :open="msg.streaming">
              <summary>🧠 Agent Thinking Monologue</summary>
              <pre class="thinking-pre">{{ msg.thinking }}</pre>
            </details>

            <!-- 2. Currently Executed Tool/Skill -->
            <details
              v-if="msg.toolStatus || (msg.tools && msg.tools.length > 0) || (msg.toolOutputs && msg.toolOutputs.length > 0)"
              class="tools-box"
              :open="msg.streaming"
            >
              <summary>
                🛠️ Currently Executed Tool/Skill<template v-if="msg.tools?.length"> ({{ msg.tools.length }})</template>
              </summary>
              <div v-if="msg.toolStatus" class="tool-status-line">{{ msg.toolStatus }}</div>
              <ul v-if="msg.tools && msg.tools.length > 0" class="tool-list">
                <li v-for="(t, idx) in msg.tools" :key="idx">{{ t }}</li>
              </ul>
              <pre v-if="msg.toolOutputs && msg.toolOutputs.length > 0" class="tool-output-pre">{{ msg.toolOutputs.join('\n---\n') }}</pre>
            </details>

            <!-- 3. System Logs (Stdout/Logger) -->
            <details v-if="msg.logs" class="logs-box">
              <summary>💻 System Logs (Stdout/Logger)</summary>
              <pre class="logs-pre">{{ msg.logs }}</pre>
            </details>

            <!-- Main Content -->
            <div
              v-if="msg.role === 'assistant'"
              class="md-body"
              v-html="renderMarkdown(msg.content || (msg.streaming ? '…' : ''))"
            ></div>
            <div v-else class="user-text">{{ msg.content }}</div>

            <!-- Error Banner -->
            <div v-if="msg.error" class="msg-error">{{ msg.error }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Composer with floating `/` Slash Auto-Suggestions (Commands + Skills) -->
    <div class="composer-wrap" v-if="activeWorkspace">
      <div v-if="slashSuggestions.length > 0" ref="slashListEl" class="slash-popup" role="listbox">
        <div class="slash-popup-header">
          Commands &amp; Skills ({{ slashSuggestions.length }}) · ↑↓ select · Tab/Enter insert
        </div>
        <button
          v-for="(item, idx) in slashSuggestions"
          :key="item.name"
          class="slash-item"
          :class="{ selected: idx === selectedSuggestionIdx }"
          @mousedown.prevent="acceptSlashCommand(item.name)"
        >
          <span class="slash-name">/{{ item.name }}</span>
          <span class="slash-kind">{{ item.kind }}</span>
        </button>
      </div>

      <div class="composer">
        <textarea
          ref="textareaEl"
          v-model="promptInput"
          class="composer-input"
          rows="2"
          placeholder="Ask the agent… (/ for commands · Enter for newline · ⌘S / Ctrl+S to send)"
          :disabled="isStreaming"
          @keydown="handleKeydown"
        ></textarea>
        <div class="composer-actions">
          <button
            v-if="isStreaming"
            class="danger-btn stop-btn"
            title="Stop agent on server immediately"
            @click="stopTabStreaming()"
          >
            ■ Stop
          </button>
          <button
            v-else
            class="primary-btn"
            title="Send (⌘S / Ctrl+S)"
            :disabled="!promptInput.trim()"
            @click="handleSend()"
          >
            Send ↑
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.chat-panel {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-width: 0;
  background: var(--bg);
}

.chat-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 7px 12px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-elev);
  flex-wrap: wrap;
}

.toolbar-selects {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.compact-select {
  padding: 4px 8px;
  font-size: 12.5px;
  max-width: 170px;
}

.toolbar-actions {
  display: flex;
  gap: 5px;
}

.sm-icon {
  padding: 4px 8px;
  font-size: 12.5px;
}

.commands-bar {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-panel);
}

.cmd-chip {
  border: 1px solid var(--border);
  background: var(--bg-elev);
  color: var(--accent-hover);
  border-radius: 14px;
  padding: 3px 10px;
  font-size: 12px;
}

.cmd-chip:hover {
  border-color: var(--accent);
}

.messages-scroll {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  padding: 16px;
}

.welcome-empty {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  max-width: 440px;
  margin: 0 auto;
  gap: 8px;
}

.welcome-img {
  width: 64px;
  height: 64px;
  border-radius: 16px;
}

.welcome-icon {
  font-size: 42px;
}

.welcome-empty h3 {
  margin: 4px 0 0;
}

.welcome-empty p {
  margin: 0;
  font-size: 13.5px;
  color: var(--text-muted);
}

.messages-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
  max-width: 860px;
  margin: 0 auto;
}

.msg-row {
  display: flex;
}

.msg-row.user {
  justify-content: flex-end;
}

.msg-row.assistant {
  justify-content: flex-start;
}

.msg-bubble {
  max-width: 95%;
  border-radius: 12px;
  padding: 10px 14px;
  border: 1px solid var(--border);
  background: var(--bg-elev);
  min-width: 0;
  overflow: hidden;
  overflow-wrap: anywhere;
}

.msg-row.user .msg-bubble {
  background: var(--accent);
  color: #fff;
  border-color: transparent;
}

.user-text {
  white-space: pre-wrap;
  font-size: 14px;
  line-height: 1.5;
}

.msg-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 6px;
  font-size: 11px;
}

.badge {
  background: var(--bg-panel);
  border: 1px solid var(--border);
  padding: 1px 7px;
  border-radius: 10px;
  font-weight: 600;
  text-transform: uppercase;
  font-size: 10px;
}

.badge.subtle {
  color: var(--text-muted);
  text-transform: none;
}

.pulse-dot {
  color: var(--success);
  font-weight: 600;
}

.thinking-box,
.tools-box,
.logs-box {
  margin: 6px 0 8px;
  padding: 6px 10px;
  border-radius: 8px;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  font-size: 12px;
  max-width: 100%;
  overflow: hidden;
}

.thinking-box summary,
.tools-box summary,
.logs-box summary {
  cursor: pointer;
  color: var(--text-muted);
  font-weight: 600;
}

.thinking-pre,
.tool-output-pre,
.logs-pre {
  margin: 6px 0 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  word-break: break-word;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 11.5px;
  color: var(--text-muted);
  max-height: 240px;
  overflow-y: auto;
  overflow-x: auto;
}

.tool-status-line {
  margin-top: 6px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 11.5px;
  color: var(--accent-hover);
  font-weight: 600;
  overflow-wrap: anywhere;
  word-break: break-word;
}

.tool-list {
  margin: 6px 0 0;
  padding-left: 16px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 11.5px;
  color: var(--text-muted);
  max-height: 240px;
  overflow-y: auto;
  overflow-wrap: anywhere;
  word-break: break-word;
}

.tool-list li {
  margin-bottom: 3px;
}

.msg-error {
  margin-top: 8px;
  padding: 6px 10px;
  border-radius: 6px;
  background: rgba(239, 68, 68, 0.14);
  color: var(--danger);
  font-size: 12.5px;
}

.composer-wrap {
  position: relative;
  border-top: 1px solid var(--border);
  background: var(--bg-elev);
}

.slash-popup {
  position: absolute;
  left: 12px;
  right: 12px;
  bottom: calc(100% + 6px);
  max-height: 240px;
  overflow-y: auto;
  background: var(--bg-elev);
  border: 1px solid var(--accent);
  border-radius: 10px;
  box-shadow: var(--shadow);
  padding: 4px;
  z-index: 30;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.slash-popup-header {
  font-size: 11px;
  color: var(--text-muted);
  padding: 4px 8px 6px;
  border-bottom: 1px solid var(--border);
  margin-bottom: 2px;
}

.slash-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  border: none;
  background: transparent;
  text-align: left;
  padding: 7px 10px;
  border-radius: 7px;
  font-size: 13px;
  color: var(--text);
}

.slash-item:hover,
.slash-item.selected {
  background: var(--bg-active);
  color: var(--accent-hover);
  font-weight: 600;
}

.slash-name {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}

.slash-kind {
  font-size: 10.5px;
  color: var(--text-muted);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.composer {
  display: flex;
  gap: 8px;
  align-items: flex-end;
  padding: 10px 12px;
  padding-bottom: calc(10px + env(safe-area-inset-bottom));
}

.composer-input {
  flex: 1;
  resize: none;
  background: var(--bg);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 9px 12px;
  font-size: 14px;
  line-height: 1.45;
  outline: none;
  min-height: 44px;
  max-height: 180px;
}

.composer-input:focus {
  border-color: var(--accent);
}

.composer-actions {
  display: flex;
  flex-shrink: 0;
}

.stop-btn {
  font-weight: 600;
}
</style>
