# Advanced Topic: Running Multiple Server Instances & Role-Based Workspace Isolation

A single workstation or server can host **multiple independent `agent-server` instances** simultaneously—each with its own configuration file, port, authentication token, workspace list, and folder/read-only rules.

This pattern is useful for organizations or teams that host multiple agentic workspaces on one machine and want to grant different access levels (for example, **Executive / High-Rank Staff** accessing all workspaces with full read/write, while **General Staff** access only a subset of workspaces or read-only folders).

---

## 1. Multi-Instance Setup on One Device

Create one YAML configuration file per access tier, using a distinct port and Bearer token for each instance.

### Example: `server-exec.yaml` (Executive / Full Access)

```yaml
server:
  name: "Company Server (Executive)"
  listen: "0.0.0.0:9420"
  token: "exec-strong-random-token"

workspaces:
  - id: "trading"
    name: "Trading Ecosystem"
    icon: "📈"
    path: "/srv/workspaces/trading"
    files:
      roots: ["*"]
      read_only: false

  - id: "finance"
    name: "Finance & Strategy"
    icon: "💼"
    path: "/srv/workspaces/finance"
    files:
      roots: ["*"]
      read_only: false

  - id: "research"
    name: "Shared Research"
    icon: "🔬"
    path: "/srv/workspaces/research"
    files:
      roots: ["*"]
      read_only: false
```

### Example: `server-staff.yaml` (General Staff / Restricted Access)

```yaml
server:
  name: "Company Server (Staff)"
  listen: "0.0.0.0:9421"
  token: "staff-strong-random-token"

workspaces:
  - id: "research"
    name: "Shared Research"
    icon: "🔬"
    path: "/srv/workspaces/research"
    files:
      roots:
        - path: "published-reports"
          label: "Published Reports"
          read_only: true
          sort: "desc"
        - path: "team-notes"
          label: "Team Notes"
      include_root_files: false
      read_only: false
```

### Launching Both Instances

```bash
# Terminal 1 (or background service 1)
./server/bin/agent-server --config server-exec.yaml

# Terminal 2 (or background service 2)
./server/bin/agent-server --config server-staff.yaml
```

- Distribute the port `9420` Pairing URI to executive staff.
- Distribute the port `9421` Pairing URI to general staff.
- Because sessions are stored in memory per process and temporary files use unique per-run filenames, the two instances do not conflict with each other.

---

## 2. Security Boundary: Isolating CLI Agents at the OS or Container Level

> **Important:** `server.yaml` strictly enforces folder visibility and `read_only` rules on the **HTTP file API and File Tree**. However, subscribed CLI agents (`claude`, `agy`, `codex`, `grok`) execute with tool/shell permissions under the **OS user** running `agent-server`.

If `server-staff.yaml` runs under the **same OS user** that owns `/srv/workspaces/finance`, a prompt to the CLI agent could still instruct the shell to read `../finance`.

To enforce true organizational isolation, use one of these two deployment patterns:

### Pattern A — Separate OS Users (Recommended for Native macOS / Linux)
1. Create a dedicated OS account for each tier (e.g. `agent-exec` and `agent-staff`).
2. Set directory permissions (`chown` / `chmod 700` or POSIX ACLs) so `agent-staff` has **zero OS read/write permissions** on `/srv/workspaces/finance` and `/srv/workspaces/trading`.
3. Run each `agent-server` instance as its respective OS user (via `systemd` on Linux or `launchd` on macOS):
   ```ini
   # Example /etc/systemd/system/agent-server-staff.service
   [Unit]
   Description=Remote Agent Server (Staff)
   After=network.target

   [Service]
   User=agent-staff
   Group=agent-staff
   ExecStart=/usr/local/bin/agent-server --config /etc/agent-server/server-staff.yaml
   Restart=on-failure

   [Install]
   WantedBy=multi-user.target
   ```

### Pattern B — Separate Docker Containers (Strict Volume Isolation)
Run one container per tier and **only bind-mount the workspaces that tier is allowed to touch**:

```yaml
services:
  agent-server-exec:
    image: remote-agent-server:latest
    ports:
      - "9420:9420"
    volumes:
      - ./server-exec.yaml:/etc/agent-server/server.yaml:ro
      - /srv/workspaces/trading:/workspaces/trading
      - /srv/workspaces/finance:/workspaces/finance
      - /srv/workspaces/research:/workspaces/research

  agent-server-staff:
    image: remote-agent-server:latest
    ports:
      - "9421:9420"
    volumes:
      - ./server-staff.yaml:/etc/agent-server/server.yaml:ro
      - /srv/workspaces/research/published-reports:/workspaces/research/published-reports:ro
      - /srv/workspaces/research/team-notes:/workspaces/research/team-notes
```

Because `/srv/workspaces/finance` is never mounted into `agent-server-staff`, neither the HTTP API nor any CLI agent inside that container can access it.

---

## 3. Optional: Clean HTTPS Hostnames via Reverse Proxy

If you prefer friendly HTTPS URLs instead of exposing raw ports (`:9420`, `:9421`), bind each instance to `127.0.0.1` and terminate TLS with a reverse proxy (such as Caddy or Nginx) that forwards WebSocket upgrades (`/events`):

```caddyfile
exec-agents.example.com {
    reverse_proxy 127.0.0.1:9420
}

staff-agents.example.com {
    reverse_proxy 127.0.0.1:9421
}
```
