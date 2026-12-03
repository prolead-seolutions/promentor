#!/bin/bash
# ==============================================================================
# ProMentor Ecosystem - ProLead Meet Production Deployment Script
# Domain: meet.proleadsolutions.co
# Usage: sudo bash deploy-meet.sh
# ==============================================================================

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Locate ProLead Meet source directory
MEET_SRC=""
for candidate in \
    "$SCRIPT_DIR/../promentor system/prolead meet" \
    "/home/afari/Projects/promentor system/prolead meet" \
    "$SCRIPT_DIR/prolead-meet" \
    "$SCRIPT_DIR/meet"; do
    if [ -f "$candidate/backend/cmd/server/main.go" ]; then
        MEET_SRC="$(cd "$candidate" && pwd)"
        break
    fi
done

if [ -z "$MEET_SRC" ]; then
    echo -e "\033[0;31mError: ProLead Meet directory not found.\033[0m"
    echo "Expected location: /home/afari/Projects/promentor system/prolead meet"
    exit 1
fi

echo -e "\033[0;34m================================================================\033[0m"
echo -e "\033[0;36m       Deploying ProLead Meet (meet.proleadsolutions.co)        \033[0m"
echo -e "\033[0;34m================================================================\033[0m"
echo -e "Source found at: \033[0;32m$MEET_SRC\033[0m"
echo ""

cd "$MEET_SRC"
bash "$MEET_SRC/deploy.sh"
