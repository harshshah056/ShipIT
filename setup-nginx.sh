#!/bin/bash

# NGINX Setup Script for ShipIt
# This script installs and configures NGINX with sites-available/sites-enabled structure

set -e  # Exit on error

echo "╔══════════════════════════════════════════════════════════════╗"
echo "║          NGINX Setup for ShipIt - Local Ubuntu              ║"
echo "╚══════════════════════════════════════════════════════════════╝"
echo ""

# Check if running as root
if [ "$EUID" -ne 0 ]; then 
    echo "❌ This script must be run as root (use sudo)"
    exit 1
fi

echo "📦 Step 1: Installing NGINX..."
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Update package list
apt-get update -qq

# Install NGINX
apt-get install -y nginx

echo "✅ NGINX installed successfully"
echo ""

echo "📁 Step 2: Creating directory structure..."
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Create sites-available and sites-enabled directories
mkdir -p /etc/nginx/sites-available
mkdir -p /etc/nginx/sites-enabled

echo "✅ Created /etc/nginx/sites-available/"
echo "✅ Created /etc/nginx/sites-enabled/"
echo ""

echo "⚙️  Step 3: Configuring NGINX main config..."
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Backup original nginx.conf
if [ ! -f /etc/nginx/nginx.conf.backup ]; then
    cp /etc/nginx/nginx.conf /etc/nginx/nginx.conf.backup
    echo "✅ Backed up original nginx.conf to nginx.conf.backup"
fi

# Check if sites-enabled include already exists
if ! grep -q "include /etc/nginx/sites-enabled/\*;" /etc/nginx/nginx.conf; then
    # Add include directive for sites-enabled
    sed -i '/http {/a \    # Include sites-enabled configurations\n    include /etc/nginx/sites-enabled/*;' /etc/nginx/nginx.conf
    echo "✅ Added sites-enabled include to nginx.conf"
else
    echo "✅ sites-enabled include already exists in nginx.conf"
fi

# Remove default site if it exists in sites-enabled
if [ -f /etc/nginx/sites-enabled/default ]; then
    rm /etc/nginx/sites-enabled/default
    echo "✅ Removed default site from sites-enabled"
fi

echo ""

echo "🧪 Step 4: Creating test configuration..."
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Create a test configuration
cat > /etc/nginx/sites-available/shipit-test.conf << 'EOF'
# ShipIt Test Configuration
# This is a test config to verify NGINX setup

server {
    listen 80;
    server_name shipit.test localhost;

    location / {
        return 200 "ShipIt NGINX is working! ✅\n";
        add_header Content-Type text/plain;
    }

    location /health {
        return 200 "OK\n";
        add_header Content-Type text/plain;
    }
}
EOF

echo "✅ Created test configuration: /etc/nginx/sites-available/shipit-test.conf"

# Create symlink
ln -sf /etc/nginx/sites-available/shipit-test.conf /etc/nginx/sites-enabled/shipit-test.conf
echo "✅ Created symlink: /etc/nginx/sites-enabled/shipit-test.conf"
echo ""

echo "🔍 Step 5: Testing NGINX configuration..."
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Test NGINX configuration
if nginx -t; then
    echo "✅ NGINX configuration is valid"
else
    echo "❌ NGINX configuration test failed"
    exit 1
fi
echo ""

echo "🔄 Step 6: Starting NGINX service..."
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Enable NGINX to start on boot
systemctl enable nginx

# Restart NGINX
systemctl restart nginx

# Check status
if systemctl is-active --quiet nginx; then
    echo "✅ NGINX is running"
else
    echo "❌ NGINX failed to start"
    systemctl status nginx
    exit 1
fi
echo ""

echo "📊 Step 7: Verifying setup..."
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Display NGINX version
nginx -v

# Display directory structure
echo ""
echo "Directory structure:"
ls -la /etc/nginx/sites-available/
echo ""
ls -la /etc/nginx/sites-enabled/
echo ""

echo "╔══════════════════════════════════════════════════════════════╗"
echo "║                  ✅ NGINX Setup Complete!                    ║"
echo "╚══════════════════════════════════════════════════════════════╝"
echo ""
echo "📋 Summary:"
echo "   • NGINX installed and running"
echo "   • Directory structure created:"
echo "     - /etc/nginx/sites-available/"
echo "     - /etc/nginx/sites-enabled/"
echo "   • Test configuration deployed"
echo ""
echo "🧪 Test your setup:"
echo "   curl http://localhost"
echo "   # Should return: ShipIt NGINX is working! ✅"
echo ""
echo "📁 Configuration files:"
echo "   • Main config: /etc/nginx/nginx.conf"
echo "   • Backup: /etc/nginx/nginx.conf.backup"
echo "   • Sites available: /etc/nginx/sites-available/"
echo "   • Sites enabled: /etc/nginx/sites-enabled/"
echo ""
echo "🚀 Next steps:"
echo "   1. Add domain to /etc/hosts:"
echo "      sudo nano /etc/hosts"
echo "      # Add: 127.0.0.1    demo.example.com"
echo ""
echo "   2. Deploy your app using ShipIt Web UI"
echo "      http://localhost:8888"
echo ""
echo "   3. Copy generated NGINX config:"
echo "      sudo cp /tmp/shipit-web/PROJECT/DOMAIN.conf /etc/nginx/sites-available/"
echo "      sudo ln -s /etc/nginx/sites-available/DOMAIN.conf /etc/nginx/sites-enabled/"
echo "      sudo nginx -t"
echo "      sudo systemctl reload nginx"
echo ""
echo "✅ NGINX is ready for ShipIt deployments!"

