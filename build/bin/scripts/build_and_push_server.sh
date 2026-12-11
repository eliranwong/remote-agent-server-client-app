#!/usr/bin/env bash
set -euo pipefail

export PATH="/opt/homebrew/bin:/usr/local/go/bin:/usr/local/bin:$HOME/go/bin:$PATH"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
SERVER_DIR="$REPO_ROOT/server"
CLIENT_DIR="$REPO_ROOT/client"
OUT_DIR="$REPO_ROOT/build/bin/server"

COMMIT_MSG="${1:-chore: rebuild remote-agent-server binaries}"

for cmd in go npm zip unzip git; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "Error: '$cmd' is required but not found in PATH." >&2
    exit 1
  fi
done

cd "$REPO_ROOT"

echo "==> Building Vue Web/PWA client to embed into agent-server..."
(
  cd "$CLIENT_DIR"
  if [[ ! -d node_modules ]]; then
    npm ci
  fi
  npm run build
)
rm -rf "$SERVER_DIR/internal/webui/dist/"*
cp -R "$CLIENT_DIR/dist/"* "$SERVER_DIR/internal/webui/dist/"

TARGETS=(
  "darwin:arm64:macOS-arm64:agent-server"
  "darwin:amd64:macOS-amd64:agent-server"
  "windows:amd64:Windows:agent-server.exe"
  "windows:arm64:Windows-arm:agent-server.exe"
  "linux:amd64:Linux:agent-server"
  "linux:arm64:Linux-arm:agent-server"
)

ARCHIVES=()
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

for entry in "${TARGETS[@]}"; do
  IFS=":" read -r GOOS GOARCH SUBDIR BIN_NAME <<< "$entry"
  mkdir -p "$OUT_DIR/$SUBDIR"
  echo "==> Cross-compiling agent-server ($GOOS/$GOARCH)..."
  (
    cd "$SERVER_DIR"
    CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
      go build -tags embed_webui -trimpath -ldflags="-s -w" \
      -o "$TMP_DIR/$BIN_NAME" ./cmd/agent-server
  )
  ARCHIVE_PATH="$OUT_DIR/$SUBDIR/${BIN_NAME}.zip"
  rm -f "$ARCHIVE_PATH"
  (cd "$TMP_DIR" && zip -q "$ARCHIVE_PATH" "$BIN_NAME")
  rm -f "$TMP_DIR/$BIN_NAME"
  unzip -tq "$ARCHIVE_PATH"
  ARCHIVES+=("build/bin/server/$SUBDIR/${BIN_NAME}.zip")
done

if [[ "${NO_PUSH:-0}" == "1" ]]; then
  echo "==> NO_PUSH=1 set; skipping git commit and push."
  exit 0
fi

echo "==> Staging, committing, and pushing server archives..."
git add "${ARCHIVES[@]}"

if git diff --cached --quiet; then
  echo "No changes to the server binary archives; skipping commit and push."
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
