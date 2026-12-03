#!/usr/bin/env bash
# ─────────────────────────────────────────────────────────────────────────────
# ProMentor — Pre-Flight & Production Deployment Verification Script
# Validates Go runtime, packages, migrations, backend compilation, and frontend builds.
# ─────────────────────────────────────────────────────────────────────────────

set -euo pipefail

# Text formatting
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

pass() { echo -e "  [${GREEN}PASSED${NC}] $1"; }
fail() { echo -e "  [${RED}FAILED${NC}] $1"; exit 1; }
info() { echo -e "${BLUE}==>${NC} $1"; }

echo ""
echo -e "${YELLOW}╔════════════════════════════════════════════════════════════╗${NC}"
echo -e "${YELLOW}║         ProMentor Pre-Flight Deployment Verifier           ║${NC}"
echo -e "${YELLOW}╚════════════════════════════════════════════════════════════╝${NC}"
echo ""

# 1. Toolchain & Prerequisites
info "Checking runtime toolchain prerequisites..."
command -v go >/dev/null 2>&1 || fail "Go compiler not found in PATH"
command -v node >/dev/null 2>&1 || fail "Node.js runtime not found in PATH"
command -v npm >/dev/null 2>&1 || fail "npm package manager not found in PATH"
pass "Toolchain prerequisites verified (Go: $(go version | awk '{print $3}'), Node: $(node --version))"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# 2. Database Migrations Sanity Check
info "Auditing database migrations..."
MIGRATIONS_DIR="$REPO_ROOT/backend/db/migrations"
if [ -d "$MIGRATIONS_DIR" ]; then
  MIGRATION_COUNT=$(ls -1 "$MIGRATIONS_DIR"/*.sql 2>/dev/null | wc -l)
  if [ "$MIGRATION_COUNT" -gt 0 ]; then
    pass "Discovered $MIGRATION_COUNT migration scripts in $MIGRATIONS_DIR"
  else
    fail "No migration SQL files found in $MIGRATIONS_DIR"
  fi
else
  fail "Directory $MIGRATIONS_DIR not found"
fi

# 3. Backend Static Analysis (go vet)
info "Running Go static analysis (go vet)..."
(cd "$REPO_ROOT/backend" && go vet ./...) || fail "Go vet detected issues"
pass "Go static analysis passed cleanly"

# 4. Backend Unit & Package Tests
info "Executing core Go test suites..."
(cd "$REPO_ROOT/backend" && go test -count=1 ./pkg/... ./internal/session/delivery/http/...) || fail "Go test suites failed"
pass "Go unit and package tests passed"

# 5. Backend Production Binary Compilation
info "Verifying backend server production compilation..."
(cd "$REPO_ROOT/backend" && CGO_ENABLED=0 go build -ldflags="-w -s" -trimpath -o /dev/null ./cmd/server) || fail "Backend production build failed"
pass "Backend server binary compiled successfully"

# 6. Frontend Angular Production Build
info "Compiling Angular client application..."
(
  cd "$REPO_ROOT/apps/web"
  npm run build || fail "Frontend production build failed"
)
pass "Angular client application compiled successfully"

echo ""
echo -e "${GREEN}════════════════════════════════════════════════════════════${NC}"
echo -e "${GREEN} ✓ All pre-flight deployment verification checks passed!   ${NC}"
echo -e "${GREEN}════════════════════════════════════════════════════════════${NC}"
echo ""
