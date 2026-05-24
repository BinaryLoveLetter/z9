#!/bin/bash
set -e
echo "========================================"
echo "Alaric Build Script"
echo "========================================"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(dirname "$SCRIPT_DIR")"

echo "[1/3] Building frontend..."
cd "$ROOT/frontend"
npm ci --silent 2>/dev/null
npm run build:embed

echo "[2/3] Frontend dist synced for Go embed"
cd "$ROOT"

echo "[3/3] Building Go binary..."
go build -o alaric ./cmd/alaric

echo ""
echo "Build complete: ./alaric"
echo "Run: ./alaric --web  (Web mode) or ./alaric --tui  (Terminal mode)"
