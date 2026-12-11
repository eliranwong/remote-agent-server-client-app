#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec "$SCRIPT_DIR/_build_and_push_linux.sh" "linux/arm64" "Linux-arm" "${1:-chore: rebuild Linux (arm64) desktop binary}"
