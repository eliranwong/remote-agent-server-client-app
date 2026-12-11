# Remote Agent Server & Client App

**Take your subscribed AI CLI agents and agentic workspaces anywhere—from iPhone, Android, Web, macOS, Windows, and Linux, with zero extra API keys.**

If you already subscribe to **Antigravity (`agy`)**, **Claude Code (`claude`)**, **Codex (`codex`)**, or **Grok Build (`grok`)** and have agentic workspaces on your computer—complete with custom `agents.md` personas, `skills/`, slash commands, local scripts, and data—you've probably hit the same wall: those powerful CLI agents are stuck in a terminal on one machine.

**Remote Agent Server & Client App** turns any workstation or server into a private, real-time AI workspace hub. You run the lightweight Go server (`agent-server`) next to your workspaces, and connect from any device using the cross-platform client app—streaming live reasoning, tool execution, and Markdown reports straight to your screen.

---

## Why Use Remote Agent Server?

- **Use Your Existing AI Subscriptions (No Extra API Keys):** Runs the official `agy`, `claude`, `codex`, and `grok` CLI tools directly on your host machine using your signed-in plan subscriptions—no separate per-token API billing required.
- **Full Access to Agentic Workspaces (Agents, Skills & Scripts):** Unlike generic mobile chat apps that only know plain text, agents run *inside* your actual workspace directory with access to your `.agents/`, `.claude/`, `.codex/`, and `.grok/` personas, skills, slash commands, Python/shell scripts, and local files.
- **Live Streaming from Server to Client:** Watch the agent's **Thinking**, **Tool Calls**, and **Markdown** output stream in real time over WebSocket—whether you're on the same Mac, across home Wi-Fi, over Tailscale, or on the road.
- **Guaranteed Stop (Zero Wasted Tokens):** Clicking **■ Stop** aborts the stream and immediately terminates the agent's entire server process group (including child scripts).

---

## Practical Use Cases

1. **AI Research & Trading Workstation on the Go:**
   Leave your Mac Studio or Linux box running `agentic-trading-ecosystem` (or any research repo). From your iPhone or iPad, trigger `/ticker-deep-dive` or `/wiim`, watch the agent run market scripts, tap the generated report link in the reply, and read wide financial tables comfortably in the Reader.
2. **Remote Software Engineering from Any Device:**
   Connect to multiple dev machines (*Home Mac*, *Office Linux*, *Cloud VPS*), browse project files, inspect logs, ask Claude Code or Codex to investigate a bug, and review or edit code remotely.
3. **Parallel Multi-Tab Workflows:**
   Start a long deep-dive analysis in **Tab 1**, open **Tab 2** on the **same** server and workspace to ask another question while Tab 1 streams in the background, and get a green completion indicator when Tab 1 finishes.
4. **Team & Role-Based Workspace Sharing:**
   Run multiple `agent-server` instances on one host with different configs and ports—for example, exposing all read/write workspaces to senior staff on port `9420` and a curated read-only subset to general staff on port `9421` (see [Multi-Instance Guide](docs/ADVANCED_MULTI_INSTANCE.md)).

---

## Distinctive Features

### Multi-Server, Multi-Workspace & Multi-Tab
- **Left Drawer Switcher:** Add multiple servers in Settings (with one-click `agentapp://connect?...` Pairing URI import), see live online/offline status dots, and switch between any server and workspace in one tap. Collapsible via `☰`, `«`, or `⌘B` / `Ctrl+B`.
- **Independent Tabs:** Each tab keeps its own server, workspace, backend, persona, skill, CLI session, chat history, and open Reader file—with **Close**, **Close Other Tabs**, and **Close All Tabs**.

### Smart Composer & Agent Controls
- **`/` Auto-Suggestions:** Typing `/` pops up a live-filtered list of all discovered workspace **commands** and **skills** (`↑`/`↓` to navigate, `Tab`/`Enter` to insert).
- **Safe Multi-Line Composing:** `Enter` starts a new line; `⌘S` / `Ctrl+S` (or `⌘↵` / `Ctrl+↵`) sends the prompt.
- **Auto-Discovered Catalog:** Automatically loads personas from `agents.md` / `AGENTS.md`, skills from `skills/`, and slash commands from `commands/` & `workflows/`.

### Configurable File Tree & Rich Reader
- **Two-Layer File Tree:** The server defines exposed folders (`roots` allowlist or `"*"` auto-discovery), `.gitignore` rules, and `read_only` boundaries; the client lets you **pin (`📌`)** favorite folders to the top, **hide (`🙈`)** noisy ones locally, and filter files in real time.
- **Clickable Report Links:** Tapping relative or `file://` links in an agent's reply opens the file straight in the Reader.
- **Multi-Format Viewer & Editor:** Renders Markdown (with horizontally scrollable, readable tables), CSV/TSV tables, pretty-printed JSON, code/text, images, and PDFs. Supports remote editing with `409 Conflict` protection and auto-reload after agent turns.
- **Draggable Splitter & Maximize Mode:** Resize Chat and Reader smoothly on desktop (double-click to reset 50/50), or click **⤢ Maximize** (`Esc` to restore) for distraction-free reading. On mobile (`≤ 860px`), Chat and Reader switch cleanly at full width.

### All Platforms from One Codebase
- **Web / PWA:** Embedded directly inside `agent-server` (`make bundle-web`)—works in any browser.
- **Desktop (macOS, Windows, Linux):** Native Wails v2 app with built-in **Check for Updates on Launch** (toggleable) and one-click **Restart & Update**.
- **Mobile (iOS & Android):** Capacitor app communicating over HTTP + WebSocket (no embedded Go runtime required on mobile).

---

## Downloads (GitHub Releases)

Prebuilt binaries and mobile packages are available on the [GitHub Releases](https://github.com/eliranwong/remote-agent-server-client-app/releases/latest) page:

### Desktop & Mobile Client Apps
| Platform | Architecture / Format | Release Asset |
| --- | --- | --- |
| **macOS** | Universal (`arm64` + `amd64`) | `RemoteAgentClient-macOS-universal.zip` |
| **Linux** | `x86_64` (`amd64`) | `RemoteAgentClient-Linux-amd64.zip` |
| **Linux** | `arm64` | `RemoteAgentClient-Linux-arm64.zip` |
| **Windows** | `x86_64` (`amd64`) | `RemoteAgentClient-Windows-amd64.exe.zip` |
| **Windows** | `arm64` | `RemoteAgentClient-Windows-arm64.exe.zip` |
| **Android** | APK (sideloadable) | `RemoteAgentClient-Android.apk` |
| **iOS / iPadOS** | IPA *(development-signed; sideload or re-sign as needed)* | `RemoteAgentClient-iOS.ipa` |

### Remote Agent Server (`agent-server` with embedded Web/PWA UI)
| Platform | Architecture | Release Asset |
| --- | --- | --- |
| **macOS** | Apple Silicon (`arm64`) | `agent-server-macOS-arm64.zip` |
| **macOS** | Intel (`amd64`) | `agent-server-macOS-amd64.zip` |
| **Linux** | `x86_64` (`amd64`) | `agent-server-Linux-amd64.zip` |
| **Linux** | `arm64` | `agent-server-Linux-arm64.zip` |
| **Windows** | `x86_64` (`amd64`) | `agent-server-Windows-amd64.exe.zip` |
| **Windows** | `arm64` | `agent-server-Windows-arm64.exe.zip` |

> **Tip:** To run without building from source, download `agent-server` for your server OS, unzip it, and run `./agent-server --workspace "MyProject=/path/to/repo" --generate-token`, then connect from any client app or browser.

---

## Quick Start

### 1. Start the Remote Agent Server (Zero-Config)

```bash
cd server
go run ./cmd/agent-server \
  --workspace "Trading=/path/to/agentic-trading-ecosystem" \
  --port 9420 \
  --generate-token
```

Or copy `server.example.yaml` to `server.yaml` for a multi-workspace setup with custom folder rules:

```bash
cp server.example.yaml server.yaml
cd server
go run ./cmd/agent-server --config ../server.yaml
```

If port `9420` is already in use, pick another port (`--port 9425`) or pass `--auto-port` to automatically grab the next free port.

### 2. Run the Client App

**Option A — Single-binary Web/PWA (recommended for fastest tryout):**
```bash
make client-install
make bundle-web
./server/bin/agent-server --config server.yaml
# Open http://127.0.0.1:9420 in any browser!
```

**Option B — Development mode (hot reload):**
```bash
# Terminal 1: Start Go server
cd server && go run ./cmd/agent-server --config ../server.yaml

# Terminal 2: Start Vue dev server
cd client && npm install && npm run dev
# Open http://localhost:5173 and add your server in Settings (or paste the Pairing URI printed by the server)
```

### 3. Connect the Client App (Settings)

When you open the client app (Web, Desktop, iOS, or Android), open **⚙️ Settings & Remote Servers** and add your server using either method:

**Option A — Paste the Pairing URI (fastest):**
1. Copy the **`Pairing URI:`** line printed in the server terminal (starts with `agentapp://connect?...`).
2. Paste it into the **Paste Pairing URI** field in Settings and click **Import**.
3. Click **Test Connection** (optional) and then **Save Server**.

**Option B — Enter the fields manually:**
- **Server Name:** Any friendly label (e.g. `My Mac`, `Home Server`).
- **Server URL:**
  - **Same device:** `http://127.0.0.1:9420` (replace `9420` with your chosen `--port`).
  - **Another device (phone/tablet/laptop on the same Wi-Fi or Tailscale):** Use the **`Network URL:`** printed by the server (e.g. `http://192.168.1.50:9420` or `http://100.x.y.z:9420`).
- **Auth Token:** Copy the **`Auth Token:`** printed by the server (or leave blank only if you started the server without a token).

Click **Save Server** — your server and all of its configured workspaces will immediately appear in the left drawer menu.

> **Tip:** `--generate-token` creates a new random token on every server restart. For daily use, set a fixed token via `--token my-secret-token`, `AGENT_SERVER_TOKEN`, or `server.yaml` so you don't have to re-enter it in your client apps after restarts.

---

## Repository Structure

```
remote-agent-server-client-app/
├── server/                # Go Remote Agent Server (HTTP API + WebSocket + CLI runner)
├── client/                # Vue 3 + TypeScript + Vite + Capacitor (Web/PWA, iOS, Android)
├── desktop/               # Wails v2 Desktop wrapper (macOS, Windows, Linux)
├── docker/                # Multi-stage Dockerfile & docker-compose.yml
├── docs/                  # Architecture, Configuration, and Platform Build Guides
├── server.example.yaml    # Annotated multi-workspace configuration example
└── Makefile               # Common build, bundle, and test targets
```

## Documentation

### Core Architecture & Setup
- [Architecture & Protocol](docs/ARCHITECTURE.md)
- [Server & File Tree Configuration Reference](docs/CONFIGURATION.md)
- [Building for Web, iOS, Android, Desktop, and Docker](docs/PLATFORMS.md)
- [Android Termux Setup (Run Server & Agents Directly on Android)](https://github.com/eliranwong/termux-agents-setup)
- [Release Build Scripts](build/bin/scripts/README.md)

### Detailed Feature Guides
- [Multi-Tab Management & Parallel Conversations](docs/FEATURES_TABS.md)
- [Chat, Subscribed CLI Agents, Slash Suggestions & Stop Control](docs/FEATURES_CHAT_AND_AGENTS.md)
- [Configurable File Tree, Reader, Splitter & Remote File Sync](docs/FEATURES_FILE_TREE_AND_READER.md)
- [Multi-Server Settings, Collapsible Left Drawer & Port Selection](docs/FEATURES_SERVERS_AND_DRAWER.md)
- [Mobile & Desktop Experience + Custom App Icon](docs/FEATURES_MOBILE_AND_DESKTOP.md)

### Advanced Topics
- [Home Server Remote Access (Tailscale & Cloudflare Tunnel)](docs/ADVANCED_HOME_SERVER_REMOTE_ACCESS.md)
- [Running Multiple Server Instances & Role-Based Workspace Isolation](docs/ADVANCED_MULTI_INSTANCE.md)
