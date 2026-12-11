# Build & Release Scripts

This directory contains helper scripts to build, zip, verify (`unzip -tq`), and optionally commit & push release binaries for both the **Desktop Client (`RemoteAgentClient`)** and the **Remote Agent Server (`agent-server` with embedded Web/PWA UI)**.

---

## Scripts Overview

| Script | Where to Run | What It Builds | Output Archive(s) |
| --- | --- | --- | --- |
| `build_and_push_server.sh` | macOS or Linux | Cross-compiles `agent-server` (with embedded Vue Web/PWA UI) for **all 6 platforms** | `build/bin/server/macOS-arm64/agent-server.zip`<br>`build/bin/server/macOS-amd64/agent-server.zip`<br>`build/bin/server/Windows/agent-server.exe.zip`<br>`build/bin/server/Windows-arm/agent-server.exe.zip`<br>`build/bin/server/Linux/agent-server.zip`<br>`build/bin/server/Linux-arm/agent-server.zip` |
| `build_and_push.sh` | macOS | Builds Wails desktop client for **macOS (universal)**, **Windows (amd64)**, and **Windows (arm64)** | `build/bin/macOS/RemoteAgentClient.zip`<br>`build/bin/Windows/RemoteAgentClient.exe.zip`<br>`build/bin/Windows-arm/RemoteAgentClient.exe.zip` |
| `build_and_push_linux_amd64.sh` | Linux (`x86_64`) | Builds Wails desktop client for **Linux (amd64)** | `build/bin/Linux/RemoteAgentClient.zip` |
| `build_and_push_linux_arm64.sh` | Linux (`arm64`) | Builds Wails desktop client for **Linux (arm64)** | `build/bin/Linux-arm/RemoteAgentClient.zip` |
| `_build_and_push_linux.sh` | *(internal helper)* | Shared Linux Wails builder called by the two Linux wrapper scripts above | — |

---

## Prerequisites

### Common (all scripts)
- **Go 1.24+**
- **Node.js 20+** and **npm**
- **`zip`**, **`unzip`**, and **`git`**

### Desktop Client Builds (`build_and_push.sh` & Linux scripts)
- **Wails v2 CLI:**
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
- **macOS (`build_and_push.sh`):** Xcode Command Line Tools (`xcode-select --install`) and `ditto` (built into macOS).
- **Linux (`build_and_push_linux_*.sh`):** GTK3 and WebKit2GTK development headers (the script automatically detects `webkit2gtk-4.0` vs `webkit2gtk-4.1` and passes `-tags webkit2_41` when needed):
  ```bash
  # Ubuntu / Debian example
  sudo apt-get update
  sudo apt-get install -y build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev zip unzip
  ```

> **Note:** `build_and_push_server.sh` does **not** require Wails or Xcode/GTK—it cross-compiles pure Go binaries (`CGO_ENABLED=0`) for all 6 platforms from a single macOS or Linux machine.

---

## Usage

Run any script from the repository root or directly by path.

### 1. Build All Remote Agent Server Binaries (macOS, Windows, Linux)

```bash
# Build, zip, verify, commit, and push with default commit message
./build/bin/scripts/build_and_push_server.sh

# With a custom commit message
./build/bin/scripts/build_and_push_server.sh "release: v0.2.0 server binaries"
```

### 2. Build macOS & Windows Desktop Client Binaries (run on macOS)

```bash
# Build darwin/universal, windows/amd64, windows/arm64, commit, and push
./build/bin/scripts/build_and_push.sh

# With a custom commit message
./build/bin/scripts/build_and_push.sh "release: v0.2.0 macOS and Windows desktop clients"
```

### 3. Build Linux Desktop Client Binaries (run on Linux)

On an **x86_64 (amd64)** Linux machine:
```bash
./build/bin/scripts/build_and_push_linux_amd64.sh
```

On an **ARM64** Linux machine (e.g., Raspberry Pi / ARM VPS):
```bash
./build/bin/scripts/build_and_push_linux_arm64.sh
```

You can also pass a custom commit message as the first argument:
```bash
./build/bin/scripts/build_and_push_linux_amd64.sh "release: v0.2.0 Linux amd64 desktop client"
```

---

## Useful Environment Variables

| Variable | Effect | Example |
| --- | --- | --- |
| `NO_PUSH=1` | Builds and verifies the `.zip` archives locally **without** staging, committing, or pushing to Git. | `NO_PUSH=1 ./build/bin/scripts/build_and_push_server.sh` |
| `GITHUB_TOKEN=...` | Uses a GitHub Personal Access Token for non-interactive `git push` (useful on headless Linux servers or CI). | `GITHUB_TOKEN=ghp_xxx ./build/bin/scripts/build_and_push_linux_amd64.sh` |

---

## Output Directory Layout

After running all scripts, `build/bin/` will contain:

```text
build/bin/
├── macOS/
│   └── RemoteAgentClient.zip
├── Windows/
│   └── RemoteAgentClient.exe.zip
├── Windows-arm/
│   └── RemoteAgentClient.exe.zip
├── Linux/
│   └── RemoteAgentClient.zip
├── Linux-arm/
│   └── RemoteAgentClient.zip
├── server/
│   ├── macOS-arm64/agent-server.zip
│   ├── macOS-amd64/agent-server.zip
│   ├── Windows/agent-server.exe.zip
│   ├── Windows-arm/agent-server.exe.zip
│   ├── Linux/agent-server.zip
│   └── Linux-arm/agent-server.zip
└── scripts/
    └── ...
```

---

## Troubleshooting

- **`Error: 'wails' is required but not found in PATH.`**
  Install Wails (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`) and ensure `$HOME/go/bin` is in your `PATH`.
- **Permission denied when running a script**
  Run `chmod +x build/bin/scripts/*.sh`.
- **No changes committed**
  If the freshly built archive is byte-for-byte identical to the previously committed archive, `git diff --cached --quiet` detects this and skips committing/pushing cleanly.
- **Want to build mobile apps (iOS / Android)?**
  Mobile builds use Capacitor rather than these desktop/server scripts. See [`docs/PLATFORMS.md`](../../../docs/PLATFORMS.md) for `npx cap sync ios` / `npx cap sync android` instructions.
