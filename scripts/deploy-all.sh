#!/bin/bash
# ==============================================================================
# ProMentor - Master Production Deployment Orchestrator
# Executes full-stack production deployment in a single run:
#   1. Backend Go Cluster (Multi-Instance Systemd & Nginx Load Balancer)
#   2. Public Website & Member/Mentor Portal (Angular Build & Nginx Hosting)
#   3. Admin Operations Portal SPA (Angular Build & Nginx Hosting)
#
# Domain: getpromentor.com (api.getpromentor.com / admin.getpromentor.com)
# Usage: sudo bash deploy-all.sh
# ==============================================================================

set -e

# Trap errors so failures in sub-scripts are clearly reported
trap 'echo -e "\033[0;31m\n[ERROR] deploy-all.sh aborted at line $LINENO (exit code $?). Check output above for details.\033[0m" >&2' ERR

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
BOLD='\033[1m'
NC='\033[0m' # No Color

# Check if running as root
if [ "$EUID" -ne 0 ]; then 
    echo -e "${RED}Please run as root (use: sudo bash deploy-all.sh)${NC}"
    exit 1
fi

echo -e "${BLUE}================================================================${NC}"
echo -e "${CYAN}${BOLD}         PROMENTOR - FULL-STACK PRODUCTION DEPLOYMENT          ${NC}"
echo -e "${BLUE}================================================================${NC}"
echo ""
echo -e "${YELLOW}This master orchestrator will deploy all core production components for getpromentor.com:${NC}"
echo -e "   1. ${BOLD}Backend Go Cluster${NC}      (Multi-Instance API on https://api.getpromentor.com)"
echo -e "   2. ${BOLD}Public Website & App${NC}    (Landing & Portal on https://getpromentor.com)"
echo -e "   3. ${BOLD}Admin Operations Portal${NC} (Command Center on https://admin.getpromentor.com)"
echo -e "   4. ${BOLD}ProLead Meet Conferencing${NC} (WebRTC Video Room on https://meet.proleadsolutions.co)"
echo ""
read -p "Do you want to proceed with full-stack production deployment? (y/n) [default: y]: " CONFIRM_DEPLOY
CONFIRM_DEPLOY=${CONFIRM_DEPLOY:-y}

if [ "$CONFIRM_DEPLOY" != "y" ] && [ "$CONFIRM_DEPLOY" != "Y" ]; then
    echo -e "${YELLOW}Deployment cancelled by user.${NC}"
    exit 0
fi

read -p "Do you also want to deploy ProLead Meet (https://meet.proleadsolutions.co)? (y/n) [default: y]: " DEPLOY_MEET
DEPLOY_MEET=${DEPLOY_MEET:-y}

START_TIME=$(date +%s)

echo ""
echo -e "${BLUE}================================================================${NC}"
echo -e "${CYAN}${BOLD}>>> STEP 1: Deploying Production Backend Cluster...${NC}"
echo -e "${BLUE}================================================================${NC}"
bash "$SCRIPT_DIR/deploy-backend.sh"

echo ""
echo -e "${BLUE}================================================================${NC}"
echo -e "${CYAN}${BOLD}>>> STEP 2: Deploying Production Public Website & Portal...${NC}"
echo -e "${BLUE}================================================================${NC}"
bash "$SCRIPT_DIR/deploy-frontend.sh"

echo ""
echo -e "${BLUE}================================================================${NC}"
echo -e "${CYAN}${BOLD}>>> STEP 3: Deploying Production Admin Portal...${NC}"
echo -e "${BLUE}================================================================${NC}"
bash "$SCRIPT_DIR/deploy-admin-frontend.sh"

if [ "$DEPLOY_MEET" = "y" ] || [ "$DEPLOY_MEET" = "Y" ]; then
    echo ""
    echo -e "${BLUE}================================================================${NC}"
    echo -e "${CYAN}${BOLD}>>> STEP 4: Deploying ProLead Meet (meet.proleadsolutions.co)...${NC}"
    echo -e "${BLUE}================================================================${NC}"
    bash "$SCRIPT_DIR/deploy-meet.sh"
fi

END_TIME=$(date +%s)
DURATION=$((END_TIME - START_TIME))

# Final Nginx test & reload
echo -e "${YELLOW}Performing final Nginx validation...${NC}"
nginx -t && systemctl reload nginx

echo ""
echo -e "${GREEN}================================================================${NC}"
echo -e "${GREEN}${BOLD}   ✨ FULL-STACK PRODUCTION DEPLOYMENT COMPLETED SUCCESSFULLY!  ${NC}"
echo -e "${GREEN}================================================================${NC}"
echo -e "${CYAN}Total Deployment Time:${NC} ${DURATION}s"
echo ""
echo -e "${BOLD}Production Service Summary:${NC}"
echo -e "  🌐 ${CYAN}Public Website & Portal:${NC} https://getpromentor.com"
echo -e "  🛡️ ${CYAN}Admin Operations:${NC}       https://admin.getpromentor.com"
echo -e "  ⚡ ${CYAN}API Gateway:${NC}            https://api.getpromentor.com"
echo -e "  📹 ${CYAN}ProLead Meet:${NC}           https://meet.proleadsolutions.co"
echo ""
echo -e "${BOLD}Management Commands:${NC}"
echo -e "  • Cluster Status:     ${CYAN}sudo systemctl status promentor-backend.target${NC}"
echo -e "  • ProLead Meet Status:${CYAN}sudo systemctl status prolead-meet${NC}"
echo -e "  • Cluster Restart:    ${CYAN}sudo systemctl restart promentor-backend.target${NC}"
echo -e "  • Real-time Logs:     ${CYAN}sudo journalctl -u 'promentor-backend@*' -f${NC}"
echo -e "  • Meet Real-time Logs:${CYAN}sudo journalctl -u prolead-meet -f${NC}"
echo -e "  • Nginx Status:       ${CYAN}sudo systemctl status nginx${NC}"
echo -e "${GREEN}================================================================${NC}"
echo ""
