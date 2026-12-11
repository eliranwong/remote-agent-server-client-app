# Docker Deployment

The `Dockerfile` builds a single self-contained image with both the Go Remote Agent Server and the embedded Vue Web/PWA client.

## Quick Start

1. Copy `server.example.yaml` to `server.yaml` at the repo root and update workspace paths to match your container volume mounts (e.g. `/workspaces/trading`).
2. Set a strong token and optional custom host port:
   ```bash
   export AGENT_SERVER_TOKEN="your-secret-token"
   export AGENT_HOST_PORT=9425
   ```
3. Launch:
   ```bash
   cd docker
   docker compose up -d --build
   ```

> **Note on subscribed CLI agents:** If your subscribed CLI agents (`claude`, `agy`, `codex`, `grok`) rely on host OS keychains or local installs, running `agent-server` natively on macOS/Linux (instead of inside Docker) is usually the simplest option.
