# 🌐 NGINX Setup Guide for ShipIt - Local Ubuntu

This guide will help you install and configure NGINX on your local Ubuntu machine with the same structure as your production servers.

---

## 📋 Prerequisites

- Ubuntu/Debian-based system
- `sudo` access
- ShipIt already running at http://localhost:8888

---

## 🚀 Quick Setup (Automated)

### Step 1: Run the Setup Script

```bash
cd /home/harsh/Files/ShipIt
sudo ./setup-nginx.sh
```

This script will:
- ✅ Install NGINX
- ✅ Create `/etc/nginx/sites-available/` directory
- ✅ Create `/etc/nginx/sites-enabled/` directory
- ✅ Configure NGINX to use sites-enabled
- ✅ Create a test configuration
- ✅ Start NGINX service

### Step 2: Verify Installation

```bash
# Check NGINX status
sudo systemctl status nginx

# Test the setup
curl http://localhost
# Should return: ShipIt NGINX is working! ✅
```

---

## 📁 Directory Structure

After setup, you'll have:

```
/etc/nginx/
├── nginx.conf                    # Main NGINX configuration
├── nginx.conf.backup             # Backup of original config
├── sites-available/              # All available site configs
│   └── shipit-test.conf          # Test configuration
└── sites-enabled/                # Active site configs (symlinks)
    └── shipit-test.conf          # Symlink to sites-available
```

---

## 🧪 Complete Test Workflow

### 1. Add Test Domain to /etc/hosts

```bash
sudo nano /etc/hosts
```

Add this line:
```
127.0.0.1    demo.example.com
127.0.0.1    myapp.local
```

Save and exit (Ctrl+X, Y, Enter).

### 2. Deploy Application Using ShipIt

1. Open http://localhost:8888
2. Fill in configuration:
   ```
   Project Name: test-deployment
   Domain: demo.example.com
   
   Frontend:
     ✅ Enabled
     Repo: git@bitbucket.org:veefin/veetick-fe.git
     Branch: qa
     Port: 3000
   
   Backend:
     ✅ Enabled
     Repo: git@bitbucket.org:veefin/veetick-be.git
     Branch: dev
     Port: 8080
   
   Database:
     ✅ Enabled
     DB Name: test_db
     DB User: test_user
     DB Password: test123
   ```

3. Click "🚀 Run Real Test"
4. Wait for all 9 phases to complete

### 3. Deploy NGINX Configuration

After Phase 9 completes, you'll see the generated config path. Deploy it:

```bash
# Using the helper script (recommended)
sudo ./deploy-nginx-config.sh \
  /tmp/shipit-web/test-deployment/demo.example.com.conf \
  demo.example.com
```

**OR manually:**

```bash
# Copy config to sites-available
sudo cp /tmp/shipit-web/test-deployment/demo.example.com.conf \
  /etc/nginx/sites-available/demo.example.com.conf

# Create symlink to sites-enabled
sudo ln -s /etc/nginx/sites-available/demo.example.com.conf \
  /etc/nginx/sites-enabled/demo.example.com.conf

# Test configuration
sudo nginx -t

# Reload NGINX
sudo systemctl reload nginx
```

### 4. Access Your Application

```bash
# Test in terminal
curl http://demo.example.com

# Or open in browser
http://demo.example.com
```

You should see your frontend application! 🎉

---

## 🛠️ Manual Setup (If Automated Script Fails)

### Step 1: Install NGINX

```bash
sudo apt-get update
sudo apt-get install -y nginx
```

### Step 2: Create Directory Structure

```bash
sudo mkdir -p /etc/nginx/sites-available
sudo mkdir -p /etc/nginx/sites-enabled
```

### Step 3: Configure NGINX

Edit the main NGINX configuration:

```bash
sudo nano /etc/nginx/nginx.conf
```

Add this line inside the `http {` block:

```nginx
http {
    # ... existing config ...
    
    # Include sites-enabled configurations
    include /etc/nginx/sites-enabled/*;
    
    # ... rest of config ...
}
```

### Step 4: Remove Default Site

```bash
sudo rm /etc/nginx/sites-enabled/default
```

### Step 5: Test and Restart

```bash
sudo nginx -t
sudo systemctl restart nginx
sudo systemctl enable nginx
```

---

## 📊 Useful Commands

### NGINX Service Management

```bash
# Start NGINX
sudo systemctl start nginx

# Stop NGINX
sudo systemctl stop nginx

# Restart NGINX
sudo systemctl restart nginx

# Reload NGINX (without dropping connections)
sudo systemctl reload nginx

# Check status
sudo systemctl status nginx

# Enable on boot
sudo systemctl enable nginx
```

### Configuration Management

```bash
# Test configuration
sudo nginx -t

# List available sites
ls -la /etc/nginx/sites-available/

# List enabled sites
ls -la /etc/nginx/sites-enabled/

# View NGINX version
nginx -v

# View detailed version info
nginx -V
```

### Log Management

```bash
# View access logs
sudo tail -f /var/log/nginx/access.log

# View error logs
sudo tail -f /var/log/nginx/error.log

# View specific domain logs
sudo tail -f /var/log/nginx/demo.example.com_access.log
sudo tail -f /var/log/nginx/demo.example.com_error.log
```

---

## 🔧 Troubleshooting

### Issue: Port 80 Already in Use

```bash
# Check what's using port 80
sudo lsof -i :80

# Or
sudo netstat -tulpn | grep :80

# Stop conflicting service (e.g., Apache)
sudo systemctl stop apache2
sudo systemctl disable apache2
```

### Issue: NGINX Configuration Test Fails

```bash
# Test configuration and see detailed errors
sudo nginx -t

# Check syntax of specific config
sudo nginx -t -c /etc/nginx/sites-available/demo.example.com.conf
```

### Issue: Permission Denied

```bash
# Fix permissions
sudo chown -R www-data:www-data /var/log/nginx/
sudo chmod -R 755 /etc/nginx/sites-available/
sudo chmod -R 755 /etc/nginx/sites-enabled/
```

### Issue: Can't Access Domain

```bash
# Verify /etc/hosts entry
cat /etc/hosts | grep demo.example.com

# Test DNS resolution
ping demo.example.com

# Check if NGINX is listening
sudo netstat -tulpn | grep nginx

# Check firewall
sudo ufw status
```

---

## 🗑️ Removing a Site Configuration

```bash
# Remove symlink from sites-enabled
sudo rm /etc/nginx/sites-enabled/demo.example.com.conf

# Remove config from sites-available
sudo rm /etc/nginx/sites-available/demo.example.com.conf

# Reload NGINX
sudo systemctl reload nginx
```

---

## 📋 Example NGINX Configuration

Here's what a ShipIt-generated config looks like:

```nginx
server {
    listen 80;
    server_name demo.example.com;

    # Security headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;

    # Logging
    access_log /var/log/nginx/demo.example.com_access.log;
    error_log /var/log/nginx/demo.example.com_error.log;

    # Client body size limit
    client_max_body_size 100M;

    # Backend API routing
    location /api {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
    }

    # Frontend routing
    location / {
        proxy_pass http://localhost:3000;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
    }
}
```

---

## ✅ Verification Checklist

- [ ] NGINX installed and running
- [ ] `/etc/nginx/sites-available/` directory exists
- [ ] `/etc/nginx/sites-enabled/` directory exists
- [ ] `nginx.conf` includes sites-enabled
- [ ] Test configuration works (`curl http://localhost`)
- [ ] Domain added to `/etc/hosts`
- [ ] ShipIt deployment completed (all 9 phases)
- [ ] NGINX config deployed and symlinked
- [ ] Application accessible via domain

---

## 🎯 Next Steps

1. ✅ Run `sudo ./setup-nginx.sh`
2. ✅ Add your domain to `/etc/hosts`
3. ✅ Deploy your app using ShipIt Web UI
4. ✅ Deploy NGINX config using `sudo ./deploy-nginx-config.sh`
5. ✅ Access your app at `http://your-domain.com`

---

**Your local machine is now configured exactly like your production servers!** 🎉

