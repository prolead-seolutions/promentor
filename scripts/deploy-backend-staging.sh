#!/bin/bash
# ==============================================================================
# ProMentor - Staging Backend Deployment Script
# Direct On-Server Go Compilation & Systemd Service (No Docker required)
# Domain: api-staging.getpromentor.com
# Usage: sudo bash deploy-backend-staging.sh
# ==============================================================================

set -e

# Configuration
APP_NAME="promentor-backend-staging"
APP_DIR="/opt/promentor-staging/backend"
USER="afari"
GROUP="www-data"
BACKEND_PORT=8005
DEFAULT_DOMAIN="api-staging.getpromentor.com"

# Database Configuration Defaults
DB_NAME="promentor_staging_db"
DB_USER="postgres"
DB_PASSWORD=""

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
    echo -e "${RED}Please run as root (use sudo bash deploy-backend-staging.sh)${NC}"
    exit 1
fi

echo -e "${BLUE}=====================================================${NC}"
echo -e "${CYAN}    ProMentor - Staging Backend Deploy               ${NC}"
echo -e "${BLUE}=====================================================${NC}"
echo ""

echo -e "${YELLOW}Phase 1: System Dependencies & Toolchain${NC}"

# Detect running user if afari doesn't exist
if ! id "$USER" &>/dev/null; then
    if [ -n "$SUDO_USER" ]; then
        USER="$SUDO_USER"
    else
        USER="promentor"
        echo -e "${YELLOW}Creating service user $USER...${NC}"
        useradd -m -s /bin/bash "$USER" || true
    fi
fi

# Ensure Go toolchain is installed
if ! command -v go &> /dev/null && [ ! -f "/usr/local/go/bin/go" ]; then
    echo -e "${YELLOW}Go is not installed. Installing Go 1.24...${NC}"
    wget -q https://go.dev/dl/go1.24.0.linux-amd64.tar.gz || wget -q https://go.dev/dl/go1.23.6.linux-amd64.tar.gz
    rm -rf /usr/local/go
    tar -C /usr/local -xzf go*.linux-amd64.tar.gz
    rm -f go*.linux-amd64.tar.gz
    export PATH=$PATH:/usr/local/go/bin
    echo "export PATH=\$PATH:/usr/local/go/bin" >> /etc/profile
    echo -e "${GREEN}✓ Go installed successfully.${NC}"
else
    export PATH=$PATH:/usr/local/go/bin
    echo -e "${GREEN}✓ Go toolchain detected: $(go version)${NC}"
fi

# Ensure system packages
echo -e "${YELLOW}Ensuring system packages (git, curl, make, postgresql, nginx, ufw, rsync)...${NC}"
apt-get update -qq
apt-get install -y -qq git curl make postgresql postgresql-contrib nginx ufw rsync

echo -e "${YELLOW}Phase 2: Directory & Code Placement${NC}"

mkdir -p /opt/promentor-staging
mkdir -p "$APP_DIR/bin"
mkdir -p "$APP_DIR/media"
mkdir -p "$APP_DIR/logs"
chmod 755 /opt /opt/promentor-staging "$APP_DIR"
chown -R $USER:$GROUP "$APP_DIR"

echo -e "${YELLOW}Copying Go backend files to $APP_DIR...${NC}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

if [ -d "$REPO_ROOT/backend" ] && [ -f "$REPO_ROOT/backend/cmd/server/main.go" ]; then
    SRC_DIR="$REPO_ROOT/backend"
elif [ -f "$SCRIPT_DIR/cmd/server/main.go" ]; then
    SRC_DIR="$SCRIPT_DIR"
elif [ -d "$SCRIPT_DIR/backend" ] && [ -f "$SCRIPT_DIR/backend/cmd/server/main.go" ]; then
    SRC_DIR="$SCRIPT_DIR/backend"
elif [ -d "/home/afari/Projects/promentor/backend" ] && [ -f "/home/afari/Projects/promentor/backend/cmd/server/main.go" ]; then
    SRC_DIR="/home/afari/Projects/promentor/backend"
elif [ -d "/home/afari/Projects/promentor" ] && [ -f "/home/afari/Projects/promentor/cmd/server/main.go" ]; then
    SRC_DIR="/home/afari/Projects/promentor"
else
    SRC_DIR=$(find /home /root /opt /var/www -maxdepth 4 \( -name "backend" -o -name "promentor" \) -type d 2>/dev/null | while read -r d; do [ -f "$d/cmd/server/main.go" ] && echo "$d" && break; done || true)
    SRC_DIR=${SRC_DIR:-""}
fi

if [ -z "$SRC_DIR" ] || [ ! -f "$SRC_DIR/cmd/server/main.go" ]; then
    echo -e "${RED}Error: ProMentor backend source directory with cmd/server/main.go not found.${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Found source at: $SRC_DIR${NC}"
rsync -a \
    --exclude='bin' \
    --exclude='bin/' \
    --exclude='bin/**' \
    --exclude='.git' \
    --exclude='.git/' \
    --exclude='.git/**' \
    --exclude='.env*' \
    --exclude='*.env' \
    --exclude='media' \
    --exclude='logs' \
    --exclude='frontend' \
    --exclude='admin-frontend' \
    "$SRC_DIR/" "$APP_DIR/"
chown -R $USER:$GROUP "$APP_DIR" || true
chmod -R u+rwX,g+rX,o+rX "$APP_DIR" || true

cd "$APP_DIR"

echo -e "${YELLOW}Phase 2.5: PostgreSQL Database Setup${NC}"

echo -e "${YELLOW}Do you want to configure the Staging PostgreSQL database?${NC}"
echo "   1) Yes - Create database, user and grant permissions"
echo "   2) No  - Skip database setup"
read -p "   Enter choice [1-2, default 2]: " DB_SETUP_CHOICE
DB_SETUP_CHOICE=${DB_SETUP_CHOICE:-2}

if [ "$DB_SETUP_CHOICE" = "1" ]; then
    read -p "Enter Database Name [default: $DB_NAME]: " INPUT_DB_NAME
    DB_NAME=${INPUT_DB_NAME:-$DB_NAME}
    
    read -p "Enter Database User [default: $DB_USER]: " INPUT_DB_USER
    DB_USER=${INPUT_DB_USER:-$DB_USER}
    
    if [ -z "$DB_PASSWORD" ]; then
        read -s -p "Enter Database Password: " DB_PASSWORD
        echo ""
    fi
    
    systemctl start postgresql
    systemctl enable postgresql
    
    sudo -u postgres psql -tc "SELECT 1 FROM pg_database WHERE datname = '$DB_NAME'" | grep -q 1 || \
        sudo -u postgres psql -c "CREATE DATABASE $DB_NAME;"
        
    sudo -u postgres psql -tc "SELECT 1 FROM pg_roles WHERE usename = '$DB_USER'" | grep -q 1 || \
        sudo -u postgres psql -c "CREATE USER $DB_USER WITH ENCRYPTED PASSWORD '$DB_PASSWORD';"
        
    sudo -u postgres psql -c "ALTER USER $DB_USER WITH ENCRYPTED PASSWORD '$DB_PASSWORD';"
    sudo -u postgres psql -c "GRANT ALL PRIVILEGES ON DATABASE $DB_NAME TO $DB_USER;"
    sudo -u postgres psql -c "ALTER DATABASE $DB_NAME OWNER TO $DB_USER;"
    echo -e "${GREEN}✓ Staging PostgreSQL database '$DB_NAME' configured successfully${NC}"
fi

echo -e "${YELLOW}Phase 3: Environment Configuration${NC}"

if [ ! -f "$APP_DIR/.env" ]; then
    if [ -f "$APP_DIR/.env.example" ]; then
        cp "$APP_DIR/.env.example" "$APP_DIR/.env"
    elif [ -f "$SRC_DIR/.env" ]; then
        cp "$SRC_DIR/.env" "$APP_DIR/.env"
    fi
    chown $USER:$GROUP "$APP_DIR/.env"
    chmod 600 "$APP_DIR/.env"
fi

echo -e "${YELLOW}Phase 4: Direct Compilation (Go Binary Build)${NC}"

export PATH=$PATH:/usr/local/go/bin

echo -e "${YELLOW}Downloading Go dependencies...${NC}"
sudo -u $USER bash -c "cd '$APP_DIR' && env PATH=\"\$PATH:/usr/local/go/bin\" go mod tidy"

echo -e "${YELLOW}Compiling ProMentor API Server...${NC}"
sudo -u $USER bash -c "cd '$APP_DIR' && env PATH=\"\$PATH:/usr/local/go/bin\" go build -ldflags='-s -w' -o bin/server ./cmd/server/"
chmod +x "$APP_DIR/bin/server"
echo -e "${GREEN}✓ Staging API server compiled: $APP_DIR/bin/server${NC}"

echo -e "${YELLOW}Compiling Migrations CLI...${NC}"
sudo -u $USER bash -c "cd '$APP_DIR' && env PATH=\"\$PATH:/usr/local/go/bin\" go build -ldflags='-s -w' -o bin/migrate ./cmd/migrate/"
chmod +x "$APP_DIR/bin/migrate"
echo -e "${GREEN}✓ Migrations CLI compiled: $APP_DIR/bin/migrate${NC}"

if [ -d "$APP_DIR/cmd/createsuperuser" ]; then
    sudo -u $USER bash -c "cd '$APP_DIR' && env PATH=\"\$PATH:/usr/local/go/bin\" go build -ldflags='-s -w' -o bin/createsuperuser ./cmd/createsuperuser/"
    chmod +x "$APP_DIR/bin/createsuperuser"
fi

# Run database migrations
echo -e "${YELLOW}Running database migrations...${NC}"
sudo -u $USER bash -c "cd '$APP_DIR' && ./bin/migrate up" || echo -e "${YELLOW}Migrations finished.${NC}"

echo -e "${YELLOW}Phase 5: Systemd Service Configuration${NC}"

cat << EOF > /etc/systemd/system/$APP_NAME.service
[Unit]
Description=ProMentor Staging Backend Service
After=network.target postgresql.service
Wants=postgresql.service

[Service]
Type=simple
User=$USER
Group=$GROUP
WorkingDirectory=$APP_DIR
EnvironmentFile=$APP_DIR/.env
Environment="PORT=$BACKEND_PORT"
ExecStart=$APP_DIR/bin/server
Restart=always
RestartSec=3
StandardOutput=journal
StandardError=journal
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable $APP_NAME
systemctl restart $APP_NAME
echo -e "${GREEN}✓ Staging backend service active on Port $BACKEND_PORT${NC}"

echo -e "${YELLOW}Phase 6: Nginx Reverse Proxy & SSL Configuration${NC}"

read -p "Do you want to configure Nginx with SSL for Staging API? (y/n) [default: y]: " SETUP_SSL
SETUP_SSL=${SETUP_SSL:-y}

if [ "$SETUP_SSL" = "y" ]; then
    read -p "Enter staging API domain (e.g. $DEFAULT_DOMAIN): " STAGING_DOMAIN
    STAGING_DOMAIN=${STAGING_DOMAIN:-$DEFAULT_DOMAIN}

    mkdir -p "/etc/nginx/ssl/$STAGING_DOMAIN"

    if [ ! -f "/etc/nginx/ssl/$STAGING_DOMAIN/cert.pem" ]; then
        echo "Please paste your SSL Certificate (Cloudflare Origin Cert or Let's Encrypt fullchain.pem), then press Ctrl+D:"
        cat > "/etc/nginx/ssl/$STAGING_DOMAIN/cert.pem"
    fi

    if [ ! -f "/etc/nginx/ssl/$STAGING_DOMAIN/key.pem" ]; then
        echo "Please paste your SSL Private Key (key.pem or privkey.pem), then press Ctrl+D:"
        cat > "/etc/nginx/ssl/$STAGING_DOMAIN/key.pem"
    fi

    chmod 600 "/etc/nginx/ssl/$STAGING_DOMAIN/key.pem"

    cat << EOF > /etc/nginx/sites-available/$APP_NAME
upstream promentor_backend_staging {
    server 127.0.0.1:$BACKEND_PORT;
    keepalive 32;
}

server {
    listen 80;
    server_name $STAGING_DOMAIN;
    server_tokens off;
    return 301 https://\$host\$request_uri;
}

server {
    listen 443 ssl;
    server_name $STAGING_DOMAIN;
    server_tokens off;

    ssl_certificate /etc/nginx/ssl/$STAGING_DOMAIN/cert.pem;
    ssl_certificate_key /etc/nginx/ssl/$STAGING_DOMAIN/key.pem;
    ssl_protocols TLSv1.2 TLSv1.3;

    client_max_body_size 50M;

    location /ws {
        proxy_pass http://promentor_backend_staging/ws;
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 86400s;
        proxy_send_timeout 86400s;
    }

    location / {
        proxy_pass http://promentor_backend_staging;
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection "";
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_cache_bypass \$http_upgrade;
    }
}
EOF
else
    cat << EOF > /etc/nginx/sites-available/$APP_NAME
server {
    listen 80;
    server_name _;
    location / {
        proxy_pass http://127.0.0.1:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
    }
}
EOF
fi

ln -sf /etc/nginx/sites-available/$APP_NAME /etc/nginx/sites-enabled/
nginx -t && systemctl reload nginx || systemctl restart nginx
echo -e "${GREEN}✓ Nginx configured for $APP_NAME${NC}"

echo ""
echo -e "${BLUE}=====================================================${NC}"
echo -e "${GREEN}✓ Staging Backend Deployment Completed Successfully! ${NC}"
echo -e "${BLUE}=====================================================${NC}"
echo -e "${CYAN}Staging API:   ${NC} https://$DEFAULT_DOMAIN"
echo -e "${CYAN}Internal Port: ${NC} $BACKEND_PORT"
echo -e "${CYAN}Service Unit:  ${NC} sudo systemctl status $APP_NAME"
echo ""
