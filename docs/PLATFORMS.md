# Building & Deploying Across All Platforms

The Vue client (`client/`) only communicates with servers over HTTP + WebSocket, so the same frontend runs everywhere with zero native Go embedding on mobile.

## 1. Web App / PWA (Embedded in Server)

Build the Vue app and embed it directly into the Go server binary:

```bash
make client-install
make bundle-web
./server/bin/agent-server --config server.yaml
```

Open `http://<server-ip>:9420` in Safari or Chrome. On iOS/Android, tap **Share → Add to Home Screen** for a full-screen PWA experience.

## 2. iOS (Capacitor)

Prerequisites: macOS with Xcode installed.

```bash
cd client
npm install
npm run build
npx cap add ios
npm run cap:assets   # Generates all iOS AppIcon sizes from client/resources/icon.png
npx cap sync ios
npx cap open ios
```

In Xcode, select your signing team and run on your iPhone/iPad or archive for TestFlight/App Store.

## 3. Android (Capacitor)

Prerequisites: Android Studio & JDK 17+.

```bash
cd client
npm install
npm run build
npx cap add android
npm run cap:assets   # Generates all Android adaptive icons from client/resources/icon.png
npx cap sync android
npx cap open android
```

In Android Studio, build an APK for sideloading or an AAB for Google Play.

## 4. Desktop — macOS, Windows, Linux (Wails v2)

Prerequisites: Go 1.24+, Node.js 20+, and Wails CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`).

```bash
make desktop-build
```

Native binaries are generated in `desktop/build/bin/` for your current OS.

## 5. Docker

See [`docker/README.md`](../docker/README.md) for building and running the containerized server + Web UI.
