<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { activeServer, activeTab, activeWorkspace, bootstrapApp, installDesktopUpdate, reviewDesktopUpdate, state } from './stores/appStore'
import LeftDrawer from './components/LeftDrawer.vue'
import TabBar from './components/TabBar.vue'
import ChatPanel from './components/ChatPanel.vue'
import FileViewer from './components/FileViewer.vue'
import SettingsModal from './components/SettingsModal.vue'

const panesEl = ref<HTMLElement | null>(null)
const dragging = ref(false)

const hasReader = computed(() =>
  Boolean(activeTab.value?.activeFile || activeTab.value?.fileLoading || activeTab.value?.fileError)
)
const readerMaximized = computed(() => Boolean(activeTab.value?.readerMaximized && hasReader.value))

const splitStyle = computed(() => {
  if (!hasReader.value || readerMaximized.value) return {}
  const leftPct = Math.min(78, Math.max(22, state.splitRatio))
  return {
    gridTemplateColumns: `${leftPct}% 6px 1fr`,
  }
})

function toggleDrawer() {
  if (window.innerWidth <= 860) {
    state.drawerOpen = !state.drawerOpen
  } else {
    state.drawerCollapsed = !state.drawerCollapsed
  }
}

function startDrag(e: PointerEvent) {
  if (!panesEl.value) return
  dragging.value = true
  ;(e.currentTarget as HTMLElement)?.setPointerCapture?.(e.pointerId)
}

function onPointerMove(e: PointerEvent) {
  if (!dragging.value || !panesEl.value) return
  const rect = panesEl.value.getBoundingClientRect()
  if (rect.width <= 0) return
  const pct = ((e.clientX - rect.left) / rect.width) * 100
  state.splitRatio = Math.round(Math.min(78, Math.max(22, pct)) * 10) / 10
}

function stopDrag() {
  dragging.value = false
}

function resetSplit() {
  state.splitRatio = 50
}

function handleGlobalKeydown(e: KeyboardEvent) {
  // Cmd/Ctrl + B toggles the left drawer on desktop
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'b') {
    e.preventDefault()
    toggleDrawer()
    return
  }
  // Esc restores maximized reader
  if (e.key === 'Escape' && activeTab.value?.readerMaximized) {
    activeTab.value.readerMaximized = false
  }
}

onMounted(() => {
  void bootstrapApp()
  void reviewDesktopUpdate(false)
  window.addEventListener('keydown', handleGlobalKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
})
</script>

<template>
  <div class="app-shell" :class="{ 'is-dragging': dragging }">
    <!-- Mobile drawer backdrop -->
    <div
      v-if="state.drawerOpen"
      class="drawer-backdrop"
      @click="state.drawerOpen = false"
    ></div>

    <!-- Left Drawer: Multi-Server / Multi-Workspace Switcher + Configurable File Tree -->
    <LeftDrawer />

    <!-- Main Content Area -->
    <div class="main-area">
      <header class="top-bar">
        <div class="top-left">
          <button
            class="icon-btn menu-btn"
            title="Toggle left drawer (⌘B / Ctrl+B)"
            @click="toggleDrawer"
          >
            ☰
          </button>
          <div class="active-crumb" v-if="activeWorkspace && activeServer">
            <span class="crumb-icon">{{ activeWorkspace.icon }}</span>
            <span class="crumb-ws">{{ activeWorkspace.name }}</span>
            <span class="crumb-sep">/</span>
            <span class="crumb-srv">{{ activeServer.name }}</span>
          </div>
          <div class="active-crumb" v-else>
            <span class="crumb-ws">Remote Agent Client</span>
          </div>
        </div>

        <div class="top-right">
          <!-- Mobile tab toggle between Chat and Open File -->
          <div class="mobile-tabs" v-if="activeTab && hasReader">
            <button
              class="tab-btn"
              :class="{ active: activeTab.mobileTab === 'chat' }"
              @click="activeTab.mobileTab = 'chat'"
            >
              Chat
            </button>
            <button
              class="tab-btn"
              :class="{ active: activeTab.mobileTab === 'file' }"
              @click="activeTab.mobileTab = 'file'"
            >
              Reader
            </button>
          </div>
          <button class="icon-btn" title="Settings & Servers" @click="state.settingsOpen = true">⚙️</button>
        </div>
      </header>

      <!-- Multi-Tab Strip -->
      <TabBar />

      <!-- Conversation + Draggable Splitter + Reader -->
      <main
        ref="panesEl"
        class="workspace-panes"
        :class="{ 'has-file': hasReader && !readerMaximized, 'reader-max': readerMaximized }"
        :style="splitStyle"
        @pointermove="onPointerMove"
        @pointerup="stopDrag"
        @pointercancel="stopDrag"
      >
        <section
          v-show="!readerMaximized"
          class="pane chat-pane"
          :class="{ 'mobile-hidden': hasReader && activeTab?.mobileTab === 'file' }"
        >
          <ChatPanel />
        </section>

        <!-- Draggable Splitter Handle (desktop only) -->
        <div
          v-if="hasReader && !readerMaximized"
          class="splitter"
          title="Drag to resize · Double-click to reset 50/50"
          @pointerdown="startDrag"
          @dblclick="resetSplit"
        >
          <div class="splitter-grip"></div>
        </div>

        <section
          v-if="hasReader"
          class="pane file-pane"
          :class="{ 'mobile-hidden': activeTab?.mobileTab === 'chat' }"
        >
          <FileViewer />
        </section>
      </main>
    </div>

    <SettingsModal />

    <!-- Desktop Auto-Update Confirmation Modal -->
    <div v-if="state.updatePromptOpen" class="update-backdrop" @click.self="state.updatePromptOpen = false">
      <div class="update-card">
        <h3>Update Available</h3>
        <p>A newer Remote Agent Client build is published on GitHub. Restart to install it now?</p>
        <div class="update-modal-actions">
          <button
            class="icon-btn"
            :disabled="state.updateInstalling"
            @click="state.updatePromptOpen = false"
          >
            Later
          </button>
          <button
            class="primary-btn"
            :disabled="state.updateInstalling"
            @click="installDesktopUpdate()"
          >
            {{ state.updateInstalling ? 'Downloading & Installing…' : 'Restart and Update' }}
          </button>
        </div>
      </div>
    </div>

    <div v-if="state.toast" class="toast">{{ state.toast }}</div>
  </div>
</template>

<style scoped>
.app-shell {
  display: flex;
  height: 100%;
  width: 100%;
  overflow: hidden;
  position: relative;
}

.app-shell.is-dragging {
  cursor: col-resize;
  user-select: none;
}

.drawer-backdrop {
  display: none;
}

.main-area {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
}

.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 7px 12px;
  padding-top: calc(7px + env(safe-area-inset-top));
  border-bottom: 1px solid var(--border);
  background: var(--bg-elev);
  flex-shrink: 0;
}

.top-left,
.top-right {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.menu-btn {
  display: inline-flex;
  padding: 5px 9px;
}

.active-crumb {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 14px;
  min-width: 0;
}

.crumb-ws {
  font-weight: 700;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.crumb-sep,
.crumb-srv {
  color: var(--text-muted);
  font-size: 12.5px;
  white-space: nowrap;
}

.mobile-tabs {
  display: none;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 2px;
}

.tab-btn {
  border: none;
  background: transparent;
  padding: 4px 10px;
  border-radius: 6px;
  font-size: 12px;
  color: var(--text-muted);
}

.tab-btn.active {
  background: var(--accent);
  color: #fff;
  font-weight: 600;
}

.workspace-panes {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: 1fr;
}

.workspace-panes.reader-max {
  grid-template-columns: 1fr;
}

.pane {
  min-width: 0;
  min-height: 0;
  height: 100%;
  overflow: hidden;
}

.splitter {
  width: 6px;
  cursor: col-resize;
  background: var(--border);
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background 0.15s;
  touch-action: none;
}

.splitter:hover,
.app-shell.is-dragging .splitter {
  background: var(--accent);
}

.splitter-grip {
  width: 2px;
  height: 32px;
  border-radius: 2px;
  background: var(--text-muted);
  opacity: 0.6;
}

.toast {
  position: fixed;
  bottom: calc(20px + env(safe-area-inset-bottom));
  left: 50%;
  transform: translateX(-50%);
  background: var(--bg-panel);
  border: 1px solid var(--accent);
  color: var(--text);
  padding: 8px 16px;
  border-radius: 20px;
  font-size: 13px;
  box-shadow: var(--shadow);
  z-index: 200;
}

.update-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.62);
  z-index: 150;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}

.update-card {
  width: 100%;
  max-width: 420px;
  background: var(--bg-elev);
  border: 1px solid var(--border);
  border-radius: 14px;
  padding: 18px 20px;
  box-shadow: var(--shadow);
}

.update-card h3 {
  margin: 0 0 8px;
  font-size: 16px;
}

.update-card p {
  margin: 0 0 16px;
  font-size: 13.5px;
  color: var(--text-muted);
  line-height: 1.5;
}

.update-modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

@media (max-width: 860px) {
  .drawer-backdrop {
    display: block;
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.55);
    z-index: 40;
  }

  .crumb-sep,
  .crumb-srv {
    display: none;
  }

  .mobile-tabs {
    display: flex;
  }

  .workspace-panes,
  .workspace-panes.has-file,
  .workspace-panes.reader-max {
    grid-template-columns: 1fr !important;
  }

  .splitter {
    display: none;
  }

  .mobile-hidden {
    display: none;
  }
}
</style>
