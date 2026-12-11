# Architecture & Protocol

## Overview

```
┌───────────────────────────────────────────────┐
│  Client App (Web / PWA / iOS / Android / Wails)│
│  • Multiple Server Profiles (URL + Token)     │
│  • Left Drawer: Server → Workspace Switcher   │
│  • Local Folder Pins / Hidden Filters         │
└───────────────────┬───────────────────────────┘
                    │ HTTPS + WebSocket (Bearer Token)
       ┌────────────┴────────────┐
       ▼                         ▼
┌─────────────────────┐   ┌─────────────────────┐
│ Remote Agent Server │   │ Remote Agent Server │
│ (Home Mac :9420)    │   │ (Cloud VPS :9420)   │
│  ├── trading/       │   │  └── research/      │
│  └── notes/         │   │                     │
│  CLIs: claude, agy  │   │  CLIs: codex, grok  │
└─────────────────────┘   └─────────────────────┘
```

## HTTP & WebSocket API

All `/api/*` and `/events` endpoints require `Authorization: Bearer <token>` (or `?token=<token>` for WebSockets and raw file downloads) whenever a server token is configured.

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/health` | Public health check (`ok`, `name`, `version`, `authRequired`) |
| `GET` | `/api/server` | Server metadata, available CLI backends, and list of exposed workspaces |
| `GET` | `/api/workspaces/:ws/backends` | Available CLI agents on this server |
| `GET` | `/api/workspaces/:ws/catalog?backend=...` | Discovered personas, skills, and slash commands |
| `GET` | `/api/workspaces/:ws/files` | Configured file tree for `:ws` |
| `GET` | `/api/workspaces/:ws/file?path=...` | Read file with format classification (`markdown`, `json`, `csv`, `code`, `text`, `image`, `pdf`, `binary`) |
| `GET` | `/api/workspaces/:ws/raw?path=...&download=1` | Stream or download raw file bytes |
| `PUT` | `/api/workspaces/:ws/file` | Save or create a text file (enforces `read_only`) |
| `POST` | `/api/workspaces/:ws/file/rename` | Rename/move a file within allowed roots |
| `DELETE` | `/api/workspaces/:ws/file?path=...` | Delete a file within allowed roots |
| `POST` | `/api/workspaces/:ws/chat/stream` | Execute one CLI agent turn in `:ws` |
| `POST` | `/api/workspaces/:ws/chat/cancel` | Cancel the active turn in `:ws` |
| `POST` | `/api/workspaces/:ws/chat/clear` | Clear persisted CLI session for `(:ws, backend)` |
| `GET` | `/events` (WebSocket) | Live `workspace:event` stream (`text`, `replace_text`, `thinking`, `replace_thinking`, `tool`, `tool_output`, `log`, `error`, `done`) |

## Security Model

1. **Server-enforced file scope:** Clients can never access files outside the workspace root, outside configured explicit `roots`, or matching ignored patterns (such as `.git` or `.env*`).
2. **Symlink escape prevention:** Every resolved path (and parent directory for writes) is checked with `filepath.EvalSymlinks` to ensure it stays strictly inside the workspace root.
3. **Read-only enforcement:** Both workspace-level `read_only: true` and per-folder `read_only: true` block `PUT`, `POST /file/rename`, and `DELETE` requests with HTTP `403 Forbidden`.
4. **Constant-time token comparison:** Bearer tokens are verified with `crypto/subtle.ConstantTimeCompare`.
