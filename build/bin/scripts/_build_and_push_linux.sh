#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 2 ]]; then
  echo "Usage: $0 <platform> <output-subdir> [commit-message]" >&2
  exit 1
fi

PLATFORM="$1"
OUT_SUBDIR="$2"
COMMIT_MSG="${3:-chore: rebuild Linux ($PLATFORM) desktop binary}"

export PATH="/usr/local/go/bin:$HOME/go/bin:$HOME/.local/bin:/home/linuxbrew/.linuxbrew/bin:/usr/local/bin:$PATH"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
DESKTOP_DIR="$REPO_ROOT/desktop"
DESKTOP_BIN_DIR="$DESKTOP_DIR/build/bin"
CLIENT_DIR="$REPO_ROOT/client"
BIN_DIR="$REPO_ROOT/build/bin"
ARCHIVE_REL="build/bin/$OUT_SUBDIR/RemoteAgentClient.zip"

for cmd in wails npm zip unzip git; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "Error: '$cmd' is required but not found in PATH." >&2
    exit 1
  fi
done

cd "$REPO_ROOT"
mkdir -p "$BIN_DIR/$OUT_SUBDIR"

if ! (cd "$CLIENT_DIR" && node -e "require('rollup')" >/dev/null 2>&1); then
  echo "==> Installing Linux frontend dependencies..."
  (cd "$CLIENT_DIR" && npm ci)
fi

echo "==> Building Vue client frontend..."
(cd "$CLIENT_DIR" && npm run build)
rm -rf "$DESKTOP_DIR/frontend/dist"
mkdir -p "$DESKTOP_DIR/frontend/dist"
cp -R "$CLIENT_DIR/dist/"* "$DESKTOP_DIR/frontend/dist/"

WAILS_TAGS=()
if command -v pkg-config >/dev/null 2>&1 && ! pkg-config --exists webkit2gtk-4.0 && pkg-config --exists webkit2gtk-4.1; then
  WAILS_TAGS=(-tags webkit2_41)
fi

echo "==> Building Linux desktop client ($PLATFORM)..."
(cd "$DESKTOP_DIR" && go mod tidy && wails build -s -platform "$PLATFORM" "${WAILS_TAGS[@]}")

rm -f "$REPO_ROOT/$ARCHIVE_REL"
(cd "$DESKTOP_BIN_DIR" && zip -q "$REPO_ROOT/$ARCHIVE_REL" RemoteAgentClient)
unzip -tq "$REPO_ROOT/$ARCHIVE_REL"

if [[ "${NO_PUSH:-0}" == "1" ]]; then
  echo "==> NO_PUSH=1 set; skipping git commit and push."
  exit 0
fi

echo "==> Staging, committing, and pushing $ARCHIVE_REL..."
git add "$ARCHIVE_REL"

if git diff --cached --quiet; then
  echo "No changes to $ARCHIVE_REL; skipping commit and push."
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
