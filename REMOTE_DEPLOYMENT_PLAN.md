# Remote Deployment Feature - Implementation Plan

## 🎯 **Goal**
Add capability to deploy applications to remote servers via SSH instead of only local deployment.

---

## 📋 **Feature Overview**

### **Current State:**
- ShipIt deploys to **localhost** only
- Docker containers run on the same machine as ShipIt
- No remote server support

### **Target State:**
- Support **remote server deployment** via SSH
- User provides destination IP/hostname
- Secure authentication via SSH keys or password
- Transfer Docker images/compose files to remote server
- Execute deployment commands remotely

---

## 🔐 **Authentication Methods**

### **Option 1: SSH Key-Based (Recommended)**
✅ **Most Secure**
- User provides path to private SSH key
- No password stored in config
- Standard practice for production deployments

**Configuration:**
```yaml
remote:
  enabled: true
  host: 192.168.1.100
  port: 22
  user: deploy
  auth_method: ssh_key
  ssh_key_path: ~/.ssh/id_rsa
```

### **Option 2: Password-Based**
⚠️ **Less Secure** (for development/testing)
- User provides password in config
- Simpler setup but less secure

**Configuration:**
```yaml
remote:
  enabled: true
  host: 192.168.1.100
  port: 22
  user: deploy
  auth_method: password
  password: secret123
```

### **Option 3: SSH Agent**
✅ **Best for Development**
- Uses SSH agent for key management
- No key path needed in config

**Configuration:**
```yaml
remote:
  enabled: true
  host: 192.168.1.100
  port: 22
  user: deploy
  auth_method: agent
```

---

## 🏗️ **Architecture Design**

### **Deployment Modes:**

#### **Mode 1: Local Deployment (Current)**
```
ShipIt → Docker (localhost) → Containers
```

#### **Mode 2: Remote Deployment (New)**
```
ShipIt → SSH → Remote Server → Docker → Containers
```

### **Remote Deployment Flow:**

1. **Phase 1-5: Local Build** (unchanged)
   - Config validation
   - Git clone
   - Stack detection
   - Dockerfile generation
   - Compose file generation

2. **Phase 6: Database Provisioning**
   - Connect to remote MySQL via SSH tunnel
   - Create database on remote server

3. **Phase 7: Transfer Artifacts**
   - Transfer Dockerfiles via SCP/SFTP
   - Transfer docker-compose.yml
   - Transfer source code (or build locally and transfer images)

4. **Phase 8: Remote Deployment**
   - SSH into remote server
   - Execute `docker-compose build`
   - Execute `docker-compose up -d`
   - Stream logs back to ShipIt

---

## 📦 **Required Go Packages**

```bash
go get golang.org/x/crypto/ssh
go get github.com/pkg/sftp
```

---

## 🗂️ **File Structure Changes**

### **New Files:**
```
internal/remote/
├── connection.go      # SSH connection management
├── deployer.go        # Remote command execution
├── transfer.go        # SCP/SFTP file transfers
└── tunnel.go          # SSH tunneling for MySQL
```

### **Modified Files:**
```
internal/config/types.go           # Add RemoteConfig struct
internal/deploy/engine.go          # Add remote deployment logic
web/index.html                     # Add remote deployment form
web/style.css                      # Style remote deployment section
web/script.js                      # Handle remote config in YAML
examples/fullstack-remote.yaml     # Example remote deployment
```

---

## ✅ **Implementation Checklist**

### **Phase 1: Planning & Design** ✓
- [x] Research authentication methods
- [x] Design configuration schema
- [x] Design deployment flow
- [x] Plan file structure

### **Phase 2: Backend Implementation**
- [ ] Add SSH client package
- [ ] Create `internal/remote/connection.go`
- [ ] Create `internal/remote/deployer.go`
- [ ] Create `internal/remote/transfer.go`
- [ ] Update `internal/config/types.go`
- [ ] Update `internal/deploy/engine.go`

### **Phase 3: Frontend Implementation**
- [ ] Update `web/index.html` with remote section
- [ ] Update `web/style.css`
- [ ] Update `web/script.js`

### **Phase 4: Testing & Documentation**
- [ ] Write unit tests
- [ ] Write integration tests
- [ ] Create `REMOTE_DEPLOYMENT.md` guide
- [ ] Update example YAMLs
- [ ] Update README.md

---

## 🔧 **Configuration Schema**

```yaml
# New remote section in deployment config
remote:
  enabled: true              # Enable remote deployment
  host: 192.168.1.100       # IP or hostname
  port: 22                  # SSH port (default: 22)
  user: deploy              # SSH user
  auth_method: ssh_key      # ssh_key | password | agent
  ssh_key_path: ~/.ssh/id_rsa  # Path to private key (if ssh_key)
  password: secret          # Password (if password method)
  docker_host: unix:///var/run/docker.sock  # Docker socket on remote
  workspace: /opt/deployments  # Remote workspace path
```

---

*Next: Start implementation with backend components*

