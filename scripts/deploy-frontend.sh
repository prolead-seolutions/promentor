#!/bin/bash
# ==============================================================================
# ProMentor - Production Public Website & Mentee Portal Deployment Script
# Direct Angular SPA Build & Nginx Static Hosting (No Docker required)
# Domain: getpromentor.com (and www.getpromentor.com)
# Usage: sudo bash deploy-frontend.sh
# ==============================================================================

set -e

# Configuration
APP_NAME="promentor-frontend"
BUILD_DIR="/opt/promentor/frontend-build"
WEB_DIR="/var/www/promentor-frontend"
USER="afari"
GROUP="www-data"
DEFAULT_DOMAIN="getpromentor.com"
API_BASE_URL="https://api.getpromentor.com/api/v1"

# Cloudflare Cache Purge (optional)
CF_ZONE_ID=""
CF_API_TOKEN=""

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Check if running as root
if [ "$EUID" -ne 0 ]; then 
    echo -e "${RED}Please run as root (use sudo bash deploy-frontend.sh)${NC}"
    exit 1
fi

echo -e "${BLUE}=====================================================${NC}"
echo -e "${CYAN}    ProMentor - Production Frontend Deployment       ${NC}"
echo -e "${BLUE}=====================================================${NC}"
echo ""

echo -e "${YELLOW}Phase 1: System Dependencies & Node.js Environment${NC}"

# Detect running user
if ! id "$USER" &>/dev/null; then
    if [ -n "$SUDO_USER" ]; then
        USER="$SUDO_USER"
    else
        USER="promentor"
        echo -e "${YELLOW}Creating service user $USER...${NC}"
        useradd -m -s /bin/bash "$USER" || true
    fi
fi

# Ensure Node.js & npm are installed
if ! command -v node &> /dev/null; then
    echo -e "${YELLOW}Node.js is not installed. Installing Node.js 22 LTS...${NC}"
    curl -fsSL https://deb.nodesource.com/setup_22.x | bash -
    apt-get install -y -qq nodejs
    echo -e "${GREEN}✓ Node.js installed successfully.${NC}"
fi

export PATH=$PATH:/usr/bin:/usr/local/bin:/snap/bin

# Check nvm locations if applicable
SUDO_USER_HOME=$(getent passwd "${SUDO_USER:-$USER}" | cut -d: -f6)
for NVM_DIR in "$SUDO_USER_HOME/.nvm" "/root/.nvm"; do
    if [ -d "$NVM_DIR" ]; then
        NVM_NODE=$(ls "$NVM_DIR/versions/node" 2>/dev/null | sort -V | tail -1)
        [ -n "$NVM_NODE" ] && export PATH="$NVM_DIR/versions/node/$NVM_NODE/bin:$PATH"
        break
    fi
done

if ! command -v npm &> /dev/null; then
    echo -e "${RED}npm not found. Please install Node.js system-wide:${NC}"
    echo "  curl -fsSL https://deb.nodesource.com/setup_22.x | bash -"
    echo "  apt-get install -y nodejs"
    exit 1
fi

echo -e "${GREEN}✓ Node $(node -v) / npm $(npm -v) active${NC}"

# Ensure Nginx & rsync are installed
apt-get update -qq
apt-get install -y -qq nginx rsync

echo -e "${YELLOW}Phase 2: Code Placement & Build Directory${NC}"

mkdir -p "$BUILD_DIR"
mkdir -p "$WEB_DIR"
chmod 755 /var/www "$WEB_DIR"
chown -R $USER:$GROUP "$BUILD_DIR"

echo -e "${YELLOW}Copying frontend source files to $BUILD_DIR...${NC}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

if [ -d "$REPO_ROOT/apps/web" ] && [ -f "$REPO_ROOT/apps/web/package.json" ]; then
    SRC_DIR="$REPO_ROOT/apps/web"
elif [ -d "$SCRIPT_DIR/frontend" ] && [ -f "$SCRIPT_DIR/frontend/package.json" ]; then
    SRC_DIR="$SCRIPT_DIR/frontend"
elif [ -f "$SCRIPT_DIR/package.json" ] && [ -d "$SCRIPT_DIR/src/app" ]; then
    SRC_DIR="$SCRIPT_DIR"
elif [ -d "/home/afari/Projects/promentor/apps/web" ]; then
    SRC_DIR="/home/afari/Projects/promentor/apps/web"
elif [ -d "/home/afari/Projects/promentor/frontend" ]; then
    SRC_DIR="/home/afari/Projects/promentor/frontend"
else
    SRC_DIR=$(find /home /root /opt /var/www -maxdepth 4 \( -name "web" -o -name "frontend" \) -type d 2>/dev/null | while read -r d; do [ -f "$d/package.json" ] && echo "$d" && break; done || true)
    SRC_DIR=${SRC_DIR:-""}
fi

if [ -z "$SRC_DIR" ] || [ ! -f "$SRC_DIR/package.json" ]; then
    echo -e "${RED}Error: ProMentor frontend source directory not found.${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Found source at: $SRC_DIR${NC}"
rsync -a \
    --exclude='node_modules' \
    --exclude='dist' \
    --exclude='.angular' \
    --exclude='.git' \
    "$SRC_DIR/" "$BUILD_DIR/"

chown -R $USER:$GROUP "$BUILD_DIR"
cd "$BUILD_DIR"

echo -e "${YELLOW}Phase 3: Installing Dependencies & Building Angular SPA${NC}"

# Configure production environment API URL
read -p "Enter backend API Gateway URL [default: $API_BASE_URL]: " INPUT_API_URL
API_BASE_URL=${INPUT_API_URL:-$API_BASE_URL}

ENV_PROD="$BUILD_DIR/src/environments/environment.prod.ts"
ENV_DEF="$BUILD_DIR/src/environments/environment.ts"

for ENV_FILE in "$ENV_PROD" "$ENV_DEF"; do
    if [ -f "$ENV_FILE" ]; then
        sed -i "s|apiUrl:.*|apiUrl: '$API_BASE_URL',|g" "$ENV_FILE"
        sed -i "s|apiBaseUrl:.*|apiBaseUrl: '$API_BASE_URL',|g" "$ENV_FILE"
        echo -e "${GREEN}✓ Configured API endpoint in $(basename "$ENV_FILE") -> $API_BASE_URL${NC}"
    fi
done

echo -e "${YELLOW}Running npm clean install (or install)...${NC}"
sudo -u $USER bash -c "cd '$BUILD_DIR' && env PATH=\"\$PATH\" npm ci || env PATH=\"\$PATH\" npm install"

echo -e "${YELLOW}Compiling optimized Angular production build...${NC}"
sudo -u $USER bash -c "cd '$BUILD_DIR' && env PATH=\"\$PATH\" npm run build -- --configuration=production"

# Locate build output
DIST_DIR=""
for candidate in \
    "$BUILD_DIR/dist/frontend/browser" \
    "$BUILD_DIR/dist/frontend" \
    "$BUILD_DIR/dist/browser" \
    "$BUILD_DIR/dist"; do
    if [ -f "$candidate/index.html" ]; then
        DIST_DIR="$candidate"
        break
    fi
done

if [ -z "$DIST_DIR" ]; then
    DIST_DIR=$(find "$BUILD_DIR/dist" -name "index.html" -type f -exec dirname {} \; 2>/dev/null | head -n 1 || true)
fi

if [ -z "$DIST_DIR" ] || [ ! -f "$DIST_DIR/index.html" ]; then
    echo -e "${RED}Error: Angular build output (index.html) not found in $BUILD_DIR/dist${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Build artifacts found at: $DIST_DIR${NC}"

echo -e "${YELLOW}Deploying built assets to $WEB_DIR...${NC}"
rsync -a --delete "$DIST_DIR/" "$WEB_DIR/"
chown -R www-data:www-data "$WEB_DIR"
chmod -R 755 "$WEB_DIR"
echo -e "${GREEN}✓ Static assets deployed to $WEB_DIR${NC}"

echo -e "${YELLOW}Phase 4: Nginx Web Server & SSL Configuration${NC}"

read -p "Do you want to configure Nginx with SSL for the public frontend? (y/n) [default: y]: " SETUP_SSL
SETUP_SSL=${SETUP_SSL:-y}

if [ "$SETUP_SSL" = "y" ]; then
    read -p "Enter primary domain (e.g. $DEFAULT_DOMAIN): " MAIN_DOMAIN
    MAIN_DOMAIN=${MAIN_DOMAIN:-$DEFAULT_DOMAIN}
    
    mkdir -p "/etc/nginx/ssl/$MAIN_DOMAIN"
    
    if [ ! -f "/etc/nginx/ssl/$MAIN_DOMAIN/cert.pem" ]; then
        echo "Please paste your SSL Certificate (Cloudflare Origin Cert or Let's Encrypt fullchain.pem), then press Ctrl+D:"
        cat > "/etc/nginx/ssl/$MAIN_DOMAIN/cert.pem"
    else
        echo -e "${GREEN}✓ SSL Certificate found at /etc/nginx/ssl/$MAIN_DOMAIN/cert.pem${NC}"
    fi
    
    if [ ! -f "/etc/nginx/ssl/$MAIN_DOMAIN/key.pem" ]; then
        echo "Please paste your SSL Private Key (key.pem or privkey.pem), then press Ctrl+D:"
        cat > "/etc/nginx/ssl/$MAIN_DOMAIN/key.pem"
    else
        echo -e "${GREEN}✓ SSL Private Key found at /etc/nginx/ssl/$MAIN_DOMAIN/key.pem${NC}"
    fi
    
    chmod 600 "/etc/nginx/ssl/$MAIN_DOMAIN/key.pem"

    cat << EOF > /etc/nginx/sites-available/$APP_NAME
server {
    listen 80;
    server_name $MAIN_DOMAIN www.$MAIN_DOMAIN;
    server_tokens off;
    
    # Drop direct IP scans
    if (\$host ~* "^[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}$") {
        return 444;
    }
    
    return 301 https://\$host\$request_uri;
}

server {
    listen 443 ssl http2;
    server_name $MAIN_DOMAIN www.$MAIN_DOMAIN;
    server_tokens off;

    # Drop direct IP scans
    if (\$host ~* "^[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}$") {
        return 444;
    }

    access_log /var/log/nginx/access.log combined;
    error_log /var/log/nginx/error.log warn;

    ssl_certificate /etc/nginx/ssl/$MAIN_DOMAIN/cert.pem;
    ssl_certificate_key /etc/nginx/ssl/$MAIN_DOMAIN/key.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_prefer_server_ciphers on;
    ssl_ciphers 'ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:DHE-RSA-AES128-GCM-SHA256:DHE-RSA-AES256-GCM-SHA384';

    # Security Headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains; preload" always;

    root $WEB_DIR;
    index index.html;

    # Compression
    gzip on;
    gzip_vary on;
    gzip_proxied any;
    gzip_comp_level 6;
    gzip_types text/plain text/css text/xml application/json application/javascript application/rss+xml application/atom+xml image/svg+xml;

    # SPA routing - redirect all non-file routes to index.html
    location = /index.html {
        add_header Cache-Control "no-cache, no-store, must-revalidate";
        try_files \$uri =404;
    }

    location = / {
        add_header Cache-Control "no-cache, no-store, must-revalidate";
        try_files /index.html =404;
    }

    location ~ ^/(how-it-works|mentors(/[^/]+)?|pricing|login|signup|forgot-password|reset-password|verify-email|onboarding|terms|terms-of-service|privacy|privacy-policy|hub|kit|career-roadmap|ai-coach|learning-hub|mentee-dashboard|member-dashboard|mentee-sessions|member-sessions|mentee-profile|member-profile|masterclasses(/(player|checkout)/[^/]+|/[^/]+)?|session-room/[^/]+|mentee(/(dashboard|discovery|ai-match|mentor-profile|mentors/[^/]+|booking|payment|confirmed|sessions|calendar|session-room(/[^/]+)?|review|progress|coach|roadmap|learning|discussions|async-reviews|tasks|messages|billing|mentor/[^/]+|complete|payments|notifications|profile|trust|enterprise))?|member/(dashboard|discovery|ai-match|mentor-profile|mentors/[^/]+|booking|payment|confirmed|sessions|calendar|session-room(/[^/]+)?|review|progress|coach|roadmap|learning|discussions|async-reviews|tasks|messages|billing|mentor/[^/]+|complete|payments|notifications|profile|trust|enterprise|masterclasses)|mentor/(session-room(/[^/]+)?|messages|enterprise|trust|welcome|apply|submitted|review-status|classes|activation|dashboard|sessions|profile|prep|availability|earnings|plans|requests(/[^/]+)?|mentees|masterclasses|async-reviews|tasks|discussions))/?\$ {
        add_header Cache-Control "no-cache, no-store, must-revalidate";
        try_files \$uri /index.html;
    }

    error_page 404 /index.html;
    location / {
        add_header Cache-Control "no-cache, no-store, must-revalidate";
        try_files \$uri @notfound;
    }

    location @notfound {
        return 404;
    }

    # Progressive Web App (PWA) Service Worker, Manifest, and SEO files
    location ~* (?:sw\.js|manifest\.json|robots\.txt|sitemap\.xml)$ {
        expires -1;
        add_header Cache-Control "no-cache, no-store, must-revalidate";
        add_header Service-Worker-Allowed "/";
    }

    # Static assets long-term cache
    location ~* \.(?:ico|css|js|gif|jpe?g|png|woff2?|eot|ttf|svg|webp|avif)$ {
        expires 1y;
        add_header Cache-Control "public, max-age=31536000, immutable";
        access_log off;
    }
}
EOF
else
    cat << EOF > /etc/nginx/sites-available/$APP_NAME
server {
    listen 80;
    server_name _;
    server_tokens off;

    root $WEB_DIR;
    index index.html;

    location = /index.html {
        add_header Cache-Control "no-cache, no-store, must-revalidate";
        try_files \$uri =404;
    }

    location = / {
        add_header Cache-Control "no-cache, no-store, must-revalidate";
        try_files /index.html =404;
    }

    location ~ ^/(how-it-works|mentors(/[^/]+)?|pricing|login|signup|forgot-password|reset-password|verify-email|onboarding|terms|terms-of-service|privacy|privacy-policy|hub|kit|career-roadmap|ai-coach|learning-hub|mentee-dashboard|member-dashboard|mentee-sessions|member-sessions|mentee-profile|member-profile|masterclasses(/(player|checkout)/[^/]+|/[^/]+)?|session-room/[^/]+|mentee(/(dashboard|discovery|ai-match|mentor-profile|mentors/[^/]+|booking|payment|confirmed|sessions|calendar|session-room(/[^/]+)?|review|progress|coach|roadmap|learning|discussions|async-reviews|tasks|messages|billing|mentor/[^/]+|complete|payments|notifications|profile|trust|enterprise))?|member/(dashboard|discovery|ai-match|mentor-profile|mentors/[^/]+|booking|payment|confirmed|sessions|calendar|session-room(/[^/]+)?|review|progress|coach|roadmap|learning|discussions|async-reviews|tasks|messages|billing|mentor/[^/]+|complete|payments|notifications|profile|trust|enterprise|masterclasses)|mentor/(session-room(/[^/]+)?|messages|enterprise|trust|welcome|apply|submitted|review-status|classes|activation|dashboard|sessions|profile|prep|availability|earnings|plans|requests(/[^/]+)?|mentees|masterclasses|async-reviews|tasks|discussions))/?\$ {
        add_header Cache-Control "no-cache, no-store, must-revalidate";
        try_files \$uri /index.html;
    }

    error_page 404 /index.html;
    location / {
        add_header Cache-Control "no-cache, no-store, must-revalidate";
        try_files \$uri @notfound;
    }

    location @notfound {
        return 404;
    }

    location ~* (?:sw\.js|manifest\.json|robots\.txt|sitemap\.xml)$ {
        expires -1;
        add_header Cache-Control "no-cache, no-store, must-revalidate";
        add_header Service-Worker-Allowed "/";
    }

    location ~* \.(?:ico|css|js|gif|jpe?g|png|woff2?|eot|ttf|svg|webp|avif)$ {
        expires 1y;
        add_header Cache-Control "public, max-age=31536000, immutable";
        access_log off;
    }
}
EOF
fi

# Link and reload Nginx
ln -sf /etc/nginx/sites-available/$APP_NAME /etc/nginx/sites-enabled/
nginx -t && systemctl reload nginx || systemctl restart nginx
echo -e "${GREEN}✓ Nginx configured and reloaded for $APP_NAME${NC}"

# Optional Cloudflare Cache Purge
if [ -n "$CF_ZONE_ID" ] && [ -n "$CF_API_TOKEN" ]; then
    echo -e "${YELLOW}Purging Cloudflare cache for frontend...${NC}"
    CF_RESPONSE=$(curl -s -X POST "https://api.cloudflare.com/client/v4/zones/$CF_ZONE_ID/purge_cache" \
        -H "Authorization: Bearer $CF_API_TOKEN" \
        -H "Content-Type: application/json" \
        --data '{"purge_everything":true}')
    if echo "$CF_RESPONSE" | grep -q '"success":true'; then
        echo -e "${GREEN}✓ Cloudflare cache purged successfully${NC}"
    else
        echo -e "${YELLOW}⚠ Cloudflare purge status: $CF_RESPONSE${NC}"
    fi
fi

echo ""
echo -e "${BLUE}=====================================================${NC}"
echo -e "${GREEN}✓ Frontend Deployment Completed Successfully!        ${NC}"
echo -e "${BLUE}=====================================================${NC}"
echo -e "${CYAN}Public URL:    ${NC} https://$DEFAULT_DOMAIN"
echo -e "${CYAN}Web Root:      ${NC} $WEB_DIR"
echo -e "${CYAN}API Target:    ${NC} $API_BASE_URL"
echo ""
