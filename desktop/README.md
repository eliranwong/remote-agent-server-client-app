# Desktop Client (Wails v2 — macOS, Windows, Linux)

This folder wraps the shared Vue frontend (`../client`) into a native desktop application for macOS, Windows, and Linux using [Wails v2](https://wails.io/).

## Prerequisites

1. Go 1.24+
2. Node.js 20+
3. Wails CLI:
   ```bash
   go install github.com/wailsapp/wails/v2/cmd/wails@latest
   ```

## Development

```bash
cd desktop
wails dev
```

## Production Build

From the repository root:

```bash
make desktop-build
```

Or manually:

```bash
cd client && npm install && npm run build
mkdir -p ../desktop/frontend/dist && cp -R dist/* ../desktop/frontend/dist/
cd ../desktop && go mod tidy && wails build
```

Output binaries are placed in `desktop/build/bin/`.
