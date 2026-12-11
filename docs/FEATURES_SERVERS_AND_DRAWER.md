# Feature Guide: Multi-Server Settings, Collapsible Left Drawer & Port Selection

---

## Managing Multiple Servers

In **⚙️ Settings & Remote Servers**, you can configure as many Remote Agent Servers as you want (e.g., *Home Mac Studio*, *Office Linux Box*, *Cloud VPS*):

- **Fastest Setup — Pairing URI:** Copy the `Pairing URI:` printed in the server terminal (`agentapp://connect?name=...&url=...&token=...`), paste it into **Paste Pairing URI**, click **Import**, and click **Save Server**.
- **Manual Setup:**
  - **Server Name:** Friendly label shown in the Left Drawer.
  - **Server URL:** `http://127.0.0.1:9420` (same device) or `http://<LAN-or-Tailscale-IP>:9420` (another device).
  - **Auth Token:** The server's Bearer token (set via `--token`, `AGENT_SERVER_TOKEN`, `server.yaml`, or `--generate-token`).
- **Test Connection:** Verifies reachability, authentication, server version, workspace count, and installed agent CLIs before saving.
- **Live Status Dots:** Each server in the Left Drawer displays a live indicator:
  - 🟢 Online
  - 🟡 Connecting
  - 🔴 Offline / Auth Error (click the server row to retry)

---

## Collapsible Left Drawer

- **Toggle Button (`☰`):** Always available in the top-left corner on both **desktop** and **mobile**.
- **Collapse Button (`«`):** Located inside the drawer header.
- **Keyboard Shortcut:** Press **`⌘B` (macOS)** or **`Ctrl+B` (Windows/Linux)** to collapse or expand the Left Drawer at any time.
- Your desktop collapsed/expanded preference is persisted automatically across sessions.
- On mobile (`≤ 860px`), the drawer opens as a smooth slide-over panel with a tap-to-close backdrop.

---

## Port Selection & Conflict Avoidance

The Go server defaults to port **`9420`** (chosen to avoid common ports like `3000`, `5000`, `8080`, or `biblemate-server`). To avoid conflicts when running multiple services on the same machine:

1. **CLI flag:** `--port 9425` or `--listen 127.0.0.1:9425`
2. **Environment variable:** `AGENT_SERVER_PORT=9425` or `AGENT_SERVER_LISTEN=0.0.0.0:9425`
3. **Config file (`server.yaml`):** `server.listen: "0.0.0.0:9425"`
4. **Automatic fallback:** Pass `--auto-port` (or `auto_port: true` in `server.yaml`) so if the requested port is busy, the server automatically binds the next available port and prints the exact URL & Pairing URI.
