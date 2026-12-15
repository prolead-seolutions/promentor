#!/usr/bin/env bash
set -euo pipefail

# Staging bootstrap helper:
# 1. Seeds demo mentors, mentees, and catalog data (via backend/cmd/seed).
# 2. Creates or verifies an admin superuser (via backend/cmd/createsuperuser).
# 3. Optionally approves a pending mentor application via the Admin API.
#
# Usage:
#   ./scripts/bootstrap-staging.sh
#   ADMIN_EMAIL=admin@example.com ADMIN_PASSWORD=... ./scripts/bootstrap-staging.sh

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR/backend"

echo "1) Seeding staging mentors and catalog..."
go run ./cmd/seed/main.go

if [[ -n "${ADMIN_EMAIL:-}" && -n "${ADMIN_PASSWORD:-}" ]]; then
  echo "2) Creating/updating staging superuser ($ADMIN_EMAIL)..."
  go run ./cmd/createsuperuser/main.go -email "$ADMIN_EMAIL" -password "$ADMIN_PASSWORD"
else
  echo "2) Skipping createsuperuser (set ADMIN_EMAIL and ADMIN_PASSWORD to create an admin)."
fi

echo "Done. To approve a mentor application via API:"
echo "  1. Sign in to admin-staging.getpromentor.com (or POST /api/v1/auth/login as admin)."
echo "  2. GET  /api/v1/admin/applications"
echo "  3. POST /api/v1/admin/applications/<application_id>/approve"
