#!/usr/bin/env bash
set -euo pipefail

export PATH="/opt/homebrew/bin:/usr/local/bin:$HOME/go/bin:$PATH"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
DESKTOP_DIR="$REPO_ROOT/desktop"
DESKTOP_BIN_DIR="$DESKTOP_DIR/build/bin"
CLIENT_DIR="$REPO_ROOT/client"
BIN_DIR="$REPO_ROOT/build/bin"

COMMIT_MSG="${1:-chore: rebuild macOS and Windows desktop binaries}"

for cmd in wails npm zip unzip ditto git; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "Error: '$cmd' is required but not found in PATH." >&2
    exit 1
  fi
done

cd "$REPO_ROOT"

mkdir -p "$BIN_DIR/macOS" "$BIN_DIR/Windows" "$BIN_DIR/Windows-arm"

echo "==> Building Vue client frontend..."
(
  cd "$CLIENT_DIR"
  if [[ ! -d node_modules ]]; then
    npm ci
  fi
  npm run build
)
rm -rf "$DESKTOP_DIR/frontend/dist"
mkdir -p "$DESKTOP_DIR/frontend/dist"
cp -R "$CLIENT_DIR/dist/"* "$DESKTOP_DIR/frontend/dist/"

echo "==> Building macOS desktop client (darwin/universal)..."
(cd "$DESKTOP_DIR" && go mod tidy && wails build -s -platform darwin/universal)
rm -f "$BIN_DIR/macOS/RemoteAgentClient.zip"
ditto -c -k --keepParent "$DESKTOP_BIN_DIR/RemoteAgentClient.app" "$BIN_DIR/macOS/RemoteAgentClient.zip"
unzip -tq "$BIN_DIR/macOS/RemoteAgentClient.zip"

echo "==> Building Windows desktop client (windows/amd64)..."
(cd "$DESKTOP_DIR" && wails build -s -platform windows/amd64)
rm -f "$BIN_DIR/Windows/RemoteAgentClient.exe.zip"
(cd "$DESKTOP_BIN_DIR" && zip -q "$BIN_DIR/Windows/RemoteAgentClient.exe.zip" RemoteAgentClient.exe)
unzip -tq "$BIN_DIR/Windows/RemoteAgentClient.exe.zip"

echo "==> Building Windows desktop client (windows/arm64)..."
(cd "$DESKTOP_DIR" && wails build -s -platform windows/arm64)
rm -f "$BIN_DIR/Windows-arm/RemoteAgentClient.exe.zip"
(cd "$DESKTOP_BIN_DIR" && zip -q "$BIN_DIR/Windows-arm/RemoteAgentClient.exe.zip" RemoteAgentClient.exe)
unzip -tq "$BIN_DIR/Windows-arm/RemoteAgentClient.exe.zip"

if [[ "${NO_PUSH:-0}" == "1" ]]; then
  echo "==> NO_PUSH=1 set; skipping git commit and push."
  exit 0
fi

echo "==> Staging, committing, and pushing archives..."
git add \
  build/bin/macOS/RemoteAgentClient.zip \
  build/bin/Windows/RemoteAgentClient.exe.zip \
  build/bin/Windows-arm/RemoteAgentClient.exe.zip

if git diff --cached --quiet; then
  echo "No changes to the binary archives; skipping commit and push."
  exit 0
fi

git commit -m "$COMMIT_MSG"
if [[ -n "${GITHUB_TOKEN:-}" ]]; then
  GIT_TERMINAL_PROMPT=0 git \
    -c credential.helper= \
    -c credential.helper='!f() { if [ "$1" = "get" ]; then printf "username=x-access-token\npassword=%s\n" "$GITHUB_TOKEN"; fi; }; f' \
    push
else
  git push
fi

echo "==> Done!"
