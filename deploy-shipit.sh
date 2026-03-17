#!/bin/bash

# ShipIt Deployment Script
# Deploys ShipIt on shipit.com domain

set -e

echo "╔══════════════════════════════════════════════════════════════╗"
echo "║          ShipIt Domain Deployment Script                    ║"
echo "╚══════════════════════════════════════════════════════════════╝"
echo ""

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

DOMAIN="shipit.com"
CONFIG_FILE="shipit.com.conf"

echo -e "${YELLOW}📋 Configuration Details:${NC}"
echo "   Domain: $DOMAIN"
echo "   Config: $CONFIG_FILE"
echo "   Backend: localhost:8888"
echo ""

# Check if running as root
if [ "$EUID" -ne 0 ]; then 
    echo -e "${RED}❌ This script must be run as root (use sudo)${NC}"
    exit 1
fi

# Check if config file exists
if [ ! -f "$CONFIG_FILE" ]; then
    echo -e "${RED}❌ Config file not found: $CONFIG_FILE${NC}"
    exit 1
fi

# Check if Nginx is installed
if ! command -v nginx &> /dev/null; then
    echo -e "${RED}❌ Nginx is not installed${NC}"
    echo "   Install it with: sudo apt install nginx"
    exit 1
fi

echo -e "${GREEN}✅ Prerequisites check passed${NC}"
echo ""

# Step 1: Copy configuration
echo -e "${YELLOW}📄 Step 1: Deploying Nginx configuration...${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

AVAILABLE_PATH="/etc/nginx/sites-available/${DOMAIN}.conf"
ENABLED_PATH="/etc/nginx/sites-enabled/${DOMAIN}.conf"

# Copy to sites-available
cp "$CONFIG_FILE" "$AVAILABLE_PATH"
echo -e "${GREEN}✅ Copied to: $AVAILABLE_PATH${NC}"

# Create symlink to sites-enabled
if [ -L "$ENABLED_PATH" ]; then
    rm "$ENABLED_PATH"
    echo "   Removed old symlink"
fi

ln -s "$AVAILABLE_PATH" "$ENABLED_PATH"
echo -e "${GREEN}✅ Symlinked to: $ENABLED_PATH${NC}"
echo ""

# Step 2: Test Nginx configuration
echo -e "${YELLOW}🔍 Step 2: Testing Nginx configuration...${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

if nginx -t; then
    echo -e "${GREEN}✅ Nginx configuration is valid${NC}"
else
    echo -e "${RED}❌ Nginx configuration test failed${NC}"
    echo "   Rolling back..."
    rm "$ENABLED_PATH"
    rm "$AVAILABLE_PATH"
    exit 1
fi
echo ""

# Step 3: Reload Nginx
echo -e "${YELLOW}🔄 Step 3: Reloading Nginx...${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

systemctl reload nginx
echo -e "${GREEN}✅ Nginx reloaded successfully${NC}"
echo ""

# Step 4: Verify
echo -e "${YELLOW}✅ Step 4: Deployment Summary${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo -e "${GREEN}✅ ShipIt is now deployed on: http://${DOMAIN}${NC}"
echo ""
echo "📝 Configuration files:"
echo "   • Available: $AVAILABLE_PATH"
echo "   • Enabled: $ENABLED_PATH"
echo ""
echo "🔍 Verify deployment:"
echo "   • Check Nginx status: systemctl status nginx"
echo "   • View access logs: tail -f /var/log/nginx/shipit.com.access.log"
echo "   • View error logs: tail -f /var/log/nginx/shipit.com.error.log"
echo ""
echo "🌐 Access ShipIt:"
echo "   • Open browser: http://shipit.com"
echo ""
echo -e "${GREEN}🎉 Deployment complete!${NC}"

