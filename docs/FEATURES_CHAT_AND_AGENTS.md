# Feature Guide: Chat, Subscribed CLI Agents, Slash Suggestions & Stop Control

Remote Agent Server wraps your signed-in CLI agents (`agy`, `claude`, `codex`, `grok`) and streams live reasoning, tool calls, and Markdown answers to any connected client.

---

## Supported Agent Backends & Workspace Discovery

- **Automatic CLI detection:** On startup, the server detects which CLIs are installed on `PATH` (or `~/.local/bin`, `/opt/homebrew/bin`, nvm Node bins, etc.) and reports them in the Backend dropdown.
- **Dynamic Catalog per Workspace:** When you select a workspace and backend, the server discovers:
  - **Personas** from `<agent-folder>/agents.md`, `.agents/agents.md`, or root `AGENTS.md`
  - **Skills** from `<agent-folder>/skills/` or `.agents/skills/`
  - **Slash Commands** from `<agent-folder>/commands/` and `<agent-folder>/workflows/`

---

## `/` Slash Command Auto-Suggestions

Just like in BibleMate:
1. Type **`/`** at the start of the chat composer to open the floating **Slash Commands** popup directly above the input box.
2. Keep typing (e.g. `/scan` or `/deep`) to filter matching workspace commands live.
3. Navigate and insert using keyboard or touch:
   - **`↑` / `↓`** — Move selection
   - **`Tab`** or **`Enter`** — Insert the highlighted `/command ` into the composer
   - **`Esc`** — Dismiss the popup
   - **Click / Tap** — Insert immediately on desktop or mobile
4. You can also toggle the quick-pick `/` chip bar from the chat toolbar.

---

## Keyboard Shortcuts in the Composer

- **`Enter`** — Starts a **new line** (never sends accidentally while composing multi-line prompts).
- **`⌘S` (macOS) / `Ctrl+S` (Windows & Linux)** — **Sends** the prompt to the agent.
  - *Note:* When your cursor is inside the **File Viewer editor**, `⌘S` / `Ctrl+S` saves the file instead of sending a chat message.
- **Send ↑ button** — Works on all platforms and is the primary way to send on mobile touchscreens.

---

## Stop Button & Guaranteed Server-Side Cancellation (No Wasted Tokens)

When an agent is streaming, the **Send ↑** button turns into **■ Stop**. Clicking **■ Stop**:
1. Immediately aborts the client HTTP request and closes the turn's WebSocket stream.
2. Sends `POST /api/workspaces/:ws/chat/cancel` with the active `tabId`.
3. On the server (macOS/Linux), each CLI run is launched in its own OS **process group (`Setpgid: true`)**. Cancelling sends `SIGTERM` followed by `SIGKILL` to the **entire process group** (`-pgid`)—terminating both the CLI (`claude`, `agy`, `codex`, `grok`) and any child subprocesses (Python/Node scripts) it spawned.

This guarantees the server stops consuming tokens and CPU immediately, while leaving any other open tabs running untouched.

---

## Thinking, Tool Activity & Chat Export

- **Collapsible Thinking:** Live reasoning/thought blocks stream inside an expandable `Thinking` section.
- **Tool Activity:** Every tool invocation is logged in a collapsible `Tools (N)` list.
- **Clickable Workspace Links:** Relative file links in an agent's reply (e.g. `earnings-price/AMD.md`) open directly in the Reader pane.
- **Export Chat (`⬇`):** Exports the active tab's conversation to a downloadable `.md` file.
- **Clear Session (`🗑`):** Clears the active tab's messages and resets that tab's CLI resume session on the server.
