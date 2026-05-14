#!/bin/bash
set -e
echo "========================================"
echo "Z9 Build Script"
echo "========================================"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(dirname "$SCRIPT_DIR")"

echo "[1/3] Building frontend..."
cd "$ROOT/frontend"
npm install --silent 2>/dev/null
npm run build

echo "[2/3] Copying frontend dist..."
cd "$ROOT"
rm -rf internal/app/dist
cp -r frontend/dist internal/app/dist

echo "[3/3] Building Go binary..."
go build -o z9 ./cmd/alaric

echo ""
echo "Build complete: ./z9"
echo "Run: ./z9 --web  (Web mode) or ./z9 --tui  (Terminal mode)"
