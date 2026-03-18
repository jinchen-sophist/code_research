#!/usr/bin/env bash
# build.sh — Compile git-diff-ast from source for the current platform.
#
# Run this if the bundled binary in assets/git-diff-ast doesn't work on
# your OS/arch (e.g. you're on macOS or Windows/WSL and the binary was
# compiled on Linux).
#
# Prerequisites: Go 1.21+ installed (https://go.dev/dl/)
#
# Usage:
#   bash scripts/build.sh                  # output to assets/git-diff-ast
#   bash scripts/build.sh --out ./mybin    # custom output path

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILL_DIR="$(dirname "$SCRIPT_DIR")"
SRC_DIR="$SKILL_DIR/assets/src"
OUT="$SKILL_DIR/assets/git-diff-ast"

while [[ $# -gt 0 ]]; do
  case $1 in
    --out) OUT="$2"; shift 2 ;;
    *) echo "Unknown arg: $1" >&2; exit 1 ;;
  esac
done

if ! command -v go &>/dev/null; then
  echo "Error: Go not found. Install from https://go.dev/dl/" >&2
  exit 1
fi

GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
echo "Using Go $GO_VERSION"
echo "Building from $SRC_DIR"
echo "Output: $OUT"

cd "$SRC_DIR"
go build -o "$OUT" ./cmd/git-diff-ast

chmod +x "$OUT"
echo "Done. Binary size: $(du -sh "$OUT" | cut -f1)"
echo "Test: $OUT --version"
"$OUT" --version
