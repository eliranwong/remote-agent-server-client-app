# Remote Agent Server & Client App

A general-purpose, **multi-server, multi-workspace** remote agent server (Go) and cross-platform client app (Vue 3 + Capacitor + Wails) for working with subscribed CLI agents (`agy`, `claude`, `codex`, `grok`) running on your own workstation or server—from **iPhone, Android, Web/PWA, macOS, Windows, and Linux**.

---

## Key Features

- **Workspace-Agnostic Remote Agent Server (Go):**
  - Run against **any** agentic workspace (e.g. `agentic-trading-ecosystem`, research repos, software projects, notes).
  - Host **one or multiple named workspaces** from a single server instance.
  - Zero-config single-workspace mode (`agent-server --workspace /path/to/dir`) or full YAML/JSON configuration (`server.yaml`).
  - Flexible **port configuration** (`--port`, `--listen`, `AGENT_SERVER_PORT`, or `--auto-port` fallback) to avoid conflicts with other local services.
  - Streams live reasoning/thinking, tool calls, and Markdown replies over WebSocket (`/events`) with per-workspace session isolation and cancellation.
- **Configurable File Tree (Server Security + Client UX):**
  - **Server-side:** Expose explicit folders (`roots`) with optional custom labels, sort order (`asc`/`desc`), `read_only`, and extension filters—**or** auto-discover the entire workspace root (`roots: ["*"]`) while honoring `.gitignore` and ignore patterns (`.git`, `.env*`, `node_modules`, `.venv`, etc.).
  - **Client-side:** Within what the server allows, users can **pin** favorite folders to the top, **hide** folders locally per workspace, and filter files in real time.
- **Multi-Server & Multi-Workspace Left Drawer:**
  - Configure **multiple servers** in Settings (e.g. *Home Mac*, *Office Linux*, *Cloud VPS*), including one-click **Pairing URI** import (`agentapp://connect?...`).
  - Left drawer menu displays each server's online/offline status and auto-discovered workspaces—switch between any server/workspace in one tap.
- **Rich Multi-Format File Viewer & Editor:**
  - Markdown preview + editor, JSON pretty-printer, CSV/TSV table preview, code/text viewer & editor, image viewer, PDF preview, plus rename, delete, and raw file download.
- **All Platforms from One Codebase:**
  - **Web / PWA** (can be embedded directly into the Go server binary via `make bundle-web`)
  - **iOS & Android** via **Capacitor** (no embedded Go needed on mobile!)
  - **macOS, Windows, Linux** via **Wails v2**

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
- [Release Build Scripts](build/bin/scripts/README.md)

### Detailed Feature Guides
- [Multi-Tab Management & Parallel Conversations](docs/FEATURES_TABS.md)
- [Chat, Subscribed CLI Agents, Slash Suggestions & Stop Control](docs/FEATURES_CHAT_AND_AGENTS.md)
- [Configurable File Tree, Reader, Splitter & Remote File Sync](docs/FEATURES_FILE_TREE_AND_READER.md)
- [Multi-Server Settings, Collapsible Left Drawer & Port Selection](docs/FEATURES_SERVERS_AND_DRAWER.md)
- [Mobile & Desktop Experience + Custom App Icon](docs/FEATURES_MOBILE_AND_DESKTOP.md)

### Advanced Topics
- [Running Multiple Server Instances & Role-Based Workspace Isolation](docs/ADVANCED_MULTI_INSTANCE.md)
