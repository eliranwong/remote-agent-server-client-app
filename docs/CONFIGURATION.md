# Configuration Reference

The Remote Agent Server supports configuration via:
1. A YAML or JSON config file (`--config server.yaml`)
2. Environment variables (`AGENT_SERVER_PORT`, `AGENT_SERVER_LISTEN`, `AGENT_SERVER_TOKEN`, `AGENT_SERVER_NAME`, `AGENT_SERVER_AUTO_PORT`, `AGENT_SERVER_STATIC_DIR`)
3. CLI flags (`--port`, `--listen`, `--auto-port`, `--token`, `--generate-token`, `--name`, `--workspace`, `--static-dir`)

Precedence: **CLI flags > Environment variables > Config file > Defaults**.

---

## Port Selection & Conflict Avoidance

- Default listen address: `0.0.0.0:9420` (chosen to avoid common ports like `3000`, `5000`, `8080`).
- Pick a custom port:
  ```bash
  agent-server --config server.yaml --port 9425
  ```
- Bind localhost-only (e.g. behind SSH tunnel or reverse proxy):
  ```bash
  agent-server --config server.yaml --listen 127.0.0.1:9425
  ```
- Automatically pick the next free port if the requested one is busy:
  ```bash
  agent-server --config server.yaml --auto-port
  ```

---

## Configurable File Tree (`workspaces[].files`)

Each workspace defines its own file tree rules:

```yaml
workspaces:
  - id: "trading"
    name: "Trading Ecosystem"
    path: "/path/to/agentic-trading-ecosystem"
    files:
      # Option A: Explicit folder list (string or object)
      roots:
        - "plans"
        - path: "ticker-deep-dive"
          label: "Deep Dives"
          sort: "desc"              # "asc" (default) or "desc"
        - path: "docs"
          read_only: true
        - path: "reports"
          extensions: [".md", ".csv", ".png"]

      # Option B: Auto-discover all non-ignored folders in workspace root
      # roots: ["*"]

      include_root_files: true      # Show files directly in workspace root (e.g. README.md)
      respect_gitignore: true       # Skip entries matched by workspace .gitignore
      ignore:                       # Defaults hide .git, node_modules, .venv, .env*, etc.
        - ".git"
        - ".env"
        - ".env.*"
      extensions: []                # Empty = allow all non-ignored files
      max_file_size_mb: 12
      max_depth: 6
      read_only: false
```

### Client-Side Folder Customization

Within the folders exposed by the server, each user on each client device can hover over any top-level folder in the Left Drawer to:
- **Pin (📌)** it to the top of the file tree
- **Hide (🙈)** it from their view (and toggle hidden folders with the `👁` button)

These preferences are saved per `(serverId, workspaceId)` in the client app.
