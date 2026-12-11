# Feature Guide: Mobile & Desktop Experience + Custom App Icon

One shared Vue 3 frontend powers **Web/PWA**, **iOS & Android (Capacitor)**, and **macOS / Windows / Linux (Wails v2)**—with zero embedded Go required on mobile.

---

## Mobile & Small-Screen UX (`≤ 860px`)

- **Single-Pane Clarity:** On phones, Conversation and Reader each take 100% of the screen width instead of a cramped split pane. When a file is open, a **Chat / Reader** segmented toggle appears in the top bar for instant switching.
- **Slide-Over Left Drawer:** Tap `☰` to open Servers, Workspaces, and the File Tree; tapping any workspace or file automatically closes the drawer.
- **Touch-Friendly Tab Bar:** Open tabs scroll horizontally, while the `[N ▾]` button stays anchored on the right for **New Tab / Close Tab / Close Others / Close All**.
- **Scrollable Tables:** Wide Markdown and CSV tables scroll horizontally with native touch momentum without crushing the first column.
- **Safe-Area Support:** Respects iOS/Android notch and home-indicator insets (`env(safe-area-inset-top)` / `env(safe-area-inset-bottom)`).
- **Slash Suggestions & Thumb Send:** Typing `/` floats the command picker right above the composer; tapping **Send ↑** submits while `Enter` creates a new line.

---

## Desktop Experience (Wails v2 — macOS, Windows, Linux)

- Native window wrapping the exact same Vue bundle (`desktop/`).
- Supports collapsible Left Drawer (`⌘B` / `Ctrl+B`), draggable Chat/Reader splitter, Maximize Reader (`⤢` / `Esc`), multi-tab parallel sessions, and `⌘S` / `Ctrl+S` send/save shortcuts.
- Release build scripts are provided in [`build/bin/scripts/`](../build/bin/scripts/README.md).

### Automatic & Manual Desktop Updates (GitHub-Backed)

Just like `biblematedesktop`, the Wails desktop app includes a built-in self-updater:

- **Check on Launch (ON by default):** In **⚙️ Settings → Desktop App Updates**, toggle **Check for app updates on launch** on or off.
- **Manual Check:** Click **↻ Check for Update Now** in Settings at any time.
- **How It Works:**
  1. Queries the GitHub Contents API (`eliranwong/remote-agent-server-client-app`, `main`) for the published archive matching your OS & CPU architecture:
     - macOS: `build/bin/macOS/RemoteAgentClient.zip`
     - Windows: `build/bin/Windows/RemoteAgentClient.exe.zip` (`amd64`) / `build/bin/Windows-arm/RemoteAgentClient.exe.zip` (`arm64`)
     - Linux: `build/bin/Linux/RemoteAgentClient.zip` (`amd64`) / `build/bin/Linux-arm/RemoteAgentClient.zip` (`arm64`)
  2. Compares the published Git blob `sha` against `<UserConfigDir>/RemoteAgentClient/.app_release.json` (the first run records the current SHA without prompting).
  3. When a newer build is published, prompts with **Later** or **Restart and Update**.
  4. On confirmation, verifies the trusted GitHub download host, safely extracts the archive to a staging folder, launches a detached swap script (`swap_unix.go` / `swap_windows.go`) that waits for the app to exit, atomically replaces the installed `.app` / `.exe` / binary (with rollback on error), clears macOS quarantine attributes, and relaunches the updated app.
  5. Development runs (`wails dev`) are automatically detected and skipped so your local dev binary is never overwritten.

---

## Custom App Icon

A custom 1024×1024 app icon (frosted-glass hexagonal terminal hub with luminous cyan-indigo orbital arcs on a midnight navy background) is wired into all targets:

- **Desktop (Wails macOS/Windows/Linux):** `desktop/build/appicon.png` (1024×1024 PNG — Wails automatically generates `.icns` for macOS and `.ico` for Windows on build)
- **Web / PWA:** `client/public/icon-512.png`, `client/public/icon-192.png`, and `client/public/manifest.webmanifest`
- **iOS Home Screen:** `client/public/apple-touch-icon.png` (180×180 PNG)
