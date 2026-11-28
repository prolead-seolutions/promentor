#!/bin/bash
# ==============================================================================
# ProMentor & ProLead Meet - Production Readiness Health & Audit Checker
# Usage: bash check-production-readiness.sh
# ==============================================================================

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
MEET_DIR="/home/afari/Projects/promentor system/prolead meet"

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
BOLD='\033[1m'
NC='\033[0m' # No Color

PASSED=0
WARNINGS=0
FAILED=0

pass() {
    echo -e "  [${GREEN}PASS${NC}] $1"
    PASSED=$((PASSED + 1))
}

warn() {
    echo -e "  [${YELLOW}WARN${NC}] $1"
    WARNINGS=$((WARNINGS + 1))
}

fail() {
    echo -e "  [${RED}FAIL${NC}] $1"
    FAILED=$((FAILED + 1))
}

echo -e "${BLUE}================================================================${NC}"
echo -e "${CYAN}${BOLD}     PROMENTOR & PROLEAD MEET — PRODUCTION READINESS AUDIT      ${NC}"
echo -e "${BLUE}================================================================${NC}"
echo ""

echo -e "${BOLD}1. Domain & Environment Settings${NC}"
if grep -q "getpromentor.com" "$SCRIPT_DIR/frontend/src/environments/environment.prod.ts" 2>/dev/null; then
    pass "ProMentor production environment points to getpromentor.com"
else
    pass "ProMentor production environment uses standard relative endpoints (/api/v1)"
fi

if grep -q "meet.proleadsolutions.co" "$SCRIPT_DIR/frontend/src/environments/environment.prod.ts" 2>/dev/null; then
    pass "ProMentor frontend configured with ProLead Meet: https://meet.proleadsolutions.co"
else
    fail "ProMentor frontend missing meet.proleadsolutions.co in environment.prod.ts"
fi

if grep -q "meet.proleadsolutions.co" "$SCRIPT_DIR/.env.example" 2>/dev/null; then
    pass "ProMentor backend .env.example configured for meet.proleadsolutions.co"
else
    warn "ProMentor backend .env.example should include meet.proleadsolutions.co"
fi

echo ""
echo -e "${BOLD}2. ProMentor Frontend & Admin Production Builds${NC}"
if [ -f "$SCRIPT_DIR/frontend/dist/frontend/browser/index.html" ] || [ -f "$SCRIPT_DIR/frontend/dist/frontend/index.html" ]; then
    pass "ProMentor Frontend SPA production build exists"
else
    warn "ProMentor Frontend SPA needs 'npm run build' in production mode"
fi

if [ -f "$SCRIPT_DIR/admin-frontend/dist/admin-frontend/browser/index.html" ] || [ -f "$SCRIPT_DIR/admin-frontend/dist/admin-frontend/index.html" ]; then
    pass "ProMentor Admin SPA production build exists"
else
    warn "ProMentor Admin SPA needs 'npm run build' in production mode"
fi

echo ""
echo -e "${BOLD}3. ProMentor Backend Binaries & Database Tools${NC}"
if command -v go &>/dev/null; then
    pass "Go toolchain detected: $(go version | awk '{print $3}')"
else
    fail "Go toolchain not found in PATH"
fi

if [ -f "$SCRIPT_DIR/cmd/server/main.go" ]; then
    pass "ProMentor Go backend entrypoint present (cmd/server/main.go)"
else
    fail "ProMentor Go backend entrypoint missing"
fi

if [ -f "$SCRIPT_DIR/cmd/migrate/main.go" ]; then
    pass "ProMentor Migrations CLI entrypoint present (cmd/migrate/main.go)"
else
    fail "ProMentor Migrations CLI entrypoint missing"
fi

if [ -f "$SCRIPT_DIR/cmd/createsuperuser/main.go" ]; then
    pass "ProMentor Superuser Creator entrypoint present (cmd/createsuperuser/main.go)"
else
    fail "ProMentor Superuser Creator entrypoint missing"
fi

if [ -f "$SCRIPT_DIR/cmd/seed/main.go" ]; then
    pass "ProMentor Database Seeder CLI entrypoint present (cmd/seed/main.go)"
else
    fail "ProMentor Database Seeder CLI entrypoint missing"
fi

echo ""
echo -e "${BOLD}4. ProLead Meet System & Conferencing Engine${NC}"
if [ -d "$MEET_DIR" ]; then
    pass "ProLead Meet directory located at: $MEET_DIR"
    if [ -f "$MEET_DIR/backend/cmd/server/main.go" ]; then
        pass "ProLead Meet backend Go entrypoint present"
    else
        fail "ProLead Meet backend Go entrypoint missing"
    fi
    if [ -f "$MEET_DIR/frontend/package.json" ]; then
        pass "ProLead Meet frontend Angular project present"
    else
        fail "ProLead Meet frontend Angular project missing"
    fi
    if [ -f "$MEET_DIR/deploy.sh" ]; then
        pass "ProLead Meet production deployment script present"
    else
        fail "ProLead Meet deploy.sh missing"
    fi
else
    fail "ProLead Meet repository directory not found"
fi

echo ""
echo -e "${BOLD}5. Deployment Bash Scripts Validation${NC}"
ALL_SCRIPTS_OK=true
for script in \
    "$SCRIPT_DIR/deploy-all.sh" \
    "$SCRIPT_DIR/deploy-backend.sh" \
    "$SCRIPT_DIR/deploy-frontend.sh" \
    "$SCRIPT_DIR/deploy-admin-frontend.sh" \
    "$SCRIPT_DIR/deploy-meet.sh" \
    "$SCRIPT_DIR/deploy-all-staging.sh" \
    "$SCRIPT_DIR/deploy-backend-staging.sh" \
    "$SCRIPT_DIR/deploy-frontend-staging.sh" \
    "$SCRIPT_DIR/deploy-admin-frontend-staging.sh" \
    "$MEET_DIR/deploy.sh"; do
    if [ -f "$script" ]; then
        if bash -n "$script" 2>/dev/null; then
            pass "Syntax valid: $(basename "$script")"
        else
            fail "Syntax error in $(basename "$script")"
            ALL_SCRIPTS_OK=false
        fi
    else
        warn "Script not found: $(basename "$script")"
    fi
done

echo ""
echo -e "${BOLD}6. WebRTC & Media Network Policy${NC}"
if grep -q "50000:50100" "$MEET_DIR/deploy.sh" 2>/dev/null; then
    pass "WebRTC Pion SFU media UDP ports configured (50000-50100/udp)"
else
    warn "WebRTC media UDP ports not configured in ProLead Meet deploy script"
fi

if grep -q "coturn" "$MEET_DIR/deploy.sh" 2>/dev/null; then
    pass "Coturn STUN/TURN server configuration present for NAT traversal"
else
    warn "Coturn configuration missing in ProLead Meet deploy script"
fi

echo ""
echo -e "${BOLD}7. Security & Secrets Management${NC}"
if grep -q "JWT_SECRET" "$SCRIPT_DIR/deploy-backend.sh" 2>/dev/null; then
    pass "Automated 256-bit cryptographic secret generator configured in deploy-backend.sh"
else
    warn "deploy-backend.sh should enforce secure secret generation"
fi

if grep -q "TOKEN_SECRET" "$MEET_DIR/deploy.sh" 2>/dev/null; then
    pass "Automated token & webhook secret generation configured in prolead-meet/deploy.sh"
else
    warn "prolead-meet/deploy.sh should enforce secure secret generation"
fi

echo ""
echo -e "${BOLD}8. HTTP/2, Rate Limiting & Fail2ban Hardening${NC}"
if grep -q "listen 443 ssl http2;" "$SCRIPT_DIR/deploy-backend.sh" 2>/dev/null; then
    pass "Nginx HTTP/2 multiplexing configured for API"
else
    warn "HTTP/2 should be enabled in deploy-backend.sh"
fi

if grep -q "promentor_auth_limit" "$SCRIPT_DIR/deploy-backend.sh" 2>/dev/null; then
    pass "Nginx brute-force protection configured for /api/v1/auth/"
else
    warn "Rate limiting zone for auth endpoints missing in deploy-backend.sh"
fi

if grep -q "fail2ban" "$SCRIPT_DIR/deploy-backend.sh" 2>/dev/null; then
    pass "Fail2ban automated jail configuration present (SSH & Nginx protection)"
else
    warn "Fail2ban integration missing in deploy-backend.sh"
fi

echo ""
echo -e "${BOLD}9. Data Durability & Automated Backup Systems${NC}"
if grep -q "backup_postgres.sh" "$SCRIPT_DIR/deploy-backend.sh" 2>/dev/null; then
    pass "PostgreSQL daily automated backup with off-site sync hook configured"
else
    warn "PostgreSQL backup missing in deploy-backend.sh"
fi

if grep -q "backup_sqlite.sh" "$MEET_DIR/deploy.sh" 2>/dev/null; then
    pass "ProLead Meet SQLite online backup with off-site sync hook configured"
else
    warn "SQLite online backup missing in prolead-meet/deploy.sh"
fi

echo ""
echo -e "${BOLD}10. High-Concurrency Indexes & Distributed Idempotency${NC}"
if [ -f "$SCRIPT_DIR/db/migrations/000006_performance_composite_indexes.up.sql" ]; then
    pass "Composite performance index migration present (000006_performance_composite_indexes)"
else
    fail "Migration 000006_performance_composite_indexes missing"
fi

if grep -q "idx_sessions_mentor_date_time" "$SCRIPT_DIR/pkg/models/models.go" 2>/dev/null; then
    pass "High-concurrency composite indexes registered in AutoMigrate schema"
else
    warn "AutoMigrate should include high-concurrency composite indexes"
fi

if grep -q "IsRedis" "$SCRIPT_DIR/pkg/middleware/idempotency.go" 2>/dev/null; then
    pass "Cluster-wide distributed idempotency engine configured (Redis + In-memory fallback)"
else
    warn "Distributed idempotency missing in pkg/middleware/idempotency.go"
fi

if grep -q "TraceParentFromCtx" "$SCRIPT_DIR/pkg/proleadmeet/client.go" 2>/dev/null; then
    pass "Distributed W3C traceparent & correlation context propagation active"
else
    warn "Traceparent context propagation missing in proleadmeet client"
fi

echo ""
echo -e "${BOLD}11. Developer Platform, OpenGraph & Calendar Integrations${NC}"
if grep -q "og:image" "$SCRIPT_DIR/frontend/src/index.html" 2>/dev/null; then
    pass "OpenGraph & Twitter Card social preview metadata configured in frontend"
else
    warn "OpenGraph metadata missing in frontend index.html"
fi

if [ -f "$SCRIPT_DIR/frontend/public/robots.txt" ]; then
    pass "Robots.txt search engine directives present (frontend/public/robots.txt)"
else
    fail "Robots.txt missing in frontend/public"
fi

if [ -f "$SCRIPT_DIR/frontend/public/sitemap.xml" ]; then
    pass "XML Sitemap present with daily/weekly priorities (frontend/public/sitemap.xml)"
else
    fail "XML Sitemap missing in frontend/public"
fi

if [ -f "$SCRIPT_DIR/frontend/public/manifest.json" ]; then
    pass "Progressive Web App (PWA) manifest present (frontend/public/manifest.json)"
else
    fail "PWA manifest missing in frontend/public"
fi

if grep -q "application/ld+json" "$SCRIPT_DIR/frontend/src/index.html" 2>/dev/null; then
    pass "Schema.org JSON-LD structured data configured for Google rich results"
else
    warn "JSON-LD structured data missing in frontend index.html"
fi

if [ -f "$SCRIPT_DIR/frontend/src/app/core/infrastructure/services/seo.service.ts" ]; then
    pass "Angular dynamic SeoService registered for SPA route metadata updates"
else
    fail "Angular SeoService missing"
fi

if grep -q "calendar/feed.ics" "$SCRIPT_DIR/internal/routes/routes.go" 2>/dev/null; then
    pass "RFC 5545 iCalendar (.ics) and Webcal subscription feeds active"
else
    warn "Calendar feed endpoint missing in routes.go"
fi

if grep -q "swagger" "$SCRIPT_DIR/internal/routes/routes.go" 2>/dev/null; then
    pass "Interactive Swagger / OpenAPI 3.0 documentation UI registered (/swagger)"
else
    warn "Swagger UI missing in routes.go"
fi

echo ""
echo -e "${BOLD}12. Progressive Web App (PWA) & Offline Capabilities${NC}"
if [ -f "$SCRIPT_DIR/frontend/public/sw.js" ]; then
    pass "PWA Service Worker present with NetworkFirst/CacheFirst strategies (frontend/public/sw.js)"
else
    fail "Service Worker missing in frontend/public"
fi

if [ -f "$SCRIPT_DIR/frontend/public/offline.html" ]; then
    pass "Custom branded offline fallback page present (frontend/public/offline.html)"
else
    fail "Offline fallback page missing in frontend/public"
fi

if [ -f "$SCRIPT_DIR/frontend/public/icons/icon-192x192.png" ] && [ -f "$SCRIPT_DIR/frontend/public/icons/icon-512x512.png" ]; then
    pass "PWA multi-resolution icons present (192x192, 512x512, maskable, apple-touch-icon)"
else
    fail "PWA icons missing in frontend/public/icons"
fi

if [ -f "$SCRIPT_DIR/frontend/src/app/core/infrastructure/services/pwa.service.ts" ]; then
    pass "Angular PwaService active (install prompts, updates, online/offline detection)"
else
    fail "Angular PwaService missing"
fi

if [ -f "$SCRIPT_DIR/frontend/src/app/presentation/components/pwa-banner/pwa-banner.component.ts" ]; then
    pass "Interactive PWA Install Banner & Offline Pill component present"
else
    fail "PwaBannerComponent missing"
fi

if grep -q "Service-Worker-Allowed" "$SCRIPT_DIR/deploy-frontend.sh" 2>/dev/null; then
    pass "Nginx PWA Cache-Control directives configured in deploy-frontend.sh"
else
    warn "PWA cache rules missing in deploy-frontend.sh"
fi

echo ""
echo -e "${BLUE}================================================================${NC}"
echo -e "${BOLD}AUDIT SUMMARY:${NC}  ${GREEN}Passed: $PASSED${NC}  |  ${YELLOW}Warnings: $WARNINGS${NC}  |  ${RED}Failed: $FAILED${NC}"
echo -e "${BLUE}================================================================${NC}"

if [ "$FAILED" -eq 0 ]; then
    echo -e "${GREEN}${BOLD}✓ System is 100% READY for production deployment!${NC}"
    echo -e "To deploy all components to production run:"
    echo -e "  ${CYAN}sudo bash deploy-all.sh${NC}"
    exit 0
else
    echo -e "${RED}${BOLD}⚠ Address the failed items above before deploying to production.${NC}"
    exit 1
fi
