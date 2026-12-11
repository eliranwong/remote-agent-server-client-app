# Advanced Topic: Home Server Remote Access (Tailscale & Cloudflare Tunnel)

Running `agent-server` on a home Mac, Linux PC, or Windows workstation is one of the best ways to use Remote Agent—your local repos, subscribed CLI tools (`agy`, `claude`, `codex`, `grok`), and credentials stay on your own hardware.

However, home networks introduce two classic hurdles when you leave home and connect over 4G/5G or public Wi-Fi:
1. **Private LAN IP (`192.168.x.x` / `10.x.x.x`):** Your server only has a local address behind your home router's NAT, which is unreachable from outside your Wi-Fi.
2. **Dynamic WAN IP (and CGNAT):** Your ISP changes your home's public IP address periodically—and many fiber/mobile ISPs use Carrier-Grade NAT (CGNAT), which blocks traditional router port forwarding completely.

This guide walks step-by-step through the two best, **$0/month** solutions—**Tailscale** and **Cloudflare Tunnel**—so you can connect reliably from iPhone, iPad, Android, Desktop, or Web anywhere in the world without touching your router.

---

## Which Approach Should You Choose?

| Feature | **Tailscale** *(Recommended)* | **Cloudflare Tunnel (`cloudflared`)** |
| --- | --- | --- |
| **Cost** | Free Personal plan (up to 3 users, 100 devices) | Free plan (only requires a domain name, ~\$10/yr; or temporary `trycloudflare.com` for testing) |
| **Public Internet Exposure** | **None** — private encrypted mesh VPN for your devices only | **Public HTTPS URL** — protected by your `agent-server` token (and optional Cloudflare Access) |
| **Router Port Forwarding** | Not needed (works behind NAT & CGNAT) | Not needed (works behind NAT & CGNAT) |
| **Client Device Setup** | Install Tailscale app on phone/tablet/laptop | None — works directly from any browser or app via `https://...` |
| **Best For** | Personal/private access from your own phone, iPad, Android, and laptop | Accessing Web/PWA from any browser without installing a VPN app |

---

## Option A: Tailscale Step-by-Step (Recommended)

Tailscale gives every one of your devices a **permanent private IP** (e.g. `100.85.12.34`) and MagicDNS hostname that **never changes**, even when your home ISP IP changes or your phone switches between Wi-Fi and 5G.

### Step 1: Install Tailscale on Your Home Server

- **macOS:**
  - Download from [tailscale.com/download/mac](https://tailscale.com/download/mac) (or install via Homebrew: `brew install --cask tailscale`).
  - Open **Tailscale**, click **Log in**, and sign in with Google, GitHub, Apple, or Microsoft.
- **Linux (Ubuntu / Debian / Raspberry Pi / etc.):**
  ```bash
  curl -fsSL https://tailscale.com/install.sh | sh
  sudo tailscale up
  ```
  Open the printed authentication URL in a browser to log in.
- **Windows:**
  - Download and run the installer from [tailscale.com/download/windows](https://tailscale.com/download/windows) (or `winget install Tailscale.Tailscale`) and sign in.

### Step 2: Find Your Home Server's Permanent Tailscale IP

Run on your home server (or check the Tailscale menu bar / tray icon):

```bash
tailscale ip -4
```

Example output:
```text
100.85.12.34
```

You can also view your MagicDNS hostname with:
```bash
tailscale status
```

> **Note:** This `100.x.y.z` IP is private to your Tailscale account and stays the same permanently.

### Step 3: Start `agent-server` with a Fixed Auth Token

Use a **fixed** `--token` (or set `server.token` in `server.yaml`) so your client apps don't need to be re-paired when you restart the server.

**Option 1 — CLI flags:**
```bash
./agent-server \
  --workspace "MyProject=/path/to/your/repo" \
  --listen "0.0.0.0:9420" \
  --token "choose-a-long-random-secret-token"
```

**Option 2 — `server.yaml`:**
```yaml
server:
  name: "Home Workstation"
  listen: "0.0.0.0:9420"
  token: "choose-a-long-random-secret-token"

workspaces:
  - id: "my-project"
    name: "My Project"
    icon: "💻"
    path: "/path/to/your/repo"
    files:
      roots: ["*"]
      read_only: false
```
Then run:
```bash
./agent-server --config server.yaml
```

> **Extra Security Tip:** If you *only* ever connect via Tailscale (and not over local `192.168.x.x` LAN), you can bind directly to your Tailscale IP instead of `0.0.0.0`:
> ```bash
> --listen "100.85.12.34:9420"
> ```
> That ensures `agent-server` isn't even reachable on your home Wi-Fi LAN—only over encrypted Tailscale.

### Step 4: Install Tailscale on Your Client Devices

Install the **Tailscale** app on your iPhone, iPad, Android, or laptop and **sign in with the exact same account**:
- **iOS / iPadOS:** App Store → *Tailscale* → Sign in & enable VPN toggle.
- **Android:** Google Play → *Tailscale* → Sign in & enable VPN toggle.
- **macOS / Windows / Linux:** Install Tailscale and sign in.

### Step 5: Connect in the Remote Agent Client App

1. Open **Remote Agent** on your phone, tablet, or desktop.
2. Go to **⚙️ Settings & Remote Servers**.
3. Enter:
   - **Server Name:** `Home Workstation`
   - **Server URL:** `http://100.85.12.34:9420` *(use your actual Tailscale IP from Step 2)*
   - **Auth Token:** `choose-a-long-random-secret-token`
4. Click **Test Connection** → **Save Server**.

You can now connect seamlessly from home Wi-Fi, 5G cellular, or anywhere else.

### Optional: Automatic HTTPS with Tailscale Serve

If you want `https://` inside your tailnet (useful for PWA installation in mobile browsers), you can proxy `agent-server` with Tailscale Serve:

```bash
tailscale serve --bg 9420
```

Your server will be available at `https://<machine-name>.<your-tailnet>.ts.net` (visible in the output of `tailscale serve status`).

---

## Option B: Cloudflare Tunnel Step-by-Step (No Client VPN Needed)

Cloudflare Tunnel creates a secure **outbound** tunnel from your home server to Cloudflare's edge, giving you a permanent `https://agent.yourdomain.com` URL without opening any router ports.

**Prerequisites:**
- A free [Cloudflare](https://dash.cloudflare.com/) account.
- A domain name whose DNS is managed by Cloudflare (e.g., `yourdomain.com`).

> **Just want to test without a domain?** You can run a temporary Quick Tunnel:
> ```bash
> cloudflared tunnel --url http://127.0.0.1:9420
> ```
> Cloudflare will print a temporary `https://something-random.trycloudflare.com` URL. Note that this URL changes every time you restart the command; for a permanent URL, follow the steps below.

### Step 1: Install `cloudflared` on Your Home Server

- **macOS:**
  ```bash
  brew install cloudflared
  ```
- **Linux (Debian / Ubuntu):**
  ```bash
  curl -L --output cloudflared.deb https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-linux-amd64.deb
  sudo dpkg -i cloudflared.deb
  ```
  *(For `arm64` Linux, use `cloudflared-linux-arm64.deb`.)*
- **Windows:**
  ```powershell
  winget install Cloudflare.cloudflared
  ```

### Step 2: Authenticate `cloudflared`

```bash
cloudflared tunnel login
```

This opens a browser window—log in to Cloudflare and select the domain you want to use.

### Step 3: Create a Named Tunnel

```bash
cloudflared tunnel create remote-agent
```

Note the **Tunnel ID** printed in the output (e.g., `a1b2c3d4-e5f6-7890-abcd-ef1234567890`) and the credentials JSON path (typically `~/.cloudflared/<TUNNEL_ID>.json`).

### Step 4: Bind a Subdomain to Your Tunnel

```bash
cloudflared tunnel route dns remote-agent agent.yourdomain.com
```

This automatically creates a `CNAME` DNS record in Cloudflare pointing `agent.yourdomain.com` to your tunnel.

### Step 5: Create the Tunnel Configuration File

Create `~/.cloudflared/config.yml` (on Windows: `%USERPROFILE%\.cloudflared\config.yml`):

```yaml
tunnel: <TUNNEL_ID>
credentials-file: /Users/youruser/.cloudflared/<TUNNEL_ID>.json

ingress:
  - hostname: agent.yourdomain.com
    service: http://127.0.0.1:9420
  - service: http_status:404
```

> **WebSockets:** `cloudflared` proxies WebSocket connections (`/events`) automatically with no extra configuration.

### Step 6: Start `agent-server` (Localhost Only) & Run the Tunnel

Because `cloudflared` connects to `agent-server` locally on the same machine, bind `agent-server` to `127.0.0.1` and **always set a strong `--token`** (since `https://agent.yourdomain.com` is reachable from the public internet):

```bash
# Terminal 1: Start agent-server bound only to localhost
./agent-server \
  --workspace "MyProject=/path/to/your/repo" \
  --listen "127.0.0.1:9420" \
  --token "use-a-very-strong-random-token-here"

# Terminal 2: Start Cloudflare Tunnel
cloudflared tunnel run remote-agent
```

To keep the tunnel running automatically in the background on boot:
- **Linux / macOS:**
  ```bash
  sudo cloudflared service install
  ```
- **Windows (Administrator PowerShell):**
  ```powershell
  cloudflared service install
  ```

### Step 7: Connect from Any Client

Open **Remote Agent** (Web/PWA at `https://agent.yourdomain.com`, or native iOS / Android / Desktop app):
- **Server URL:** `https://agent.yourdomain.com`
- **Auth Token:** `use-a-very-strong-random-token-here`

---

## Keeping Your Home Server Always Reachable

1. **Prevent Sleep:** Configure your home Mac/PC not to sleep when plugged into power (on macOS: *System Settings → Energy / Battery → Prevent automatic sleeping when the display is off*).
2. **Auto-Start `agent-server` on Boot:**
   - **Linux (`systemd`):** Create `/etc/systemd/system/agent-server.service` and run `sudo systemctl enable --now agent-server`.
   - **macOS (`launchd`):** Create a LaunchAgent plist in `~/Library/LaunchAgents/dev.remoteagent.server.plist` so it starts automatically after login/reboot.
3. **Never Omit `--token`:** Especially when using Cloudflare Tunnel (or any public endpoint), always require a strong Bearer token.
