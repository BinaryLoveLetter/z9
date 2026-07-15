#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$REPO_ROOT"

step() {
  echo ""
  echo "==> $1"
}

step "Go architecture boundary"
go test -count=1 ./internal/architecture

step "Go core packages"
go test -count=1 ./internal/app ./internal/harness ./internal/runner ./internal/db ./internal/provider

step "Frontend lint"
(cd frontend && npm run lint)

step "Run Details data smoke"
(cd frontend && npm run smoke:run-details-data)

step "Workspace lazy tree smoke"
(cd frontend && npm run smoke:workspace-lazy-tree)

step "Collaboration layout smoke"
(cd frontend && npm run smoke:collaboration-layout)

step "Frontend acceptance smoke"
(cd frontend && npm run smoke:acceptance)

step "Release optional smoke"
(cd frontend && npm run smoke:release-optional)

step "Interaction performance smoke"
(
  cd frontend
  ALARIC_SMOKE_LONG_TASK_MS="${ALARIC_SMOKE_LONG_TASK_MS:-400}"
  export ALARIC_SMOKE_LONG_TASK_MS
  npm run smoke:interaction-performance
)

echo ""
echo "regression-preflight:ok"
