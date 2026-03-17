#!/bin/bash

# Test deployment for Veetick Frontend

echo "🚀 Testing ShipIt Deployment - Veetick Frontend"
echo "================================================"
echo ""

# Deployment configuration
cat > /tmp/veetick-deploy.json <<EOF
{
  "project_name": "veetick",
  "domain": "veetick.local",
  "frontend": {
    "repo": "git@bitbucket.org:veefin/veetick-fe.git",
    "branch": "main",
    "port": 3000,
    "stack": "auto"
  }
}
EOF

echo "📋 Deployment Configuration:"
cat /tmp/veetick-deploy.json
echo ""
echo ""

echo "🔄 Starting deployment..."
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# Send deployment request
curl -X POST http://localhost:8888/api/deploy \
  -H "Content-Type: application/json" \
  -d @/tmp/veetick-deploy.json \
  2>/dev/null | jq '.' || echo "Deployment request sent (install jq for formatted output)"

echo ""
echo "✅ Deployment test complete!"
echo ""
echo "📁 Check deployment files at: /tmp/shipit-web/veetick/"
echo "🌐 If successful, access at: http://veetick.local"
echo ""
echo "💡 Don't forget to add to /etc/hosts:"
echo "   127.0.0.1    veetick.local"

