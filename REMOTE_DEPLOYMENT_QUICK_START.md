# Remote Deployment - Quick Start Guide

## 🚀 **Quick Start**

### **1. Prepare Your Remote Server**

#### **Install Docker & Docker Compose:**
```bash
# On remote server (Ubuntu/Debian)
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker $USER

# Install Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose
```

#### **Create Deployment User:**
```bash
# On remote server
sudo useradd -m -s /bin/bash deploy
sudo usermod -aG docker deploy
```

### **2. Set Up SSH Key Authentication**

#### **On Your Local Machine (ShipIt):**
```bash
# Generate SSH key if you don't have one
ssh-keygen -t rsa -b 4096 -C "shipit@deployment"

# Copy public key to remote server
ssh-copy-id deploy@192.168.1.100

# Test connection
ssh deploy@192.168.1.100 "docker --version"
```

### **3. Create Deployment Configuration**

**File:** `my-app-remote.yaml`
```yaml
project_name: my-awesome-app
domain: app.example.com

# Remote deployment configuration
remote:
  enabled: true
  host: 192.168.1.100
  port: 22
  user: deploy
  auth_method: ssh_key
  ssh_key_path: ~/.ssh/id_rsa
  workspace: /opt/deployments/my-awesome-app

frontend:
  repo: git@github.com:user/frontend.git
  port: 3000

backend:
  repo: git@github.com:user/backend.git
  port: 8080

database:
  enabled: true
  db_name: myapp_db
  db_user: myapp_user
  db_password: secure_password_123
```

### **4. Deploy!**

```bash
# Using ShipIt CLI (when implemented)
./shipit deploy my-app-remote.yaml

# Or via Web UI
# Navigate to http://localhost:8888
# Fill in the remote deployment form
# Click "Deploy Now"
```

---

## 🔐 **Authentication Methods**

### **Method 1: SSH Key (Recommended)**
```yaml
remote:
  auth_method: ssh_key
  ssh_key_path: ~/.ssh/id_rsa
```

**Pros:**
- ✅ Most secure
- ✅ No passwords in config
- ✅ Industry standard

**Setup:**
```bash
ssh-keygen -t rsa -b 4096
ssh-copy-id deploy@remote-server
```

### **Method 2: Password**
```yaml
remote:
  auth_method: password
  password: your_password
```

**Pros:**
- ✅ Simple setup

**Cons:**
- ⚠️ Password stored in config file
- ⚠️ Less secure

### **Method 3: SSH Agent**
```yaml
remote:
  auth_method: agent
```

**Pros:**
- ✅ No key path needed
- ✅ Uses system SSH agent

**Setup:**
```bash
eval $(ssh-agent)
ssh-add ~/.ssh/id_rsa
```

---

## 📋 **Configuration Reference**

### **Remote Section Fields:**

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `enabled` | bool | Yes | false | Enable remote deployment |
| `host` | string | Yes | - | Remote server IP or hostname |
| `port` | int | No | 22 | SSH port |
| `user` | string | Yes | - | SSH username |
| `auth_method` | string | Yes | - | `ssh_key`, `password`, or `agent` |
| `ssh_key_path` | string | Conditional | - | Path to private key (if `ssh_key`) |
| `password` | string | Conditional | - | Password (if `password`) |
| `workspace` | string | No | `/opt/deployments/{project_name}` | Remote workspace directory |
| `docker_host` | string | No | `unix:///var/run/docker.sock` | Docker socket path |

---

## 🔍 **Troubleshooting**

### **Connection Failed**
```
Error: failed to connect to 192.168.1.100:22
```

**Solutions:**
1. Check if SSH port is open: `telnet 192.168.1.100 22`
2. Verify firewall rules on remote server
3. Check SSH service: `sudo systemctl status ssh`

### **Authentication Failed**
```
Error: ssh: handshake failed: ssh: unable to authenticate
```

**Solutions:**
1. Verify SSH key is correct: `ssh -i ~/.ssh/id_rsa deploy@192.168.1.100`
2. Check key permissions: `chmod 600 ~/.ssh/id_rsa`
3. Verify public key is in `~/.ssh/authorized_keys` on remote

### **Docker Not Found**
```
Error: Docker not found on remote server
```

**Solutions:**
1. Install Docker on remote server
2. Add user to docker group: `sudo usermod -aG docker deploy`
3. Logout and login again

### **Permission Denied**
```
Error: failed to create directory /opt/deployments
```

**Solutions:**
1. Create directory with proper permissions:
   ```bash
   sudo mkdir -p /opt/deployments
   sudo chown deploy:deploy /opt/deployments
   ```

---

## 📊 **Deployment Flow**

```
Local Machine (ShipIt)          Remote Server
┌─────────────────┐            ┌─────────────────┐
│ 1. Parse YAML   │            │                 │
│ 2. Validate     │            │                 │
│ 3. Clone Repos  │            │                 │
│ 4. Detect Stack │            │                 │
│ 5. Gen Dockerfile│           │                 │
│ 6. Gen Compose  │            │                 │
└─────────────────┘            └─────────────────┘
        │                               │
        │  7. SSH Connect               │
        ├──────────────────────────────→│
        │                               │
        │  8. Transfer Files            │
        ├──────────────────────────────→│
        │                               │
        │  9. docker-compose build      │
        ├──────────────────────────────→│
        │                               │
        │  10. docker-compose up        │
        ├──────────────────────────────→│
        │                               │
        │  11. Stream Logs              │
        │←──────────────────────────────┤
        │                               │
```

---

## ✅ **Best Practices**

1. **Use SSH Keys**: Always prefer SSH key authentication over passwords
2. **Dedicated User**: Create a dedicated deployment user on remote server
3. **Firewall**: Only allow SSH from trusted IPs
4. **Workspace**: Use separate workspace directories for each project
5. **Backups**: Backup your SSH keys securely
6. **Testing**: Test SSH connection manually before deploying

---

**Ready to deploy to remote servers!** 🚀

