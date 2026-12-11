# Feature Guide: Multi-Tab Management & Parallel Conversations

Remote Agent Client supports a full multi-tab workflow designed for working across **multiple servers**, **multiple workspaces**, and even **multiple simultaneous conversations on the same server and workspace**.

---

## Opening & Switching Tabs

- **New Tab (`+`):** Click `+` at the right end of the tab bar (or choose **＋ New Tab** from the tab actions menu) to open a fresh tab on the current server and workspace.
- **Open a Workspace in a New Tab:**
  - Click the **`+`** button that appears on hover next to any workspace in the Left Drawer, **or**
  - Hold **`⌘` (macOS)** / **`Ctrl` (Windows/Linux)** while clicking a workspace in the Left Drawer.
  - If your current tab already has messages or an active stream, clicking a different workspace automatically opens it in a new tab so your existing conversation is never overwritten.
- **Auto-Generated Tab Titles:** New tabs start with the workspace name (e.g. `Trading`) and automatically update to a short snippet of your first prompt so multiple tabs on the same workspace are easy to tell apart.

---

## Parallel Conversations on the Same Server

Each tab maintains its own independent state:
- Target **Server** and **Workspace**
- Selected **Agent CLI Backend**, **Persona**, and **Skill**
- Independent **CLI session ID** on the server (keyed by `workspaceId + tabId + backend`)
- Independent **chat transcript** and **open Reader file**

Because the server isolates active runs and CLI sessions per `tabId`, you can:
1. Start a long-running deep-dive in **Tab 1** on `Trading`.
2. Click `+` to open **Tab 2** on the **same** `Trading` workspace (or a different server/workspace) and start another prompt while Tab 1 continues streaming in the background.
3. Stopping Tab 1 kills **only** Tab 1's server process group and never interrupts Tab 2.

---

## Tab Status Indicators

- **Pulsing amber dot (`●`)** — An agent is currently streaming a response in this tab (visible even while you work in another tab).
- **Solid green dot (`●`)** — A background tab finished its response while you were viewing another tab. Clicking the tab clears the unread dot.
- **Orange dot (`●`) next to the title** — The Reader in this tab has unsaved file edits.

---

## Closing Tabs (`Close`, `Close Others`, `Close All`)

- **Close a single tab:** Click the **`×`** button on the tab, or right-click any tab and select **✕ Close Tab**.
- **Tab Actions Menu (`[N ▾]`):** Click the tab-count menu button on the right edge of the tab bar (or right-click any tab) to access:
  - **＋ New Tab**
  - **✕ Close Tab**
  - **⊘ Close Other Tabs** (keeps only the selected tab)
  - **🗑 Close All Tabs** (closes all tabs and opens one clean tab)
- **Safety Guards:**
  - Closing a tab with an active stream automatically sends a server-side cancel request so tokens are not wasted in the background.
  - Closing a tab with unsaved file edits prompts for confirmation first.

---

## Mobile Behavior

On small screens (`≤ 860px`), the tab strip scrolls horizontally with touch momentum, and the compact `[N ▾]` menu button stays pinned on the right so you can always create a new tab, close others, or close all with a single tap.
