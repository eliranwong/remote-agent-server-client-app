#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec "$SCRIPT_DIR/_build_and_push_linux.sh" "linux/amd64" "Linux" "${1:-chore: rebuild Linux (amd64) desktop binary}"
